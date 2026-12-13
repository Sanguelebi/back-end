package swagger_source

// @Summary Create an active registration
// @Description Creates a registration with the provided start and end times. Only one active registration is allowed. Send timestamps in RFC3339 format; an explicit offset such as +04:00 is supported.
// @Tags registrations
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param registration body models.RegistrationRequest true "Registration dates, e.g. 2027-01-13T09:00:00+04:00"
// @Success 201 {object} models.JsonActiveRegistrationResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid request or date range"
// @Failure 409 {object} models.JsonErrorResponse "An active registration already exists"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/registrations/active [post]
func _doc_CreateActiveRegistration() {}

// @Summary Edit an active registration
// @Description Updates the start and end times of an active registration. Send timestamps in RFC3339 format; an explicit offset such as +04:00 is supported.
// @Tags registrations
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param id path int true "Active registration ID"
// @Param registration body models.RegistrationRequest true "Updated registration dates"
// @Success 200 {object} models.JsonSuccesfulResponse "Registration updated successfully."
// @Failure 400 {object} models.JsonErrorResponse "Invalid request, ID, or date range"
// @Failure 404 {object} models.JsonErrorResponse "Registration not found"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/registrations/active/{id} [put]
func _doc_EditActiveRegistration() {}

// @Summary Get the active registration
// @Description Returns the registration when its window is open. Before the start time, returns 403 with the registration dates in data. At or after the end time, archives the registration and returns 403. If no registration exists, returns 403 without data.
// @Tags registrations
// @Security BearerAuth
// @Produce json
// @Success 200 {object} models.JsonActiveRegistrationResponse "Registration is in progress."
// @Failure 403 {object} models.JsonRegistrationWindowErrorResponse "Registration has not started, has ended, or no registration is scheduled"
// @Failure 500 {object} models.JsonErrorResponse "Could not retrieve or archive registration"
// @Failure 503 {object} models.JsonErrorResponse "Registration cache is not ready"
// @Router /api/registrations/active [get]
func _doc_GetActiveRegistration() {}

// @Summary Archive an active registration
// @Description Moves an active registration to the inactive archive and clears it from the registration cache.
// @Tags registrations
// @Security BearerAuth
// @Produce json
// @Param id path int true "Active registration ID"
// @Success 200 {object} models.JsonSuccesfulResponse "Registration archived successfully."
// @Failure 400 {object} models.JsonErrorResponse "Invalid registration ID"
// @Failure 404 {object} models.JsonErrorResponse "Registration not found"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/registrations/active/{id} [delete]
func _doc_ArchiveActiveRegistration() {}

// @Summary Get inactive registrations
// @Description Returns archived registrations ordered newest first by archive time, with pagination.
// @Tags registrations
// @Security BearerAuth
// @Produce json
// @Param limit query int false "Maximum number of registrations to return" default(50) minimum(1) maximum(100)
// @Param offset query int false "Number of registrations to skip" default(0) minimum(0)
// @Success 200 {object} models.JsonInactiveRegistrationResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid limit or offset"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/registrations/inactive [get]
func _doc_GetInactiveRegistrations() {}
