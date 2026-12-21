package models

type JsonErrorResponse struct {
	Error string `json:"error" example:"Invalid request format"`
}

type JsonSuccesfulResponse struct {
	Message string `json:"message" example:"The action has been executed succesfully!"`
}

// ==== FILES ====
type JsonFileUploadResponse struct {
	Key string `json:"key" example:"profile-pictures/550e8400-e29b-41d4-a716-446655440000.png"`
}

// ==== USER =====

type JsonGetUsersResponse struct {
	Message string  `json:"message" example:"Fetched users succesfully!"`
	Users   []Users `json:"users"`
}

type JsonAddUserResponse struct {
	Message string `json:"message" example:"User added succesfully!"`
	ID      uint   `json:"id" example:"2"`
}

type JsonLoginResponse struct {
	Message string            `json:"message" example:"User logged in succesfully!"`
	User    LoginUserResponse `json:"user"`
}

// ==== CHOOSABLE SUBJECTS ====
type JsonChoosableSubjectResponse struct {
	Message  string                     `json:"message" example:"Choosable Subjects Fetched Succesfully!"`
	Subjects []ChoosableSubjectResponse `json:"subjects"`
}

type JsonSubjectAllowanceResponse struct {
	Message   string                  `json:"message" example:"Allowance fetched succesfully."`
	Allowance StudentSubjectAllowance `json:"allowance"`
}

// ==== SUBJECTS =====

type JsonGetSubjectsResponse struct {
	Message  string    `json:"message" example:"Subjects fetched succesfully!"`
	HasMore  bool      `json:"has_more" example:"true"`
	Subjects []Subject `json:"subjects"`
}

// ==== PREREQUISITES ====

type JsonGetPrerequisitesResponse struct {
	Message       string                `json:"message" example:"Prerequisites fetched succesfully!"`
	Prerequisites []SubjectPrerequisite `json:"prerequisites"`
}

// ==== FACULTIES ====
type JsonGetFacultiesResponse struct {
	Message   string    `json:"message" example:"Faculties fetched succesfully!"`
	Faculties []Faculty `json:"faculties"`
}

// ===== COURSES ======
type JsonGetCoursesResponse struct {
	Message string   `json:"message" example:"Courses retrieved successfully!"`
	Data    []Course `json:"data"`
}

type JsonGetCourseResponse struct {
	Message string `json:"message" example:"Course retrieved successfully!"`
	Data    Course `json:"data"`
}

type JsonAddCourseResponse struct {
	Message string `json:"message" example:"Course created successfully!"`
	ID      uint   `json:"id" example:"1"`
}

// ==== PRIORITIES ====

type JsonGetPrioritiesResponse struct {
	Message    string                `json:"message" example:"Priority list fetched succesfully!"`
	Priorities []StudentPriorityList `json:"priorities"`
}

// ===== MANAGER =====
type JsonGetSubjectStudentOverviewResponse struct {
	Message  string                           `json:"message" example:"Overview list fetched succesfully!"`
	Overview []SubjectStudentOverviewResponse `json:"overview"`
}

// ====== COORDINATOR ======
type JsonGetCoordinatorPrioritiesResponse struct {
	Message string                `json:"message" example:"Student priorities fetched succesfully!"`
	Data    []StudentPriorityList `json:"data"`
}

// ====== REGISTRATION =====

type JsonActiveRegistrationResponse struct {
	Message string             `json:"message" example:"Successfully created an active registration!"`
	Data    ActiveRegistration `json:"data"`
}

type JsonInactiveRegistrationResponse struct {
	Message string                 `json:"message" example:"Successfully created an active registration!"`
	Data    []InactiveRegistration `json:"data"`
}

type JsonRegistrationWindowErrorResponse struct {
	Error string              `json:"error" example:"Registration has not started yet."`
	Data  *ActiveRegistration `json:"data,omitempty"`
}

// ==== SUBJECT GROUPS ====

type JsonGetSubjectGroupsResponse struct {
	Message       string                 `json:"message" example:"Subject groups fetched successfully!"`
	SubjectGroups []SubjectGroupResponse `json:"subject_groups"`
}

type JsonGetSubjectGroupResponse struct {
	Message      string               `json:"message" example:"Subject group fetched successfully!"`
	SubjectGroup SubjectGroupResponse `json:"subject_group"`
}

type JsonAddSubjectGroupResponse struct {
	Message string `json:"message" example:"Subject group successfully added!"`
	ID      uint   `json:"id" example:"1"`
}
