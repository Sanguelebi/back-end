package main

import (
	"course-selection-platform/config"
	"course-selection-platform/database"
	"course-selection-platform/internal/models"
	"course-selection-platform/internal/routes"
	"errors"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

//go:generate swag init -d ../../swagger_source,../../internal/models -g api_info.go -o ../../docs --parseInternal

func main() {
	// Load .env values first
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return
	}

	dbCfg, err := config.LoadDBConfig()
	if err != nil {
		log.Fatalf("DB Config Initialization failed: %v", err)
	}

	db, err := database.ConnectDB(dbCfg)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	// Load the Secrets from .env
	appData, err := config.LoadAppConfig(db)
	if err != nil {
		log.Fatalf("App Config initialization has failed: %v", err)
	}

	// Run Database Seeder
	if gin.Mode() == gin.DebugMode {
		/*
			log.Println("[INFO] Running in debug mode. Executing seeder...")
			if err := database.SeedDatabase(appData.DB); err != nil {
				log.Printf("Database seeding failed: %v", err)
			}
		*/
	}

	// Create a super-admin.
	adminUsername := os.Getenv("ADMIN_USERNAME")
	adminPassword := os.Getenv("ADMIN_PASSWORD")

	if adminUsername != "" && adminPassword != "" {
		var adminUser models.Users
		err := appData.DB.Model(&models.Users{}).Where("email = ?", adminUsername).First(&adminUser).Error
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Fatalf("Error! %s", err.Error())
			}

			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
			if err != nil {
				log.Fatalf("Error hashing super admin password: %s", err.Error())
			}

			superAdmin := models.Users{
				Email:         adminUsername,
				Password:      string(hashedPassword),
				Role:          models.RoleSuperAdmin,
				FirstName:     "Super",
				LastName:      "Admin",
				Gender:        models.Male,
				PersonalNo:    "",
				PhoneNumber:   "",
				PhotoUrl:      "",
				StudentStatus: nil,
				CourseID:      nil,
			}

			if err := appData.DB.Create(&superAdmin).Error; err != nil {
				log.Fatalf("Error creating super admin: %s", err.Error())
			}
		}
	}

	if err := appData.LoadActiveRegistrationCache(); err != nil {
		log.Fatalf("Registration cache initialization failed: %v", err)
	}

	// This SetupRouter() function will contain all of our API endpoints.
	router := routes.SetupRouter(appData)

	// Get PORT from .env
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // If can't access, set a default.
	}

	log.Print("Server is successfully running.")
	// Use that PORT here.
	router.Run(":" + port)
}
