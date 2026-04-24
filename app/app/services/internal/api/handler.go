package api

import (
	"encoding/json"
	"net/http"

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
	mux := http.NewServeMux()

	// Departments
	mux.HandleFunc("GET /departments", h.GetDepartments)
	mux.HandleFunc("GET /departments/{id}", h.GetDepartmentByID)

	// Subjects
	mux.HandleFunc("GET /subjects", h.GetSubjects)

	// Universities
	mux.HandleFunc("GET /universities", h.GetUniversities)
	mux.HandleFunc("GET /universities/{id}", h.GetUniversityByID)

	// Groups
	mux.HandleFunc("GET /groups", h.GetGroups)
	mux.HandleFunc("GET /groups/{id}", h.GetGroupByID)

	// Students
	mux.HandleFunc("GET /students/{id}", h.GetStudentDetails)
	mux.HandleFunc("GET /students/{id}/gpa", h.GetStudentGPA)

	// Teachers
	mux.HandleFunc("GET /teachers", h.GetTeachers)

	// Projects
	mux.HandleFunc("GET /projects", h.GetProjects)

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
