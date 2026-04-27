package api

import (
	"html/template"
	"net/http"
	"path/filepath"
	"strings"
)

func (h *Handler) renderTemplate(w http.ResponseWriter, tmplName string, data map[string]any) {
	// Отключаем кэширование
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")

	if data == nil {
		data = make(map[string]any)
	}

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

func (h *Handler) getSortParams(r *http.Request) (string, string) {
	sort := strings.TrimSpace(r.URL.Query().Get("sort"))
	order := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("order")))
	if order != "asc" && order != "desc" {
		order = "asc"
	}
	return sort, order
}

func getNextOrder(currentSort, currentOrder, colName string) string {
	if currentSort == colName && currentOrder == "asc" {
		return "desc"
	}
	return "asc"
}

func (h *Handler) StudentsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	students, _ := h.Service.GetStudentsList(r.Context(), sort, order)
	h.renderTemplate(w, "students.html", map[string]any{
		"Entity":              "students",
		"Data":                students,
		"SortBy":              sort,
		"SortOrder":           order,
		"NextOrderId":         getNextOrder(sort, order, "id"),
		"NextOrderFullName":   getNextOrder(sort, order, "fullName"),
		"NextOrderUniversity": getNextOrder(sort, order, "universityName"),
		"NextOrderGroup":      getNextOrder(sort, order, "groupName"),
		"NextOrderAddedAt":    getNextOrder(sort, order, "addedAt"),
	})
}

func (h *Handler) TeachersPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	teachers, _ := h.Service.GetTeachersList(r.Context(), sort, order)
	h.renderTemplate(w, "teachers.html", map[string]any{
		"Entity":              "teachers",
		"Data":                teachers,
		"SortBy":              sort,
		"SortOrder":           order,
		"NextOrderId":         getNextOrder(sort, order, "id"),
		"NextOrderFullName":   getNextOrder(sort, order, "fullName"),
		"NextOrderUniversity": getNextOrder(sort, order, "universityName"),
		"NextOrderDepartment": getNextOrder(sort, order, "departmentName"),
	})
}

func (h *Handler) UniversitiesPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	unis, _ := h.Service.GetUniversitiesList(r.Context(), sort, order)
	h.renderTemplate(w, "universities.html", map[string]any{
		"Entity":        "universities",
		"Data":          unis,
		"SortBy":        sort,
		"SortOrder":     order,
		"NextOrderId":   getNextOrder(sort, order, "id"),
		"NextOrderName": getNextOrder(sort, order, "name"),
	})
}

func (h *Handler) ProjectsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	projs, _ := h.Service.GetProjectsList(r.Context(), sort, order)
	h.renderTemplate(w, "projects.html", map[string]any{
		"Entity":            "projects",
		"Data":              projs,
		"SortBy":            sort,
		"SortOrder":         order,
		"NextOrderId":       getNextOrder(sort, order, "id"),
		"NextOrderTitle":    getNextOrder(sort, order, "title"),
		"NextOrderOwner":    getNextOrder(sort, order, "ownerName"),
		"NextOrderStatus":   getNextOrder(sort, order, "status"),
		"NextOrderDeadline": getNextOrder(sort, order, "deadline"),
	})
}

func (h *Handler) DepartmentsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	depts, _ := h.Service.GetDepartamentsList(r.Context(), sort, order)
	h.renderTemplate(w, "departments.html", map[string]any{
		"Entity":              "departments",
		"Data":                depts,
		"SortBy":              sort,
		"SortOrder":           order,
		"NextOrderId":         getNextOrder(sort, order, "id"),
		"NextOrderName":       getNextOrder(sort, order, "name"),
		"NextOrderUniversity": getNextOrder(sort, order, "universityName"),
	})
}

func (h *Handler) GroupsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	groups, _ := h.Service.GetGroupsList(r.Context(), sort, order)
	h.renderTemplate(w, "groups.html", map[string]any{
		"Entity":              "groups",
		"Data":                groups,
		"SortBy":              sort,
		"SortOrder":           order,
		"NextOrderId":         getNextOrder(sort, order, "id"),
		"NextOrderName":       getNextOrder(sort, order, "name"),
		"NextOrderUniversity": getNextOrder(sort, order, "universityName"),
	})
}

func (h *Handler) SubjectsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	subjects, _ := h.Service.GetSubjectsList(r.Context(), sort, order)
	h.renderTemplate(w, "subjects.html", map[string]any{
		"Entity":        "subjects",
		"Data":          subjects,
		"SortBy":        sort,
		"SortOrder":     order,
		"NextOrderId":   getNextOrder(sort, order, "id"),
		"NextOrderName": getNextOrder(sort, order, "name"),
	})
}
