package handlers

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/models"
	"course-selection-platform/internal/services"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetStudentChoosableSubjectsHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		idVal, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized from access."})
			return
		}

		facultyQuery := c.Query("subjectType")
		if facultyQuery == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Specify subject type."})
			return
		}
		faculty, err := models.ParseSubjectType(facultyQuery)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Incorrect subject type."})
			return
		}

		studentID := idVal.(uint)
		status, data, err := services.GetStudentChoosableSubjectsService(app, studentID, faculty)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}
		c.JSON(status, gin.H{"message": "Choosable Subjects Fetched Succesfully!", "subjects": data})
	}
}

func AddStudentChoosableSubjectHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.AddChoosableSubjectRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}

		status, id, err := services.AddStudentChoosableSubjectService(app, req)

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

func EditStudentChoosableSubjectHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		choosableSubjectIDQuery := c.Query("id")
		if choosableSubjectIDQuery == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Specify choosable subject id."})
			return
		}
		choosableSubjectID, err := strconv.ParseUint(choosableSubjectIDQuery, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Specify choosable subject id."})
			return
		}

		var req models.EditChoosableSubjectRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}

		status, err := services.EditStudentChoosableSubjectService(
			app, uint(choosableSubjectID), req,
		)

		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}
		c.JSON(status, gin.H{"message": "Choosable Subject succesfully edited!"})
	}
}

func DeleteStudentChoosableSubjectHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		choosableSubjectIDQuery := c.Query("id")
		if choosableSubjectIDQuery == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Specify choosable subject id."})
			return
		}
		choosableSubjectID, err := strconv.ParseUint(choosableSubjectIDQuery, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Specify choosable subject id."})
			return
		}

		status, err := services.DeleteStudentChoosableSubjectService(
			app, uint(choosableSubjectID),
		)

		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}
		c.JSON(status, gin.H{"message": "Choosable Subject succesfully deleted!"})
	}
}

func GetStudentSubjectAllowanceHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized from access."})
			return
		}

		studentID := val.(uint)

		status, allowance, err := services.GetStudentSubjectAllowanceService(app, studentID)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Allowance fetched succesfully.", "allowance": allowance})
	}
}

func GetStudentPrioritiesHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized from access."})
			return
		}

		studentID := val.(uint)

		priorities, err := services.GetStudentPrioritiesService(db, studentID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Priorities fetched succesfully.", "priorities": priorities})
	}
}

func AddStudentPriorityHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		studentID := val.(uint)

		var req models.PriorityRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}

		// --- Explicit Validation Checks ---
		if req.SlotID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "slot_id is required and must be greater than 0"})
			return
		}
		if req.SubjectType <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "subject_type is required and cannot be empty"})
			return
		}
		if req.SubjectGroupID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "subject_group_id is required and must be valid"})
			return
		}

		if err := services.AddStudentPriorityService(db, studentID, req.SubjectGroupID, req.SlotID, req.SubjectType); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "Priority added successfully"})
	}
}

func DeleteStudentPriorityHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized from access."})
			return
		}
		studentID := val.(uint)

		parsedID, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || parsedID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid priority id"})
			return
		}

		if err := services.DeleteStudentPriorityService(db, studentID, uint(parsedID)); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Priority deleted and re-indexed"})
	}
}
