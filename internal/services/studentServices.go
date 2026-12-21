package services

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/models"
	"errors"
	"fmt"
	"net/http"

	"gorm.io/gorm"
)

func GetStudentPrioritiesService(db *gorm.DB, studentID uint) ([]models.StudentPriorityResponse, error) {
	var priorities []models.StudentPriorityList
	if err := db.
		Preload("SubjectGroup.Subject").
		Where("student_id = ?", studentID).
		Order("slot_id ASC, priority ASC").
		Find(&priorities).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch student priorities: %w", err)
	}
	if len(priorities) == 0 {
		return []models.StudentPriorityResponse{}, nil
	}

	groupIDs := make([]uint, 0, len(priorities))
	seen := make(map[uint]bool, len(priorities))
	for _, p := range priorities {
		if !seen[p.SubjectGroupId] {
			seen[p.SubjectGroupId] = true
			groupIDs = append(groupIDs, p.SubjectGroupId)
		}
	}

	sessionsByGroup, err := loadSessionsByGroupIDs(db, groupIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch priority group sessions: %w", err)
	}

	response := make([]models.StudentPriorityResponse, len(priorities))
	for i, p := range priorities {
		response[i] = models.StudentPriorityResponse{
			ID:             p.ID,
			Priority:       p.Priority,
			SlotID:         p.SlotID,
			SubjectGroupId: p.SubjectGroupId,
			SubjectGroup: models.SubjectGroupResponse{
				ID:         p.SubjectGroup.ID,
				GroupNo:    p.SubjectGroup.GroupNo,
				SubjectId:  p.SubjectGroup.SubjectId,
				Subject:    p.SubjectGroup.Subject,
				MaxStudent: p.SubjectGroup.MaxStudent,
				Sessions:   sessionsByGroup[p.SubjectGroupId],
			},
			StudentId:   p.StudentId,
			StudentInfo: p.StudentInfo,
			Confirm:     p.Confirm,
			SubjectType: p.SubjectType,
		}
	}

	return response, nil
}

func AddStudentPriorityService(db *gorm.DB, studentID, groupID uint, slotID int, subjectType models.SubjectType) error {
	var group models.SubjectGroup
	if err := db.First(&group, groupID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("subject group not found")
		}
		return err
	}

	var duplicate models.StudentPriorityList
	if err := db.Where("student_id = ? AND subject_group_id = ?", studentID, groupID).First(&duplicate).Error; err == nil {
		return errors.New("this subject group is already in your priority list")
	}

	var count int64
	if err := db.Model(&models.StudentPriorityList{}).
		Where("student_id = ? AND slot_id = ? AND subject_type = ?", studentID, slotID, subjectType).
		Count(&count).Error; err != nil {
		return err
	}

	if count > 3 {
		return errors.New("maximum 3 priorities allowed per slot")
	}

	entry := models.StudentPriorityList{
		StudentId:      studentID,
		SubjectGroupId: groupID,
		SlotID:         uint(slotID),
		SubjectType:    subjectType,
		Priority:       int16(count + 1),
	}

	return db.Create(&entry).Error
}

func DeleteStudentPriorityService(db *gorm.DB, studentID, priorityID uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var target models.StudentPriorityList
		if err := tx.
			Where("id = ? AND student_id = ?", priorityID, studentID).
			First(&target).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("priority item not found")
			}
			return err
		}

		if err := tx.Delete(&target).Error; err != nil {
			return err
		}

		var remaining []models.StudentPriorityList
		if err := tx.
			Where("student_id = ? AND slot_id = ? AND subject_type = ?", studentID, target.SlotID, target.SubjectType).
			Order("priority ASC, id ASC").
			Find(&remaining).Error; err != nil {
			return err
		}

		for i := range remaining {
			if err := tx.Model(&remaining[i]).
				Update("priority", int16(i+1)).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func GetStudentSubjectAllowanceService(app *config.AppData, studentID uint) (int, models.StudentSubjectAllowance, error) {
	currentSemester, err := calculateCurrentSemester(app.DB, studentID)
	if err != nil {
		return http.StatusInternalServerError, models.StudentSubjectAllowance{}, fmt.Errorf("failed to calculate student semester: %w", err)
	}

	var allowance models.StudentSubjectAllowance
	if err := app.DB.
		Where("student_id = ? AND semester = ?", studentID, currentSemester).
		First(&allowance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return http.StatusNotFound, models.StudentSubjectAllowance{}, fmt.Errorf("allowance not found for student %d in semester %d", studentID, currentSemester)
		}
		return http.StatusInternalServerError, models.StudentSubjectAllowance{}, fmt.Errorf("failed to fetch student subject allowance: %w", err)
	}

	return http.StatusOK, allowance, nil
}

