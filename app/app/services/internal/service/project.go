package service

import (
	"context"
	"fmt"

	"app.services/internal/models"
)

func (s *Service) GetProjectsList(ctx context.Context) ([]models.ProjectResponse, error) {
	projects, err := s.client.GetProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch projects: %w", err)
	}

	persons, _ := s.client.GetPersons(ctx)
	personMap := make(map[int]string)
	for _, p := range persons {
		personMap[p.ID] = p.LastName + " " + p.FirstName
	}

	var result []models.ProjectResponse
	for _, p := range projects {
		ownerName := "Unknown"
		if name, ok := personMap[p.OwnerID]; ok {
			ownerName = name
		}

		desc := ""
		if p.Description != nil {
			desc = *p.Description
		}

		dl := ""
		if p.Deadline != nil {
			dl = *p.Deadline
		}

		result = append(result, models.ProjectResponse{
			ID:          p.ID,
			Title:       p.Title,
			Description: desc,
			Status:      p.Status,
			OwnerName:   ownerName,
			Deadline:    dl,
		})
	}
	return result, nil
}
