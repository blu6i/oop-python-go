package service

import (
	"context"

	"app.services/internal/models"
)

func (s *Service) GetSubjectsList(ctx context.Context) ([]models.PythonSubject, error) {
	return s.client.GetSubjects(ctx)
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
