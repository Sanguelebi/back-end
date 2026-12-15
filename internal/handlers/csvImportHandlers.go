package handlers

import (
	"net/http"

	"course-selection-platform/internal/services"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ImportCSVTemplateHandler(
	s3Client *s3.Client,
	bucket string,
	db *gorm.DB,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		template := c.Param("template")
		if !services.IsValidCSVTemplate(template) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported CSV template."})
			return
		}

		fileHeader, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "File is required."})
			return
		}

		file, err := fileHeader.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Could not open file."})
			return
		}
		defer file.Close()

		count, err := services.ImportCSVTemplateService(
			c.Request.Context(),
			s3Client,
			bucket,
			db,
			template,
			file,
			fileHeader.Size,
		)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"template": template,
			"imported": count,
		})
	}
}
