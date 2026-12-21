package services

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/models"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GetAllSubjectsService(db *gorm.DB, facultyID, courseID *uint, name string, page, pageSize int) ([]models.Subject, bool, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
	}

	var subjects []models.Subject
	query := db.Model(&models.Subject{})

	if facultyID != nil {
		query = query.
			Joins("JOIN courses ON courses.id = subjects.course_id").
			Where("courses.faculty_id = ?", *facultyID)
	}
	if courseID != nil {
		query = query.Where("subjects.course_id = ?", *courseID)
	}
	if name != "" {
		query = query.Where("subjects.name ILIKE ?", "%"+name+"%")
	}

	offset := (page - 1) * pageSize

	err := query.
		Order("subjects.id ASC").
		Offset(offset).
		Limit(pageSize + 1).
		Find(&subjects).Error
	if err != nil {
		return nil, false, err
	}

	hasMore := false
	if len(subjects) > pageSize {
		hasMore = true
		subjects = subjects[:pageSize]
	}

	return subjects, hasMore, nil
}

func AddSubjectService(
	app *config.AppData,
	req models.AddSubjectRequest,
) (int, *uint, error) {
	subject := &models.Subject{
		Name:           req.Name,
		Description:    req.Description,
		Credit:         req.Credit,
		CourseID:       req.CourseID,
		SyllabusPdfURL: req.SyllabusPdfURL,
		SubjectUUID:    uuid.NewString(),
	}
	if err := app.DB.Create(subject).Error; err != nil {
		return http.StatusInternalServerError, nil, err
	}
	return http.StatusCreated, &subject.ID, nil
}

func EditSubjectService(
	app *config.AppData,
	subjectID uint,
	req models.EditSubjectRequest,
) (int, error) {
	updates := map[string]interface{}{}

	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Credit != nil {
		updates["credit"] = *req.Credit
	}
	if req.CourseID != nil {
		updates["course_id"] = *req.CourseID
	}
	if req.SyllabusPdfURL != nil {
		updates["syllabus_pdf_url"] = *req.SyllabusPdfURL
	}

	if len(updates) == 0 {
		return http.StatusBadRequest, errors.New("no fields to update")
	}

	result := app.DB.Model(&models.Subject{}).
		Where("id = ?", subjectID).
		Updates(updates)

	if result.Error != nil {
		return http.StatusInternalServerError, result.Error
	}
	if result.RowsAffected == 0 {
		return http.StatusNotFound, errors.New("subject not found")
	}

	return http.StatusOK, nil
}

func DeleteSubjectService(
	app *config.AppData,
	subjectID uint,
) (int, error) {
	result := app.DB.Delete(&models.Subject{}, subjectID)

	if result.Error != nil {
		return http.StatusInternalServerError, result.Error
	}
	if result.RowsAffected == 0 {
		return http.StatusNotFound, errors.New("Subject not found")
	}

	return http.StatusOK, nil
}

func GetPrerequisitesBySubjectService(app *config.AppData, subjectId uint) (int, []models.SubjectPrerequisite, error) {
	if subjectId == 0 {
		return http.StatusBadRequest, nil, errors.New("Invalid subject ID.")
	}

	var prerequisites []models.SubjectPrerequisite
	err := app.DB.Model(&models.SubjectPrerequisite{}).
		Where("subject_id = ?", subjectId).
		Order("bucket_id ASC, subject_prerequisite_id ASC").
		Find(&prerequisites).Error

	if err != nil {
		return http.StatusInternalServerError, nil, err
	}

	return http.StatusOK, prerequisites, nil
}

