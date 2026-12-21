package handlers

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/auth"
	"course-selection-platform/internal/models"
	"course-selection-platform/internal/services"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	accessCookieName  = "token"
	refreshCookieName = "refresh_token"
	refreshCookiePath = "/api"
)

func setAuthCookies(c *gin.Context, tokens services.AuthTokens, isSecure bool) {
	accessMaxAge := 0
	refreshMaxAge := 0
	if tokens.RememberMe {
		accessMaxAge = int(auth.AccessTokenTTL.Seconds())         // 900s (15m)
		refreshMaxAge = int(auth.RefreshTokenTTL(true).Seconds()) // 2592000s (30d)
	}
	// When RememberMe is false, MaxAge=0 issues session cookies; the DB still enforces 24h expiry.

	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(accessCookieName, tokens.AccessToken, accessMaxAge, "/", "", isSecure, true)
	c.SetCookie(refreshCookieName, tokens.RefreshToken, refreshMaxAge, refreshCookiePath, "", isSecure, true)
}

func clearAuthCookies(c *gin.Context, isSecure bool) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(accessCookieName, "", -1, "/", "", isSecure, true)
	c.SetCookie(refreshCookieName, "", -1, refreshCookiePath, "", isSecure, true)
}

func LoginHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.LoginUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
			return
		}

		tokens, err := services.LoginService(req.Email, req.Password, req.RememberMe, app)
		if err != nil {
			if errors.Is(err, services.ErrInvalidCredentials) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to login"})
			return
		}

		setAuthCookies(c, tokens, app.IsSecure)
		c.JSON(http.StatusOK, gin.H{"message": "Login successful", "user": tokens.User})
	}
}

func RefreshHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawRefresh, err := c.Cookie(refreshCookieName)
		if err != nil || rawRefresh == "" {
			clearAuthCookies(c, app.IsSecure)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing refresh token"})
			return
		}

		tokens, err := services.RefreshService(rawRefresh, app)
		if err != nil {
			if errors.Is(err, services.ErrInvalidRefreshToken) {
				clearAuthCookies(c, app.IsSecure)
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired refresh token"})
				return
			}
			// Keep cookies intact on transient DB errors so the client can retry.
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to refresh token"})
			return
		}

		setAuthCookies(c, tokens, app.IsSecure)
		c.JSON(http.StatusOK, gin.H{"message": "Token refreshed", "user": tokens.User})
	}
}

func LogoutHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawRefresh, _ := c.Cookie(refreshCookieName)
		err := services.LogoutService(rawRefresh, app)
		clearAuthCookies(c, app.IsSecure)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to revoke session"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "logged out successfully"})
	}
}

func GetAllUsersHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		userData, err := services.GetAllUsersService(app)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Can't get users from DB."})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Fetched users succesfully", "users": userData})
	}
}

func AddUserHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.RegisterUserRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
			return
		}

		newUserId, status, err := services.AddUserService(&req, app)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "User created succesfully!", "id": newUserId})
	}
}

func EditUserHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.EditUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
			return
		}

		idParam := c.Param("id")
		parsedID, err := strconv.ParseUint(idParam, 10, 0)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID Format."})
			return
		}

		status, err := services.EditUserService(uint(parsedID), &req, app)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "User edited successfully!"})
	}
}

func DeleteUserHandler(app *config.AppData) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		parsedID, err := strconv.ParseUint(idParam, 10, 0)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID Format."})
			return
		}

		status, err := services.DeleteUserService(uint(parsedID), app)
		if err != nil {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(status, gin.H{"message": "User deleted successfully!"})
	}
}
