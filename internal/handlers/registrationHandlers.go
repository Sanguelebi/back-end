package handlers

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/models"
	"course-selection-platform/internal/services"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateActiveRegistrationHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request models.RegistrationRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Valid From and To times are required.",
			})
			return
		}

		registration, err := services.CreateActiveRegistrationService(
			c.Request.Context(),
			app,
			request.From,
			request.To,
		)
		if err != nil {
			writeRegistrationError(c, err)
			return
		}

		c.JSON(http.StatusCreated,
			gin.H{"message": "Successfully created an active registration.",
				"data": registration},
		)
	}
}

func EditActiveRegistrationHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parseRegistrationID(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid registration ID."})
			return
		}

		var request models.RegistrationRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Valid from and to times are required.",
			})
			return
		}

		if err := services.EditActiveRegistrationService(
			c.Request.Context(),
			app,
			id,
			request.From,
			request.To,
		); err != nil {
			writeRegistrationError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Registration updated successfully.",
		})
	}
}

func GetActiveRegistrationHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		registration, err := services.GetActiveRegistrationService(
			c.Request.Context(),
			app,
		)
		if err != nil {
			writeRegistrationError(c, err)
			return
		}

		c.JSON(http.StatusOK,
			gin.H{"message": "Registration is in process.",
				"data": registration},
		)
	}
}

func ArchiveActiveRegistrationHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parseRegistrationID(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid registration ID."})
			return
		}

		if err := services.ArchiveActiveRegistrationService(
			c.Request.Context(),
			app,
			id,
		); err != nil {
			writeRegistrationError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Registration archived successfully.",
		})
	}
}

func GetInactiveRegistrationsHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, err := parseQueryInt(c, "limit", 50)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit."})
			return
		}

		offset, err := parseQueryInt(c, "offset", 0)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid offset."})
			return
		}

		registrations, err := services.GetInactiveRegistrationsService(
			c.Request.Context(),
			app,
			limit,
			offset,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not retrieve archived registrations.",
			})
			return
		}

		c.JSON(http.StatusOK,
			gin.H{"message": "Successfully fetched inactive registrations.",
				"data": registrations},
		)
	}
}

// === Helpers ===

func parseRegistrationID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	return uint(id), err
}

func parseQueryInt(c *gin.Context, name string, fallback int) (int, error) {
	value := c.Query(name)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

func writeRegistrationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidRegistrationRange):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrActiveRegistrationExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Registration not found."})
	case errors.Is(err, services.ErrMultipleActiveRegistrations):
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Multiple active registrations exist.",
		})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Could not process registration.",
		})
	}
}
