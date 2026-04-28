package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"app.services/internal/client"
	"app.services/internal/service"
)

type Handler struct {
	Service *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{
		Service: svc,
	}
}

// SetupRoutes настраивает базовый http.ServeMux маршрутизатор (Go 1.22+)
func (h *Handler) SetupRoutes() *http.ServeMux {
	fmt.Println("Setting up routes...")
	mux := http.NewServeMux()

	// Статические файлы (из локальной папки static)
	staticDir := "static"
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))

	// Главная страница
	mux.HandleFunc("GET /", h.IndexPage)

	// HTML Views (SSR)
	mux.HandleFunc("GET /universities", h.UniversitiesPage)
	mux.HandleFunc("POST /universities", h.CreateUniversity)

	mux.HandleFunc("GET /students", h.StudentsPage)
	mux.HandleFunc("POST /students", h.CreateStudent)

	mux.HandleFunc("GET /teachers", h.TeachersPage)
	mux.HandleFunc("POST /teachers", h.CreateTeacher)

	mux.HandleFunc("GET /projects", h.ProjectsPage)
	mux.HandleFunc("POST /projects", h.CreateProject)

	mux.HandleFunc("GET /departments", h.DepartmentsPage)
	mux.HandleFunc("POST /departments", h.CreateDepartament)

	mux.HandleFunc("GET /groups", h.GroupsPage)
	mux.HandleFunc("POST /groups", h.CreateGroup)

	mux.HandleFunc("GET /subjects", h.SubjectsPage)
	mux.HandleFunc("POST /subjects", h.CreateSubject)

	// Departments
	mux.HandleFunc("GET /api/departments", h.GetDepartments)
	mux.HandleFunc("POST /api/departments", h.CreateDepartament)
	mux.HandleFunc("GET /api/departments/{id}", h.GetDepartmentByID)

	// Subjects
	mux.HandleFunc("GET /api/subjects", h.GetSubjects)
	mux.HandleFunc("POST /api/subjects", h.CreateSubject)
	mux.HandleFunc("GET /api/subjects/{id}", h.GetSubjectByID)

	// Universities
	mux.HandleFunc("GET /api/universities", h.GetUniversities)
	mux.HandleFunc("POST /api/universities", h.CreateUniversity)
	mux.HandleFunc("POST /api/universities/", h.CreateUniversity)
	mux.HandleFunc("GET /api/universities/{id}", h.GetUniversityByID)
	mux.HandleFunc("GET /api/universities/{id}/stats", h.GetUniversityStats)

	// Groups
	mux.HandleFunc("GET /api/groups", h.GetGroups)
	mux.HandleFunc("POST /api/groups", h.CreateGroup)
	mux.HandleFunc("GET /api/groups/{id}", h.GetGroupByID)

	// Students
	mux.HandleFunc("GET /api/students", h.GetStudents)
	mux.HandleFunc("POST /api/students", h.CreateStudent)
	mux.HandleFunc("POST /api/students/", h.CreateStudent)
	mux.HandleFunc("GET /api/students/{id}", h.GetStudentDetails)
	mux.HandleFunc("GET /api/students/{id}/gpa", h.GetStudentGPA)

	// Teachers
	mux.HandleFunc("GET /api/teachers", h.GetTeachers)
	mux.HandleFunc("POST /api/teachers", h.CreateTeacher)
	mux.HandleFunc("GET /api/teachers/{id}", h.GetTeacherByID)

	// Projects
	mux.HandleFunc("GET /api/projects", h.GetProjects)
	mux.HandleFunc("POST /api/projects", h.CreateProject)
	mux.HandleFunc("GET /api/projects/{id}", h.GetProjectByID)
	mux.HandleFunc("GET /api/projects/{id}/stats", h.GetProjectStats)
	mux.HandleFunc("GET /api/projects/{id}/participants", h.GetProjectParticipants)
	mux.HandleFunc("POST /api/projects/{id}/participants", h.GetProjectParticipants)

	// DELETE routes
	mux.HandleFunc("DELETE /api/universities/{id}", h.DeleteUniversity)
	mux.HandleFunc("DELETE /api/students/{id}", h.DeleteStudent)
	mux.HandleFunc("DELETE /api/teachers/{id}", h.DeleteTeacher)
	mux.HandleFunc("DELETE /api/projects/{id}", h.DeleteProject)
	mux.HandleFunc("DELETE /api/departments/{id}", h.DeleteDepartament)
	mux.HandleFunc("DELETE /api/groups/{id}", h.DeleteGroup)
	mux.HandleFunc("DELETE /api/subjects/{id}", h.DeleteSubject)

	// PATCH routes
	mux.HandleFunc("PATCH /api/universities/{id}", h.UpdateUniversity)
	mux.HandleFunc("PATCH /api/students/{id}", h.UpdateStudent)
	mux.HandleFunc("PATCH /api/teachers/{id}", h.UpdateTeacher)
	mux.HandleFunc("PATCH /api/projects/{id}", h.UpdateProject)
	mux.HandleFunc("PATCH /api/departments/{id}", h.UpdateDepartament)
	mux.HandleFunc("PATCH /api/groups/{id}", h.UpdateGroup)
	mux.HandleFunc("PATCH /api/subjects/{id}", h.UpdateSubject)

	return mux
}

// Утилитная функция для JSON ответов
func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func (h *Handler) respondWithError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(apiErr.Status)
		w.Write(apiErr.Body)
		return
	}

	status := http.StatusInternalServerError
	msg := err.Error()

	respondError(w, status, msg)
}
