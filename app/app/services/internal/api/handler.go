package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"html/template"
	"path/filepath"
	"strings"

	"app.services/internal/client"
	"app.services/internal/service"
)

// Handler содержит зависимости для обработки HTTP-запросов
type Handler struct {
	Service *service.Service
}

// NewHandler создает новый экземпляр Handler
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
// respondJSON отправляет ответ в формате JSON с указанным статусом
func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// respondError отправляет сообщение об ошибке в формате JSON
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// respondWithError обрабатывает ошибки API, пробрасывая детализированные ошибки от бэкенда на фронтенд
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

// renderTemplate рендерит HTML-шаблон с заданными данными, подключая базовый layout и модальные окна
func (h *Handler) renderTemplate(w http.ResponseWriter, tmplName string, data map[string]any) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")

	if data == nil {
		data = make(map[string]any)
	}

	basePath := filepath.Join("static", "..", "templates", "layout.html")
	modalPath := filepath.Join("static", "..", "templates", "modals.html")
	contentPath := filepath.Join("static", "..", "templates", tmplName)

	tmpl, err := template.ParseFiles(basePath, modalPath, contentPath)
	if err != nil {
		http.Error(w, "Template parsing error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout.html", data)
	if err != nil {
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
	}
}

// getSortParams извлекает и валидирует параметры сортировки из параметров запроса
func (h *Handler) getSortParams(r *http.Request) (string, string) {
	sort := strings.TrimSpace(r.URL.Query().Get("sort"))
	order := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("order")))
	if order != "asc" && order != "desc" {
		order = "asc"
	}
	return sort, order
}

// getNextOrder определяет следующий порядок сортировки для переключения между ASC и DESC
func getNextOrder(currentSort, currentOrder, colName string) string {
	if currentSort == colName && currentOrder == "asc" {
		return "desc"
	}
	return "asc"
}

// IndexPage перенаправляет пользователя на страницу университетов при обращении к корню
func (h *Handler) IndexPage(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/universities", http.StatusFound)
}
