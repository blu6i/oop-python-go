package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// DepartmentsPage рендерит HTML-страницу со списком кафедр
func (h *Handler) DepartmentsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	uID, _ := strconv.Atoi(r.URL.Query().Get("universityId"))
	search := r.URL.Query().Get("search")

	depts, _ := h.Service.GetDepartamentsList(r.Context(), sort, order, uID, search)
	unis, _ := h.Service.GetUniversitiesList(r.Context(), "name", "asc", "")

	h.renderTemplate(w, "departments.html", map[string]any{
		"Entity":       "departments",
		"Data":         depts,
		"Universities": unis,
		"SelectedUni":  uID,
		"Search":       search,
		"SortBy":       sort,
		"SortOrder":           order,
		"NextOrderId":         getNextOrder(sort, order, "id"),
		"NextOrderName":       getNextOrder(sort, order, "name"),
		"NextOrderUniversity": getNextOrder(sort, order, "universityName"),
	})
}

// CreateDepartament создает новую запись кафедры
func (h *Handler) CreateDepartament(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name           string `json:"name"`
		UniversityID   int    `json:"universityId"`
		UniversityName string `json:"universityName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	resp, err := h.Service.CreateDepartament(r.Context(), input.Name, input.UniversityID, input.UniversityName)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

// GetDepartments возвращает список всех кафедр в формате JSON
func (h *Handler) GetDepartments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	uID, _ := strconv.Atoi(r.URL.Query().Get("universityId"))
	search := r.URL.Query().Get("search")

	resp, err := h.Service.GetDepartamentsList(ctx, sort, order, uID, search)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetDepartmentByID возвращает детальную информацию о кафедре по ID
func (h *Handler) GetDepartmentByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idParam := r.PathValue("id") // Фича Go 1.22

	id, err := strconv.Atoi(idParam)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetDepartamentDetails(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if resp == nil {
		respondError(w, http.StatusNotFound, "Department not found")
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// UpdateDepartament выполняет частичное обновление данных кафедры
func (h *Handler) UpdateDepartament(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	var input map[string]any
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	resp, err := h.Service.UpdateDepartament(r.Context(), id, input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// DeleteDepartament удаляет запись кафедры по ID
func (h *Handler) DeleteDepartament(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.Service.DeleteDepartament(r.Context(), id); err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}
