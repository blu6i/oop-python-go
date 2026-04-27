package service

import (
	"context"

	"app.services/internal/models"
)

func (s *Service) GetSubjectsList(ctx context.Context, sortBy, order string) ([]models.PythonSubject, error) {
	subjects, err := s.client.GetSubjects(ctx)
	if err != nil {
		return nil, err
	}

	// Сортировка
	switch sortBy {
	case "id":
		SortSlices(subjects, func(s models.PythonSubject) int { return s.ID }, order)
	case "name":
		SortSlices(subjects, func(s models.PythonSubject) string { return s.Name }, order)
	}

	return subjects, nil
}

func (s *Service) GetSubjectByID(ctx context.Context, id int) (*models.PythonSubject, error) {
	subjects, err := s.client.GetSubjects(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range subjects {
		if s.ID == id {
			return &s, nil
		}
	}
	return nil, nil
}
