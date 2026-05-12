package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// StudentsPage рендерит HTML-страницу со списком студентов
func (h *Handler) StudentsPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	uID, _ := strconv.Atoi(r.URL.Query().Get("universityId"))
	gID, _ := strconv.Atoi(r.URL.Query().Get("groupId"))
	search := r.URL.Query().Get("search")

	students, _ := h.Service.GetStudentsList(r.Context(), sort, order, uID, gID, search)

	unis, _ := h.Service.GetUniversitiesList(r.Context(), "name", "asc", "")
	groups, _ := h.Service.GetGroupsList(r.Context(), "name", "asc", uID, "") // For filter dropdown

	// Логика сброса: если выбранная группа не принадлежит выбранному университету
	if uID > 0 && gID > 0 {
		found := false
		for _, g := range groups {
			if g.ID == gID {
				found = true
				break
			}
		}
		if !found {
			gID = 0
			// Перезапрашиваем список студентов без неверного фильтра группы
			students, _ = h.Service.GetStudentsList(r.Context(), sort, order, uID, gID, search)
		}
	}

	h.renderTemplate(w, "students.html", map[string]any{
		"Entity":              "students",
		"Data":                students,
		"Universities":        unis,
		"Groups":              groups,
		"SelectedUni":         uID,
		"SelectedGroup":       gID,
		"Search":              search,
		"SortBy":              sort,
		"SortOrder":           order,
		"NextOrderId":         getNextOrder(sort, order, "id"),
		"NextOrderFullName":   getNextOrder(sort, order, "fullName"),
		"NextOrderUniversity": getNextOrder(sort, order, "universityName"),
		"NextOrderGroup":      getNextOrder(sort, order, "groupName"),
		"NextOrderAddedAt":    getNextOrder(sort, order, "addedAt"),
	})
}

// CreateStudent создает новую запись студента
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

	resp, err := h.Service.CreateStudent(r.Context(), input.LastName, input.FirstName, input.MiddleName, input.UniversityID, input.UniversityName, input.GroupID, input.GroupName)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

// GetStudents возвращает список всех студентов в формате JSON
func (h *Handler) GetStudents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	uID, _ := strconv.Atoi(r.URL.Query().Get("universityId"))
	gID, _ := strconv.Atoi(r.URL.Query().Get("groupId"))
	search := r.URL.Query().Get("search")

	resp, err := h.Service.GetStudentsList(ctx, sort, order, uID, gID, search)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetStudentDetails возвращает детальную информацию о студенте по ID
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

// GetStudentGPA возвращает информацию о среднем балле студента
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

// UpdateStudent выполняет частичное обновление данных студента
func (h *Handler) UpdateStudent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	var input map[string]any
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	resp, err := h.Service.UpdateStudent(r.Context(), id, input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// DeleteStudent удаляет запись студента по ID
func (h *Handler) DeleteStudent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.Service.DeleteStudent(r.Context(), id); err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}
