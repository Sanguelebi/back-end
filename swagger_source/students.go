package swagger_source

// @Summary Get choosable subjects for a student
// @Description Retrieves a list of subjects that a student can choose
// @Tags choosable subjects
// @Produce json
// @Security BearerAuth
// @Param subjectType query string true "Filter by subject type" Enums(professional, free)
// @Success 200 {array} models.JsonChoosableSubjectResponse
// @Failure 400 {object} models.JsonErrorResponse "Error returned will be 'Specify subject type.'"
// @Failure 403 {object} models.JsonErrorResponse "Error returned will be: 'Unauthorized from access.'"
// @Router /api/student/choosable-subject [get]
func _doc_GetStudentChoosableSubjects() {}

// @Summary Add a choosable subject
// @Description Adds a subject to a faculty's choosable subjects. The response message includes the created ID.
// @Tags choosable subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param request body models.AddChoosableSubjectRequest true "Choosable subject data"
// @Success 201 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid payload or subject already exists for this faculty"
// @Failure 404 {object} models.JsonErrorResponse "Subject or faculty not found"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/student/choosable-subjects [post]
func _doc_AddStudentChoosableSubject() {}

// @Summary Edit a choosable subject
// @Description Updates exactly one field on a choosable subject. Include the ID as a query parameter and provide exactly one editable field in the JSON body; other fields may be omitted.
// @Tags choosable subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param id query int true "Choosable subject ID"
// @Param request body models.EditChoosableSubjectRequest true "Provide exactly one field to update"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse "Missing or invalid ID, invalid payload, or not exactly one update field provided"
// @Failure 404 {object} models.JsonErrorResponse "Choosable subject, faculty, or subject not found"
// @Failure 409 {object} models.JsonErrorResponse "Subject already exists for this faculty"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/student/choosable-subjects [patch]
func _doc_EditStudentChoosableSubject() {}

// @Summary Delete a choosable subject
// @Description Deletes the specified choosable subject. Provide its ID as a query parameter.
// @Tags choosable subjects
// @Security BearerAuth
// @Produce json
// @Param id query int true "Choosable subject ID"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse "Missing or invalid ID"
// @Failure 404 {object} models.JsonErrorResponse "Choosable subject not found"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/student/choosable-subjects [delete]
func _doc_DeleteStudentChoosableSubject() {}

// @Summary Get student subject allowance
// @Description Retrieves the subject slot allowances assigned to the authenticated student.
// @Tags student
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.JsonSubjectAllowanceResponse
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be: 'Unauthorized from access.'"
// @Failure 500 {object} models.JsonErrorResponse "Error returned will be 'failed to fetch student subject allowance'"
// @Router /api/student/subject-allowance [get]
func _doc_GetStudentSubjectAllowance() {}

// @Summary Get priorities
// @Description Retrieves a list of priorities for the logged-in student
// @Tags student
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.JsonGetPrioritiesResponse
// @Failure 403 {object} models.JsonErrorResponse "Error returned will be: 'Unauthorized from access.'"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /api/priority [get]
func _doc_GetPriorities() {}

// @Summary Add priority
// @Description Creates a new priority for the logged-in student
// @Tags student
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param priority body models.PriorityRequest true "Priority Data"
// @Success 201 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse "Error returned will be: 'Unauthorized.'"
// @Router /api/priority [post]
func _doc_AddPriority() {}

// @Summary Delete priority
// @Description Deletes a priority by ID and re-indexes the remaining priorities
// @Tags student
// @Produce json
// @Security BearerAuth
// @Param id path string true "Priority ID"
// @Success 200 {object} models.JsonSuccesfulResponse "Priority deleted and re-indexed"
// @Failure 400 {object} models.JsonErrorResponse "Service error"
// @Router /api/priority/{id} [delete]
func _doc_DeletePriority() {}
