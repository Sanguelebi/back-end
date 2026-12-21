package models

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Status int
type Semester int

const (
	StatusActive Status = iota + 1
	StatusPassed
	StatusFailed
)

func (s Status) String() string {
	switch s {
	case StatusActive:
		return "active"
	case StatusPassed:
		return "passed"
	case StatusFailed:
		return "failed"
	default:
		return ""
	}
}

func (s Semester) IsFall() bool {
	return s%2 != 0
}

func (s Semester) IsSpring() bool {
	return s%2 == 0
}

func (s Semester) Year() int {
	return (int(s) + 1) / 2
}

type Faculty struct {
	ID          uint    `gorm:"primaryKey;autoIncrement" json:"id" example:"1"`
	Name        string  `gorm:"type:varchar(255);not null" json:"name" example:"კომპიუტერული მეცნიერება და IT"`
	Description string  `gorm:"type:varchar(255);not null" json:"description" example:"კომპიუტერული მეცნიერების, პროგრამული ინჟინერიისა და ინფორმაციული ტექნოლოგიების ფაკულტეტი"`
	PhotoURL    *string `gorm:"type:text" json:"photo_url,omitempty" example:"http://url_to_photo"`
}

type StudentStatus int

const (
	Active StudentStatus = iota + 1
	Inactive
	AcademicPause
)

func (s StudentStatus) String() string {
	switch s {
	case Active:
		return "active"
	case Inactive:
		return "inactive"
	case AcademicPause:
		return "academicPause"
	default:
		return ""
	}
}

func (s *StudentStatus) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	switch strings.TrimSpace(strings.ToLower(str)) {
	case "active":
		*s = Active
	case "inactive":
		*s = Inactive
	case "academicpause":
		*s = AcademicPause
	default:
		return fmt.Errorf("Invalid Student Status provided: %q", str)
	}
	return nil
}

func (s StudentStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

type Gender int

const (
	Male Gender = iota + 1
	Female
)

func (g Gender) String() string {
	switch g {
	case Male:
		return "male"
	case Female:
		return "female"
	default:
		return ""
	}
}

func (g *Gender) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	switch strings.TrimSpace(strings.ToLower(s)) {
	case "male":
		*g = Male
	case "female":
		*g = Female
	default:
		return fmt.Errorf("Invalid Gender provided: %q", s)
	}
	return nil
}

func (g Gender) MarshalJSON() ([]byte, error) {
	return json.Marshal(g.String())
}

type Users struct {
	ID            uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Email         string         `gorm:"type:varchar(254);not null;unique" json:"email"`
	Password      string         `gorm:"type:varchar(255);not null" json:"-"`
	Role          Role           `gorm:"type:smallint;not null" json:"role" swaggertype:"string" example:"student"`
	FirstName     string         `gorm:"type:varchar(255);not null" json:"first_name"`
	LastName      string         `gorm:"type:varchar(255);not null" json:"last_name"`
	Gender        Gender         `gorm:"type:smallint;not null" json:"gender" swaggertype:"string" example:"male"`
	PersonalNo    string         `gorm:"type:varchar(255);" json:"personal_no"`
	PhoneNumber   string         `gorm:"type:varchar(255);" json:"phone_number"`
	PhotoUrl      string         `gorm:"type:text;not null" json:"photo_url"`
	StudentStatus *StudentStatus `gorm:"type:smallint" json:"student_status" swaggertype:"string" example:"active"`

	CourseID  *uint  `gorm:"type:integer" json:"course_id,omitempty"`
	CourseIDs []uint `gorm:"-" json:"course_ids,omitempty"`
}

type RefreshTokenStatus int16

const (
	RefreshTokenActive  RefreshTokenStatus = 1
	RefreshTokenRotated RefreshTokenStatus = 2
	RefreshTokenRevoked RefreshTokenStatus = 3
)

