package models

// --- Внешние DTO (То, что Go отдает клиентам, агрегировано согласно API.md) ---

// NestedItem используется как навигационный элемент для агрегированных списков
type NestedItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// --- Университеты ---
type UniversityResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type UniversityDetailsResponse struct {
	ID          int          `json:"id"`
	Name        string       `json:"name"`
	Departments []NestedItem `json:"departments"`
	Groups      []NestedItem `json:"groups"`
}

type UniversityStatsResponse struct {
	TeachersCount int     `json:"teachers_count"`
	StudentsCount int     `json:"students_count"`
	GroupsCount   int     `json:"groups_count"`
	AverageGPA    float64 `json:"average_gpa"`
}

// --- Кафедры ---
type DepartamentResponse struct {
	ID             int          `json:"id"`
	Name           string       `json:"name"`
	UniversityName string       `json:"university_name"`
	Teachers       []NestedItem `json:"teachers"`
}

// --- Учебные группы ---
type GroupResponse struct {
	ID             int          `json:"id"`
	Name           string       `json:"name"`
	UniversityName string       `json:"university_name"`
	Students       []NestedItem `json:"students"`
}

// --- Пользователи ---
type StudentResponse struct {
	ID             int      `json:"id"`
	FullName       string   `json:"full_name"`
	UniversityName string   `json:"university_name"`
	GroupName      string   `json:"group_name"`
	AddedAt        string   `json:"added_at"`
	Subjects       []string `json:"subjects"`
}

type StudentGPAResponse struct {
	StudentID int     `json:"student_id"`
	FullName  string  `json:"full_name"`
	GPA       float64 `json:"gpa"`
}

type TeacherResponse struct {
	ID              int          `json:"id"`
	FullName        string       `json:"full_name"`
	UniversityName  string       `json:"university_name"`
	DepartamentName string       `json:"departament_name"`
	Subjects        []string     `json:"subjects"`
	Projects        []NestedItem `json:"projects"` // Проекты, которыми руководит
}

// --- Проекты ---
type ProjectResponse struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status"`
	OwnerName   string `json:"owner_name"`
	Deadline    string `json:"deadline,omitempty"`
}

type ProjectParticipant struct {
	StudentID int    `json:"student_id"`
	FullName  string `json:"full_name"`
	GroupName string `json:"group_name"`
	Grade     string `json:"grade"` // Оценка, если выставлена (e.g., "A", "B")
}

type ProjectStatsResponse struct {
	ProjectID         int     `json:"project_id"`
	Title             string  `json:"title"`
	ParticipantsCount int     `json:"participants_count"`
	AverageGrade      float64 `json:"average_grade,omitempty"` // Если оценки цифровые, иначе пусто
	Status            string  `json:"status"`
}
