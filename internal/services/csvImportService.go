package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"course-selection-platform/internal/models"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const maxImportCSVSize = 5 << 20

var allowedCSVTemplates = map[string]bool{
	"faculties":                 true,
	"courses":                   true,
	"users":                     true,
	"coordinator_courses":       true,
	"lecturers":                 true,
	"subjects":                  true,
	"subject_groups":            true,
	"subject_prerequisites":     true,
	"choosable_subjects":        true,
	"student_subject_allowance": true,
	"enrollment_table":          true,
}

func IsValidCSVTemplate(template string) bool {
	return allowedCSVTemplates[strings.TrimSpace(template)]
}

func optionalStringPtr(s string) *string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func parseRole(val string) (models.Role, error) {
	v := strings.TrimSpace(val)
	if v == "" {
		return 0, errors.New("role is required")
	}
	if n, err := strconv.Atoi(v); err == nil {
		return models.Role(n), nil
	}
	switch strings.ToLower(v) {
	case "admin":
		return models.RoleAdmin, nil
	case "student":
		return models.RoleStudent, nil
	case "manager":
		return models.RoleManager, nil
	case "coordinator", "cordinator":
		return models.RoleCordinator, nil
	default:
		return 0, fmt.Errorf("invalid role %q", val)
	}
}

func parseGender(val string) (models.Gender, error) {
	v := strings.TrimSpace(val)
	if v == "" {
		return 0, nil
	}
	if n, err := strconv.Atoi(v); err == nil {
		return models.Gender(n), nil
	}
	switch strings.ToLower(v) {
	case "male", "m":
		return models.Male, nil
	case "female", "f":
		return models.Female, nil
	default:
		return 0, fmt.Errorf("invalid gender %q", val)
	}
}

func parseStudentStatus(val string) (*models.StudentStatus, error) {
	v := strings.TrimSpace(val)
	if v == "" {
		return nil, nil
	}
	var st models.StudentStatus
	if n, err := strconv.Atoi(v); err == nil {
		st = models.StudentStatus(n)
		return &st, nil
	}
	switch strings.ToLower(v) {
	case "active":
		st = models.Active
		return &st, nil
	default:
		return nil, fmt.Errorf("invalid student_status %q", val)
	}
}

func parseLectureType(val string) (models.LectureType, error) {
	v := strings.TrimSpace(val)
	if v == "" {
		return 0, errors.New("lecture_type is required")
	}
	if n, err := strconv.Atoi(v); err == nil {
		return models.LectureType(n), nil
	}
	switch strings.ToLower(v) {
	case "lecture":
		return models.Lecture, nil
	case "seminar":
		return models.Seminar, nil
	default:
		return 0, fmt.Errorf("invalid lecture_type %q", val)
	}
}

func parseSubjectType(val string) (models.SubjectType, error) {
	v := strings.TrimSpace(val)
	if v == "" {
		return 0, errors.New("subject_type is required")
	}
	if n, err := strconv.Atoi(v); err == nil {
		return models.SubjectType(n), nil
	}
	switch strings.ToLower(v) {
	case "free":
		return models.SubjectFree, nil
	case "professional":
		return models.SubjectProfessional, nil
	default:
		return 0, fmt.Errorf("invalid subject_type %q", val)
	}
}

func parseEnrollmentStatus(val string) (models.Status, error) {
	v := strings.TrimSpace(val)
	if v == "" {
		return 0, errors.New("status is required")
	}
	if n, err := strconv.Atoi(v); err == nil {
		return models.Status(n), nil
	}
	switch strings.ToLower(v) {
	case "active":
		return models.StatusActive, nil
	case "passed":
		return models.StatusPassed, nil
	case "failed":
		return models.StatusFailed, nil
	default:
		return 0, fmt.Errorf("invalid status %q", val)
	}
}

