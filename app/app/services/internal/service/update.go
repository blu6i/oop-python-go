package service

import (
	"context"

	"app.services/internal/models"
)

func (s *Service) UpdateUniversity(ctx context.Context, id int, in any) (*models.PythonUniversity, error) {
	resp, err := s.client.UpdateUniversity(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

func (s *Service) UpdateStudent(ctx context.Context, id int, in any) (*models.PythonStudent, error) {
	resp, err := s.client.UpdateStudent(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

func (s *Service) UpdateTeacher(ctx context.Context, id int, in any) (*models.PythonTeacher, error) {
	resp, err := s.client.UpdateTeacher(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

func (s *Service) UpdateProject(ctx context.Context, id int, in any) (*models.PythonProject, error) {
	resp, err := s.client.UpdateProject(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

func (s *Service) UpdateDepartament(ctx context.Context, id int, in any) (*models.PythonDepartament, error) {
	resp, err := s.client.UpdateDepartament(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

func (s *Service) UpdateGroup(ctx context.Context, id int, in any) (*models.PythonStudyGroup, error) {
	resp, err := s.client.UpdateGroup(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

func (s *Service) UpdateSubject(ctx context.Context, id int, in any) (*models.PythonSubject, error) {
	resp, err := s.client.UpdateSubject(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}
