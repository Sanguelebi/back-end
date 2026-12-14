package handlers

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/models"
	"course-selection-platform/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetAllCoursesHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var facultyID *uint
		if rawFaculty := c.Query("faculty"); rawFaculty != "" {
			parsed, err := strconv.ParseUint(rawFaculty, 10, 32)
			if err != nil || parsed == 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid faculty ID."})
				return
			}
			val := uint(parsed)
			facultyID = &val
		}

		courses, status, err := services.GetAllCoursesService(facultyID, app)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, models.JsonGetCoursesResponse{
			Message: "Courses retrieved successfully!",
			Data:    courses,
		})
	}
}

func GetCourseByIDHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID."})
			return
		}

		course, status, err := services.GetCourseByIDService(uint(id), app)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, models.JsonGetCourseResponse{
			Message: "Course retrieved successfully!",
			Data:    *course,
		})
	}
}

func AddCourseHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.AddCourseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
			return
		}

		id, status, err := services.AddCourseService(&req, app)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, models.JsonAddCourseResponse{
			Message: "Course created successfully!",
			ID:      *id,
		})
	}
}

func EditCourseHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID."})
			return
		}

		var req models.EditCourseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
			return
		}

		status, err := services.EditCourseService(uint(id), &req, app)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, models.JsonSuccesfulResponse{
			Message: "Course edited successfully!",
		})
	}
}

func DeleteCourseHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID."})
			return
		}

		status, err := services.DeleteCourseService(uint(id), app)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, models.JsonSuccesfulResponse{
			Message: "Course deleted successfully!",
		})
	}
}
