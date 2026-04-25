package api

import (
	"html/template"
	"net/http"
	"path/filepath"
)

// renderTemplate — общая функция для сборки страницы из базового макета и контента
func (h *Handler) renderTemplate(w http.ResponseWriter, tmplName string, data any) {
	// Собираем пути к шаблонам
	basePath := filepath.Join("templates", "layout.html")
	modalPath := filepath.Join("templates", "modals.html")
	contentPath := filepath.Join("templates", tmplName)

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

// Обработчики страниц
func (h *Handler) IndexPage(w http.ResponseWriter, r *http.Request) {
	// По умолчанию редиректим на университеты
	http.Redirect(w, r, "/universities", http.StatusFound)
}

func (h *Handler) StudentsPage(w http.ResponseWriter, r *http.Request) {
	students, _ := h.Service.GetStudentsList(r.Context())
	h.renderTemplate(w, "students.html", map[string]any{
		"Entity": "students",
		"Data":   students,
	})
}

func (h *Handler) TeachersPage(w http.ResponseWriter, r *http.Request) {
	teachers, _ := h.Service.GetTeachersList(r.Context())
	h.renderTemplate(w, "teachers.html", map[string]any{
		"Entity": "teachers",
		"Data":   teachers,
	})
}

func (h *Handler) UniversitiesPage(w http.ResponseWriter, r *http.Request) {
	unis, _ := h.Service.GetUniversitiesList(r.Context())
	h.renderTemplate(w, "universities.html", map[string]any{
		"Entity": "universities",
		"Data":   unis,
	})
}

func (h *Handler) ProjectsPage(w http.ResponseWriter, r *http.Request) {
	projs, _ := h.Service.GetProjectsList(r.Context())
	h.renderTemplate(w, "projects.html", map[string]any{
		"Entity": "projects",
		"Data":   projs,
	})
}

func (h *Handler) DepartmentsPage(w http.ResponseWriter, r *http.Request) {
	depts, _ := h.Service.GetDepartamentsList(r.Context())
	h.renderTemplate(w, "departments.html", map[string]any{
		"Entity": "departments",
		"Data":   depts,
	})
}

func (h *Handler) GroupsPage(w http.ResponseWriter, r *http.Request) {
	groups, _ := h.Service.GetGroupsList(r.Context())
	h.renderTemplate(w, "groups.html", map[string]any{
		"Entity": "groups",
		"Data":   groups,
	})
}

func (h *Handler) SubjectsPage(w http.ResponseWriter, r *http.Request) {
	subjects, _ := h.Service.GetSubjectsList(r.Context())
	h.renderTemplate(w, "subjects.html", map[string]any{
		"Entity": "subjects",
		"Data":   subjects,
	})
}
