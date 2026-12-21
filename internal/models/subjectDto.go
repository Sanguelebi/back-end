package models

type PriorityRequest struct {
	SubjectGroupID uint        `json:"subject_group_id" example:"2"`
	SlotID         int         `json:"slot_id" example:"1"`
	SubjectType    SubjectType `json:"subject_type" swaggertype:"string" example:"free"`
}

type ChoosableSubjectResponse struct {
	SubjectData   Subject                `json:"subject_data"`
	SubjectGroups []SubjectGroupResponse `json:"subject_groups"`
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

type SubjectGroupResponse struct {
	ID         uint                  `json:"id"`
	GroupNo    int16                 `json:"group_no"`
	SubjectId  uint                  `json:"subject_id"`
	Subject    *Subject              `json:"subject,omitempty"`
	MaxStudent int8                  `json:"max_student"`
	Sessions   []SubjectGroupSession `json:"sessions"`
}

type StudentPriorityResponse struct {
	ID             uint                 `json:"id" example:"1"`
	Priority       int16                `json:"priority" example:"1"`
	SlotID         uint                 `json:"slot_id" example:"1"`
	SubjectGroupId uint                 `json:"subject_group_id" example:"2"`
	SubjectGroup   SubjectGroupResponse `json:"subject_group"`
	StudentId      uint                 `json:"student_id" example:"2"`
	StudentInfo    *StudentSummary      `json:"student,omitempty"`
	Confirm        bool                 `json:"confirm" example:"false"`
	SubjectType    SubjectType          `json:"subject_type" swaggertype:"string" example:"professional"`
}

type SessionInput struct {
	Day         int8        `example:"1" json:"day"`
	From        string      `example:"10:00" json:"from"`
	To          string      `example:"12:00" json:"to"`
	LectureType LectureType `swaggertype:"string" example:"lecture" json:"lecture_type"`
	LecturerId  uint        `example:"1" json:"lecturer_id"`
}

type AddSubjectGroupRequest struct {
	SubjectId  uint           `example:"1" json:"subject_id"`
	MaxStudent int8           `example:"20" json:"max_student"`
	Sessions   []SessionInput `json:"sessions"`
}

type EditSubjectGroupRequest struct {
	MaxStudent *int8          `example:"20" json:"max_student"`
	Sessions   []SessionInput `json:"sessions"`
}