func GetStudentChoosableSubjectsService(app *config.AppData, studentID uint, subjectType models.SubjectType) (int, []models.ChoosableSubjectResponse, error) {
	// Dynamically calculate the student's current semester based on enrollment history
	currentSemester, err := calculateCurrentSemester(app.DB, studentID)
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to calculate current semester: %w", err)
	}

	// Fetch the student
	var student models.Users
	if err := app.DB.Select("course_id").First(&student, studentID).Error; err != nil {
		return http.StatusInternalServerError, nil, err
	}

	if student.CourseID == nil {
		return http.StatusBadRequest, nil, fmt.Errorf("student is not assigned to a course")
	}

	var choosableSubjects []models.ChoosableSubjects
	err = app.DB.
		Where("subject_type = ?", subjectType).
		Where("from_semester <= ?", currentSemester).
		Where("to_semester >= ?", currentSemester).
		Where("course_id = ?", *student.CourseID).
		Preload("Subject").
		Find(&choosableSubjects).Error

	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to fetch choosable subjects: %w", err)
	}

	if len(choosableSubjects) == 0 {
		return http.StatusOK, []models.ChoosableSubjectResponse{}, nil
	}

	// Get passed subjects for prerequisite checking and filtering
	passedMap, err := getPassedSubjects(app.DB, studentID)
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to fetch passed subjects: %w", err)
	}

	// Fetch prerequisites and evaluate valid subjects
	validChoosableSubjects, validSubjectIDs, err := evaluatePrerequisites(app.DB, choosableSubjects, passedMap)
	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to evaluate prerequisites: %w", err)
	}

	if len(validSubjectIDs) == 0 {
		return http.StatusOK, []models.ChoosableSubjectResponse{}, nil
	}

	// Fetch SubjectGroups and map to final response DTO
	response, err := buildSubjectResponseDTO(app.DB, validChoosableSubjects, validSubjectIDs)
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}

	return http.StatusOK, response, nil
}

func AddStudentChoosableSubjectService(
	app *config.AppData,
	req models.AddChoosableSubjectRequest,
) (int, *uint, error) {
	var course models.Course
	err := app.DB.First(&course, req.CourseID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, nil, errors.New("Course with this ID not found.")
	}
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}

	var subject models.Subject
	err = app.DB.First(&subject, req.SubjectID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, nil, errors.New("Subject with this ID not found.")
	}
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}

	var count int64
	err = app.DB.Model(&models.ChoosableSubjects{}).
		Where("course_id = ? AND subject_id = ?", req.CourseID, req.SubjectID).
		Count(&count).Error
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}
	if count > 0 {
		return http.StatusConflict, nil,
			errors.New("This subject is already configured for this course.")
	}

	choosableSubject := &models.ChoosableSubjects{
		CourseID:     req.CourseID,
		SubjectID:    req.SubjectID,
		SubjectType:  models.SubjectType(req.SubjectType),
		FromSemester: req.FromSemester,
		ToSemester:   req.ToSemester,
	}

	if err := app.DB.Create(choosableSubject).Error; err != nil {
		return http.StatusInternalServerError, nil, err
	}

	return http.StatusCreated, &choosableSubject.ID, nil
}

