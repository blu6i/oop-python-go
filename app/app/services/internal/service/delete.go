package service

import (
	"context"
)

func (s *Service) DeleteUniversity(ctx context.Context, id int) error {
	if err := s.client.DeleteUniversity(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}

func (s *Service) DeleteStudent(ctx context.Context, id int) error {
	if err := s.client.DeleteStudent(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}

func (s *Service) DeleteTeacher(ctx context.Context, id int) error {
	if err := s.client.DeleteTeacher(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}

func (s *Service) DeleteProject(ctx context.Context, id int) error {
	if err := s.client.DeleteProject(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}

func (s *Service) DeleteDepartament(ctx context.Context, id int) error {
	if err := s.client.DeleteDepartament(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}

func (s *Service) DeleteGroup(ctx context.Context, id int) error {
	if err := s.client.DeleteGroup(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}

func (s *Service) DeleteSubject(ctx context.Context, id int) error {
	if err := s.client.DeleteSubject(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}
