package middleware

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/services"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func CheckRegistrationMiddleware(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		registration, loaded := app.RegistrationCache.Snapshot()

		if !loaded {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "Registration cache is not ready.",
			})
			return
		}

		// No active or scheduled registration: block, with no data.
		if registration == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "No registration is scheduled.",
			})
			return
		}

		now := time.Now()

		// Registration exists, but starts in the future: block and return its dates.
		if now.Before(registration.From) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Registration has not started yet.",
				"data":  registration,
			})
			return
		}

		// Registration has ended: archive it, clear the cache, and block.
		if !now.Before(registration.To) {
			if err := services.ArchiveActiveRegistrationService(
				c.Request.Context(),
				app,
				registration.ID,
			); err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "Could not archive the expired registration.",
				})
				return
			}

			app.RegistrationCache.Set(nil)

			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Registration period has ended.",
			})
			return
		}

		// The window is open: continue to the route handler.
		c.Next()
	}
}
