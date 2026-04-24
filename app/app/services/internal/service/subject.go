package service

import (
	"context"
	"fmt"

	"app.services/internal/models"
)

// У предметов нет сложных агрегированных ответов в API.md, поэтому возвращаем как есть.
func (s *Service) GetSubjectsList(ctx context.Context) ([]models.NestedItem, error) {
	subjects, err := s.client.GetSubjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch subjects: %w", err)
	}

	var result []models.NestedItem
	for _, subj := range subjects {
		result = append(result, models.NestedItem{
			ID:   subj.ID,
			Name: subj.Name,
		})
	}
	return result, nil
}
