package handlers

import (
	"net/http"

	"course-selection-platform/internal/services"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
)

func UploadImageHandler(client *s3.Client, bucket string) gin.HandlerFunc {
	return func(c *gin.Context) {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
			return
		}

		file, err := fileHeader.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Could not open the file."})
			return
		}
		defer file.Close()

		key, err := services.UploadImageService(
			c.Request.Context(),
			client,
			bucket,
			c.Param("category"),
			file,
			fileHeader.Size,
		)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"key": key})
	}
}

func DownloadFileHandler(client *s3.Client, bucket string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.Query("key")
		if key == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Key is required."})
			return
		}

		download, err := services.DownloadFileService(
			c.Request.Context(),
			client,
			bucket,
			key,
		)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found."})
			return
		}
		defer download.Body.Close()

		c.DataFromReader(
			http.StatusOK,
			download.ContentLength,
			download.ContentType,
			download.Body,
			nil,
		)
	}
}

// TODO: Create a necessary handler for importing a .csv and parsing data
// into the necessary tables based on the strict .csv format.

func UploadCSVHandler(client *s3.Client, bucket string) gin.HandlerFunc {
	// Since this is only just a template, we don't want to do any other checks
	// or anything of that kind, as we already assume that this
	// thing should be OK.
	return uploadFileHandler(client, bucket, "csv")
}

func UploadPDFHandler(client *s3.Client, bucket string) gin.HandlerFunc {
	return uploadFileHandler(client, bucket, "pdf")
}

func uploadFileHandler(
	client *s3.Client,
	bucket string,
	fileType string,
) gin.HandlerFunc {
	return func(c *gin.Context) {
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

		key, err := services.UploadFileService(
			c.Request.Context(),
			client,
			bucket,
			fileType,
			file,
			fileHeader.Size,
		)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"key": key})
	}
}
