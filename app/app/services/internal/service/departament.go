package service

import (
	"context"
	"fmt"

	"app.services/internal/models"
)

// GetDepartamentsList возвращает все кафедры с маппингом названия университета
func (s *Service) GetDepartamentsList(ctx context.Context) ([]models.DepartamentResponse, error) {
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

	// Нам нужны имена преподов, поэтому надо забрать Persons
	allPersons, err := s.client.GetPersons(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch persons: %w", err)
	}

	personMap := make(map[int]models.PythonPerson)
	for _, p := range allPersons {
		personMap[p.ID] = p
	}

	var teachers []models.NestedItem
	for _, t := range allTeachers {
		if t.DepartamentID == id { // препод этой кафедры
			name := "Unknown"
			if p, ok := personMap[t.PersonID]; ok {
				name = p.LastName + " " + p.FirstName
			}
			teachers = append(teachers, models.NestedItem{
				ID:   t.PersonID,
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
