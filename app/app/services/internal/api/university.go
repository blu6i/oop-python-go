package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// UniversitiesPage рендерит HTML-страницу со списком университетов
func (h *Handler) UniversitiesPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	search := r.URL.Query().Get("search")

	unis, _ := h.Service.GetUniversitiesList(r.Context(), sort, order, search)
	h.renderTemplate(w, "universities.html", map[string]any{
		"Entity":        "universities",
		"Data":          unis,
		"Search":        search,
		"SortBy":        sort,
		"SortOrder":     order,
		"NextOrderId":   getNextOrder(sort, order, "id"),
		"NextOrderName": getNextOrder(sort, order, "name"),
	})
}

// CreateUniversity создает новую запись университета
func (h *Handler) CreateUniversity(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	resp, err := h.Service.CreateUniversity(r.Context(), input.Name)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

// GetUniversities возвращает список всех университетов в формате JSON
func (h *Handler) GetUniversities(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	search := r.URL.Query().Get("search")

	resp, err := h.Service.GetUniversitiesList(ctx, sort, order, search)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetUniversityByID возвращает детальную информацию об университете по ID
func (h *Handler) GetUniversityByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetUniversityDetails(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp == nil {
		respondError(w, http.StatusNotFound, "University not found")
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetUniversityStats возвращает статистику университета
func (h *Handler) GetUniversityStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetUniversityStats(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// UpdateUniversity выполняет частичное обновление данных университета
func (h *Handler) UpdateUniversity(w http.ResponseWriter, r *http.Request) {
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

	resp, err := h.Service.UpdateUniversity(r.Context(), id, input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// DeleteUniversity удаляет запись университета по ID
func (h *Handler) DeleteUniversity(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.Service.DeleteUniversity(r.Context(), id); err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}