type RefreshToken struct {
	ID         uint               `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint               `gorm:"not null;index" json:"user_id"`
	User       Users              `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	FamilyID   string             `gorm:"type:varchar(36);not null;index" json:"family_id"`
	TokenHash  string             `gorm:"type:char(64);not null;uniqueIndex" json:"-"`
	Status     RefreshTokenStatus `gorm:"type:smallint;not null" json:"status"`
	RememberMe bool               `gorm:"not null;default:false" json:"remember_me"`
	ExpiresAt  time.Time          `gorm:"not null;index" json:"expires_at"`
	RevokedAt  *time.Time         `json:"revoked_at,omitempty"`
	CreatedAt  time.Time          `gorm:"not null" json:"created_at"`
}

type Course struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string `gorm:"type:varchar(255);not null;uniqueIndex:ux_courses_faculty_name,priority:2" json:"name"`
	Description string `gorm:"type:text" json:"description"`

	FacultyID uint     `gorm:"type:integer;not null;uniqueIndex:ux_courses_faculty_name,priority:1;index" json:"faculty_id"`
	Faculty   *Faculty `gorm:"foreignKey:FacultyID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"faculty,omitempty"`

	Subjects []Subject `gorm:"foreignKey:CourseID" json:"-"`
}

type CoordinatorCourse struct {
	UserID   uint   `gorm:"primaryKey"`
	CourseID uint   `gorm:"primaryKey"`
	User     Users  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Course   Course `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

type Subject struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string `gorm:"type:varchar(255);not null" json:"name"`
	Description string `gorm:"type:varchar(255);not null" json:"description"`
	Credit      int32  `gorm:"type:integer;not null" json:"credit"`

	CourseID uint    `gorm:"type:integer;not null;index" json:"course_id"`
	Course   *Course `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"course,omitempty"`

	SubjectUUID    string  `gorm:"column:subject_uuid;type:uuid;not null;uniqueIndex"`
	SyllabusPdfURL *string `gorm:"type:text" json:"syllabus_pdf_url,omitempty"`
}

type SubjectPrerequisite struct {
	SubjectId             uint    `json:"subject_id" gorm:"primaryKey;type:integer;not null"`
	Subject               Subject `json:"-" gorm:"foreignKey:SubjectId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	SubjectPrerequisiteId uint    `json:"prerequisite_id" gorm:"primaryKey;type:integer;not null"`
	PrerequisiteSubject   Subject `json:"-" gorm:"foreignKey:SubjectPrerequisiteId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	BucketId              uint    `json:"bucket_id" gorm:"type:integer;not null"`
}

type EnrollmentTable struct {
	ID             uint         `gorm:"primaryKey;autoIncrement"`
	Status         Status       `gorm:"type:smallint;not null"`
	SubjectGroupID uint         `gorm:"type:integer;not null"`
	SubjectGroup   SubjectGroup `gorm:"foreignKey:SubjectGroupID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Year           int16        `gorm:"type:smallint;not null"`
	Semester       Semester     `gorm:"type:smallint;not null;check:semester BETWEEN 1 AND 16;"`
	StudentID      uint         `gorm:"type:integer;not null"`
	Student        Users        `gorm:"foreignKey:StudentID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type SubjectType int

const (
	SubjectProfessional SubjectType = iota + 1
	SubjectFree
)

func (s SubjectType) String() string {
	switch s {
	case SubjectProfessional:
		return "professional"
	case SubjectFree:
		return "free"
	default:
		return ""
	}
}

func (s SubjectType) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func ParseSubjectType(s string) (SubjectType, error) {
	switch strings.TrimSpace(strings.ToLower(s)) {
	case "professional":
		return SubjectProfessional, nil
	case "free":
		return SubjectFree, nil
	default:
		return 0, fmt.Errorf("Invalid Subject Type provided: %q", s)
	}
}

func (s *SubjectType) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	subjectType, err := ParseSubjectType(str)
	if err != nil {
		return err
	}
	*s = subjectType

	return nil
}

type ChoosableSubjects struct {
	ID uint `gorm:"primaryKey;autoIncrement"`

	// The course whose students can choose this subject.
	CourseID uint   `gorm:"type:integer;not null;uniqueIndex:ux_course_subject,priority:1"`
	Course   Course `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`

	// The subject, which may belong to a different course.
	SubjectID uint    `gorm:"type:integer;not null;uniqueIndex:ux_course_subject,priority:2"`
	Subject   Subject `gorm:"foreignKey:SubjectID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`

	SubjectType  SubjectType `gorm:"type:smallint;not null"`
	FromSemester Semester    `gorm:"type:smallint;not null;check:from_semester BETWEEN 1 AND 16"`
	ToSemester   Semester    `gorm:"type:smallint;not null;check:to_semester BETWEEN 1 AND 16;check:to_semester >= from_semester"`
}

