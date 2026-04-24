package api

import (
	"net/http"
)

// GetTeachers godoc
// @Summary Получить всех преподавателей
// @Tags teachers
// @Produce json
// @Success 200 {array} models.TeacherResponse
// @Router /teachers [get]
func (h *Handler) GetTeachers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	resp, err := h.Service.GetTeachersList(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}
