package service

import (
	"context"

	"fmt"
	"strings"
	"time"

	"app.services/internal/models"
)

// GetSubjectsList возвращает отсортированный список всех учебных предметов с поддержкой поиска
func (s *Service) GetSubjectsList(ctx context.Context, sortBy, order string, search string) ([]models.PythonSubject, error) {
	cacheKey := fmt.Sprintf("subject_list_%s_%s", sortBy, order)
	if cached, ok := s.cache.Get(cacheKey); ok {
		return cached.([]models.PythonSubject), nil
	}

	subjects, err := s.client.GetSubjects(ctx)
	if err != nil {
		return nil, err
	}

	var result []models.PythonSubject
	for _, sub := range subjects {
		if search != "" {
			search = strings.ToLower(search)
			if !strings.Contains(strings.ToLower(sub.Name), search) {
				continue
			}
		}
		result = append(result, sub)
	}

	// Сортировка
	switch sortBy {
	case "id":
		SortSlices(result, func(s models.PythonSubject) int { return s.ID }, order)
	case "name":
		SortSlices(result, func(s models.PythonSubject) string { return s.Name }, order)
	}

	s.cache.Set(cacheKey, result, 1*time.Minute)
	return result, nil
}

// GetSubjectByID возвращает детальную информацию о предмете по ID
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

// CreateSubject создает новую запись об учебном предмете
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

// UpdateSubject обновляет данные существующего предмета
func (s *Service) UpdateSubject(ctx context.Context, id int, in any) (*models.PythonSubject, error) {
	resp, err := s.client.UpdateSubject(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

// DeleteSubject удаляет запись о предмете и очищает кэш
func (s *Service) DeleteSubject(ctx context.Context, id int) error {
	if err := s.client.DeleteSubject(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}
