package api

import (
	"net/http"
	"strconv"
)

// GetDepartments godoc
// @Summary Получить список кафедр
// @Description Возвращает все кафедры с названием их университетов
// @Tags departments
// @Produce json
// @Success 200 {array} models.DepartamentResponse
// @Router /departments [get]
func (h *Handler) GetDepartments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	resp, err := h.Service.GetDepartamentsList(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// GetDepartmentByID godoc
// @Summary Получить детали кафедры
// @Description Возвращает детали кафедры, включая полный список её преподавателей
// @Tags departments
// @Produce json
// @Param id path int true "ID Кафедры"
// @Success 200 {object} models.DepartamentResponse
// @Failure 404 {object} map[string]string
// @Router /departments/{id} [get]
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
