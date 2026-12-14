package services

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
)

func UploadImageService(
	ctx context.Context, // If using Gin, this is *gin.Context.Request.Context()
	client *s3.Client,
	bucket string,
	category string,
	file multipart.File,
	size int64,
) (string, error) {
	prefixes := map[string]string{
		"profile-picture": "profile-pictures/",
		"subject-banner":  "subject-banners/",
		"faculty-banner":  "faculty-banners/",
	}

	prefix, ok := prefixes[category]
	if !ok {
		return "", errors.New("Unsupported Category.")
	}
	// We use bit shifting to quickly write up 5 MiB.
	if size > 5<<20 {
		return "", errors.New("File exceeds 5 MiB")
	}

	// 512 bytes from the start of the file
	// helps us make sure to get the file type.
	header := make([]byte, 512)
	n, err := file.Read(header)
	if err != nil && err != io.EOF {
		return "", err
	}

	contentType := http.DetectContentType(header[:n])
	extensions := map[string]string{
		"image/png":  ".png",
		"image/jpeg": ".jpg",
		"image/webp": ".webp",
	}

	extension, ok := extensions[contentType]
	if !ok {
		return "", errors.New("Unsupported image type.")
	}

	// This is the fun part! We will be creating a key for our image.
	// It shall contained the prefix we chose, the generated UUID and
	// the matching extension. This will be easy to find, as the DB
	// will basically have a "key" for this, AND because we are returning
	// the key anyway!
	key := prefix + uuid.NewString() + extension
	// Since we have already read the first "n" bytes of the file, we just
	// continue reading AFTER that amount of "n" bytes of data.
	body := io.MultiReader(bytes.NewReader(header[:n]), file)

	// This actually sends the file :)
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
		// We must include the Content Length.
		ContentLength: aws.Int64(size),
	})
	if err != nil {
		return "", err
	}

	return key, nil
}

func UploadFileService(
	ctx context.Context,
	client *s3.Client,
	bucket string,
	fileType string,
	filename string,
	file multipart.File,
	size int64,
) (string, error) {
	const maxSize = 5 << 20

	if size > maxSize {
		return "", errors.New("File exceeds 5 MiB")
	}

	// If the size of the file is bigger than 5 MiB, call the thing off.
	data, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > maxSize {
		return "", errors.New("file exceeds 5 MiB")
	}

	var key, contentType string

	switch fileType {
	case "csv":
		// Confirm the file is readable as CSV.
		reader := csv.NewReader(bytes.NewReader(data))
		reader.FieldsPerRecord = -1
		if _, err := reader.ReadAll(); err != nil {
			return "", errors.New("invalid CSV file")
		}

		cleanName := strings.TrimSpace(filepath.Base(filename))
		if cleanName == "" || !strings.HasSuffix(strings.ToLower(cleanName), ".csv") {
			return "", errors.New("invalid CSV filename")
		}

		key = "import-templates/" + cleanName
		contentType = "text/csv"

	case "pdf":
		// Check the PDF file signature.
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return "", errors.New("invalid PDF file")
		}

		key = "documents/" + uuid.NewString() + ".pdf"
		contentType = "application/pdf"

	default:
		return "", errors.New("Unsupported file type")
	}

	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
		// Again, included so that AWS doesn't yell at us.
		ContentLength: aws.Int64(int64(len(data))),
	})
	if err != nil {
		return "", err
	}

	return key, nil
}

type DownloadFile struct {
	Body          io.ReadCloser
	ContentType   string
	ContentLength int64
}

func DownloadFileService(
	ctx context.Context,
	client *s3.Client,
	bucket string,
	key string,
) (*DownloadFile, error) {
	if strings.TrimSpace(bucket) == "" {
		return nil, errors.New("bucket is required")
	}
	if strings.TrimSpace(key) == "" {
		return nil, errors.New("key is required")
	}
	if client == nil {
		return nil, errors.New("S3 client is required")
	}

	output, err := client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("get S3 object: %w", err)
	}
	if output.Body == nil {
		return nil, errors.New("S3 returned an empty object body")
	}

	contentType := "application/octet-stream"
	if output.ContentType != nil && *output.ContentType != "" {
		contentType = *output.ContentType
	}

	var contentLength int64
	if output.ContentLength != nil {
		contentLength = *output.ContentLength
	}

	return &DownloadFile{
		Body:          output.Body,
		ContentType:   contentType,
		ContentLength: contentLength,
	}, nil
}
