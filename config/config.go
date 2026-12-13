package config

import (
	"context"
	"course-selection-platform/internal/models"
	"fmt"
	"os"
	"strconv"
	"sync"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"gorm.io/gorm"
)

type RegistrationCache struct {
	mu     sync.RWMutex
	loaded bool
	active *models.ActiveRegistration
}

func (c *RegistrationCache) Snapshot() (*models.ActiveRegistration, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.loaded {
		return nil, false
	}
	if c.active == nil {
		return nil, true // initialized, but no active registration
	}

	copy := *c.active
	return &copy, true
}

func (c *RegistrationCache) Set(reg *models.ActiveRegistration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.loaded = true
	if reg == nil {
		c.active = nil
		return
	}

	copy := *reg
	c.active = &copy
}

// This will be the main config for DB connection.
// Since this is a config folder, we only want configuration files here.
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type AppData struct {
	JWTSecret []byte
	IsSecure  bool
	DB        *gorm.DB

	S3       *s3.Client
	S3Bucket string

	RegistrationCache *RegistrationCache
}

func LoadAppConfig(db *gorm.DB) (*AppData, error) {
	jwt_secret := os.Getenv("JWT_SECRET")
	if jwt_secret == "" {
		return nil, fmt.Errorf("JWT Secret does not exist.")
	}

	cookieIsSecure, err := strconv.ParseBool(os.Getenv("IS_SECURE"))
	if err != nil {
		return nil, err
	}

	// Get the AWS Bucket Name for our S3.
	bucket := os.Getenv("UPLOADS_BUCKET")
	if bucket == "" {
		return nil, fmt.Errorf("UPLOADS_BUCKET is not set")
	}

	// AWS_REGION should be set in the environment.
	// Credentials are loaded through the SDK's default credential chain.
	awsConfig, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}

	// We don't have to load in AWS_ACCESS_KEY_ID or the
	// AWS_SECRET_ACCESS_KEY, due to the reason that AWS-SDK
	// reads it itself.
	return &AppData{
		JWTSecret:         []byte(jwt_secret),
		DB:                db,
		IsSecure:          cookieIsSecure,
		S3:                s3.NewFromConfig(awsConfig),
		S3Bucket:          bucket,
		RegistrationCache: &RegistrationCache{},
	}, nil
}

func (app *AppData) LoadActiveRegistrationCache() error {
	var registrations []models.ActiveRegistration

	if err := app.DB.Limit(2).Find(&registrations).Error; err != nil {
		return fmt.Errorf("load active registration: %w", err)
	}

	if len(registrations) > 1 {
		return fmt.Errorf("expected at most one active registration, found multiple")
	}

	if len(registrations) == 0 {
		app.RegistrationCache.Set(nil)
		return nil
	}

	app.RegistrationCache.Set(&registrations[0])
	return nil
}

// LoadDBConfig is the function that will populate the DBConfig and return the object of it.
func LoadDBConfig() (*DBConfig, error) {
	required := []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE"}
	for _, key := range required {
		if _, ok := os.LookupEnv(key); !ok {
			return nil, fmt.Errorf("missing environment variable: %s", key)
		}
	}

	port, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		return nil, fmt.Errorf("DB_PORT must be a valid port number")
	}

	return &DBConfig{
		Host:     os.Getenv("DB_HOST"),
		Port:     port,
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	}, nil
}
