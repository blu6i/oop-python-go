package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// TeachersPage рендерит HTML-страницу со списком преподавателей
func (h *Handler) TeachersPage(w http.ResponseWriter, r *http.Request) {
	sort, order := h.getSortParams(r)
	uID, _ := strconv.Atoi(r.URL.Query().Get("universityId"))
	dID, _ := strconv.Atoi(r.URL.Query().Get("departmentId"))
	search := r.URL.Query().Get("search")

	teachers, _ := h.Service.GetTeachersList(r.Context(), sort, order, uID, dID, search)
	unis, _ := h.Service.GetUniversitiesList(r.Context(), "name", "asc", "")
	depts, _ := h.Service.GetDepartamentsList(r.Context(), "name", "asc", uID, "") // For filter dropdown

	// Логика сброса: если выбранная кафедра не принадлежит выбранному университету
	if uID > 0 && dID > 0 {
		found := false
		for _, d := range depts {
			if d.ID == dID {
				found = true
				break
			}
		}
		if !found {
			dID = 0
			// Перезапрашиваем список преподавателей без неверного фильтра кафедры
			teachers, _ = h.Service.GetTeachersList(r.Context(), sort, order, uID, dID, search)
		}
	}

	h.renderTemplate(w, "teachers.html", map[string]any{
		"Entity":       "teachers",
		"Data":         teachers,
		"Universities": unis,
		"Departments":  depts,
		"SelectedUni":  uID,
		"SelectedDept": dID,
		"Search":       search,
		"SortBy":       sort,
		"SortOrder":           order,
		"NextOrderId":         getNextOrder(sort, order, "id"),
		"NextOrderFullName":   getNextOrder(sort, order, "fullName"),
		"NextOrderUniversity": getNextOrder(sort, order, "universityName"),
		"NextOrderDepartment": getNextOrder(sort, order, "departmentName"),
	})
}

// CreateTeacher создает новую запись преподавателя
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
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

// GetTeachers возвращает список всех преподавателей в формате JSON
func (h *Handler) GetTeachers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")
	uID, _ := strconv.Atoi(r.URL.Query().Get("universityId"))
	dID, _ := strconv.Atoi(r.URL.Query().Get("departmentId"))
	search := r.URL.Query().Get("search")

	resp, err := h.Service.GetTeachersList(ctx, sort, order, uID, dID, search)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// GetTeacherByID возвращает детальную информацию о преподавателе по ID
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

// UpdateTeacher выполняет частичное обновление данных преподавателя
func (h *Handler) UpdateTeacher(w http.ResponseWriter, r *http.Request) {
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

	resp, err := h.Service.UpdateTeacher(r.Context(), id, input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, resp)
}

// DeleteTeacher удаляет запись преподавателя по ID
func (h *Handler) DeleteTeacher(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.Service.DeleteTeacher(r.Context(), id); err != nil {
		h.respondWithError(w, err)
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}