func AddPrerequisiteService(app *config.AppData, prerequisiteOf, prerequisiteId, whichBucket uint) (int, error) {
	// Prerequisite per subject must be unique.
	// This means that there shouldn't be any duplicate prerequisites in different buckets.

	if prerequisiteId == prerequisiteOf {
		return http.StatusBadRequest, errors.New("A subject can't be it's own prerequisite.")
	}

	var count int64
	query := app.DB.Model(&models.SubjectPrerequisite{})
	err := query.
		Where(
			"subject_prerequisite_id = ? AND subject_id = ? AND bucket_id = ?",
			prerequisiteId,
			prerequisiteOf,
			whichBucket,
		).Count(&count).Error

	if err != nil {
		return http.StatusInternalServerError, err
	}
	if count > 0 {
		// The prerequisite already exists.
		return http.StatusBadRequest, errors.New("Prerequisite already exists.")
	}

	if err := query.Create(&models.SubjectPrerequisite{
		SubjectId:             prerequisiteOf,
		SubjectPrerequisiteId: prerequisiteId,
		BucketId:              whichBucket,
	}).Error; err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusCreated, nil
}

func EditPrerequisiteService(app *config.AppData, prerequisiteOf, prerequisiteId uint, newBucket, newPrerequisiteOf *uint) (int, error) {
	// We are gonna lock this into a transaction, as we want to make sure
	// that several operations succeed or fail as one unit.
	statusCode := http.StatusOK
	err := app.DB.Transaction(func(tx *gorm.DB) error {
		// We need to pick an exact subject and it's prerequisite. Since they are unique,
		// we don't need to look for in which bucket is it located in.

		var prerequisiteColumn models.SubjectPrerequisite
		query := tx.Model(&models.SubjectPrerequisite{}).
			First(&prerequisiteColumn,
				"subject_prerequisite_id = ? AND subject_id = ?",
				prerequisiteId,
				prerequisiteOf,
			)
		err := query.Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				statusCode = http.StatusNotFound
				return fmt.Errorf("Prerequisite with this ID does not exist.")
			}
			statusCode = http.StatusInternalServerError
			return err
		}

		if (newBucket != nil && newPrerequisiteOf != nil) || (newBucket == nil && newPrerequisiteOf == nil) {
			// If both of them are nil, or both of them are not nil,
			// what the hell are you even doing anyway, come on.

			// You must be doing something completely wrong in your life if
			// you decide to do this. Be better and get a life.
			statusCode = http.StatusBadRequest
			return errors.New("Only one of them can be null or not null.")
		} else if newBucket != nil {
			// If we have a newBucket passed in, then let's switch which bucket it is in.
			// We don't need to run any additional checks, as we know that prerequisites
			// are always identical.

			// Since we don't use any ID primary key, we need to use
			// .Updates() with an explicit .Where()
			err = tx.Model(&models.SubjectPrerequisite{}).
				Where(
					"subject_prerequisite_id = ? AND subject_id = ?",
					prerequisiteId,
					prerequisiteOf,
				).
				Update("bucket_id", *newBucket).Error
			if err != nil {
				statusCode = http.StatusInternalServerError
				return err
			}
			return nil
		} else if newPrerequisiteOf != nil {
			// This is a scenario where only newPrerequisiteOf is passed in.
			// This means that we must move it from one subjectID to another.

			// First off, let's check if it's even worth moving
			// this prerequisite from one SubjectID to Another.
			var count int64
			err := tx.Model(&models.SubjectPrerequisite{}).
				Where(
					"subject_prerequisite_id = ? AND subject_id = ?",
					prerequisiteId,
					newPrerequisiteOf,
				).Count(&count).Error

			if err != nil {
				statusCode = http.StatusInternalServerError
				return err
			}
			if count > 0 {
				statusCode = http.StatusBadRequest
				return errors.New("This prerequisite exists in the new Subject ID.")
			}

			// We could directly mutate prerequisiteColumn, but we won't,
			// to not only stay safe, but also because we will need it to delete the
			// previous data.
			newPrerequisiteColumn := &models.SubjectPrerequisite{
				SubjectId:             *newPrerequisiteOf,
				SubjectPrerequisiteId: prerequisiteColumn.SubjectPrerequisiteId,
				BucketId:              prerequisiteColumn.BucketId,
			}

			err = query.Delete(&prerequisiteColumn).Error
			if err != nil {
				statusCode = http.StatusInternalServerError
				return err
			}

			err = query.Create(&newPrerequisiteColumn).Error
			if err != nil {
				statusCode = http.StatusInternalServerError
				return err
			}

			return nil
		} else {
			statusCode = http.StatusBadRequest
			return errors.New("Something went wrong.")
		}
	})

	return statusCode, err
}

