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
	TeachersCount int     `json:"teachersCount"`
	StudentsCount int     `json:"studentsCount"`
	GroupsCount   int     `json:"groupsCount"`
	AverageGPA    float64 `json:"averageGpa"`
}

// --- Кафедры ---
type DepartamentResponse struct {
	ID             int          `json:"id"`
	Name           string       `json:"name"`
	UniversityID   int          `json:"universityId"`
	UniversityName string       `json:"universityName"`
	Teachers       []NestedItem `json:"teachers"`
}

// --- Учебные группы ---
type GroupResponse struct {
	ID             int          `json:"id"`
	Name           string       `json:"name"`
	UniversityID   int          `json:"universityId"`
	UniversityName string       `json:"universityName"`
	Students       []NestedItem `json:"students"`
}

// --- Пользователи ---
type StudentResponse struct {
	ID             int      `json:"id"`
	FirstName      string   `json:"firstName"`
	LastName       string   `json:"lastName"`
	MiddleName     string   `json:"middleName"`
	FullName       string   `json:"fullName"`
	UniversityID   int      `json:"universityId"`
	UniversityName string   `json:"universityName"`
	GroupID        int      `json:"groupId"`
	GroupName      string   `json:"groupName"`
	AddedAt        string   `json:"addedAt"`
	Subjects       []string `json:"subjects"`
}

type StudentGPAResponse struct {
	StudentID int     `json:"studentId"`
	FullName  string  `json:"fullName"`
	GPA       float64 `json:"gpa"`
}

type TeacherResponse struct {
	ID              int          `json:"id"`
	FirstName       string       `json:"firstName"`
	LastName        string       `json:"lastName"`
	MiddleName      string       `json:"middleName"`
	FullName        string       `json:"fullName"`
	UniversityID    int          `json:"universityId"`
	UniversityName  string       `json:"universityName"`
	DepartamentID   int          `json:"departmentId"`
	DepartamentName string       `json:"departmentName"`
	Subjects        []string     `json:"subjects"`
	Projects        []NestedItem `json:"projects"` // Проекты, которыми руководит
}

// --- Проекты ---
type ProjectResponse struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status"`
	OwnerID     int    `json:"owner_id"`
	OwnerName   string `json:"ownerName"`
	Deadline    string `json:"deadline,omitempty"`
}

type ProjectParticipant struct {
	StudentID int    `json:"studentId"`
	FullName  string `json:"fullName"`
	GroupName string `json:"groupName"`
	Grade     string `json:"grade"` // Оценка, если выставлена (e.g., "A", "B")
}

type ProjectStatsResponse struct {
	ProjectID         int     `json:"projectId"`
	Title             string  `json:"title"`
	ParticipantsCount int     `json:"participantsCount"`
	AverageGrade      float64 `json:"averageGrade,omitempty"` // Если оценки цифровые, иначе пусто
	Status            string  `json:"status"`
}
