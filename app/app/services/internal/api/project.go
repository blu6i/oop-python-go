package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// ProjectsPage рендерит HTML-страницу со списком проектов
func (h *Handler) ProjectsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	status := r.URL.Query().Get("status")
	oID, _ := strconv.Atoi(r.URL.Query().Get("ownerId"))
	search := r.URL.Query().Get("search")

	projects, _ := h.Service.GetProjectsList(r.Context(), sort, order, status, oID, search)
	teachers, _ := h.Service.GetTeachersList(r.Context(), "lastName", "asc", 0, 0, "")

	h.renderTemplate(w, "projects.html", map[string]any{
		"Entity":         "projects",
		"Data":           projects,
		"Teachers":       teachers,
		"SelectedStatus": status,
		"SelectedOwner":  oID,
		"Search":         search,
		"SortBy":         sort,
		"SortOrder":         order,
		"NextOrderId":       getNextOrder(sort, order, "id"),
		"NextOrderTitle":    getNextOrder(sort, order, "title"),
		"NextOrderOwner":    getNextOrder(sort, order, "ownerName"),
		"NextOrderStatus":   getNextOrder(sort, order, "status"),
		"NextOrderDeadline": getNextOrder(sort, order, "deadline"),
	})
}

// CreateProject создает новую запись проекта
func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		OwnerID     int    `json:"owner_id"`
		OwnerName   string `json:"ownerName"`
		Status      string `json:"status"`
		Deadline    string `json:"deadline"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	resp, err := h.Service.CreateProject(r.Context(), input.Title, input.Description, input.OwnerID, input.OwnerName, input.Status, input.Deadline)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

// GetProjectParticipants возвращает список участников проекта или добавляет нового
func (h *Handler) GetProjectParticipants(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	if r.Method == http.MethodPost {
		var input struct {
			StudentID int `json:"studentId"`
		}
		json.NewDecoder(r.Body).Decode(&input)
		err := h.Service.AddParticipant(r.Context(), id, input.StudentID)
		if err != nil {
			h.respondWithError(w, err)
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}

	resp, err := h.Service.GetProjectParticipants(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetProjects возвращает список всех проектов в формате JSON
func (h *Handler) GetProjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	status := r.URL.Query().Get("status")
	oID, _ := strconv.Atoi(r.URL.Query().Get("ownerId"))
	search := r.URL.Query().Get("search")

	resp, err := h.Service.GetProjectsList(ctx, sort, order, status, oID, search)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetProjectStats возвращает статистику проекта
func (h *Handler) GetProjectStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetProjectStats(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp == nil {
		respondError(w, http.StatusNotFound, "Project not found")
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetProjectByID возвращает детальную информацию о проекте по ID
func (h *Handler) GetProjectByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetProjectByID(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp == nil {
		respondError(w, http.StatusNotFound, "Project not found")
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// UpdateProject выполняет частичное обновление данных проекта
func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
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

	resp, err := h.Service.UpdateProject(r.Context(), id, input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// DeleteProject удаляет запись проекта по ID
func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.Service.DeleteProject(r.Context(), id); err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}