func DeletePrerequisiteService(app *config.AppData, prerequisiteOf, prerequisiteId uint) (int, error) {
	// We need to pick an exact subject and it's prerequisite. Since they are unique,
	// we don't need to look for in which bucket is it located in.

	var prerequisiteColumn models.SubjectPrerequisite
	query := app.DB.Model(&models.SubjectPrerequisite{}).
		First(&prerequisiteColumn,
			"subject_prerequisite_id = ? AND subject_id = ?",
			prerequisiteId,
			prerequisiteOf,
		)
	err := query.Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return http.StatusNotFound, fmt.Errorf("Prerequisite with this ID does not exist.")
		}
		return http.StatusInternalServerError, err
	}

	err = query.Delete(&prerequisiteColumn).Error
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusOK, nil
}

const maxGroupsPerSubject = 3

// ==================== GET ====================

// Pass subjectID = 0 to fetch all groups, or a specific subject ID to filter.
func GetSubjectGroupsService(app *config.AppData, subjectID uint) (int, []models.SubjectGroupResponse, error) {
	query := app.DB.Model(&models.SubjectGroup{}).Order("subject_id ASC, group_no ASC")
	if subjectID > 0 {
		query = query.Where("subject_id = ?", subjectID)
	}

	var groups []models.SubjectGroup
	if err := query.Find(&groups).Error; err != nil {
		return http.StatusInternalServerError, nil, err
	}
	if len(groups) == 0 {
		return http.StatusOK, []models.SubjectGroupResponse{}, nil
	}

	groupIDs := make([]uint, len(groups))
	for i, g := range groups {
		groupIDs[i] = g.ID
	}

	var sessions []models.SubjectGroupSession
	if err := app.DB.Preload("Lecturer").Where("subject_group_id IN ?", groupIDs).Find(&sessions).Error; err != nil {
		return http.StatusInternalServerError, nil, err
	}

	byGroup := make(map[uint][]models.SubjectGroupSession, len(groups))
	for _, s := range sessions {
		byGroup[s.SubjectGroupId] = append(byGroup[s.SubjectGroupId], s)
	}

	res := make([]models.SubjectGroupResponse, len(groups))
	for i, g := range groups {
		groupSessions := byGroup[g.ID]
		if groupSessions == nil {
			groupSessions = []models.SubjectGroupSession{}
		}
		sortSessions(groupSessions)

		res[i] = models.SubjectGroupResponse{
			ID:         g.ID,
			GroupNo:    g.GroupNo,
			SubjectId:  g.SubjectId,
			MaxStudent: g.MaxStudent,
			Sessions:   groupSessions,
		}
	}

	return http.StatusOK, res, nil
}

func GetSubjectGroupByIDService(app *config.AppData, groupID uint) (int, *models.SubjectGroupResponse, error) {
	if groupID == 0 {
		return http.StatusBadRequest, nil, errors.New("group_id is required")
	}

	var group models.SubjectGroup
	if err := app.DB.First(&group, groupID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return http.StatusNotFound, nil, errors.New("subject group not found")
		}
		return http.StatusInternalServerError, nil, err
	}

	var sessions []models.SubjectGroupSession
	if err := app.DB.Preload("Lecturer").Where("subject_group_id = ?", group.ID).Find(&sessions).Error; err != nil {
		return http.StatusInternalServerError, nil, err
	}
	if sessions == nil {
		sessions = []models.SubjectGroupSession{}
	}
	sortSessions(sessions)

	return http.StatusOK, &models.SubjectGroupResponse{
		ID:         group.ID,
		GroupNo:    group.GroupNo,
		SubjectId:  group.SubjectId,
		MaxStudent: group.MaxStudent,
		Sessions:   sessions,
	}, nil
}

// ==================== ADD ====================

