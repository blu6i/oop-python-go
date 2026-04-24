package api

import (
	"net/http"
	"strconv"
)

// GetGroups godoc
// @Summary Получить список групп
// @Tags groups
// @Produce json
// @Success 200 {array} models.GroupResponse
// @Router /groups [get]
func (h *Handler) GetGroups(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	resp, err := h.Service.GetGroupsList(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetGroupByID godoc
// @Summary Получить детали группы и студентов
// @Tags groups
// @Produce json
// @Param id path int true "ID Группы"
// @Success 200 {object} models.GroupResponse
// @Router /groups/{id} [get]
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
