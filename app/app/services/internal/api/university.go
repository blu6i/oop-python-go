package api

import (
	"net/http"
	"strconv"
)

// GetUniversities godoc
// @Summary Список университетов
// @Tags universities
// @Produce json
// @Success 200 {array} models.UniversityResponse
// @Router /universities [get]
func (h *Handler) GetUniversities(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	resp, err := h.Service.GetUniversitiesList(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetUniversityByID godoc
// @Summary Детали университета с кафедрами и группами
// @Tags universities
// @Produce json
// @Param id path int true "ID Университета"
// @Success 200 {object} models.UniversityDetailsResponse
// @Router /universities/{id} [get]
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
