package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"app.services/internal/models"
)

// GetDepartamentsList возвращает все кафедры с маппингом названия университета
// GetDepartamentsList возвращает список всех кафедр с названиями университетов и возможностью сортировки, фильтрации и поиска
func (s *Service) GetDepartamentsList(ctx context.Context, sortBy, order string, universityID int, search string) ([]models.DepartamentResponse, error) {
	cacheKey := fmt.Sprintf("dept_list_%s_%s_%d_%s", sortBy, order, universityID, search)
	if cached, ok := s.cache.Get(cacheKey); ok {
		return cached.([]models.DepartamentResponse), nil
	}

	depts, err := s.client.GetDepartaments(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch departaments: %w", err)
	}

	unis, err := s.client.GetUniversities(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch universities: %w", err)
	}

	// Быстрый поиск универа (имитация JOIN)
	uniMap := make(map[int]string)
	for _, u := range unis {
		uniMap[u.ID] = u.Name
	}

	var result []models.DepartamentResponse
	for _, d := range depts {
		uniName := "Unknown"
		if name, ok := uniMap[d.UniversityID]; ok {
			uniName = name
		}

		// Фильтрация
		if universityID > 0 && d.UniversityID != universityID {
			continue
		}
		if search != "" {
			search = strings.ToLower(search)
			if !strings.Contains(strings.ToLower(d.Name), search) {
				continue
			}
		}

		result = append(result, models.DepartamentResponse{
			ID:             d.ID,
			Name:           d.Name,
			UniversityID:   d.UniversityID,
			UniversityName: uniName,
		})
	}

	// Сортировка
	switch sortBy {
	case "id":
		SortSlices(result, func(d models.DepartamentResponse) int { return d.ID }, order)
	case "name":
		SortSlices(result, func(d models.DepartamentResponse) string { return d.Name }, order)
	case "universityName":
		SortSlices(result, func(d models.DepartamentResponse) string { return d.UniversityName }, order)
	}

	s.cache.Set(cacheKey, result, 1*time.Minute)
	return result, nil
}

// GetDepartamentDetails собирает полную DTO: саму кафедру, название универа и список преподов (teachers)
// GetDepartamentDetails возвращает детальную информацию о кафедре, включая список сотрудников (преподавателей)
func (s *Service) GetDepartamentDetails(ctx context.Context, id int) (*models.DepartamentResponse, error) {
	// 1. Все кафедры (ищем нужную)
	depts, err := s.client.GetDepartaments(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch departaments: %w", err)
	}

	var targetDept *models.PythonDepartament
	for _, d := range depts {
		if d.ID == id {
			targetDept = &d
			break
		}
	}
	if targetDept == nil {
		return nil, nil // Not found
	}

	// 2. Универ
	uni, _ := s.client.GetUniversity(ctx, targetDept.UniversityID)
	uniName := "Unknown"
	if uni != nil {
		uniName = uni.Name
	}

	// 3. Преподаватели (фильтруем тех, у кого department_id == id)
	allTeachers, err := s.client.GetTeachers(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch teachers: %w", err)
	}

	var teachers []models.NestedItem
	for _, t := range allTeachers {
		if t.DepartamentID == id {
			name := t.LastName + " " + t.FirstName
			teachers = append(teachers, models.NestedItem{
				ID:   t.ID,
				Name: name,
			})
		}
	}

	return &models.DepartamentResponse{
		ID:             targetDept.ID,
		Name:           targetDept.Name,
		UniversityID:   targetDept.UniversityID,
		UniversityName: uniName,
		Teachers:       teachers,
	}, nil
}

// CreateDepartament создает новую кафедру в указанном университете
func (s *Service) CreateDepartament(ctx context.Context, name string, uniID int, uniName string) (*models.PythonDepartament, error) {
	if err := s.validateString(name, "Department name"); err != nil {
		return nil, err
	}

	// 1. Поиск ID универа
	if uniID == 0 && uniName != "" {
		if cached, ok := s.cache.Get("uni_list_id_asc"); ok {
			unis := cached.([]models.UniversityResponse)
			for _, u := range unis {
				if u.Name == uniName {
					uniID = u.ID
					break
				}
			}
		}
		if uniID == 0 {
			unis, _ := s.client.GetUniversities(ctx)
			for _, u := range unis {
				if u.Name == uniName {
					uniID = u.ID
					break
				}
			}
		}
	}
	if uniID == 0 {
		return nil, fmt.Errorf("university is required")
	}

	// 2. Создание
	dept, err := s.client.CreateDepartament(ctx, models.PythonDepartamentInput{
		Name:         name,
		UniversityID: uniID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create department: %w", err)
	}

	s.cache.Clear()
	return dept, nil
}

// UpdateDepartament обновляет данные существующей кафедры
func (s *Service) UpdateDepartament(ctx context.Context, id int, in any) (*models.PythonDepartament, error) {
	resp, err := s.client.UpdateDepartament(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

// DeleteDepartament удаляет запись о кафедре и очищает кэш
func (s *Service) DeleteDepartament(ctx context.Context, id int) error {
	if err := s.client.DeleteDepartament(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}
