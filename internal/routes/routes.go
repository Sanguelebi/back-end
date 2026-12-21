package routes

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/handlers"
	"course-selection-platform/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	// Add this blank import so the generated docs.go init() function runs
	_ "course-selection-platform/docs"
	"net/http"
	"strings"
)

// The main SetupRouter function.
func SetupRouter(app *config.AppData) *gin.Engine {
	r := gin.Default()

	r.NoRoute(func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "To access the api, add /api and the endpoint you are looking for.",
			})
			return
		}

		c.JSON(http.StatusNotFound, gin.H{"error": "API endpoint not found"})
	})

	{
		api := r.Group("/api")
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Pong!",
			})
		})

		// === Admin ===

		api.GET("/users",
			middleware.RequireAuth(app.JWTSecret),
			middleware.AdminOnly(),
			handlers.GetAllUsersHandler(app),
		)
		api.POST("/user",
			middleware.RequireAuth(app.JWTSecret),
			middleware.AdminOnly(),
			handlers.AddUserHandler(app),
		)
		api.PATCH("/user/:id",
			middleware.RequireAuth(app.JWTSecret),
			middleware.AdminOnly(),
			handlers.EditUserHandler(app),
		)
		api.DELETE("/user/:id",
			middleware.RequireAuth(app.JWTSecret),
			middleware.AdminOnly(),
			handlers.DeleteUserHandler(app),
		)

		// === Coordinator ===

		api.GET("/coordinator/student-priorities",
			middleware.RequireAuth(app.JWTSecret),
			middleware.CoordinatorOnly(),
			handlers.GetCoordinatorStudentPrioritiesHandler(app),
		)
		api.POST("/coordinator/confirm-subject",
			middleware.RequireAuth(app.JWTSecret),
			middleware.CoordinatorOnly(),
			handlers.CoordinatorConfirmSubjectHandler(app),
		)

		// === Manager ===

		api.GET("/manager/subject-student-overview",
			middleware.RequireAuth(app.JWTSecret),
			middleware.ManagerOnly(),
			handlers.GetSubjectStudentOverviewHandler(app),
		)

		// === Student ===

		api.GET("/student/choosable-subjects",
			middleware.RequireAuth(app.JWTSecret),
			handlers.GetStudentChoosableSubjectsHandler(app),
		)

		api.GET("/student/subject-allowance",
			middleware.RequireAuth(app.JWTSecret),
			handlers.GetStudentSubjectAllowanceHandler(app),
		)

		api.GET("/priority",
			middleware.RequireAuth(app.JWTSecret),
			middleware.CheckRegistrationMiddleware(app),
			handlers.GetStudentPrioritiesHandler(app.DB),
		)
		api.POST("/priority",
			middleware.RequireAuth(app.JWTSecret),
			middleware.CheckRegistrationMiddleware(app),
			handlers.AddStudentPriorityHandler(app.DB),
		)
		api.DELETE("/priority/:id",
			middleware.RequireAuth(app.JWTSecret),
			middleware.CheckRegistrationMiddleware(app),
			handlers.DeleteStudentPriorityHandler(app.DB),
		)

		// === Everyone BUT students ===

		api.POST("/subjects",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.AddSubjectHandler(app),
		)

		api.DELETE("/subjects",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.DeleteSubjectHandler(app),
		)

		api.PATCH("/subjects",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.EditSubjectHandler(app),
		)

		api.POST("/student/choosable-subjects",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.AddStudentChoosableSubjectHandler(app),
		)

		api.PATCH("/student/choosable-subjects",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.EditStudentChoosableSubjectHandler(app),
		)

		api.DELETE("/student/choosable-subjects",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.DeleteStudentChoosableSubjectHandler(app),
		)

		api.GET("/prerequisite",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.GetPrerequisitesBySubjectHandler(app),
		)

		api.POST("/prerequisite",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.AddPrerequisiteHandler(app),
		)

		api.PATCH("/prerequisite",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.EditPrerequisiteHandler(app),
		)

		api.DELETE("/prerequisite",
			middleware.RequireAuth(app.JWTSecret),
			middleware.EveryoneButStudent(),
			handlers.DeletePrerequisiteHandler(app),
		)

		// === Subject Groups ===
		{
			subjectGroups := api.Group("/subject-groups")
			subjectGroups.Use(
				middleware.RequireAuth(app.JWTSecret),
			)

			subjectGroups.GET("",
				handlers.GetSubjectGroupsHandler(app),
			)
			subjectGroups.GET("/:id",
				handlers.GetSubjectGroupByIDHandler(app),
			)
			subjectGroups.POST("",
				middleware.EveryoneButStudent(),
				handlers.AddSubjectGroupHandler(app),
			)
			subjectGroups.PATCH("/:id",
				middleware.EveryoneButStudent(),
				handlers.EditSubjectGroupHandler(app),
			)
			subjectGroups.DELETE("/:id",
				middleware.EveryoneButStudent(),
				handlers.DeleteSubjectGroupHandler(app),
			)
		}

		{
			coursesGroup := api.Group("/courses")

			coursesGroup.GET("", handlers.GetAllCoursesHandler(app))
			coursesGroup.GET("/:id", handlers.GetCourseByIDHandler(app))

			adminCourses := coursesGroup.Group("", middleware.RequireAuth(app.JWTSecret), middleware.AdminOnly())
			{
				adminCourses.POST("", handlers.AddCourseHandler(app))
				adminCourses.PATCH("/:id", handlers.EditCourseHandler(app))
				adminCourses.DELETE("/:id", handlers.DeleteCourseHandler(app))
			}
		}

		// === Everyone ===

		api.GET("/subjects", handlers.GetAllSubjectsHandler(app.DB))
		api.GET("/faculties", handlers.GetFacultiesHandler(app))

		api.POST("/login", handlers.LoginHandler(app))
		api.POST("/refresh", handlers.RefreshHandler(app))
		api.POST("/logout", handlers.LogoutHandler(app))

		// === File Operations ===

		{
			files := api.Group("/files")

			// http://localhost:8080/api/files/download?key=profile-pictures/your-file.png
			files.GET(
				"/download",
				middleware.RequireAuth(app.JWTSecret),
				handlers.DownloadFileHandler(app.S3, app.S3Bucket),
			)

			files.POST(
				"/images/:category",
				middleware.RequireAuth(app.JWTSecret),
				handlers.UploadImageHandler(app.S3, app.S3Bucket),
			)

			files.POST(
				"/templates",
				middleware.RequireAuth(app.JWTSecret),
				handlers.UploadCSVHandler(app.S3, app.S3Bucket),
			)

			files.POST(
				"/syllabus",
				middleware.RequireAuth(app.JWTSecret),
				handlers.UploadPDFHandler(app.S3, app.S3Bucket),
			)
		}

		{
			importGroup := api.Group("/import")
			importGroup.Use(
				middleware.RequireAuth(app.JWTSecret),
				middleware.EveryoneButStudent(),
			)

			{
				/*
					e.g. POST /api/import/csv/subjects

					- faculties
					- courses
					- users
					- coordinator_courses
					- lecturers
					- subjects
					- subject_groups
					- subject_prerequisites
					- choosable_subjects
					- student_subject_allowance
					- enrollment_table
				*/
				importGroup.POST(
					"/csv/:template",
					handlers.ImportCSVTemplateHandler(app.S3, app.S3Bucket, app.DB),
				)
			}
		}

		// === Registrations ===
		{
			registrations := api.Group("/registrations")
			registrations.Use(
				middleware.RequireAuth(app.JWTSecret),
			)

			registrations.GET(
				"/active",
				middleware.CheckRegistrationMiddleware(app),
				handlers.GetActiveRegistrationHandler(app),
			)
			registrations.POST(
				"/active",
				middleware.EveryoneButStudent(),
				handlers.CreateActiveRegistrationHandler(app),
			)
			registrations.PUT(
				"/active/:id",
				middleware.EveryoneButStudent(),
				handlers.EditActiveRegistrationHandler(app),
			)
			registrations.DELETE(
				"/active/:id",
				middleware.EveryoneButStudent(),
				handlers.ArchiveActiveRegistrationHandler(app),
			)
			registrations.GET(
				"/inactive",
				middleware.EveryoneButStudent(),
				handlers.GetInactiveRegistrationsHandler(app),
			)
		}
	}

	// Access to Swagger only when in Dev mode.
	if gin.Mode() == gin.DebugMode {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	return r
}
