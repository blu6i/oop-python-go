package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// GroupsPage рендерит HTML-страницу со списком учебных групп
func (h *Handler) GroupsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	uID, _ := strconv.Atoi(r.URL.Query().Get("universityId"))
	search := r.URL.Query().Get("search")

	groups, _ := h.Service.GetGroupsList(r.Context(), sort, order, uID, search)
	unis, _ := h.Service.GetUniversitiesList(r.Context(), "name", "asc", "")

	h.renderTemplate(w, "groups.html", map[string]any{
		"Entity":       "groups",
		"Data":         groups,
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

// CreateGroup создает новую запись учебной группы
func (h *Handler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name           string `json:"name"`
		UniversityID   int    `json:"universityId"`
		UniversityName string `json:"universityName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	resp, err := h.Service.CreateGroup(r.Context(), input.Name, input.UniversityID, input.UniversityName)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

// GetGroups возвращает список всех учебных групп в формате JSON
func (h *Handler) GetGroups(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	uID, _ := strconv.Atoi(r.URL.Query().Get("universityId"))
	search := r.URL.Query().Get("search")

	resp, err := h.Service.GetGroupsList(ctx, sort, order, uID, search)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetGroupByID возвращает детальную информацию об учебной группе по ID
func (h *Handler) GetGroupByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetGroupDetails(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp == nil {
		respondError(w, http.StatusNotFound, "Group not found")
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// UpdateGroup выполняет частичное обновление данных учебной группы
func (h *Handler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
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

	resp, err := h.Service.UpdateGroup(r.Context(), id, input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// DeleteGroup удаляет запись учебной группы по ID
func (h *Handler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.Service.DeleteGroup(r.Context(), id); err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}
