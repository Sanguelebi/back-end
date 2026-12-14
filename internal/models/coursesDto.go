package models

type AddCourseRequest struct {
	Name        string `json:"name" validate:"required" example:"კომპიუტერული მეცნიერება და IT"`
	Description string `json:"description" example:"საბაკალავრო პროგრამა"`
	FacultyID   uint   `json:"faculty_id" validate:"required" example:"1"`
}

type EditCourseRequest struct {
	Name        *string `json:"name,omitempty" example:"კომპიუტერული მეცნიერება და IT"`
	Description *string `json:"description,omitempty" example:"განახლებული აღწერა"`
	FacultyID   *uint   `json:"faculty_id,omitempty" example:"1"`
}
