package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"app.services/internal/models"
)

// GetGroupsList возвращает список всех учебных групп с названиями университетов и возможностью сортировки, фильтрации и поиска
func (s *Service) GetGroupsList(ctx context.Context, sortBy, order string, universityID int, search string) ([]models.GroupResponse, error) {
	cacheKey := fmt.Sprintf("group_list_%s_%s_%d_%s", sortBy, order, universityID, search)
	if cached, ok := s.cache.Get(cacheKey); ok {
		return cached.([]models.GroupResponse), nil
	}

	groups, err := s.client.GetGroups(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch groups: %w", err)
	}

	unis, err := s.client.GetUniversities(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch universities: %w", err)
	}
	uniMap := make(map[int]string)
	for _, u := range unis {
		uniMap[u.ID] = u.Name
	}

	var result []models.GroupResponse
	for _, g := range groups {
		uniName := "Unknown"
		if name, ok := uniMap[g.UniversityID]; ok {
			uniName = name
		}

		// Фильтрация
		if universityID > 0 && g.UniversityID != universityID {
			continue
		}
		if search != "" {
			search = strings.ToLower(search)
			if !strings.Contains(strings.ToLower(g.Name), search) {
				continue
			}
		}

		result = append(result, models.GroupResponse{
			ID:             g.ID,
			Name:           g.Name,
			UniversityID:   g.UniversityID,
			UniversityName: uniName,
		})
	}

	// Сортировка
	switch sortBy {
	case "id":
		SortSlices(result, func(g models.GroupResponse) int { return g.ID }, order)
	case "name":
		SortSlices(result, func(g models.GroupResponse) string { return g.Name }, order)
	case "universityName":
		SortSlices(result, func(g models.GroupResponse) string { return g.UniversityName }, order)
	}

	s.cache.Set(cacheKey, result, 1*time.Minute)
	return result, nil
}

// GetGroupDetails возвращает детальную информацию об учебной группе, включая список состоящих в ней студентов
func (s *Service) GetGroupDetails(ctx context.Context, id int) (*models.GroupResponse, error) {
	// 1. Все группы (ищем нужную)
	groups, err := s.client.GetGroups(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch groups: %w", err)
	}

	var targetGroup *models.PythonStudyGroup
	for _, g := range groups {
		if g.ID == id {
			targetGroup = &g
			break
		}
	}
	if targetGroup == nil {
		return nil, nil
	}

	uni, _ := s.client.GetUniversity(ctx, targetGroup.UniversityID)
	uniName := "Unknown"
	if uni != nil {
		uniName = uni.Name
	}

	allStudents, _ := s.client.GetStudents(ctx)

	var students []models.NestedItem
	for _, st := range allStudents {
		if st.GroupID == id {
			name := "Unknown"
			name = st.LastName + " " + st.FirstName
			students = append(students, models.NestedItem{
				ID:   st.ID,
				Name: name,
			})
		}
	}

	return &models.GroupResponse{
		ID:             targetGroup.ID,
		Name:           targetGroup.Name,
		UniversityID:   targetGroup.UniversityID,
		UniversityName: uniName,
		Students:       students,
	}, nil
}

// CreateGroup создает новую учебную группу в указанном университете
func (s *Service) CreateGroup(ctx context.Context, name string, uniID int, uniName string) (*models.PythonStudyGroup, error) {
	if err := s.validateString(name, "Group name"); err != nil {
		return nil, err
	}

	// 1. Поиск ID универа
	if uniID == 0 && uniName != "" {
		if cached, ok := s.cache.Get("uni_list_id_asc"); ok {
			unis := cached.([]models.UniversityResponse)
			for _, u := range unis {
				if u.Name == uniName {
					uniID = u.ID
					break
				}
			}
		}
		if uniID == 0 {
			unis, _ := s.client.GetUniversities(ctx)
			for _, u := range unis {
				if u.Name == uniName {
					uniID = u.ID
					break
				}
			}
		}
	}
	if uniID == 0 {
		return nil, fmt.Errorf("university is required")
	}

	// 2. Создание
	group, err := s.client.CreateGroup(ctx, models.PythonStudyGroupInput{
		Name:         name,
		UniversityID: uniID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	s.cache.Clear()
	return group, nil
}

// UpdateGroup обновляет данные существующей учебной группы
func (s *Service) UpdateGroup(ctx context.Context, id int, in any) (*models.PythonStudyGroup, error) {
	resp, err := s.client.UpdateGroup(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

// DeleteGroup удаляет запись об учебной группе и очищает кэш
func (s *Service) DeleteGroup(ctx context.Context, id int) error {
	if err := s.client.DeleteGroup(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}