func AddSubjectGroupService(app *config.AppData, req models.AddSubjectGroupRequest) (int, uint, error) {
	if req.SubjectId == 0 {
		return http.StatusBadRequest, 0, errors.New("subject_id is required")
	}
	if req.MaxStudent <= 0 {
		return http.StatusBadRequest, 0, errors.New("max_student must be greater than 0")
	}
	if err := validateSessions(req.Sessions); err != nil {
		return http.StatusBadRequest, 0, err
	}

	status := http.StatusInternalServerError
	var createdID uint

	err := app.DB.Transaction(func(tx *gorm.DB) error {
		var subjectCount int64
		if err := tx.Model(&models.Subject{}).Where("id = ?", req.SubjectId).Count(&subjectCount).Error; err != nil {
			return err
		}
		if subjectCount == 0 {
			status = http.StatusNotFound
			return errors.New("subject not found")
		}

		if st, err := verifyLecturers(tx, req.Sessions); err != nil {
			status = st
			return err
		}

		var existingNos []int16
		if err := tx.Model(&models.SubjectGroup{}).
			Where("subject_id = ?", req.SubjectId).
			Pluck("group_no", &existingNos).Error; err != nil {
			return err
		}
		if len(existingNos) >= maxGroupsPerSubject {
			status = http.StatusBadRequest
			return errors.New("a subject can have at most 3 groups")
		}

		used := make(map[int16]bool, len(existingNos))
		for _, n := range existingNos {
			used[n] = true
		}
		var nextNo int16
		for n := int16(1); n <= maxGroupsPerSubject; n++ {
			if !used[n] {
				nextNo = n
				break
			}
		}

		group := models.SubjectGroup{
			GroupNo:    nextNo,
			SubjectId:  req.SubjectId,
			MaxStudent: req.MaxStudent,
		}
		if err := tx.Create(&group).Error; err != nil {
			return err
		}

		if len(req.Sessions) > 0 {
			rows := make([]models.SubjectGroupSession, len(req.Sessions))
			for i, s := range req.Sessions {
				rows[i] = models.SubjectGroupSession{
					SubjectGroupId: group.ID,
					Day:            s.Day,
					From:           s.From,
					To:             s.To,
					LectureType:    s.LectureType,
					LecturerId:     s.LecturerId,
				}
			}
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}

		createdID = group.ID
		return nil
	})
	if err != nil {
		return status, 0, err
	}

	return http.StatusCreated, createdID, nil
}

// ==================== EDIT ====================

