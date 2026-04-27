package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) CreateTeacher(w http.ResponseWriter, r *http.Request) {
	var input struct {
		LastName       string `json:"lastName"`
		FirstName      string `json:"firstName"`
		MiddleName     string `json:"middleName"`
		UniversityID   int    `json:"universityId"`
		UniversityName string `json:"universityName"`
		DepartmentID   int    `json:"departmentId"`
		DepartmentName string `json:"departmentName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	resp, err := h.Service.CreateTeacher(r.Context(), input.LastName, input.FirstName, input.MiddleName, input.UniversityID, input.UniversityName, input.DepartmentID, input.DepartmentName)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

func (h *Handler) GetTeachers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	resp, err := h.Service.GetTeachersList(ctx, sort, order)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

func (h *Handler) GetTeacherByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	resp, err := h.Service.GetTeacherDetails(ctx, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if resp == nil {
		respondError(w, http.StatusNotFound, "Teacher not found")
		return
	}
	respondJSON(w, http.StatusOK, resp)
}
