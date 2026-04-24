package api

import (
	"net/http"
	"strconv"
)

// GetStudentDetails godoc
// @Summary Получить данные студента
// @Tags students
// @Produce json
// @Param id path int true "ID Студента"
// @Success 200 {object} models.StudentResponse
// @Router /students/{id} [get]
func (h *Handler) GetStudentDetails(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetStudentDetails(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp == nil {
		respondError(w, http.StatusNotFound, "Student not found")
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetStudentGPA godoc
// @Summary Рассчитать GPA студента
// @Tags students
// @Produce json
// @Param id path int true "ID Студента"
// @Success 200 {object} models.StudentGPAResponse
// @Router /students/{id}/gpa [get]
func (h *Handler) GetStudentGPA(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetStudentGPA(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}
