package swagger_source

// @Summary Get choosable subjects for a student
// @Description Retrieves a list of subjects that the authenticated student can choose for their assigned course and current semester (excluding already passed subjects and subjects with unmet prerequisites).
// @Tags choosable subjects
// @Produce json
// @Security BearerAuth
// @Param subjectType query string true "Filter by subject type" Enums(professional, free)
// @Success 200 {object} models.JsonChoosableSubjectResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid/missing subjectType or student is not assigned to a course"
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be: 'Unauthorized from access.'"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /student/choosable-subjects [get]
func _doc_GetStudentChoosableSubjects() {}

// @Summary Add a choosable subject
// @Description Adds a subject to a course's choosable subjects. The response message includes the created ID. Non-student roles only. `subject_type`: 1 = professional, 2 = free.
// @Tags choosable subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param request body models.AddChoosableSubjectRequest true "Choosable subject data"
// @Success 201 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid payload"
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "Course or subject not found"
// @Failure 409 {object} models.JsonErrorResponse "This subject is already configured for this course."
// @Failure 500 {object} models.JsonErrorResponse
// @Router /student/choosable-subjects [post]
func _doc_AddStudentChoosableSubject() {}

// @Summary Edit a choosable subject
// @Description Updates one or more fields on a choosable subject. Include the ID as a query parameter and provide at least one editable field in the JSON body. Non-student roles only. `subject_type`: 1 = professional, 2 = free.
// @Tags choosable subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param id query int true "Choosable subject ID"
// @Param request body models.EditChoosableSubjectRequest true "Fields to update"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse "Missing or invalid ID, invalid payload, or no fields provided to update"
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "Choosable subject, course, or subject not found"
// @Failure 409 {object} models.JsonErrorResponse "This subject is already configured for this course."
// @Failure 500 {object} models.JsonErrorResponse
// @Router /student/choosable-subjects [patch]
func _doc_EditStudentChoosableSubject() {}

// @Summary Delete a choosable subject
// @Description Deletes the specified choosable subject. Provide its ID as a query parameter. Non-student roles only.
// @Tags choosable subjects
// @Security BearerAuth
// @Produce json
// @Param id query int true "Choosable subject ID"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse "Missing or invalid ID"
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "Choosable subject not found"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /student/choosable-subjects [delete]
func _doc_DeleteStudentChoosableSubject() {}

// @Summary Get student subject allowance
// @Description Retrieves the subject slot allowances assigned to the authenticated student for their current semester.
// @Tags student
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.JsonSubjectAllowanceResponse
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be: 'Unauthorized from access.'"
// @Failure 404 {object} models.JsonErrorResponse "Allowance not found for current semester"
// @Failure 500 {object} models.JsonErrorResponse "Error returned will be 'failed to fetch student subject allowance'"
// @Router /student/subject-allowance [get]
func _doc_GetStudentSubjectAllowance() {}

// @Summary Get priorities
// @Description Retrieves a list of priorities for the logged-in student. Requires an active registration window.
// @Tags student
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.JsonGetPrioritiesResponse
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be: 'Unauthorized from access.'"
// @Failure 403 {object} models.JsonErrorResponse "Registration window is not active"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /priority [get]
func _doc_GetPriorities() {}

// @Summary Add priority
// @Description Creates a new priority for the logged-in student (max 3 priorities per slot and subject type). Requires an active registration window.
// @Tags student
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param priority body models.PriorityRequest true "Priority Data"
// @Success 201 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse "Registration window is not active"
// @Router /priority [post]
func _doc_AddPriority() {}

// @Summary Delete priority
// @Description Deletes a priority by ID and re-indexes the remaining priorities. Requires an active registration window.
// @Tags student
// @Produce json
// @Security BearerAuth
// @Param id path int true "Priority ID"
// @Success 200 {object} models.JsonSuccesfulResponse "Priority deleted and re-indexed"
// @Failure 400 {object} models.JsonErrorResponse "Invalid ID or service error"
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse "Registration window is not active"
// @Router /priority/{id} [delete]
func _doc_DeletePriority() {}
