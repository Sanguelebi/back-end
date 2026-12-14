package swagger_source

// @Summary Get student subject overview list
// @Description Retrieves all subjects belonging to the authenticated manager's assigned course, along with their groups and actively enrolled students. Manager only.
// @Tags manager
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.JsonGetSubjectStudentOverviewResponse
// @Failure 400 {object} models.JsonErrorResponse "Error returned will be 'manager does not have a course assigned'"
// @Failure 401 {object} models.JsonErrorResponse "Error returned will be 'Unauthorized from access.'"
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse "Failed to fetch manager, subjects, groups, or enrollments"
// @Router /manager/subject-student-overview [get]
func _doc_GetSubjectStudentOverview() {}
