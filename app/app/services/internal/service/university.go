package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"app.services/internal/models"
)

// GetUniversityDetails агрегирует информацию об университете, его кафедрах и группах
// GetUniversityDetails возвращает детальную информацию об университете, включая кафедры и группы
func (s *Service) GetUniversityDetails(ctx context.Context, id int) (*models.UniversityDetailsResponse, error) {
	// 1. Получаем сам университет
	uni, err := s.client.GetUniversity(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить данные университета: %w", err)
	}
	if uni == nil { // Not found
		return nil, nil
	}

	// 2. Получаем все кафедры и фильтруем в памяти
	allDepts, err := s.client.GetDepartaments(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список кафедр: %w", err)
	}
	var depts []models.NestedItem
	for _, d := range allDepts {
		if d.UniversityID == id {
			depts = append(depts, models.NestedItem{ID: d.ID, Name: d.Name})
		}
	}

	// 3. Получаем все группы и фильтруем
	allGroups, err := s.client.GetGroups(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список групп: %w", err)
	}
	var groups []models.NestedItem
	for _, g := range allGroups {
		if g.UniversityID == id {
			groups = append(groups, models.NestedItem{ID: g.ID, Name: g.Name})
		}
	}

	return &models.UniversityDetailsResponse{
		ID:          uni.ID,
		Name:        uni.Name,
		Departments: depts,
		Groups:      groups,
	}, nil
}

// GetUniversitiesList возвращает отсортированный список всех университетов с поддержкой поиска
func (s *Service) GetUniversitiesList(ctx context.Context, sortBy, order string, search string) ([]models.UniversityResponse, error) {
	cacheKey := fmt.Sprintf("uni_list_%s_%s", sortBy, order)
	if cached, ok := s.cache.Get(cacheKey); ok {
		return cached.([]models.UniversityResponse), nil
	}

	unis, err := s.client.GetUniversities(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список университетов: %w", err)
	}

	var result []models.UniversityResponse
	for _, u := range unis {
		if search != "" {
			search = strings.ToLower(search)
			if !strings.Contains(strings.ToLower(u.Name), search) {
				continue
			}
		}
		result = append(result, models.UniversityResponse{
			ID:   u.ID,
			Name: u.Name,
		})
	}

	// Сортировка
	switch sortBy {
	case "id":
		SortSlices(result, func(u models.UniversityResponse) int { return u.ID }, order)
	case "name":
		SortSlices(result, func(u models.UniversityResponse) string { return u.Name }, order)
	}

	s.cache.Set(cacheKey, result, 1*time.Minute)
	return result, nil
}

// GetUniversityStats возвращает агрегированную статистику по университету
func (s *Service) GetUniversityStats(ctx context.Context, id int) (*models.UniversityStatsResponse, error) {
	// 1. Проверяем существование
	uni, err := s.client.GetUniversity(ctx, id)
	if err != nil || uni == nil {
		return nil, fmt.Errorf("университет не найден")
	}

	// 2. Считаем статистику
	allStudents, _ := s.client.GetStudents(ctx)
	allTeachers, _ := s.client.GetTeachers(ctx)
	allGroups, _ := s.client.GetGroups(ctx)

	var stCount, tCount, gCount int
	for _, st := range allStudents {
		if st.UniversityID == id {
			stCount++
		}
	}
	for _, t := range allTeachers {
		if t.UniversityID == id {
			tCount++
		}
	}
	for _, g := range allGroups {
		if g.UniversityID == id {
			gCount++
		}
	}

	return &models.UniversityStatsResponse{
		TeachersCount: tCount,
		StudentsCount: stCount,
		GroupsCount:   gCount,
	}, nil
}

// CreateUniversity создает новую запись об университете
func (s *Service) CreateUniversity(ctx context.Context, name string) (*models.PythonUniversity, error) {
	if err := s.validateString(name, "University name"); err != nil {
		return nil, err
	}

	// 1. Создаем на бэкенде
	uni, err := s.client.CreateUniversity(ctx, models.PythonUniversityInput{Name: name})
	if err != nil {
		return nil, fmt.Errorf("не удалось создать университет: %w", err)
	}

	// 2. Инвалидируем кэш списков университетов
	s.cache.Clear()

	return uni, nil
}

// UpdateUniversity обновляет данные существующего университета
func (s *Service) UpdateUniversity(ctx context.Context, id int, in any) (*models.PythonUniversity, error) {
	resp, err := s.client.UpdateUniversity(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

// DeleteUniversity удаляет запись об университете и очищает кэш
func (s *Service) DeleteUniversity(ctx context.Context, id int) error {
	if err := s.client.DeleteUniversity(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}
