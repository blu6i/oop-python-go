package service

import (
	"context"
	"fmt"
	"time"

	"app.services/internal/models"
)

// GetDepartamentsList возвращает все кафедры с маппингом названия университета
func (s *Service) GetDepartamentsList(ctx context.Context, sortBy, order string) ([]models.DepartamentResponse, error) {
	cacheKey := fmt.Sprintf("dept_list_%s_%s", sortBy, order)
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
		result = append(result, models.DepartamentResponse{
			ID:             d.ID,
			Name:           d.Name,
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
		UniversityName: uniName,
		Teachers:       teachers,
	}, nil
}