func EditStudentChoosableSubjectService(
	app *config.AppData,
	choosableSubjectID uint,
	req models.EditChoosableSubjectRequest,
) (int, error) {
	var choosableSubject models.ChoosableSubjects
	err := app.DB.First(&choosableSubject, choosableSubjectID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound,
			errors.New("Choosable subject with this ID not found.")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}

	updates := map[string]any{}

	if req.CourseID != nil {
		var course models.Course
		err := app.DB.First(&course, *req.CourseID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return http.StatusNotFound, errors.New("Course with this ID not found.")
		}
		if err != nil {
			return http.StatusInternalServerError, err
		}
		updates["course_id"] = *req.CourseID
	}

	if req.SubjectID != nil {
		var subject models.Subject
		err := app.DB.First(&subject, *req.SubjectID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return http.StatusNotFound, errors.New("Subject with this ID not found.")
		}
		if err != nil {
			return http.StatusInternalServerError, err
		}
		updates["subject_id"] = *req.SubjectID
	}

	if req.SubjectType != nil {
		updates["subject_type"] = *req.SubjectType
	}
	if req.FromSemester != nil {
		updates["from_semester"] = *req.FromSemester
	}
	if req.ToSemester != nil {
		updates["to_semester"] = *req.ToSemester
	}

	if len(updates) == 0 {
		return http.StatusBadRequest, errors.New("No fields provided to update.")
	}

	courseID := choosableSubject.CourseID
	subjectID := choosableSubject.SubjectID
	if req.CourseID != nil {
		courseID = *req.CourseID
	}
	if req.SubjectID != nil {
		subjectID = *req.SubjectID
	}

	var count int64
	err = app.DB.Model(&models.ChoosableSubjects{}).
		Where(
			"course_id = ? AND subject_id = ? AND id <> ?",
			courseID,
			subjectID,
			choosableSubjectID,
		).
		Count(&count).Error
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if count > 0 {
		return http.StatusConflict,
			errors.New("This subject is already configured for this course.")
	}

	result := app.DB.Model(&models.ChoosableSubjects{}).
		Where("id = ?", choosableSubjectID).
		Updates(updates)
	if result.Error != nil {
		return http.StatusInternalServerError, result.Error
	}
	if result.RowsAffected == 0 {
		return http.StatusNotFound,
			errors.New("Choosable subject with this ID not found.")
	}

	return http.StatusOK, nil
}

func DeleteStudentChoosableSubjectService(
	app *config.AppData,
	choosableSubjectID uint,
) (int, error) {
	// Check if the choosable subject with this ID exists or not.
	var choosableSubject models.ChoosableSubjects
	err := app.DB.First(&choosableSubject, "id = ?", choosableSubjectID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound,
			errors.New("Choosable subject with this ID not found.")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}

	result := app.DB.Delete(&choosableSubject)
	if result.Error != nil {
		return http.StatusInternalServerError, result.Error
	}
	if result.RowsAffected == 0 {
		return http.StatusNotFound, errors.New("Choosable subject with this ID not found.")
	}
	return http.StatusOK, nil
}

// --- HELPER FUNCTIONS ---

func calculateCurrentSemester(db *gorm.DB, studentID uint) (models.Semester, error) {
	// Find the highest semester number the student has ever enrolled in
	var maxSemester models.Semester
	err := db.Model(&models.EnrollmentTable{}).
		Where("student_id = ?", studentID).
		Select("COALESCE(MAX(semester), 0)").
		Scan(&maxSemester).Error

	if err != nil {
		return 0, err
	}

	// Freshman with 0 enrollment records defaults to Semester 1
	if maxSemester == 0 {
		return 1, nil
	}

	// Check if the student still has ANY active (in-progress) subjects in that semester
	var activeCount int64
	err = db.Model(&models.EnrollmentTable{}).
		Where("student_id = ? AND semester = ? AND status = ?", studentID, maxSemester, models.StatusActive).
		Count(&activeCount).Error

	if err != nil {
		return 0, err
	}

	// If they still have active classes, they are currently in that semester
	if activeCount > 0 {
		return maxSemester, nil
	}

	// If all classes in that semester are finished (Passed or Failed), they advance to the next semester
	return maxSemester + 1, nil
}

