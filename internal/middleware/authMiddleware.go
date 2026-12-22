package middleware

import (
	"math"
	"net/http"

	"course-selection-platform/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequireAuth(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie("token")
		if err != nil || tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
			return
		}

		token, err := jwt.Parse(
			tokenString,
			func(token *jwt.Token) (any, error) {
				return secret, nil
			},
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithExpirationRequired(),
		)
		if err != nil || token == nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token payload"})
			return
		}

		subFloat, ok := claims["sub"].(float64)
		if !ok || subFloat <= 0 || subFloat != math.Trunc(subFloat) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID format in token"})
			return
		}

		c.Set("userID", uint(subFloat))
		c.Set("userRole", claims["role"])
		c.Set("userEmail", claims["email"])
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := c.Keys["userRole"]
		if userRole != models.RoleAdmin.String() && userRole != models.RoleSuperAdmin.String() {
			c.JSON(http.StatusForbidden, gin.H{"error": "Not allowed to access the endpoint."})
			c.Abort()
			return
		}
		c.Next()
	}
}

func ManagerOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := c.Keys["userRole"]
		if userRole != models.RoleManager.String() {
			c.JSON(http.StatusForbidden, gin.H{"error": "Not allowed to access the endpoint."})
			c.Abort()
			return
		}
		c.Next()
	}
}

func CoordinatorOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := c.Keys["userRole"]
		if userRole != models.RoleCordinator.String() {
			c.JSON(http.StatusForbidden, gin.H{"error": "Not allowed to access the endpoint."})
			c.Abort()
			return
		}
		c.Next()
	}
}

func EveryoneButStudent() gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := c.Keys["userRole"]
		if userRole == models.RoleStudent.String() {
			c.JSON(http.StatusForbidden, gin.H{"error": "Not allowed to access the endpoint."})
			c.Abort()
			return
		}
		c.Next()
	}
}
