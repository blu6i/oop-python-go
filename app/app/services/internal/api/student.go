package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) CreateStudent(w http.ResponseWriter, r *http.Request) {
	var input struct {
		LastName       string `json:"lastName"`
		FirstName      string `json:"firstName"`
		MiddleName     string `json:"middleName"`
		UniversityID   int    `json:"universityId"`
		UniversityName string `json:"universityName"`
		GroupID        int    `json:"groupId"`
		GroupName      string `json:"groupName"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	// Если переданы имена вместо ID, сервис их обработает (я реализовал CreateStudent с именами)
	// Но текущий JS шлет ID. Я адаптирую сервис или обработчик.
	// На текущий момент мой сервис CreateStudent принимает имена.
	// Я обновлю сервис, чтобы он был более универсальным, или просто передам имена.

	resp, err := h.Service.CreateStudent(r.Context(), input.LastName, input.FirstName, input.MiddleName, input.UniversityID, input.UniversityName, input.GroupID, input.GroupName)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

func (h *Handler) GetStudents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	resp, err := h.Service.GetStudentsList(ctx, sort, order)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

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
