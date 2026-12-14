package services

import (
	"course-selection-platform/config"
	"course-selection-platform/internal/auth"
	"course-selection-platform/internal/models"
	"errors"
	"fmt"
	"net/http"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func LoginService(email, plainPassword string, app *config.AppData) (string, models.LoginUserResponse, error) {
	var user models.Users

	err := app.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", models.LoginUserResponse{}, errors.New("invalid email or password")
		}
		return "", models.LoginUserResponse{}, err
	}

	if len(user.Password) == 0 || len(plainPassword) > 72 {
		return "", models.LoginUserResponse{}, errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(plainPassword)); err != nil {
		return "", models.LoginUserResponse{}, errors.New("invalid email or password")
	}

	var courseIDs []uint
	if user.Role == models.RoleCordinator {
		if err := app.DB.Model(&models.CoordinatorCourse{}).
			Where("user_id = ?", user.ID).
			Pluck("course_id", &courseIDs).Error; err != nil {
			return "", models.LoginUserResponse{}, err
		}
	}

	userResponse := models.LoginUserResponse{
		ID:            user.ID,
		Email:         user.Email,
		Role:          user.Role.String(),
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		PhotoUrl:      user.PhotoUrl,
		CourseID:      user.CourseID,
		CourseIDs:     courseIDs,
		StudentStatus: user.StudentStatus,
	}

	loginDTO := userResponse.CreateLoginToken()

	tokenString, err := auth.GenerateToken(*loginDTO, app.JWTSecret)
	if err != nil {
		return "", models.LoginUserResponse{}, err
	}

	return tokenString, userResponse, nil
}

func GetAllUsersService(app *config.AppData) ([]models.Users, error) {
	var users []models.Users
	if err := app.DB.Find(&users).Error; err != nil {
		return nil, err
	}

	var links []models.CoordinatorCourse
	if err := app.DB.Find(&links).Error; err != nil {
		return nil, err
	}

	byUser := make(map[uint][]uint)
	for _, link := range links {
		byUser[link.UserID] = append(byUser[link.UserID], link.CourseID)
	}
	for i := range users {
		if users[i].Role == models.RoleCordinator {
			users[i].CourseIDs = byUser[users[i].ID]
		}
	}

	return users, nil
}

func AddUserService(
	userData *models.RegisterUserRequest,
	app *config.AppData,
) (*uint, int, error) {
	// bcrypt only supports passwords up to 72 bytes.
	if len(userData.Password) < 8 || len(userData.Password) > 72 {
		return nil, http.StatusBadRequest, errors.New("Password must be 8–72 bytes.")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(userData.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	userData.Password = string(hashedPassword)

	user := userData.CreateTableUser()
	statusCode := http.StatusInternalServerError

	err = app.DB.Transaction(func(tx *gorm.DB) error {
		uniqueCourseIDs, status, err := validateUserAssignments(
			tx,
			user.Role,
			user.CourseID,
			userData.CourseIDs,
			user.StudentStatus,
		)
		if err != nil {
			statusCode = status
			return err
		}

		var count int64
		if err := tx.Model(&models.Users{}).
			Where("email = ?", user.Email).
			Count(&count).Error; err != nil {
			statusCode = http.StatusInternalServerError
			return err
		}
		if count > 0 {
			statusCode = http.StatusBadRequest
			return errors.New("User with this E-Mail already exists.")
		}

		if err := tx.Create(user).Error; err != nil {
			statusCode = http.StatusInternalServerError
			return err
		}

		if user.Role == models.RoleCordinator {
			if err := replaceCoordinatorCourses(tx, user.ID, uniqueCourseIDs); err != nil {
				statusCode = http.StatusInternalServerError
				return err
			}
		}

		statusCode = http.StatusCreated
		return nil
	})

	if err != nil {
		return nil, statusCode, err
	}

	return &user.ID, http.StatusCreated, nil
}

func EditUserService(
	id uint,
	editData *models.EditUserRequest,
	app *config.AppData,
) (int, error) {
	statusCode := http.StatusInternalServerError

	err := app.DB.Transaction(func(tx *gorm.DB) error {
		var user models.Users
		if err := tx.First(&user, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				statusCode = http.StatusNotFound
				return errors.New("User with this ID is not found.")
			}
			statusCode = http.StatusInternalServerError
			return err
		}

		oldRole := user.Role
		user.ApplyEdit(editData)

		// When changing roles, clear old fields that aren't allowed for the new role
		// unless the request explicitly supplied them (in which case validation rejects them).
		if editData.Role != nil && user.Role != oldRole {
			switch user.Role {
			case models.RoleCordinator:
				if editData.CourseID == nil {
					user.CourseID = nil
				}
				if editData.StudentStatus == nil {
					user.StudentStatus = nil
				}
			case models.RoleManager:
				if editData.StudentStatus == nil {
					user.StudentStatus = nil
				}
			case models.RoleAdmin:
				if editData.CourseID == nil {
					user.CourseID = nil
				}
				if editData.StudentStatus == nil {
					user.StudentStatus = nil
				}
			}
		}

		// Resolve effective course_ids for validation
		var courseIDs []uint
		if editData.CourseIDs != nil {
			courseIDs = *editData.CourseIDs
		} else if oldRole == models.RoleCordinator && user.Role == models.RoleCordinator {
			if err := tx.Model(&models.CoordinatorCourse{}).
				Where("user_id = ?", user.ID).
				Pluck("course_id", &courseIDs).Error; err != nil {
				statusCode = http.StatusInternalServerError
				return err
			}
		}

		uniqueCourseIDs, status, err := validateUserAssignments(
			tx,
			user.Role,
			user.CourseID,
			courseIDs,
			user.StudentStatus,
		)
		if err != nil {
			statusCode = status
			return err
		}

		if err := tx.Save(&user).Error; err != nil {
			statusCode = http.StatusInternalServerError
			return err
		}

		if user.Role == models.RoleCordinator && editData.CourseIDs != nil {
			if err := replaceCoordinatorCourses(tx, user.ID, uniqueCourseIDs); err != nil {
				statusCode = http.StatusInternalServerError
				return err
			}
		} else if oldRole == models.RoleCordinator && user.Role != models.RoleCordinator {
			if err := tx.Where("user_id = ?", user.ID).Delete(&models.CoordinatorCourse{}).Error; err != nil {
				statusCode = http.StatusInternalServerError
				return err
			}
		}

		statusCode = http.StatusOK
		return nil
	})

	if err != nil {
		return statusCode, err
	}

	return http.StatusOK, nil
}

func DeleteUserService(id uint, app *config.AppData) (int, error) {
	statusCode := http.StatusInternalServerError

	err := app.DB.Transaction(func(tx *gorm.DB) error {
		var user models.Users
		if err := tx.First(&user, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				statusCode = http.StatusNotFound
				return fmt.Errorf("User with this ID is not found.")
			}
			statusCode = http.StatusInternalServerError
			return err
		}

		for _, model := range []any{
			&models.SubjectDifficulty{},
			&models.LecturerRating{},
			&models.SubjectRecommendation{},
		} {
			if err := tx.Where("user_id = ?", user.ID).Delete(model).Error; err != nil {
				statusCode = http.StatusInternalServerError
				return err
			}
		}

		if err := tx.Delete(&user).Error; err != nil {
			statusCode = http.StatusInternalServerError
			return err
		}

		statusCode = http.StatusOK
		return nil
	})

	if err != nil {
		return statusCode, err
	}

	return http.StatusOK, nil
}

