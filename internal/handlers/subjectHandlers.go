package handlers

import (
	"fmt"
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
		var facultyID *uint
		if raw := c.Query("faculty"); raw != "" {
			parsed, err := strconv.ParseUint(raw, 10, 64)
			if err != nil || parsed == 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid faculty ID."})
				return
			}
			id := uint(parsed)
			facultyID = &id
		}

		var courseID *uint
		if raw := c.Query("course"); raw != "" {
			parsed, err := strconv.ParseUint(raw, 10, 64)
			if err != nil || parsed == 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID."})
				return
			}
			id := uint(parsed)
			courseID = &id
		}

		name := c.Query("name")

		page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if err != nil || page < 1 {
			page = 1
		}

		pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		if err != nil || pageSize < 1 {
			pageSize = 10
		}

		subjects, hasMore, err := services.GetAllSubjectsService(
			db, facultyID, courseID, name, page, pageSize,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":  "Got subjects succesfully!",
			"subjects": subjects,
			"has_more": hasMore,
		})
	}
}

func AddSubjectHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.AddSubjectRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload."})
			return
		}

		status, id, err := services.AddSubjectService(
			app,
			req,
		)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status,
			gin.H{"message": fmt.Sprintf(
				"Choosable subject succesfully created! Id: %d",
				*id,
			),
			})
	}
}

func EditSubjectHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		idQuery := c.Query("id")
		if idQuery == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Input Subject ID."})
			return
		}
		subjectId, err := strconv.ParseUint(idQuery, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Input Subject ID."})
			return
		}

		var req models.EditSubjectRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload."})
			return
		}

		status, err := services.EditSubjectService(
			app,
			uint(subjectId),
			req,
		)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "Subject succesfully edited!"})
	}
}

func DeleteSubjectHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		idQuery := c.Query("id")
		if idQuery == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Input Subject ID."})
			return
		}
		subjectId, err := strconv.ParseUint(idQuery, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Input Subject ID."})
			return
		}

		status, err := services.DeleteSubjectService(
			app,
			uint(subjectId),
		)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "Subject succesfully deleted!"})
	}
}

func GetPrerequisitesBySubjectHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawSubjectId := c.Query("subject_id")
		parsedId, err := strconv.ParseUint(rawSubjectId, 10, 64)
		if err != nil || parsedId == 0 {
			c.JSON(http.StatusBadRequest, models.JsonErrorResponse{
				Error: "Invalid or missing subject_id.",
			})
			return
		}

		status, prerequisites, err := services.GetPrerequisitesBySubjectService(app, uint(parsedId))
		if err != nil {
			c.JSON(status, models.JsonErrorResponse{
				Error: err.Error(),
			})
			return
		}

		c.JSON(status, models.JsonGetPrerequisitesResponse{
			Message:       "Prerequisites fetched succesfully!",
			Prerequisites: prerequisites,
		})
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

// GET /subject-groups          -> all groups
// GET /subject-groups?subject_id=1 -> groups for one subject
func GetSubjectGroupsHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var subjectID uint
		if raw := c.Query("subject_id"); raw != "" {
			parsed, err := strconv.ParseUint(raw, 10, 64)
			if err != nil || parsed == 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subject_id."})
				return
			}
			subjectID = uint(parsed)
		}

		status, groups, err := services.GetSubjectGroupsService(app, subjectID)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, models.JsonGetSubjectGroupsResponse{
			Message:       "Subject groups fetched successfully!",
			SubjectGroups: groups,
		})
	}
}

// GET /subject-groups/:id
func GetSubjectGroupByIDHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group id."})
			return
		}

		status, group, err := services.GetSubjectGroupByIDService(app, uint(id))
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, models.JsonGetSubjectGroupResponse{
			Message:      "Subject group fetched successfully!",
			SubjectGroup: *group,
		})
	}
}

// POST /subject-groups
func AddSubjectGroupHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.AddSubjectGroupRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload."})
			return
		}

		status, createdID, err := services.AddSubjectGroupService(app, req)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{
			"message": "Subject group successfully added!",
			"id":      createdID,
		})
	}
}

// PATCH /subject-groups/:id (or PUT)
func EditSubjectGroupHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group id."})
			return
		}

		var req models.EditSubjectGroupRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload."})
			return
		}

		status, err := services.EditSubjectGroupService(app, uint(id), req)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "Subject group successfully edited!"})
	}
}

// DELETE /subject-groups/:id
func DeleteSubjectGroupHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group id."})
			return
		}

		status, err := services.DeleteSubjectGroupService(app, uint(id))
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "Subject group successfully deleted."})
	}
}