func ImportCSVTemplateService(
	ctx context.Context,
	s3Client *s3.Client,
	bucket string,
	db *gorm.DB,
	template string,
	file multipart.File,
	size int64,
) (int, error) {
	template = strings.TrimSpace(template)
	if !IsValidCSVTemplate(template) {
		return 0, fmt.Errorf("unsupported CSV template: %s", template)
	}
	if size > maxImportCSVSize {
		return 0, errors.New("file exceeds 5 MiB")
	}

	uploadBytes, err := io.ReadAll(io.LimitReader(file, maxImportCSVSize+1))
	if err != nil {
		return 0, err
	}
	if int64(len(uploadBytes)) > maxImportCSVSize {
		return 0, errors.New("file exceeds 5 MiB")
	}

	templateKey := "import-templates/" + template + ".csv"
	tplObj, err := DownloadFileService(ctx, s3Client, bucket, templateKey)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch S3 template %q: %w", templateKey, err)
	}
	defer tplObj.Body.Close()

	expectedHeaders, err := ReadTemplateHeader(tplObj.Body)
	if err != nil {
		return 0, err
	}

	parsed, err := ParseCSVAgainstHeader(bytes.NewReader(uploadBytes), expectedHeaders)
	if err != nil {
		return 0, err
	}

	importedCount := 0
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		switch template {
		case "faculties":
			for _, r := range parsed.Rows {
				line := r["_line"]
				if r["name"] == "" {
					return fmt.Errorf("line %s: name is required", line)
				}
				fac := models.Faculty{
					Name:        r["name"],
					Description: r["description"],
					PhotoURL:    optionalStringPtr(r["photo_url"]),
				}
				if err := tx.FirstOrCreate(&fac, models.Faculty{Name: fac.Name}).Error; err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				importedCount++
			}

		case "courses":
			for _, r := range parsed.Rows {
				line := r["_line"]
				if r["name"] == "" || r["faculty_name"] == "" {
					return fmt.Errorf("line %s: name and faculty_name are required", line)
				}
				var fac models.Faculty
				if err := tx.Where("name = ?", r["faculty_name"]).First(&fac).Error; err != nil {
					return fmt.Errorf("line %s: faculty %q not found: %w", line, r["faculty_name"], err)
				}
				course := models.Course{
					Name:        r["name"],
					Description: r["description"],
					FacultyID:   fac.ID,
				}
				if err := tx.FirstOrCreate(&course, models.Course{
					Name:      course.Name,
					FacultyID: course.FacultyID,
				}).Error; err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				importedCount++
			}

		case "users":
			for _, r := range parsed.Rows {
				line := r["_line"]
				if r["email"] == "" || r["first_name"] == "" || r["last_name"] == "" || r["role"] == "" {
					return fmt.Errorf("line %s: email, role, first_name, and last_name are required", line)
				}

				var courseID *uint
				if r["course_name"] != "" {
					var c models.Course
					if err := tx.Where("name = ?", r["course_name"]).First(&c).Error; err != nil {
						return fmt.Errorf("line %s: course %q not found: %w", line, r["course_name"], err)
					}
					courseID = &c.ID
				}

				studentStatus, err := parseStudentStatus(r["student_status"])
				if err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				roleVal, err := parseRole(r["role"])
				if err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				genderVal, err := parseGender(r["gender"])
				if err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}

				var existing models.Users
				findErr := tx.Where("email = ?", r["email"]).First(&existing).Error
				if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
					return fmt.Errorf("line %s: %w", line, findErr)
				}

				password := existing.Password
				if r["password"] != "" {
					hashed, err := bcrypt.GenerateFromPassword([]byte(r["password"]), bcrypt.DefaultCost)
					if err != nil {
						return fmt.Errorf("line %s: %w", line, err)
					}
					password = string(hashed)
				} else if password == "" {
					return fmt.Errorf("line %s: password is required for new user %q", line, r["email"])
				}

				user := models.Users{
					Email:         r["email"],
					Password:      password,
					Role:          roleVal,
					FirstName:     r["first_name"],
					LastName:      r["last_name"],
					Gender:        genderVal,
					PersonalNo:    r["personal_no"],
					PhoneNumber:   r["phone_number"],
					PhotoUrl:      r["photo_url"],
					StudentStatus: studentStatus,
					CourseID:      courseID,
				}

				if errors.Is(findErr, gorm.ErrRecordNotFound) {
					if err := tx.Create(&user).Error; err != nil {
						return fmt.Errorf("line %s: %w", line, err)
					}
				} else {
					user.ID = existing.ID
					if err := tx.Model(&existing).Updates(user).Error; err != nil {
						return fmt.Errorf("line %s: %w", line, err)
					}
				}
				importedCount++
			}

		case "coordinator_courses":
			for _, r := range parsed.Rows {
				line := r["_line"]
				if r["user_email"] == "" || r["course_name"] == "" {
					return fmt.Errorf("line %s: user_email and course_name are required", line)
				}
				var u models.Users
				if err := tx.Where("email = ?", r["user_email"]).First(&u).Error; err != nil {
					return fmt.Errorf("line %s: user %q not found: %w", line, r["user_email"], err)
				}
				var c models.Course
				if err := tx.Where("name = ?", r["course_name"]).First(&c).Error; err != nil {
					return fmt.Errorf("line %s: course %q not found: %w", line, r["course_name"], err)
				}
				cc := models.CoordinatorCourse{UserID: u.ID, CourseID: c.ID}
				if err := tx.FirstOrCreate(&cc, cc).Error; err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				importedCount++
			}

		case "lecturers":
			for _, r := range parsed.Rows {
				line := r["_line"]
				if r["first_name"] == "" || r["last_name"] == "" {
					return fmt.Errorf("line %s: first_name and last_name are required", line)
				}
				lec := models.Lecturer{
					FirstName:   r["first_name"],
					LastName:    r["last_name"],
					Description: r["description"],
					PhotoUrl:    optionalStringPtr(r["photo_url"]),
				}
				if err := tx.FirstOrCreate(&lec, models.Lecturer{
					FirstName: lec.FirstName,
					LastName:  lec.LastName,
				}).Error; err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				importedCount++
			}

		case "subjects":
			for _, r := range parsed.Rows {
				line := r["_line"]
				if r["name"] == "" || r["course_name"] == "" {
					return fmt.Errorf("line %s: name and course_name are required", line)
				}
				creditVal, err := strconv.ParseInt(r["credit"], 10, 32)
				if err != nil {
					return fmt.Errorf("line %s: invalid credit %q: %w", line, r["credit"], err)
				}

				var course models.Course
				if err := tx.Where("name = ?", r["course_name"]).First(&course).Error; err != nil {
					return fmt.Errorf("line %s: course %q not found: %w", line, r["course_name"], err)
				}

				subjUUID := r["subject_uuid"]
				if subjUUID != "" {
					parsedUUID, err := uuid.Parse(subjUUID)
					if err != nil {
						return fmt.Errorf("line %s: invalid subject_uuid %q: %w", line, subjUUID, err)
					}
					subjUUID = parsedUUID.String()
				}

				var existing models.Subject
				findErr := tx.Where("name = ?", r["name"]).First(&existing).Error
				if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
					return fmt.Errorf("line %s: %w", line, findErr)
				}

				if subjUUID == "" {
					if existing.SubjectUUID != "" {
						subjUUID = existing.SubjectUUID
					} else {
						subjUUID = uuid.NewString()
					}
				}

				subj := models.Subject{
					SubjectUUID:    subjUUID,
					Name:           r["name"],
					Description:    r["description"],
					Credit:         int32(creditVal),
					CourseID:       course.ID,
					SyllabusPdfURL: optionalStringPtr(r["syllabus_pdf_url"]),
				}

				if errors.Is(findErr, gorm.ErrRecordNotFound) {
					if err := tx.Create(&subj).Error; err != nil {
						return fmt.Errorf("line %s: %w", line, err)
					}
				} else {
					subj.ID = existing.ID
					if err := tx.Model(&existing).Updates(subj).Error; err != nil {
						return fmt.Errorf("line %s: %w", line, err)
					}
				}
				importedCount++
			}

		case "subject_groups":
			type groupKey struct {
				subjectID uint
				groupNo   int16
			}
			type sessionRow struct {
				line        string
				day         int8
				from        string
				to          string
				lectureType models.LectureType
				lecturerID  uint
			}
			type stagedGroup struct {
				subjectID   uint
				subjectName string
				groupNo     int16
				maxStudent  int8
				firstLine   string
				sessions    []sessionRow
			}

			groups := make(map[groupKey]*stagedGroup)
			order := make([]groupKey, 0)
			bySubject := make(map[uint][]groupKey)

			// 1. Parse rows and group them by (subject_id, group_no)
			for _, r := range parsed.Rows {
				line := r["_line"]
				subj, err := findSubjectByUUIDOrName(tx, r["subject_uuid"], r["subject_name"])
				if err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				groupNo, err := strconv.Atoi(strings.TrimSpace(r["group_no"]))
				if err != nil || groupNo < 1 || groupNo > 3 {
					return fmt.Errorf("line %s: invalid group_no %q (must be 1..3)", line, r["group_no"])
				}
				dayVal, err := strconv.Atoi(strings.TrimSpace(r["day"]))
				if err != nil || dayVal < 1 || dayVal > 7 {
					return fmt.Errorf("line %s: invalid day %q (must be 1..7)", line, r["day"])
				}
				maxStud, err := strconv.Atoi(strings.TrimSpace(r["max_student"]))
				if err != nil || maxStud < 1 || maxStud > 127 {
					return fmt.Errorf("line %s: invalid max_student %q (must be 1..127)", line, r["max_student"])
				}
				fromVal := strings.TrimSpace(r["from"])
				toVal := strings.TrimSpace(r["to"])
				fromTime, err := time.Parse("15:04", fromVal)
				if err != nil || len(fromVal) != 5 {
					return fmt.Errorf("line %s: invalid from time %q (expected HH:MM)", line, r["from"])
				}
				toTime, err := time.Parse("15:04", toVal)
				if err != nil || len(toVal) != 5 {
					return fmt.Errorf("line %s: invalid to time %q (expected HH:MM)", line, r["to"])
				}
				if !fromTime.Before(toTime) {
					return fmt.Errorf("line %s: from (%s) must be earlier than to (%s)", line, fromVal, toVal)
				}
				lecType, err := parseLectureType(r["lecture_type"])
				if err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}

				lecFirst := strings.TrimSpace(r["lecturer_first_name"])
				lecLast := strings.TrimSpace(r["lecturer_last_name"])
				if lecFirst == "" || lecLast == "" {
					return fmt.Errorf("line %s: lecturer_first_name and lecturer_last_name are required", line)
				}
				var lec models.Lecturer
				if err := tx.Where("first_name = ? AND last_name = ?", lecFirst, lecLast).First(&lec).Error; err != nil {
					return fmt.Errorf("line %s: lecturer %s %s not found: %w", line, lecFirst, lecLast, err)
				}

				key := groupKey{subjectID: subj.ID, groupNo: int16(groupNo)}
				sg, ok := groups[key]
				if !ok {
					sg = &stagedGroup{
						subjectID:   subj.ID,
						subjectName: subj.Name,
						groupNo:     int16(groupNo),
						maxStudent:  int8(maxStud),
						firstLine:   line,
					}
					groups[key] = sg
					order = append(order, key)
					bySubject[subj.ID] = append(bySubject[subj.ID], key)
				} else if sg.maxStudent != int8(maxStud) {
					return fmt.Errorf("line %s: inconsistent max_student %d for subject %q group %d (expected %d)", line, maxStud, subj.Name, groupNo, sg.maxStudent)
				}

				sg.sessions = append(sg.sessions, sessionRow{
					line:        line,
					day:         int8(dayVal),
					from:        fromVal,
					to:          toVal,
					lectureType: lecType,
					lecturerID:  lec.ID,
				})
			}

			// 2. Validate 3 sessions per group (any lecture/seminar mix) and no intra-group overlaps
			for _, key := range order {
				sg := groups[key]
				if len(sg.sessions) != 3 {
					return fmt.Errorf("subject %q group %d (line %s): expected 3 sessions, got %d", sg.subjectName, sg.groupNo, sg.firstLine, len(sg.sessions))
				}
				for i := 0; i < len(sg.sessions); i++ {
					a := sg.sessions[i]
					for j := i + 1; j < len(sg.sessions); j++ {
						b := sg.sessions[j]
						if a.day == b.day && a.from < b.to && a.to > b.from {
							return fmt.Errorf("lines %s and %s: overlapping sessions in subject %q group %d", a.line, b.line, sg.subjectName, sg.groupNo)
						}
					}
				}
			}

			// 3. Validate max 3 groups per subject and no cross-group overlaps (CSV & untouched DB rows)
			for subjectID, keys := range bySubject {
				incomingNos := make(map[int16]bool, len(keys))
				for i := 0; i < len(keys); i++ {
					gA := groups[keys[i]]
					incomingNos[gA.groupNo] = true
					for j := i + 1; j < len(keys); j++ {
						gB := groups[keys[j]]
						for _, a := range gA.sessions {
							for _, b := range gB.sessions {
								if a.day == b.day && a.from < b.to && a.to > b.from {
									return fmt.Errorf("lines %s and %s: subject %q group %d overlaps with group %d", a.line, b.line, gA.subjectName, gA.groupNo, gB.groupNo)
								}
							}
						}
					}
				}

				var existingGroups []models.SubjectGroup
				if err := tx.Where("subject_id = ?", subjectID).Find(&existingGroups).Error; err != nil {
					return err
				}
				var untouchedIDs []uint
				for _, eg := range existingGroups {
					if !incomingNos[eg.GroupNo] {
						untouchedIDs = append(untouchedIDs, eg.ID)
					}
				}
				if len(untouchedIDs)+len(keys) > 3 {
					return fmt.Errorf("subject %q: cannot have more than 3 groups", groups[keys[0]].subjectName)
				}
				if len(untouchedIDs) > 0 {
					var untouchedSessions []models.SubjectGroupSession
					if err := tx.Where("subject_group_id IN ?", untouchedIDs).Find(&untouchedSessions).Error; err != nil {
						return err
					}
					for _, key := range keys {
						sg := groups[key]
						for _, a := range sg.sessions {
							for _, b := range untouchedSessions {
								if a.day == b.Day && a.from < b.To && a.to > b.From {
									return fmt.Errorf("line %s: subject %q group %d overlaps with existing group session", a.line, sg.subjectName, sg.groupNo)
								}
							}
						}
					}
				}
			}

			// 4. Upsert SubjectGroup headers and replace their 3 SubjectGroupSession rows
			for _, key := range order {
				sg := groups[key]

				var grp models.SubjectGroup
				err := tx.Where("subject_id = ? AND group_no = ?", sg.subjectID, sg.groupNo).First(&grp).Error
				if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("line %s: %w", sg.firstLine, err)
				}

				if errors.Is(err, gorm.ErrRecordNotFound) {
					grp = models.SubjectGroup{
						GroupNo:    sg.groupNo,
						SubjectId:  sg.subjectID,
						MaxStudent: sg.maxStudent,
					}
					if err := tx.Create(&grp).Error; err != nil {
						return fmt.Errorf("line %s: %w", sg.firstLine, err)
					}
				} else {
					if grp.MaxStudent != sg.maxStudent {
						var activeCount int64
						if err := tx.Model(&models.EnrollmentTable{}).
							Where("subject_group_id = ? AND status = ?", grp.ID, models.StatusActive).
							Count(&activeCount).Error; err != nil {
							return fmt.Errorf("line %s: %w", sg.firstLine, err)
						}
						if int64(sg.maxStudent) < activeCount {
							return fmt.Errorf("line %s: max_student (%d) below active enrollments (%d)", sg.firstLine, sg.maxStudent, activeCount)
						}
						if err := tx.Model(&models.SubjectGroup{}).Where("id = ?", grp.ID).Update("max_student", sg.maxStudent).Error; err != nil {
							return fmt.Errorf("line %s: %w", sg.firstLine, err)
						}
					}
					if err := tx.Where("subject_group_id = ?", grp.ID).Delete(&models.SubjectGroupSession{}).Error; err != nil {
						return fmt.Errorf("line %s: %w", sg.firstLine, err)
					}
				}

				sessions := make([]models.SubjectGroupSession, len(sg.sessions))
				for i, s := range sg.sessions {
					sessions[i] = models.SubjectGroupSession{
						SubjectGroupId: grp.ID,
						Day:            s.day,
						From:           s.from,
						To:             s.to,
						LectureType:    s.lectureType,
						LecturerId:     s.lecturerID,
					}
				}
				if err := tx.Create(&sessions).Error; err != nil {
					return fmt.Errorf("line %s: %w", sg.firstLine, err)
				}
				importedCount += len(sessions)
			}

		case "subject_prerequisites":
			for _, r := range parsed.Rows {
				line := r["_line"]
				subj, err := findSubjectByUUIDOrName(tx, r["subject_uuid"], r["subject_name"])
				if err != nil {
					return fmt.Errorf("line %s: subject lookup failed: %w", line, err)
				}
				prereqSubj, err := findSubjectByUUIDOrName(tx, r["prerequisite_subject_uuid"], r["prerequisite_subject_name"])
				if err != nil {
					return fmt.Errorf("line %s: prerequisite lookup failed: %w", line, err)
				}
				bucketID, err := strconv.Atoi(r["bucket_id"])
				if err != nil {
					return fmt.Errorf("line %s: invalid bucket_id %q", line, r["bucket_id"])
				}

				p := models.SubjectPrerequisite{
					SubjectId:             subj.ID,
					SubjectPrerequisiteId: prereqSubj.ID,
					BucketId:              uint(bucketID),
				}
				if err := tx.FirstOrCreate(&p, models.SubjectPrerequisite{
					SubjectId:             p.SubjectId,
					SubjectPrerequisiteId: p.SubjectPrerequisiteId,
				}).Error; err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				importedCount++
			}

		case "choosable_subjects":
			for _, r := range parsed.Rows {
				line := r["_line"]
				var c models.Course
				if err := tx.Where("name = ?", r["course_name"]).First(&c).Error; err != nil {
					return fmt.Errorf("line %s: course %q not found: %w", line, r["course_name"], err)
				}
				subj, err := findSubjectByUUIDOrName(tx, r["subject_uuid"], r["subject_name"])
				if err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				fromSem, err := strconv.Atoi(r["from_semester"])
				if err != nil {
					return fmt.Errorf("line %s: invalid from_semester %q", line, r["from_semester"])
				}
				toSem, err := strconv.Atoi(r["to_semester"])
				if err != nil {
					return fmt.Errorf("line %s: invalid to_semester %q", line, r["to_semester"])
				}
				subjType, err := parseSubjectType(r["subject_type"])
				if err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}

				cs := models.ChoosableSubjects{
					CourseID:     c.ID,
					SubjectID:    subj.ID,
					SubjectType:  subjType,
					FromSemester: models.Semester(fromSem),
					ToSemester:   models.Semester(toSem),
				}
				if err := tx.FirstOrCreate(&cs, models.ChoosableSubjects{
					CourseID:  cs.CourseID,
					SubjectID: cs.SubjectID,
				}).Error; err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				importedCount++
			}

		case "student_subject_allowance":
			for _, r := range parsed.Rows {
				line := r["_line"]
				var student models.Users
				if err := tx.Where("email = ?", r["student_email"]).First(&student).Error; err != nil {
					return fmt.Errorf("line %s: student %q not found: %w", line, r["student_email"], err)
				}
				sem, err := strconv.Atoi(r["semester"])
				if err != nil {
					return fmt.Errorf("line %s: invalid semester %q", line, r["semester"])
				}
				profAllow, err := strconv.Atoi(r["professional_subject_allowance"])
				if err != nil {
					return fmt.Errorf("line %s: invalid professional_subject_allowance %q", line, r["professional_subject_allowance"])
				}
				freeAllow, err := strconv.Atoi(r["free_subject_allowance"])
				if err != nil {
					return fmt.Errorf("line %s: invalid free_subject_allowance %q", line, r["free_subject_allowance"])
				}

				allow := models.StudentSubjectAllowance{
					StudentId:                    student.ID,
					Semester:                     models.Semester(sem),
					ProfessionalSubjectAllowance: profAllow,
					FreeSubjectAllowance:         freeAllow,
				}
				if err := tx.FirstOrCreate(&allow, models.StudentSubjectAllowance{
					StudentId: allow.StudentId,
					Semester:  allow.Semester,
				}).Error; err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				importedCount++
			}

		case "enrollment_table":
			for _, r := range parsed.Rows {
				line := r["_line"]
				var student models.Users
				if err := tx.Where("email = ?", r["student_email"]).First(&student).Error; err != nil {
					return fmt.Errorf("line %s: student %q not found: %w", line, r["student_email"], err)
				}
				subj, err := findSubjectByUUIDOrName(tx, r["subject_uuid"], r["subject_name"])
				if err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				groupNo, err := strconv.Atoi(r["group_no"])
				if err != nil {
					return fmt.Errorf("line %s: invalid group_no %q", line, r["group_no"])
				}
				yearVal, err := strconv.Atoi(r["year"])
				if err != nil {
					return fmt.Errorf("line %s: invalid year %q", line, r["year"])
				}
				semVal, err := strconv.Atoi(r["semester"])
				if err != nil {
					return fmt.Errorf("line %s: invalid semester %q", line, r["semester"])
				}
				enrStatus, err := parseEnrollmentStatus(r["status"])
				if err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}

				var grp models.SubjectGroup
				if err := tx.Where("subject_id = ? AND group_no = ?", subj.ID, groupNo).First(&grp).Error; err != nil {
					return fmt.Errorf("line %s: subject_group for subject %q group %d not found: %w", line, subj.Name, groupNo, err)
				}

				enr := models.EnrollmentTable{
					StudentID:      student.ID,
					SubjectGroupID: grp.ID,
					Year:           int16(yearVal),
					Semester:       models.Semester(semVal),
					Status:         enrStatus,
				}
				if err := tx.FirstOrCreate(&enr, models.EnrollmentTable{
					StudentID:      enr.StudentID,
					SubjectGroupID: enr.SubjectGroupID,
				}).Error; err != nil {
					return fmt.Errorf("line %s: %w", line, err)
				}
				importedCount++
			}

		default:
			return fmt.Errorf("unhandled CSV template: %s", template)
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return importedCount, nil
}

func findSubjectByUUIDOrName(tx *gorm.DB, subjUUID, subjName string) (models.Subject, error) {
	var subj models.Subject
	if u := strings.TrimSpace(subjUUID); u != "" {
		if _, err := uuid.Parse(u); err != nil {
			return subj, fmt.Errorf("invalid subject_uuid %q: %w", u, err)
		}
		if err := tx.Where("subject_uuid = ?", u).First(&subj).Error; err != nil {
			return subj, fmt.Errorf("subject with uuid %q not found: %w", u, err)
		}
		return subj, nil
	}
	if n := strings.TrimSpace(subjName); n != "" {
		if err := tx.Where("name = ?", n).First(&subj).Error; err != nil {
			return subj, fmt.Errorf("subject with name %q not found: %w", n, err)
		}
		return subj, nil
	}
	return subj, errors.New("both subject_uuid and subject_name are empty")
}
