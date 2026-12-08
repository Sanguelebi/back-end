package handlers

import (
	"net/http"
	"strconv"

	"course-selection-platform/config"
	"course-selection-platform/internal/models"
	"course-selection-platform/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetAllSubjectsHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		faculty := c.Query("faculty")
		name := c.Query("name")

		page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if err != nil || page < 1 {
			page = 1
		}

		pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		if err != nil || pageSize < 1 {
			pageSize = 10
		}

		subjects, hasMore, err := services.GetAllSubjectsService(db, faculty, name, page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Got subjects succesfully!", "subjects": subjects, "has_more": hasMore})
	}
}

func AddPrerequisiteHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.AddSubjectPrerequisiteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload."})
			return
		}

		status, err := services.AddPrerequisiteService(
			app,
			req.SubjectID,
			req.PrerequisiteID,
			req.BucketID,
		)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "Prerequisite succesfully added!"})
	}
}

func EditPrerequisiteHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.EditSubjectPrerequisiteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload."})
			return
		}

		status, err := services.EditPrerequisiteService(
			app,
			req.SubjectID,
			req.PrerequisiteID,
			req.NewBucketID,
			req.NewSubjectID,
		)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "Prerequisite succesfully edited!"})
	}
}

func DeletePrerequisiteHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.DeleteSubjectPrerequisiteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload."})
			return
		}

		status, err := services.DeletePrerequisiteService(
			app,
			req.SubjectID,
			req.PrerequisiteID,
		)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "Prerequisite succesfully deleted."})
	}
}
