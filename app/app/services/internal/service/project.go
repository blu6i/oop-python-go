package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"app.services/internal/models"
)

// GetProjectsList возвращает отсортированный список всех проектов с поддержкой фильтрации и поиска
func (s *Service) GetProjectsList(ctx context.Context, sortBy, order string, status string, ownerID int, search string) ([]models.ProjectResponse, error) {
	projects, err := s.client.GetProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список проектов: %w", err)
	}

	teachers, err := s.client.GetTeachers(ctx)
	if err != nil {
		fmt.Printf("Ошибка получения списка преподавателей: %v\n", err)
	}

	teacherMap := make(map[int]string)
	for _, t := range teachers {
		teacherMap[t.ID] = t.LastName + " " + t.FirstName
	}

	var result []models.ProjectResponse
	for _, p := range projects {
		ownerName := "Unknown"
		if name, ok := teacherMap[p.OwnerID]; ok {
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

		// Фильтрация
		if status != "" && p.Status != status {
			continue
		}
		if ownerID > 0 && p.OwnerID != ownerID {
			continue
		}
		if search != "" {
			search = strings.ToLower(search)
			if !strings.Contains(strings.ToLower(p.Title), search) {
				continue
			}
		}

		result = append(result, models.ProjectResponse{
			ID:          p.ID,
			Title:       p.Title,
			Description: desc,
			Status:      p.Status,
			OwnerID:     p.OwnerID,
			OwnerName:   ownerName,
			Deadline:    dl,
		})
	}

	// Сортировка
	switch sortBy {
	case "id":
		SortSlices(result, func(p models.ProjectResponse) int { return p.ID }, order)
	case "title":
		SortSlices(result, func(p models.ProjectResponse) string { return p.Title }, order)
	case "ownerName":
		SortSlices(result, func(p models.ProjectResponse) string { return p.OwnerName }, order)
	case "status":
		SortSlices(result, func(p models.ProjectResponse) string { return p.Status }, order)
	case "deadline":
		SortSlices(result, func(p models.ProjectResponse) string { return p.Deadline }, order)
	}

	return result, nil
}

// GetProjectByID возвращает детальную информацию о проекте по ID
func (s *Service) GetProjectByID(ctx context.Context, id int) (*models.ProjectResponse, error) {
	projects, err := s.client.GetProjects(ctx)
	if err != nil {
		return nil, err
	}

	var target *models.PythonProject
	for _, p := range projects {
		if p.ID == id {
			target = &p
			break
		}
	}
	if target == nil {
		return nil, nil
	}

	teachers, _ := s.client.GetTeachers(ctx)
	ownerName := "Unknown"
	for _, t := range teachers {
		if t.ID == target.OwnerID {
			ownerName = t.LastName + " " + t.FirstName
			break
		}
	}

	desc := ""
	if target.Description != nil {
		desc = *target.Description
	}
	dl := ""
	if target.Deadline != nil {
		dl = *target.Deadline
	}

	return &models.ProjectResponse{
		ID:          target.ID,
		Title:       target.Title,
		Description: desc,
		Status:      target.Status,
		OwnerID:     target.OwnerID,
		OwnerName:   ownerName,
		Deadline:    dl,
	}, nil
}

// GetProjectStats возвращает расширенную статистику проекта
func (s *Service) GetProjectStats(ctx context.Context, projectID int) (*models.ProjectStatsResponse, error) {
	projects, err := s.client.GetProjects(ctx)
	if err != nil {
		return nil, err
	}

	var target *models.PythonProject
	for _, p := range projects {
		if p.ID == projectID {
			target = &p
			break
		}
	}
	if target == nil {
		return nil, nil
	}

	allPS, err := s.client.GetProjectStudents(ctx)
	if err != nil {
		return nil, err
	}

	var count int
	var sum float64
	var gradeCount int

	for _, ps := range allPS {
		if ps.ProjectID == projectID {
			count++
			if ps.Grade != nil {
				if val, errParse := strconv.ParseFloat(*ps.Grade, 64); errParse == nil {
					sum += val
					gradeCount++
				}
			}
		}
	}

	avg := 0.0
	if gradeCount > 0 {
		avg = sum / float64(gradeCount)
	}

	return &models.ProjectStatsResponse{
		ProjectID:         projectID,
		Title:             target.Title,
		ParticipantsCount: count,
		AverageGrade:      avg,
		Status:            target.Status,
	}, nil
}

