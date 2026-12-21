package swagger_source

// @Summary Get all subjects
// @Description Retrieves a paginated list of subjects, with optional filtering by faculty ID, course ID, or both, plus partial subject name.
// @Tags subjects
// @Produce json
// @Param faculty query int false "Filter by faculty ID"
// @Param course query int false "Filter by course ID"
// @Param name query string false "Filter by subject name (case-insensitive)"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Items per page (max 100)" default(10)
// @Success 200 {object} models.JsonGetSubjectsResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid faculty or course ID"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /subjects [get]
func _doc_GetSubjects() {}

// @Summary Add a subject
// @Description Creates a new subject under a course. Non-student roles only.
// @Tags subjects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param subject body models.AddSubjectRequest true "Subject details"
// @Success 201 {object} models.JsonSuccesfulResponse "Message includes the created subject ID."
// @Failure 400 {object} models.JsonErrorResponse "Invalid payload."
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse "Failed to create the subject."
// @Router /subjects [post]
func _doc_AddSubject() {}

// @Summary Edit a subject
// @Description Partially updates one or more fields on a subject by query ID. Non-student roles only.
// @Tags subjects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id query int true "Subject ID"
// @Param subject body models.EditSubjectRequest true "Fields to update"
// @Success 200 {object} models.JsonSuccesfulResponse "Subject succesfully edited!"
// @Failure 400 {object} models.JsonErrorResponse "Subject ID is missing or invalid, payload is invalid, or no fields to update."
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "Subject not found."
// @Failure 500 {object} models.JsonErrorResponse "Failed to update the subject."
// @Router /subjects [patch]
func _doc_EditSubject() {}

// @Summary Delete a subject
// @Description Deletes a subject by query ID. Non-student roles only.
// @Tags subjects
// @Produce json
// @Security BearerAuth
// @Param id query int true "Subject ID"
// @Success 200 {object} models.JsonSuccesfulResponse "Subject succesfully deleted!"
// @Failure 400 {object} models.JsonErrorResponse "Subject ID is missing or invalid."
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "Subject not found."
// @Failure 500 {object} models.JsonErrorResponse "Failed to delete the subject."
// @Router /subjects [delete]
func _doc_DeleteSubject() {}

// @Summary Get prerequisites for a subject
// @Description Returns all prerequisite rows (including bucket_id) for a given subject_id. Non-student roles only.
// @Tags subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param subject_id query int true "Subject ID"
// @Success 200 {object} models.JsonGetPrerequisitesResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be 'Unauthorized from access.'"
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /prerequisite [get]
func _doc_GetPrerequisitesBySubject() {}

// @Summary Add a prerequisite
// @Description Adds a prerequisite subject to a subject. Non-student roles only.
// @Tags subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param prerequisiteRequest body models.AddSubjectPrerequisiteRequest true "Prerequisite data"
// @Success 201 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid request or prerequisite already exists"
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be 'Unauthorized from access.'"
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /prerequisite [post]
func _doc_AddPrerequisite() {}

// @Summary Edit a prerequisite
// @Description Changes a prerequisite's bucket or moves it to another subject. Provide exactly one of `new_bucket_id` or `new_subject_id`. Non-student roles only.
// @Tags subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param request body models.EditSubjectPrerequisiteRequest true "Provide exactly one update field: new_bucket_id OR new_subject_id"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid request or prerequisite already exists for the destination subject"
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be 'Unauthorized from access.'"
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "Prerequisite does not exist"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /prerequisite [patch]
func _doc_EditPrerequisite() {}

// @Summary Delete a prerequisite
// @Description Removes a prerequisite from a subject. Non-student roles only.
// @Tags subjects
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param prerequisiteRequest body models.DeleteSubjectPrerequisiteRequest true "Prerequisite identifiers"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be 'Unauthorized from access.'"
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "Prerequisite does not exist"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /prerequisite [delete]
func _doc_DeletePrerequisite() {}

// @Summary Get subject groups
// @Description Returns all subject groups with their sorted weekly sessions and lecturer details. Optionally filter by subject_id. Non-student roles only.
// @Tags subjects
// @Produce json
// @Security BearerAuth
// @Param subject_id query int false "Filter by subject ID"
// @Success 200 {object} models.JsonGetSubjectGroupsResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid subject_id."
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /subject-groups [get]
func _doc_GetSubjectGroups() {}

// @Summary Get a subject group by ID
// @Description Returns a single subject group by its primary key ID, including its sorted sessions and lecturer details. Non-student roles only.
// @Tags subjects
// @Produce json
// @Security BearerAuth
// @Param id path int true "Subject group ID"
// @Success 200 {object} models.JsonGetSubjectGroupResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid group id."
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "subject group not found"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /subject-groups/{id} [get]
func _doc_GetSubjectGroupByID() {}

// @Summary Add a subject group
// @Description Creates a new subject group along with any number of weekly sessions in one transaction. A subject can have at most 3 groups (group_no 1-3). Non-student roles only.
// @Tags subjects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param subjectGroup body models.AddSubjectGroupRequest true "Subject group and sessions payload"
// @Success 201 {object} models.JsonAddSubjectGroupResponse
// @Failure 400 {object} models.JsonErrorResponse "Invalid payload, invalid session fields, or subject already has 3 groups."
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "Subject or lecturer not found."
// @Failure 500 {object} models.JsonErrorResponse
// @Router /subject-groups [post]
func _doc_AddSubjectGroup() {}

// @Summary Edit a subject group
// @Description Updates a subject group's max_student and/or replaces all of its sessions atomically. Omit sessions to leave them untouched; pass an array (including []) to replace them. Non-student roles only.
// @Tags subjects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Subject group ID"
// @Param subjectGroup body models.EditSubjectGroupRequest true "Fields to update (provide max_student, sessions, or both)"
// @Success 200 {object} models.JsonSuccesfulResponse "Subject group successfully edited!"
// @Failure 400 {object} models.JsonErrorResponse "Invalid group id, invalid payload, no fields provided, or invalid session fields."
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "Subject group or lecturer not found."
// @Failure 500 {object} models.JsonErrorResponse
// @Router /subject-groups/{id} [patch]
func _doc_EditSubjectGroup() {}

// @Summary Delete a subject group
// @Description Deletes a subject group and all of its sessions in one transaction. Non-student roles only.
// @Tags subjects
// @Produce json
// @Security BearerAuth
// @Param id path int true "Subject group ID"
// @Success 200 {object} models.JsonSuccesfulResponse "Subject group successfully deleted."
// @Failure 400 {object} models.JsonErrorResponse "Invalid group id."
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse "subject group not found"
// @Failure 500 {object} models.JsonErrorResponse
// @Router /subject-groups/{id} [delete]
func _doc_DeleteSubjectGroup() {}
