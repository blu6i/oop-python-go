package api

import (
	"net/http"
	"strconv"
)

func (h *Handler) GetUniversities(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	resp, err := h.Service.GetUniversitiesList(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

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
