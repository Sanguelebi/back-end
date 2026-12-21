package swagger_source

// @Summary Ping the server
// @Description Returns a Pong message to check if the server is alive
// @Tags system
// @Produce json
// @Success 200 {object} models.JsonSuccesfulResponse "Pong!"
// @Router /ping [get]
func _doc_Ping() {}

// @Summary Login
// @Description Authenticate a user and set access (token) and refresh (refresh_token) HttpOnly cookies. Supports optional remember_me flag.
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body models.LoginUserRequest true "Login Credentials"
// @Success 200 {object} models.JsonLoginResponse
// @Failure 400 {object} models.JsonErrorResponse "Error returned will be: 'Invalid request format'"
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be: 'Invalid email or password'"
// @Failure 500 {object} models.JsonErrorResponse "Error returned will be: 'Failed to login'"
// @Router /login [post]
func _doc_Login() {}

// @Summary Refresh Token
// @Description Rotate the refresh_token HttpOnly cookie and issue new token and refresh_token HttpOnly cookies.
// @Tags auth
// @Produce json
// @Success 200 {object} models.JsonLoginResponse
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be: 'Missing refresh token' or 'Invalid or expired refresh token'"
// @Failure 500 {object} models.JsonErrorResponse "Error returned will be: 'Failed to refresh token'"
// @Router /refresh [post]
func _doc_Refresh() {}

// @Summary Logout
// @Description Revoke the refresh token session family and clear both token and refresh_token HttpOnly cookies.
// @Tags auth
// @Produce json
// @Success 200 {object} models.JsonSuccesfulResponse "Error/message returned: 'logged out successfully'"
// @Failure 500 {object} models.JsonErrorResponse "Error returned will be: 'Failed to revoke session'"
// @Router /logout [post]
func _doc_Logout() {}
