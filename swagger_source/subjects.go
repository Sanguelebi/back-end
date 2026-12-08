package swagger_source

// @Summary Get all subjects
// @Description Retrieves a list of all available subjects, with optional query filters
// @Tags subjects
// @Produce json
// @Param faculty query string false "Filter by faculty"
// @Param name query string false "Filter by subject name"
// @Success 200 {array} models.JsonGetSubjectsResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/subjects [get]
func _doc_GetSubjects() {}

// @Summary Add a prerequisite
// @Description Adds a prerequisite subject to a subject.
// @Tags subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param prerequisiteRequest body models.AddSubjectPrerequisiteRequest true "Prerequisite data"
// @Success 201 {object} models.JsonSuccesfulResponse
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be 'Unauthorized from access.'"
// @Failure 400 {object} models.JsonErrorResponse "Invalid request or prerequisite already exists"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/subjects/prerequisites [post]
func _doc_AddPrerequisite() {}

// @Summary Edit a prerequisite
// @Description Changes a prerequisite's bucket or moves it to another subject.
// @Tags subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param request body models.EditSubjectPrerequisiteRequest true "Provide exactly one update field: new_bucket_id OR new_prerequisite_id"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid request or prerequisite already exists for the destination subject"
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be 'Unauthorized from access.'"
// @Failure 404 {object} models.JsonErrorResponse "Prerequisite does not exist"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/subjects/prerequisites [patch]
func _doc_EditPrerequisite() {}

// @Summary Delete a prerequisite
// @Description Removes a prerequisite from a subject.
// @Tags subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param prerequisiteRequest body models.DeleteSubjectPrerequisiteRequest true "Prerequisite identifiers"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be 'Unauthorized from access.'"
// @Failure 404 {object} models.JsonErrorResponse "Prerequisite does not exist"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/subjects/prerequisites [delete]
func _doc_DeletePrerequisite() {}