func EditSubjectGroupService(app *config.AppData, groupID uint, req models.EditSubjectGroupRequest) (int, error) {
	if groupID == 0 {
		return http.StatusBadRequest, errors.New("group_id is required")
	}
	if req.MaxStudent == nil && req.Sessions == nil {
		return http.StatusBadRequest, errors.New("at least one field must be provided")
	}
	if req.MaxStudent != nil && *req.MaxStudent <= 0 {
		return http.StatusBadRequest, errors.New("max_student must be greater than 0")
	}
	if req.Sessions != nil {
		if err := validateSessions(req.Sessions); err != nil {
			return http.StatusBadRequest, err
		}
	}

	status := http.StatusInternalServerError

	err := app.DB.Transaction(func(tx *gorm.DB) error {
		var group models.SubjectGroup
		if err := tx.First(&group, groupID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				status = http.StatusNotFound
				return errors.New("subject group not found")
			}
			return err
		}

		if req.MaxStudent != nil {
			if err := tx.Model(&models.SubjectGroup{}).
				Where("id = ?", group.ID).
				Update("max_student", *req.MaxStudent).Error; err != nil {
				return err
			}
		}

		if req.Sessions != nil {
			if st, err := verifyLecturers(tx, req.Sessions); err != nil {
				status = st
				return err
			}

			if err := tx.Where("subject_group_id = ?", group.ID).
				Delete(&models.SubjectGroupSession{}).Error; err != nil {
				return err
			}

			if len(req.Sessions) > 0 {
				rows := make([]models.SubjectGroupSession, len(req.Sessions))
				for i, s := range req.Sessions {
					rows[i] = models.SubjectGroupSession{
						SubjectGroupId: group.ID,
						Day:            s.Day,
						From:           s.From,
						To:             s.To,
						LectureType:    s.LectureType,
						LecturerId:     s.LecturerId,
					}
				}
				if err := tx.Create(&rows).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return status, err
	}

	return http.StatusOK, nil
}

// ==================== DELETE ====================

func DeleteSubjectGroupService(app *config.AppData, groupID uint) (int, error) {
	if groupID == 0 {
		return http.StatusBadRequest, errors.New("group_id is required")
	}

	status := http.StatusInternalServerError

	err := app.DB.Transaction(func(tx *gorm.DB) error {
		var group models.SubjectGroup
		if err := tx.First(&group, groupID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				status = http.StatusNotFound
				return errors.New("subject group not found")
			}
			return err
		}

		if err := tx.Where("subject_group_id = ?", group.ID).
			Delete(&models.SubjectGroupSession{}).Error; err != nil {
			return err
		}

		if err := tx.Delete(&group).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return status, err
	}

	return http.StatusOK, nil
}

// ==================== Helpers ====================

func validateSessions(sessions []models.SessionInput) error {
	for _, s := range sessions {
		if s.LecturerId == 0 {
			return errors.New("lecturer_id is required for each session")
		}
		if s.Day < 1 || s.Day > 7 {
			return errors.New("day must be between 1 and 7")
		}
		if len(s.From) != 5 || len(s.To) != 5 {
			return errors.New("from and to must be in HH:MM format")
		}
		from, err := time.Parse("15:04", s.From)
		if err != nil {
			return errors.New("invalid from time format, expected HH:MM")
		}
		to, err := time.Parse("15:04", s.To)
		if err != nil {
			return errors.New("invalid to time format, expected HH:MM")
		}
		if !from.Before(to) {
			return errors.New("from time must be earlier than to time")
		}
		// Match your LectureType enum constant names if they differ.
		if s.LectureType != models.Lecture && s.LectureType != models.Seminar {
			return errors.New("invalid lecture_type; expected lecture or seminar")
		}
	}
	return nil
}

func verifyLecturers(tx *gorm.DB, sessions []models.SessionInput) (int, error) {
	if len(sessions) == 0 {
		return http.StatusOK, nil
	}
	seen := make(map[uint]bool, len(sessions))
	ids := make([]uint, 0, len(sessions))
	for _, s := range sessions {
		if !seen[s.LecturerId] {
			seen[s.LecturerId] = true
			ids = append(ids, s.LecturerId)
		}
	}
	var count int64
	if err := tx.Model(&models.Lecturer{}).Where("id IN ?", ids).Count(&count).Error; err != nil {
		return http.StatusInternalServerError, err
	}
	if count != int64(len(ids)) {
		return http.StatusNotFound, errors.New("one or more lecturers not found")
	}
	return http.StatusOK, nil
}

func sortSessions(sessions []models.SubjectGroupSession) {
	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].Day != sessions[j].Day {
			return sessions[i].Day < sessions[j].Day
		}
		if sessions[i].From != sessions[j].From {
			return sessions[i].From < sessions[j].From
		}
		return sessions[i].To < sessions[j].To
	})
}

func loadSessionsByGroupIDs(db *gorm.DB, groupIDs []uint) (map[uint][]models.SubjectGroupSession, error) {
	byGroup := make(map[uint][]models.SubjectGroupSession, len(groupIDs))
	if len(groupIDs) == 0 {
		return byGroup, nil
	}

	for _, id := range groupIDs {
		byGroup[id] = []models.SubjectGroupSession{}
	}

	var sessions []models.SubjectGroupSession
	if err := db.Preload("Lecturer").
		Where("subject_group_id IN ?", groupIDs).
		Find(&sessions).Error; err != nil {
		return nil, err
	}

	for _, s := range sessions {
		byGroup[s.SubjectGroupId] = append(byGroup[s.SubjectGroupId], s)
	}
	for id := range byGroup {
		sortSessions(byGroup[id])
	}

	return byGroup, nil
}
