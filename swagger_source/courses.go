package swagger_source

// @Summary Get all courses
// @Description Retrieves a list of all courses, optionally filtered by faculty ID.
// @Tags courses
// @Produce json
// @Security BearerAuth
// @Param faculty query int false "Filter by faculty ID"
// @Success 200 {object} models.JsonGetCoursesResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /courses [get]
func _doc_GetAllCourses() {}

// @Summary Get a course by ID
// @Description Retrieves a single course by its ID.
// @Tags courses
// @Produce json
// @Security BearerAuth
// @Param id path int true "Course ID"
// @Success 200 {object} models.JsonGetCourseResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /courses/{id} [get]
func _doc_GetCourseByID() {}

// @Summary Create a new course
// @Description Creates a new course under a faculty. Requires Admin privileges.
// @Tags courses
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param course body models.AddCourseRequest true "Course Data"
// @Success 201 {object} models.JsonAddCourseResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /courses [post]
func _doc_AddCourse() {}

// @Summary Edit a course
// @Description Updates an existing course by ID. Requires Admin privileges.
// @Tags courses
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Course ID"
// @Param course body models.EditCourseRequest true "Updated Course Data"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /courses/{id} [patch]
func _doc_EditCourse() {}

// @Summary Delete a course
// @Description Deletes a course by ID. Requires Admin privileges.
// @Tags courses
// @Produce json
// @Security BearerAuth
// @Param id path int true "Course ID"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /courses/{id} [delete]
func _doc_DeleteCourse() {}
