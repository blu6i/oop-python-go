package api

import (
	"net/http"
)

// GetSubjects godoc
// @Summary Получить предметы
// @Description Возвращает плоский список всех доступных дисциплин
// @Tags subjects
// @Produce json
// @Success 200 {array} models.NestedItem
// @Router /subjects [get]
func (h *Handler) GetSubjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	resp, err := h.Service.GetSubjectsList(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, resp)
}
