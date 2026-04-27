package api

import (
	"net/http"
	"strconv"
)

func (h *Handler) GetDepartments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	resp, err := h.Service.GetDepartamentsList(ctx, sort, order)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

func (h *Handler) GetDepartmentByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idParam := r.PathValue("id") // Фича Go 1.22

	id, err := strconv.Atoi(idParam)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetDepartamentDetails(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if resp == nil {
		respondError(w, http.StatusNotFound, "Department not found")
		return
	}

	respondJSON(w, http.StatusOK, resp)
}
