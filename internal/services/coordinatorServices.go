package services

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"course-selection-platform/config"
	"course-selection-platform/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CoordinatorConfirmSubjectService(app *config.AppData, coordinatorID, priorityId uint) (int, error) {
	statusCode := http.StatusInternalServerError

	err := app.DB.Transaction(func(tx *gorm.DB) error {
		var coordinator models.Users
		if err := tx.Select("id").First(&coordinator, coordinatorID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				statusCode = http.StatusNotFound
				return fmt.Errorf("coordinator with id %d not found", coordinatorID)
			}
			return fmt.Errorf("failed to fetch coordinator: %w", err)
		}

		var courseIDs []uint
		if err := tx.Model(&models.CoordinatorCourse{}).
			Where("user_id = ?", coordinatorID).
			Pluck("course_id", &courseIDs).Error; err != nil {
			return fmt.Errorf("failed to fetch coordinator courses: %w", err)
		}
		if len(courseIDs) == 0 {
			statusCode = http.StatusBadRequest
			return errors.New("coordinator is not assigned to any courses")
		}

		var priority models.StudentPriorityList
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("SubjectGroup").
			Preload("Student").
			First(&priority, priorityId).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				statusCode = http.StatusNotFound
				return fmt.Errorf("priority record with id %d not found", priorityId)
			}
			return fmt.Errorf("failed to fetch priority record: %w", err)
		}

		if priority.Student.CourseID == nil || !slices.Contains(courseIDs, *priority.Student.CourseID) {
			statusCode = http.StatusForbidden
			return errors.New("student does not belong to your assigned courses")
		}

		if !priority.Confirm {
			var activeCount int64
			if err := tx.Model(&models.EnrollmentTable{}).
				Where("subject_group_id = ? AND status = ?", priority.SubjectGroupId, models.StatusActive).
				Count(&activeCount).Error; err != nil {
				return fmt.Errorf("failed to check group capacity: %w", err)
			}

			if activeCount >= int64(priority.SubjectGroup.MaxStudent) {
				statusCode = http.StatusConflict
				return fmt.Errorf("subject group %d is full (%d/%d)", priority.SubjectGroupId, activeCount, priority.SubjectGroup.MaxStudent)
			}

			currentSemester, err := calculateCurrentSemester(tx, priority.StudentId)
			if err != nil {
				return fmt.Errorf("failed to calculate student semester: %w", err)
			}

			// Scope slot lookup by subject_type so free and professional slots don't overwrite each other
			var existingConfirmed models.StudentPriorityList
			err = tx.Where(
				"student_id = ? AND slot_id = ? AND subject_type = ? AND confirm = ? AND id != ?",
				priority.StudentId, priority.SlotID, priority.SubjectType, true, priority.ID,
			).First(&existingConfirmed).Error

			if err == nil {
				if err := tx.Where("student_id = ? AND subject_group_id = ? AND status = ?",
					existingConfirmed.StudentId, existingConfirmed.SubjectGroupId, models.StatusActive,
				).Delete(&models.EnrollmentTable{}).Error; err != nil {
					return fmt.Errorf("failed to remove existing enrollment: %w", err)
				}
				if err := tx.Model(&existingConfirmed).Update("confirm", false).Error; err != nil {
					return fmt.Errorf("failed to unconfirm previous priority: %w", err)
				}
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("database error checking for existing confirmations: %w", err)
			}

			enrollment := models.EnrollmentTable{
				Status:         models.StatusActive,
				SubjectGroupID: priority.SubjectGroupId,
				Year:           int16(time.Now().Year()),
				Semester:       currentSemester,
				StudentID:      priority.StudentId,
			}

			if err := tx.FirstOrCreate(&enrollment, models.EnrollmentTable{
				StudentID:      priority.StudentId,
				SubjectGroupID: priority.SubjectGroupId,
				Status:         models.StatusActive,
			}).Error; err != nil {
				return fmt.Errorf("failed to create enrollment: %w", err)
			}

			if err := tx.Model(&priority).Update("confirm", true).Error; err != nil {
				return fmt.Errorf("failed to confirm priority record: %w", err)
			}
			priority.Confirm = true
		} else {
			if err := tx.Where(
				"student_id = ? AND subject_group_id = ? AND status = ?",
				priority.StudentId,
				priority.SubjectGroupId,
				models.StatusActive,
			).Delete(&models.EnrollmentTable{}).Error; err != nil {
				return fmt.Errorf("failed to remove enrollment: %w", err)
			}

			if err := tx.Model(&priority).Update("confirm", false).Error; err != nil {
				return fmt.Errorf("failed to unconfirm priority record: %w", err)
			}
			priority.Confirm = false
		}

		return nil
	})

	if err != nil {
		return statusCode, err
	}

	return http.StatusOK, nil
}

func GetCoordinatorStudentPrioritiesService(app *config.AppData, coordinatorID uint) (int, []models.StudentPriorityList, error) {
	var coordinator models.Users
	if err := app.DB.Select("id").First(&coordinator, coordinatorID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return http.StatusNotFound, nil, fmt.Errorf("coordinator with id %d not found", coordinatorID)
		}
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to fetch coordinator: %w", err)
	}

	var courseIDs []uint
	if err := app.DB.Model(&models.CoordinatorCourse{}).
		Where("user_id = ?", coordinatorID).
		Pluck("course_id", &courseIDs).Error; err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to fetch coordinator courses: %w", err)
	}
	if len(courseIDs) == 0 {
		return http.StatusBadRequest, nil, errors.New("coordinator is not assigned to any courses")
	}

	priorities := make([]models.StudentPriorityList, 0)
	err := app.DB.
		Preload("SubjectGroup.Subject").
		Preload("SubjectGroup.Lecturer").
		Preload("StudentInfo", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "first_name", "last_name")
		}).
		Joins("JOIN users ON users.id = student_priority_lists.student_id").
		Where("users.course_id IN ? AND users.role = ?", courseIDs, models.RoleStudent).
		Order("student_priority_lists.student_id ASC, student_priority_lists.slot_id ASC, student_priority_lists.priority ASC").
		Find(&priorities).Error

	if err != nil {
		return http.StatusInternalServerError, nil, fmt.Errorf("failed to fetch student priorities: %w", err)
	}

	return http.StatusOK, priorities, nil
}
