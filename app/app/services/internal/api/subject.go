package api

import (
	"net/http"
	"strconv"
)

func (h *Handler) GetSubjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	resp, err := h.Service.GetSubjectsList(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

func (h *Handler) GetSubjectByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetSubjectByID(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp == nil {
		respondError(w, http.StatusNotFound, "Subject not found")
		return
	}
	respondJSON(w, http.StatusOK, resp)
}