func getPassedSubjects(db *gorm.DB, studentID uint) (map[uint]bool, error) {
	var passedIDs []uint
	err := db.Model(&models.EnrollmentTable{}).
		Joins("JOIN subject_groups ON subject_groups.id = enrollment_tables.subject_group_id").
		Where("enrollment_tables.student_id = ? AND enrollment_tables.status = ?", studentID, models.StatusPassed).
		Pluck("subject_groups.subject_id", &passedIDs).Error

	if err != nil {
		return nil, err
	}

	passedMap := make(map[uint]bool)
	for _, id := range passedIDs {
		passedMap[id] = true
	}
	return passedMap, nil
}

func evaluatePrerequisites(db *gorm.DB, choosable []models.ChoosableSubjects, passedMap map[uint]bool) ([]models.ChoosableSubjects, []uint, error) {
	var candidateIDs []uint
	for _, cs := range choosable {
		// Exclude subjects the student has already passed
		if !passedMap[cs.SubjectID] {
			candidateIDs = append(candidateIDs, cs.SubjectID)
		}
	}

	if len(candidateIDs) == 0 {
		return nil, nil, nil
	}

	var prereqs []models.SubjectPrerequisite
	if err := db.Where("subject_id IN ?", candidateIDs).Find(&prereqs).Error; err != nil {
		return nil, nil, err
	}

	// prereqMap[SubjectID] => map[BucketID][]PrerequisiteSubjectId
	prereqMap := make(map[uint]map[uint][]uint)
	for _, p := range prereqs {
		if prereqMap[p.SubjectId] == nil {
			prereqMap[p.SubjectId] = make(map[uint][]uint)
		}
		prereqMap[p.SubjectId][p.BucketId] = append(prereqMap[p.SubjectId][p.BucketId], p.SubjectPrerequisiteId)
	}

	var validChoosable []models.ChoosableSubjects
	var validIDs []uint

	for _, cs := range choosable {
		if passedMap[cs.SubjectID] {
			continue // Skip already passed subjects
		}

		buckets, hasPrereqs := prereqMap[cs.SubjectID]
		isUnlocked := !hasPrereqs

		if hasPrereqs {
			for _, requiredIDs := range buckets {
				bucketSatisfied := true
				for _, reqID := range requiredIDs {
					if !passedMap[reqID] {
						bucketSatisfied = false
						break
					}
				}
				if bucketSatisfied {
					isUnlocked = true
					break
				}
			}
		}

		if isUnlocked {
			validChoosable = append(validChoosable, cs)
			validIDs = append(validIDs, cs.SubjectID)
		}
	}

	return validChoosable, validIDs, nil
}

func buildSubjectResponseDTO(
	db *gorm.DB,
	validChoosableSubjects []models.ChoosableSubjects,
	validSubjectIDs []uint,
) ([]models.ChoosableSubjectResponse, error) {
	var groups []models.SubjectGroup
	if err := db.
		Where("subject_id IN ?", validSubjectIDs).
		Order("subject_id ASC, group_no ASC").
		Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch subject groups: %w", err)
	}

	groupIDs := make([]uint, len(groups))
	for i, g := range groups {
		groupIDs[i] = g.ID
	}

	sessionsByGroup, err := loadSessionsByGroupIDs(db, groupIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch subject group sessions: %w", err)
	}

	groupsBySubject := make(map[uint][]models.SubjectGroupResponse, len(validSubjectIDs))
	for _, g := range groups {
		groupsBySubject[g.SubjectId] = append(groupsBySubject[g.SubjectId], models.SubjectGroupResponse{
			ID:         g.ID,
			GroupNo:    g.GroupNo,
			SubjectId:  g.SubjectId,
			MaxStudent: g.MaxStudent,
			Sessions:   sessionsByGroup[g.ID],
		})
	}

	response := make([]models.ChoosableSubjectResponse, 0, len(validChoosableSubjects))
	for _, cs := range validChoosableSubjects {
		subjectGroups := groupsBySubject[cs.Subject.ID]
		if subjectGroups == nil {
			subjectGroups = []models.SubjectGroupResponse{}
		}

		response = append(response, models.ChoosableSubjectResponse{
			SubjectData:   cs.Subject,
			SubjectGroups: subjectGroups,
		})
	}

	return response, nil
}
