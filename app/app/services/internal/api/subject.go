package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// SubjectsPage рендерит HTML-страницу со списком учебных предметов
func (h *Handler) SubjectsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	search := r.URL.Query().Get("search")

	subjects, _ := h.Service.GetSubjectsList(r.Context(), sort, order, search)
	h.renderTemplate(w, "subjects.html", map[string]any{
		"Entity":        "subjects",
		"Data":          subjects,
		"Search":        search,
		"SortBy":        sort,
		"SortOrder":     order,
		"NextOrderId":   getNextOrder(sort, order, "id"),
		"NextOrderName": getNextOrder(sort, order, "name"),
	})
}

// CreateSubject создает новую запись предмета
func (h *Handler) CreateSubject(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	resp, err := h.Service.CreateSubject(r.Context(), input.Name)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

// GetSubjects возвращает список всех учебных предметов в формате JSON
func (h *Handler) GetSubjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	search := r.URL.Query().Get("search")

	resp, err := h.Service.GetSubjectsList(ctx, sort, order, search)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetSubjectByID возвращает детальную информацию о предмете по ID
func (h *Handler) GetSubjectByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetSubjectByID(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp == nil {
		respondError(w, http.StatusNotFound, "Subject not found")
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// UpdateSubject выполняет частичное обновление данных предмета
func (h *Handler) UpdateSubject(w http.ResponseWriter, r *http.Request) {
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

	resp, err := h.Service.UpdateSubject(r.Context(), id, input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// DeleteSubject удаляет запись предмета по ID
func (h *Handler) DeleteSubject(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.Service.DeleteSubject(r.Context(), id); err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}
