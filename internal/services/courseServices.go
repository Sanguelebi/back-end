package services

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/models"
	"errors"
	"fmt"
	"net/http"

	"gorm.io/gorm"
)

func GetAllCoursesService(facultyID *uint, app *config.AppData) ([]models.Course, int, error) {
	var courses []models.Course
	query := app.DB.Order("id ASC")

	if facultyID != nil {
		if *facultyID == 0 {
			return nil, http.StatusBadRequest, errors.New("Invalid faculty ID.")
		}
		query = query.Where("faculty_id = ?", *facultyID)
	}

	if err := query.Find(&courses).Error; err != nil {
		return nil, http.StatusInternalServerError, err
	}

	return courses, http.StatusOK, nil
}

func GetCourseByIDService(id uint, app *config.AppData) (*models.Course, int, error) {
	var course models.Course
	if err := app.DB.First(&course, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New("Course with this ID is not found.")
		}
		return nil, http.StatusInternalServerError, err
	}

	return &course, http.StatusOK, nil
}

func AddCourseService(req *models.AddCourseRequest, app *config.AppData) (*uint, int, error) {
	if req.FacultyID == 0 {
		return nil, http.StatusBadRequest, errors.New("Invalid faculty ID.")
	}

	var faculty models.Faculty
	if err := app.DB.First(&faculty, req.FacultyID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusBadRequest, errors.New("Faculty not found.")
		}
		return nil, http.StatusInternalServerError, err
	}

	course := models.Course{
		Name:        req.Name,
		Description: req.Description,
		FacultyID:   req.FacultyID,
	}

	if err := app.DB.Create(&course).Error; err != nil {
		return nil, http.StatusInternalServerError, err
	}

	return &course.ID, http.StatusCreated, nil
}

func EditCourseService(id uint, req *models.EditCourseRequest, app *config.AppData) (int, error) {
	var course models.Course
	if err := app.DB.First(&course, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return http.StatusNotFound, errors.New("Course with this ID is not found.")
		}
		return http.StatusInternalServerError, err
	}

	if req.Name != nil {
		course.Name = *req.Name
	}
	if req.Description != nil {
		course.Description = *req.Description
	}
	if req.FacultyID != nil {
		if *req.FacultyID == 0 {
			return http.StatusBadRequest, errors.New("Invalid faculty ID.")
		}
		var faculty models.Faculty
		if err := app.DB.First(&faculty, *req.FacultyID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return http.StatusBadRequest, errors.New("Faculty not found.")
			}
			return http.StatusInternalServerError, err
		}
		course.FacultyID = *req.FacultyID
	}

	if err := app.DB.Save(&course).Error; err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusOK, nil
}

func DeleteCourseService(id uint, app *config.AppData) (int, error) {
	var course models.Course
	if err := app.DB.First(&course, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return http.StatusNotFound, fmt.Errorf("Course with this ID is not found.")
		}
		return http.StatusInternalServerError, err
	}

	if err := app.DB.Delete(&course).Error; err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusOK, nil
}