type StudentSubjectAllowance struct {
	ID                           uint     `gorm:"primaryKey;autoIncrement" json:"-"`
	StudentId                    uint     `gorm:"type:integer;not null;uniqueIndex:idx_student_semester" json:"student_id" example:"2"`
	Student                      Users    `gorm:"foreignKey:StudentId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ProfessionalSubjectAllowance int      `gorm:"type:integer;not null;" json:"professional_subject_allowance" example:"2"`
	FreeSubjectAllowance         int      `gorm:"type:integer;not null;" json:"free_subject_allowance" example:"1"`
	Semester                     Semester `gorm:"type:smallint;not null;check:semester BETWEEN 1 AND 16;uniqueIndex:idx_student_semester" json:"semester" example:"2"`
}

type Role int

const (
	RoleStudent Role = iota + 1
	RoleCordinator
	RoleManager
	RoleAdmin
	RoleSuperAdmin
)

func (s Role) String() string {
	switch s {
	case RoleStudent:
		return "student"
	case RoleCordinator:
		return "coordinator"
	case RoleManager:
		return "manager"
	case RoleAdmin:
		return "admin"
	case RoleSuperAdmin:
		return "superadmin"
	default:
		return ""
	}
}

func (r *Role) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	switch strings.TrimSpace(strings.ToLower(s)) {
	case "student":
		*r = RoleStudent
	case "admin":
		*r = RoleAdmin
	case "manager":
		*r = RoleManager
	case "coordinator":
		*r = RoleCordinator
	case "superadmin":
		*r = RoleSuperAdmin
	default:
		return fmt.Errorf("Invalid role provided: %q", s)
	}
	return nil
}

func (s Role) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

type Lecturer struct {
	ID          uint    `gorm:"primaryKey;autoIncrement"`
	FirstName   string  `gorm:"type:varchar(255);not null"`
	LastName    string  `gorm:"type:varchar(255);not null"`
	Description string  `gorm:"type:text;not null"`
	PhotoUrl    *string `gorm:"type:text"`
}

type LectureType int

const (
	Lecture LectureType = iota + 1
	Seminar
)

func (s LectureType) String() string {
	switch s {
	case Lecture:
		return "lecture"
	case Seminar:
		return "seminar"
	default:
		return ""
	}
}

func (l *LectureType) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	switch strings.TrimSpace(strings.ToLower(str)) {
	case "lecture":
		*l = Lecture
	case "seminar":
		*l = Seminar
	default:
		return fmt.Errorf("Invalid Lecture Type provided: %q", str)
	}
	return nil
}

func (l LectureType) MarshalJSON() ([]byte, error) {
	return json.Marshal(l.String())
}

type SubjectGroup struct {
	ID         uint     `gorm:"primaryKey;autoIncrement" json:"id"`
	GroupNo    int16    `gorm:"type:smallint;not null" json:"group_no"`
	SubjectId  uint     `gorm:"type:integer;not null" json:"subject_id"`
	Subject    *Subject `gorm:"foreignKey:SubjectId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"subject,omitempty"`
	MaxStudent int8     `gorm:"type:smallint;not null" json:"max_student"`
}