// ==== HELPERS ====

func replaceCoordinatorCourses(tx *gorm.DB, userID uint, courseIDs []uint) error {
	if err := tx.Where("user_id = ?", userID).Delete(&models.CoordinatorCourse{}).Error; err != nil {
		return err
	}

	links := make([]models.CoordinatorCourse, len(courseIDs))
	for i, cid := range courseIDs {
		links[i] = models.CoordinatorCourse{UserID: userID, CourseID: cid}
	}
	return tx.Create(&links).Error
}

func validateUserAssignments(
	db *gorm.DB,
	role models.Role,
	courseID *uint,
	courseIDs []uint,
	studentStatus *models.StudentStatus,
) ([]uint, int, error) {
	switch role {
	case models.RoleCordinator:
		if len(courseIDs) == 0 || courseID != nil || studentStatus != nil {
			return nil, http.StatusBadRequest, errors.New(
				"Coordinator requires at least one Course in course_ids and must not have a single Course or Student Status.",
			)
		}

		seen := make(map[uint]struct{}, len(courseIDs))
		unique := make([]uint, 0, len(courseIDs))
		for _, id := range courseIDs {
			if id == 0 {
				return nil, http.StatusBadRequest, errors.New("Invalid course ID.")
			}
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				unique = append(unique, id)
			}
		}

		var count int64
		if err := db.Model(&models.Course{}).Where("id IN ?", unique).Count(&count).Error; err != nil {
			return nil, http.StatusInternalServerError, err
		}
		if int(count) != len(unique) {
			return nil, http.StatusBadRequest, errors.New("One or more courses not found.")
		}
		return unique, http.StatusOK, nil

	case models.RoleManager:
		if courseID == nil || *courseID == 0 || len(courseIDs) > 0 || studentStatus != nil {
			return nil, http.StatusBadRequest, errors.New(
				"Manager requires a Course and must not have course_ids or Student Status.",
			)
		}

		var course models.Course
		if err := db.First(&course, *courseID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusBadRequest, errors.New("Course not found.")
			}
			return nil, http.StatusInternalServerError, err
		}

	case models.RoleStudent:
		if courseID == nil || *courseID == 0 || len(courseIDs) > 0 || studentStatus == nil {
			return nil, http.StatusBadRequest, errors.New(
				"Student requires a Course and Student Status, and must not have course_ids.",
			)
		}

		var course models.Course
		if err := db.First(&course, *courseID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusBadRequest, errors.New("Course not found.")
			}
			return nil, http.StatusInternalServerError, err
		}

	case models.RoleAdmin:
		if courseID != nil || len(courseIDs) > 0 || studentStatus != nil {
			return nil, http.StatusBadRequest, errors.New(
				"Admin must not have a Course, course_ids, or Student Status.",
			)
		}

	default:
		return nil, http.StatusBadRequest, errors.New("Invalid role.")
	}

	return nil, http.StatusOK, nil
}
