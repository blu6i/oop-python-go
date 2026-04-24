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

	// Заготовка под остальные
	// mux.HandleFunc("GET /universities", h.GetUniversities)
	// mux.HandleFunc("GET /universities/{id}", h.GetUniversityByID)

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
