package swagger_source

// @Summary Get all users
// @Description Retrieves a list of all users. Requires Admin privileges.
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.JsonGetUsersResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /users [get]
func _doc_GetAllUsers() {}

// @Summary Add a new user
// @Description Creates a new user in the system. Requires Admin privileges. Role assignment rules: `coordinator` requires `course_ids` (`[]uint`) only; `manager` requires `course_id` only; `student` requires `course_id` and `student_status` (no `course_ids`); `admin` must not have `course_id`, `course_ids`, or `student_status`.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user body models.RegisterUserRequest true "User Data"
// @Success 201 {object} models.JsonAddUserResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /user [post]
func _doc_AddUser() {}

// @Summary Edit a user
// @Description Updates an existing user by ID. Requires Admin privileges. Changing a user's role clears fields disallowed for the new role; required fields for the new role must be present or included in the request.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Param user body models.EditUserRequest true "Updated User Data"
// @Success 200 {object} models.JsonSuccesfulResponse "User edited successfully!"
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /user/{id} [patch]
func _doc_EditUser() {}

// @Summary Delete a user
// @Description Deletes a user by ID. Requires Admin privileges.
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} models.JsonSuccesfulResponse "User deleted successfully!"
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /user/{id} [delete]
func _doc_DeleteUser() {}
