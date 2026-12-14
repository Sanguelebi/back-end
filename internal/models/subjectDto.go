package models

type PriorityRequest struct {
	SubjectGroupID uint        `json:"subject_group_id" example:"2"`
	SlotID         int         `json:"slot_id" example:"1"`
	SubjectType    SubjectType `json:"subject_type" swaggertype:"string" example:"free"`
}

type ChoosableSubjectResponse struct {
	SubjectData   Subject        `json:"subject_data"`
	SubjectGroups []SubjectGroup `json:"subject_groups"`
}

type SubjectGroupOverview struct {
	GroupID          uint   `json:"group_id"`
	GroupNo          int16  `json:"group_no"`
	StudentIDs       []uint `json:"student_ids"`
	AmountOfStudents int    `json:"amount_of_students"`
	MaxAmount        int8   `json:"max_amount"`
}

type SubjectStudentOverviewResponse struct {
	Subject       Subject                `json:"subject"`
	SubjectGroups []SubjectGroupOverview `json:"subject_groups"`
}

type AddSubjectRequest struct {
	Name           string  `json:"name" binding:"required,max=255"`
	Description    string  `json:"description" binding:"required,max=255"`
	Credit         int32   `json:"credit" binding:"required"`
	CourseID       uint    `json:"course_id" binding:"required,gt=0"`
	SyllabusPdfURL *string `json:"syllabus_pdf_url" binding:"omitempty,url"`
}

type EditSubjectRequest struct {
	Name           *string `json:"name" binding:"omitempty,max=255"`
	Description    *string `json:"description" binding:"omitempty,max=255"`
	Credit         *int32  `json:"credit" binding:"omitempty"`
	CourseID       *uint   `json:"course_id" binding:"omitempty,gt=0"`
	SyllabusPdfURL *string `json:"syllabus_pdf_url" binding:"omitempty,url"`
}

type AddChoosableSubjectRequest struct {
	CourseID     uint        `json:"course_id"`
	SubjectID    uint        `json:"subject_id"`
	SubjectType  SubjectType `json:"subject_type" swaggertype:"string" example:"professional"`
	FromSemester Semester    `json:"from_semester"`
	ToSemester   Semester    `json:"to_semester"`
}

type EditChoosableSubjectRequest struct {
	CourseID     *uint        `json:"course_id"`
	SubjectID    *uint        `json:"subject_id"`
	SubjectType  *SubjectType `json:"subject_type" swaggertype:"string" example:"professional"`
	FromSemester *Semester    `json:"from_semester"`
	ToSemester   *Semester    `json:"to_semester"`
}

type AddSubjectPrerequisiteRequest struct {
	SubjectID      uint `json:"subject_id"`
	PrerequisiteID uint `json:"prerequisite_id"`
	BucketID       uint `json:"bucket_id"`
}

type EditSubjectPrerequisiteRequest struct {
	SubjectID      uint  `json:"subject_id"`
	PrerequisiteID uint  `json:"prerequisite_id"`
	NewBucketID    *uint `json:"new_bucket_id"`
	NewSubjectID   *uint `json:"new_subject_id"`
}

type DeleteSubjectPrerequisiteRequest struct {
	SubjectID      uint `json:"subject_id"`
	PrerequisiteID uint `json:"prerequisite_id"`
}
