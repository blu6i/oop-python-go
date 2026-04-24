package service

import (
	"context"
	"fmt"

	"app.services/internal/models"
)

// GetUniversityDetails агрегирует информацию об университете, его кафедрах и группах
func (s *Service) GetUniversityDetails(ctx context.Context, id int) (*models.UniversityDetailsResponse, error) {
	// 1. Получаем сам университет
	uni, err := s.client.GetUniversity(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch university: %w", err)
	}
	if uni == nil { // Not found
		return nil, nil
	}

	// 2. Получаем все кафедры и фильтруем в памяти
	allDepts, err := s.client.GetDepartaments(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch departaments: %w", err)
	}
	var depts []models.NestedItem
	for _, d := range allDepts {
		if d.UniversityID == id {
			depts = append(depts, models.NestedItem{ID: d.ID, Name: d.Name})
		}
	}

	// 3. Получаем все группы и фильтруем
	allGroups, err := s.client.GetGroups(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch groups: %w", err)
	}
	var groups []models.NestedItem
	for _, g := range allGroups {
		if g.UniversityID == id {
			groups = append(groups, models.NestedItem{ID: g.ID, Name: g.Name})
		}
	}

	return &models.UniversityDetailsResponse{
		ID:          uni.ID,
		Name:        uni.Name,
		Departments: depts,
		Groups:      groups,
	}, nil
}

func (s *Service) GetUniversitiesList(ctx context.Context) ([]models.UniversityResponse, error) {
	unis, err := s.client.GetUniversities(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch universities: %w", err)
	}

	var result []models.UniversityResponse
	for _, u := range unis {
		result = append(result, models.UniversityResponse{
			ID:   u.ID,
			Name: u.Name,
		})
	}
	return result, nil
}
