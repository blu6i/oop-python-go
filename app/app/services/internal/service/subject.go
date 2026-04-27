package service

import (
	"context"

	"fmt"
	"time"

	"app.services/internal/models"
)

func (s *Service) GetSubjectsList(ctx context.Context, sortBy, order string) ([]models.PythonSubject, error) {
	cacheKey := fmt.Sprintf("subject_list_%s_%s", sortBy, order)
	if cached, ok := s.cache.Get(cacheKey); ok {
		return cached.([]models.PythonSubject), nil
	}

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

	s.cache.Set(cacheKey, subjects, 1*time.Minute)
	return subjects, nil
}

func (s *Service) GetSubjectByID(ctx context.Context, id int) (*models.PythonSubject, error) {
	subjects, err := s.client.GetSubjects(ctx)
	if err != nil {
		return nil, err
	}
	for _, sub := range subjects {
		if sub.ID == id {
			return &sub, nil
		}
	}
	return nil, nil
}
func (s *Service) CreateSubject(ctx context.Context, name string) (*models.PythonSubject, error) {
	if err := s.validateString(name, "Subject name"); err != nil {
		return nil, err
	}

	sub, err := s.client.CreateSubject(ctx, models.PythonSubjectInput{Name: name})
	if err != nil {
		return nil, fmt.Errorf("failed to create subject: %w", err)
	}

	s.cache.Clear()
	return sub, nil
}
