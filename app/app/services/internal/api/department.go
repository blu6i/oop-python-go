package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) CreateDepartament(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name           string `json:"name"`
		UniversityID   int    `json:"universityId"`
		UniversityName string `json:"universityName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	resp, err := h.Service.CreateDepartament(r.Context(), input.Name, input.UniversityID, input.UniversityName)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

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
