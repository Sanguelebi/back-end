package swagger_source

// @Summary Import CSV data for a template
// @Description Imports UTF-8 CSV records via multipart/form-data for a supported schema template (faculties, courses, users, coordinator_courses, subjects, subject_prerequisites, choosable_subjects, lecturers, subject_groups, student_subject_allowance, enrollment_table). Requires Admin privileges.
// @Tags csv-import
// @Accept mpfd
// @Produce json
// @Security BearerAuth
// @Param template path string true "CSV template name" Enums(faculties,courses,users,coordinator_courses,subjects,subject_prerequisites,choosable_subjects,lecturers,subject_groups,student_subject_allowance,enrollment_table)
// @Param file formData file true "CSV file to upload"
// @Success 200 {object} models.JsonSuccesfulResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 403 {object} models.JsonErrorResponse
// @Failure 500 {object} models.JsonErrorResponse
// @Router /import/csv/{template} [post]
func _doc_ImportCSV() {}