// GetProjectParticipants возвращает список участников конкретного проекта
func (s *Service) GetProjectParticipants(ctx context.Context, projectID int) ([]models.ProjectParticipant, error) {
	allPS, err := s.client.GetProjectStudents(ctx)
	if err != nil {
		return nil, err
	}

	students, _ := s.client.GetStudents(ctx)
	studentMap := make(map[int]models.PythonStudent)
	for _, st := range students {
		studentMap[st.ID] = st
	}

	groups, _ := s.client.GetGroups(ctx)
	groupMap := make(map[int]string)
	for _, g := range groups {
		groupMap[g.ID] = g.Name
	}

	var result []models.ProjectParticipant
	for _, ps := range allPS {
		if ps.ProjectID == projectID {
			st, ok := studentMap[ps.StudentID]
			if !ok {
				continue
			}

			fullname := st.LastName + " " + st.FirstName
			gradeStr := "N/A"
			if ps.Grade != nil {
				gradeStr = *ps.Grade
			}

			result = append(result, models.ProjectParticipant{
				StudentID: ps.StudentID,
				FullName:  fullname,
				GroupName: groupMap[st.GroupID],
				Grade:     gradeStr,
			})
		}
	}
	return result, nil
}

// CreateProject создает новый проект с валидацией данных
func (s *Service) CreateProject(ctx context.Context, title, description string, ownerID int, ownerName string, status string, deadline string) (*models.PythonProject, error) {
	if err := s.validateString(title, "Project title"); err != nil {
		return nil, err
	}
	// 1. Поиск владельца (преподавателя) по имени, если ID не задан
	if ownerID == 0 && ownerName != "" {
		teachers, _ := s.client.GetTeachers(ctx)
		for _, t := range teachers {
			fullName := t.LastName + " " + t.FirstName
			if fullName == ownerName {
				ownerID = t.ID
				break
			}
		}
	}

	if ownerID == 0 {
		return nil, fmt.Errorf("руководитель (преподаватель) обязателен")
	}

	// 2. Валидация дедлайна
	var dlPtr *string
	if deadline != "" {
		parsedDate, err := time.Parse("2006-01-02", deadline)
		if err != nil {
			return nil, fmt.Errorf("неверный формат дедлайна, ожидается ГГГГ-ММ-ДД")
		}

		// Сравниваем только даты (без времени)
		today := time.Now().Truncate(24 * time.Hour)
		if parsedDate.Before(today) {
			return nil, fmt.Errorf("дедлайн не может быть в прошлом")
		}
		dlPtr = &deadline
	}

	// 3. Создание
	var descPtr *string
	if description != "" {
		descPtr = &description
	}

	project, err := s.client.CreateProject(ctx, models.PythonProjectInput{
		Title:       title,
		Description: descPtr,
		OwnerID:     ownerID,
		Status:      status,
		Deadline:    dlPtr,
	})
	if err != nil {
		return nil, fmt.Errorf("не удалось создать проект: %w", err)
	}

	s.cache.Clear()
	return project, nil
}

// AddParticipant добавляет студента в список участников проекта
func (s *Service) AddParticipant(ctx context.Context, projectID int, studentID int) error {
	_, err := s.client.CreateProjectStudent(ctx, models.PythonProjectStudentInput{
		ProjectID: projectID,
		StudentID: studentID,
	})
	if err != nil {
		return fmt.Errorf("не удалось добавить участника: %w", err)
	}
	s.cache.Clear()
	return nil
}

// UpdateProject обновляет данные существующего проекта
func (s *Service) UpdateProject(ctx context.Context, id int, in any) (*models.PythonProject, error) {
	resp, err := s.client.UpdateProject(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

// DeleteProject удаляет запись о проекте и очищает кэш
func (s *Service) DeleteProject(ctx context.Context, id int) error {
	if err := s.client.DeleteProject(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}
