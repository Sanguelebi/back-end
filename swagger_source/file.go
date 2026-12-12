package swagger_source

// @Summary Upload an image
// @Description Uploads an image to the specified category. Maximum file size is 5 MiB. The response contains the S3 object key.
// @Tags files
// @Accept multipart/form-data
// @Produce json
// @Param category path string true "Image category" Enums(profile-picture,subject-banner,faculty-banner)
// @Param file formData file true "Image file (maximum 5 MiB)"
// @Security BearerAuth
// @Success 201 {object} models.JsonFileUploadResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Router /api/files/{category} [post]
func _doc_UploadImage() {}

// @Summary Upload a CSV template
// @Description Uploads a CSV template. Maximum file size is 5 MiB. The response contains the S3 object key.
// @Tags files
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "CSV file (maximum 5 MiB)"
// @Security BearerAuth
// @Success 201 {object} models.JsonFileUploadResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Router /api/files/templates [post]
func _doc_UploadCSV() {}

// @Summary Upload a syllabus PDF
// @Description Uploads a syllabus PDF. Maximum file size is 5 MiB. The response contains the S3 object key.
// @Tags files
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "PDF file (maximum 5 MiB)"
// @Security BearerAuth
// @Success 201 {object} models.JsonFileUploadResponse
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Router /api/files/syllabus [post]
func _doc_UploadPDF() {}

// @Summary Download a file
// @Description Downloads a file from private S3 storage using the object key returned by an upload. The response body contains the file; its Content-Type is set from the stored object.
// @Tags files
// @Produce image/png,image/jpeg,application/pdf,text/csv,application/octet-stream
// @Param key query string true "S3 object key" example(profile-pictures/550e8400-e29b-41d4-a716-446655440000.png)
// @Security BearerAuth
// @Success 200 {file} file
// @Failure 400 {object} models.JsonErrorResponse
// @Failure 401 {object} models.JsonErrorResponse
// @Failure 404 {object} models.JsonErrorResponse
// @Router /api/files/download [get]
func _doc_DownloadFile() {}
