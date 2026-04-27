package models

// --- Базовые сырые Pydantic DTO (То, что мы получаем от Python слоя) ---

type PythonUniversity struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type PythonDepartament struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	UniversityID int    `json:"university_id"`
}

type PythonStudyGroup struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	UniversityID int    `json:"university_id"`
}

type PythonSubject struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type PythonPerson struct {
	ID           int     `json:"id"`
	AddedAt      string  `json:"added_at"`
	LastName     string  `json:"last_name"`
	FirstName    string  `json:"first_name"`
	MiddleName   *string `json:"middle_name"`
	UniversityID int     `json:"university_id"`
}

type PythonStudent struct {
	ID           int             `json:"id"`
	LastName     string          `json:"last_name"`
	FirstName    string          `json:"first_name"`
	MiddleName   *string         `json:"middle_name"`
	UniversityID int             `json:"university_id"`
	AddedAt      string          `json:"added_at"`
	GroupID      int             `json:"group_id"`
	Subjects     []PythonSubject `json:"subjects"`
}

type PythonTeacher struct {
	ID            int             `json:"id"`
	LastName      string          `json:"last_name"`
	FirstName     string          `json:"first_name"`
	MiddleName    *string         `json:"middle_name"`
	UniversityID  int             `json:"university_id"`
	AddedAt       string          `json:"added_at"`
	DepartamentID int             `json:"departament_id"`
	Subjects      []PythonSubject `json:"subjects"`
}

type PythonProject struct {
	ID          int     `json:"id"`
	CreatedAt   string  `json:"created_at"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	OwnerID     int     `json:"owner_id"`
	Status      string  `json:"status"`
	Deadline    *string `json:"deadline"` // Или time.Time, если API отдает строку с датой
}

type PythonProjectStudent struct {
	ProjectID int     `json:"project_id"`
	StudentID int     `json:"student_id"`
	Grade     *string `json:"grade"`
}

// Данные для вставки в Python БД
type PythonProjectStudentInput struct {
	ProjectID int     `json:"project_id"`
	StudentID int     `json:"student_id"`
	Grade     *string `json:"grade"`
}

type PythonPersonInput struct {
	LastName     string  `json:"last_name"`
	FirstName    string  `json:"first_name"`
	MiddleName   *string `json:"middle_name"`
	UniversityID int     `json:"university_id"`
}

type PythonStudentInput struct {
	LastName     string  `json:"last_name"`
	FirstName    string  `json:"first_name"`
	MiddleName   *string `json:"middle_name"`
	UniversityID int     `json:"university_id"`
	GroupID      int     `json:"group_id"`
}

type PythonTeacherInput struct {
	LastName      string  `json:"last_name"`
	FirstName     string  `json:"first_name"`
	MiddleName    *string `json:"middle_name"`
	UniversityID  int     `json:"university_id"`
	DepartamentID int     `json:"departament_id"`
}

type PythonUniversityInput struct {
	Name string `json:"name"`
}

type PythonDepartamentInput struct {
	Name         string `json:"name"`
	UniversityID int    `json:"university_id"`
}

type PythonStudyGroupInput struct {
	Name         string `json:"name"`
	UniversityID int    `json:"university_id"`
}

type PythonSubjectInput struct {
	Name string `json:"name"`
}

type PythonProjectInput struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	OwnerID     int     `json:"owner_id"`
	Status      string  `json:"status"`
	Deadline    *string `json:"deadline"`
}