type SubjectGroupSession struct {
	ID             uint          `gorm:"primaryKey;autoIncrement" json:"id"`
	SubjectGroupId uint          `gorm:"type:integer;not null" json:"subject_group_id"`
	SubjectGroup   *SubjectGroup `gorm:"foreignKey:SubjectGroupId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"subject_group,omitempty"`
	Day            int8          `gorm:"type:smallint;not null" json:"day"`
	From           string        `gorm:"type:varchar(5);not null" json:"from"`
	To             string        `gorm:"type:varchar(5);not null" json:"to"`
	LectureType    LectureType   `gorm:"type:smallint;not null" swaggertype:"string" example:"lecture" json:"lecture_type"`
	LecturerId     uint          `gorm:"type:integer;not null" json:"lecturer_id"`
	Lecturer       Lecturer      `gorm:"foreignKey:LecturerId;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"lecturer"`
}

type StudentSummary struct {
	ID        uint   `gorm:"column:id" json:"id"`
	FirstName string `gorm:"column:first_name" json:"first_name"`
	LastName  string `gorm:"column:last_name" json:"last_name"`
}

func (StudentSummary) TableName() string {
	return "users"
}

type StudentPriorityList struct {
	ID             uint            `gorm:"primaryKey;autoIncrement" json:"id" example:"1"`
	Priority       int16           `gorm:"type:smallint;not null" json:"priority" example:"1"`
	SlotID         uint            `gorm:"type:integer;not null" json:"slot_id" example:"1"`
	SubjectGroupId uint            `gorm:"type:integer;not null" json:"subject_group_id" example:"2"`
	SubjectGroup   SubjectGroup    `gorm:"foreignKey:SubjectGroupId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"subject_group"`
	StudentId      uint            `gorm:"type:integer;not null" json:"student_id" example:"2"`
	Student        Users           `gorm:"foreignKey:StudentId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	StudentInfo    *StudentSummary `gorm:"foreignKey:StudentId;references:ID" json:"student,omitempty"`
	Confirm        bool            `gorm:"type:boolean;default:false" json:"confirm" example:"false"`
	SubjectType    SubjectType     `gorm:"type:smallint;not null" json:"subject_type" swaggertype:"string" example:"professional"`
}

type LecturerRating struct {
	ID         uint     `gorm:"primaryKey;autoIncrement"`
	LecturerId uint     `gorm:"type:integer;not null"`
	Lecturer   Lecturer `gorm:"foreignKey:LecturerId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Rating     int16    `gorm:"type:integer;not null"`
	UserID     uint     `gorm:"type:integer"`
	User       Users    `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
}

type Vote int

const (
	Like Vote = iota + 1
	Dislike
)

func (s Vote) String() string {
	switch s {
	case Like:
		return "like"
	case Dislike:
		return "dislike"
	default:
		return ""
	}
}

type SubjectRecommendation struct {
	ID        uint    `gorm:"primaryKey;autoIncrement"`
	SubjectId uint    `gorm:"type:integer;not null"`
	Subject   Subject `gorm:"foreignKey:SubjectId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	VoteType  Vote    `gorm:"not null"`
	UserID    uint    `gorm:"type:integer"`
	User      Users   `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
}

type SubjectDifficulty struct {
	ID              uint    `gorm:"primaryKey;autoIncrement"`
	SubjectId       uint    `gorm:"type:integer;not null"`
	Subject         Subject `gorm:"foreignKey:SubjectId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	DifficultyScale int16   `gorm:"type:integer;not null"`
	UserID          uint    `gorm:"type:integer"`
	User            Users   `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
}

type ActiveRegistration struct {
	ID   uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	From time.Time `gorm:"not null" json:"from"`
	To   time.Time `gorm:"not null" json:"to"`
}

type InactiveRegistration struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	OriginalID uint      `gorm:"not null;uniqueIndex" json:"original_id"`
	From       time.Time `gorm:"not null" json:"from"`
	To         time.Time `gorm:"not null" json:"to"`
	ArchivedAt time.Time `gorm:"not null;index" json:"archived_at"`
}
