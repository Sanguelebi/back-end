package services

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/models"
	"errors"
	"fmt"
	"net/http"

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

type AddSubjectGroupRequest struct {
	SubjectId   uint               `example:"Subject ID" json:"subject_id"`
	Day         int8               `example:"1" json:"day"`
	From        string             `example:"10:00" json:"from"`
	To          string             `example:"12:00" json:"to"`
	MaxStudent  int8               `example:"20" json:"max_student"`
	LectureType models.LectureType `swaggertype:"string" example:"lecture" json:"lecture_type"`
	LecturerId  uint               `json:"lecturer_id"`
}

/*
func AddSubjectGroupService(app *config.AppData, req AddSubjectGroupRequest) (int, uint, error) {
	// Check if a group on the same day and time exist for that subject.
	// If not, then check how many groups does the subject have.
	// If that's also correct, then add it.

	err := app.DB.Model(&models.SubjectGroup{}).Where("")
}

type SubjectGroup struct {
	ID          uint        `gorm:"primaryKey;autoIncrement" json:"id"`
	GroupNo     int16       `gorm:"type:smallint;not null" json:"group_no"`
	SubjectId   uint        `gorm:"type:integer;not null" json:"subject_id"`
	Subject     *Subject    `gorm:"foreignKey:SubjectId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"subject,omitempty"`
	Day         int8        `gorm:"type:smallint;not null" json:"day"`
	From        string      `gorm:"type:varchar(5);not null" json:"from"`
	To          string      `gorm:"type:varchar(5);not null" json:"to"`
	MaxStudent  int8        `gorm:"type:smallint;not null" json:"max_student"`
	LectureType LectureType `gorm:"type:smallint;not null" swaggertype:"string" example:"lecture" json:"lecture_type"`
	LecturerId  uint        `gorm:"type:integer;not null" json:"lecturer_id"`
	Lecturer    Lecturer    `gorm:"foreignKey:LecturerId;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"lecturer"`
}
*/
