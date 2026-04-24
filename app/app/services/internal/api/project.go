package api

import (
	"net/http"
)

// GetProjects godoc
// @Summary Получить список проектов
// @Tags projects
// @Produce json
// @Success 200 {array} models.ProjectResponse
// @Router /projects [get]
func (h *Handler) GetProjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	resp, err := h.Service.GetProjectsList(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}
