package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"app.services/internal/models"
)

// GetStudentDetails собирает полную DTO для пользователя, комбинируя Persons, Students, Groups, Universities
// GetStudentDetails собирает полную информацию о студенте, объединяя данные из разных сущностей
func (s *Service) GetStudentDetails(ctx context.Context, personID int) (*models.StudentResponse, error) {
	// 1. Получаем список студентов (вместе с данными о человеке)
	students, err := s.client.GetStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список студентов: %w", err)
	}

	var student *models.PythonStudent
	for _, st := range students {
		if st.ID == personID {
			student = &st
			break
		}
	}
	if student == nil {
		return nil, nil
	}

	fullname := student.LastName + " " + student.FirstName
	if student.MiddleName != nil {
		fullname += " " + *student.MiddleName
	}

	// 2. Университет
	uni, _ := s.client.GetUniversity(ctx, student.UniversityID)
	uniName := "Unknown"
	if uni != nil {
		uniName = uni.Name
	}

	// 3. Группа
	groups, _ := s.client.GetGroups(ctx)
	groupName := "Unknown"
	for _, g := range groups {
		if g.ID == student.GroupID {
			groupName = g.Name
			break
		}
	}

	addedAt := student.AddedAt
	if len(addedAt) > 10 {
		addedAt = addedAt[:10]
	}

	var subjects []string
	for _, sub := range student.Subjects {
		subjects = append(subjects, sub.Name)
	}

	mid := ""
	if student.MiddleName != nil {
		mid = *student.MiddleName
	}

	return &models.StudentResponse{
		ID:             personID,
		FirstName:      student.FirstName,
		LastName:       student.LastName,
		MiddleName:     mid,
		FullName:       fullname,
		UniversityID:   student.UniversityID,
		UniversityName: uniName,
		GroupID:        student.GroupID,
		GroupName:      groupName,
		AddedAt:        addedAt,
		Subjects:       subjects,
	}, nil
}

// GetStudentGPA вычисляет средний балл студента на основе оценок в проектах
// GetStudentGPA вычисляет средний балл студента на основе его оценок в проектах
func (s *Service) GetStudentGPA(ctx context.Context, personID int) (*models.StudentGPAResponse, error) {
	// 1. Получаем данные студента (имя)
	st, err := s.GetStudentDetails(ctx, personID)
	if err != nil || st == nil {
		return nil, fmt.Errorf("студент не найден")
	}

	// 2. Получаем все связи студент-проект
	allPS, err := s.client.GetProjectStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить оценки: %w", err)
	}

	var sum float64
	var count int
	for _, ps := range allPS {
		if ps.StudentID == personID && ps.Grade != nil {
			if val, errParse := strconv.ParseFloat(*ps.Grade, 64); errParse == nil {
				sum += val
				count++
			}
		}
	}

	gpa := 0.0
	if count > 0 {
		gpa = sum / float64(count)
	}

	return &models.StudentGPAResponse{
		StudentID: personID,
		FullName:  st.FullName,
		GPA:       gpa,
	}, nil
}
// GetStudentsList возвращает отсортированный список всех студентов с поддержкой фильтрации и поиска
func (s *Service) GetStudentsList(ctx context.Context, sortBy, order string, universityID, groupID int, search string) ([]models.StudentResponse, error) {
	students, err := s.client.GetStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список студентов: %w", err)
	}

	groups, _ := s.client.GetGroups(ctx)
	unis, _ := s.client.GetUniversities(ctx)

	groupMap := make(map[int]string)
	for _, g := range groups {
		groupMap[g.ID] = g.Name
	}
	uniMap := make(map[int]string)
	for _, u := range unis {
		uniMap[u.ID] = u.Name
	}

	var result []models.StudentResponse
	for _, st := range students {
		fullname := st.LastName + " " + st.FirstName
		if st.MiddleName != nil {
			fullname += " " + *st.MiddleName
		}

		uniName := "Unknown"
		if name, ok := uniMap[st.UniversityID]; ok {
			uniName = name
		}

		groupName := "Unknown"
		if name, ok := groupMap[st.GroupID]; ok {
			groupName = name
		}

		addedAt := st.AddedAt
		if len(addedAt) > 10 {
			addedAt = addedAt[:10]
		}

		var subjects []string
		for _, sub := range st.Subjects {
			subjects = append(subjects, sub.Name)
		}

		mid := ""
		if st.MiddleName != nil {
			mid = *st.MiddleName
		}

		// Фильтрация
		if universityID > 0 && st.UniversityID != universityID {
			continue
		}
		if groupID > 0 && st.GroupID != groupID {
			continue
		}
		if search != "" {
			search = strings.ToLower(search)
			fullNameLower := strings.ToLower(fullname)
			if !strings.Contains(fullNameLower, search) {
				continue
			}
		}

		result = append(result, models.StudentResponse{
			ID:             st.ID,
			FirstName:      st.FirstName,
			LastName:       st.LastName,
			MiddleName:     mid,
			FullName:       fullname,
			UniversityID:   st.UniversityID,
			UniversityName: uniName,
			GroupID:        st.GroupID,
			GroupName:      groupName,
			AddedAt:        addedAt,
			Subjects:       subjects,
		})
	}

	// Сортировка
	switch sortBy {
	case "id":
		SortSlices(result, func(s models.StudentResponse) int { return s.ID }, order)
	case "fullName":
		SortSlices(result, func(s models.StudentResponse) string { return s.FullName }, order)
	case "universityName":
		SortSlices(result, func(s models.StudentResponse) string { return s.UniversityName }, order)
	case "groupName":
		SortSlices(result, func(s models.StudentResponse) string { return s.GroupName }, order)
	case "addedAt":
		SortSlices(result, func(s models.StudentResponse) string { return s.AddedAt }, order)
	}

	return result, nil
}

// CreateStudent создает нового студента с предварительной валидацией данных
func (s *Service) CreateStudent(ctx context.Context, lastName, firstName, middleName string, uniID int, uniName string, groupID int, groupName string) (*models.PythonStudent, error) {
	if err := s.validateString(lastName, "Last name"); err != nil {
		return nil, err
	}
	if err := s.validateString(firstName, "First name"); err != nil {
		return nil, err
	}

	// 1. Валидация/Поиск University ID
	if uniID == 0 && uniName != "" {
		// Пробуем найти по имени в кэше
		if cached, ok := s.cache.Get("uni_list_id_asc"); ok {
			unis := cached.([]models.UniversityResponse)
			for _, u := range unis {
				if u.Name == uniName {
					uniID = u.ID
					break
				}
			}
		}
		// Если не нашли в кэше, идем в клиент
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
		return nil, fmt.Errorf("ID или название университета обязательно и должно быть корректным")
	}

	// 2. Валидация/Поиск Group ID
	if groupID == 0 && groupName != "" {
		if cached, ok := s.cache.Get("group_list_id_asc"); ok {
			groups := cached.([]models.GroupResponse)
			for _, g := range groups {
				if g.Name == groupName && (uniName == "" || g.UniversityName == uniName) {
					groupID = g.ID
					break
				}
			}
		}
		if groupID == 0 {
			groups, _ := s.client.GetGroups(ctx)
			for _, g := range groups {
				if g.Name == groupName && g.UniversityID == uniID {
					groupID = g.ID
					break
				}
			}
		}
	}

	if groupID == 0 {
		return nil, fmt.Errorf("ID или название группы обязательно и должно быть корректным")
	}

	// 3. Создаем Student напрямую (включает в себя Person в схеме Python бэкенда)
	student, err := s.client.CreateStudent(ctx, models.PythonStudentInput{
		LastName:     lastName,
		FirstName:    firstName,
		MiddleName:   &middleName,
		UniversityID: uniID,
		GroupID:      groupID,
	})
	if err != nil {
		return nil, fmt.Errorf("не удалось создать студента: %w", err)
	}

	s.cache.Clear()
	return student, nil
}

// UpdateStudent обновляет данные существующего студента
func (s *Service) UpdateStudent(ctx context.Context, id int, in any) (*models.PythonStudent, error) {
	resp, err := s.client.UpdateStudent(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

// DeleteStudent удаляет запись о студенте и очищает кэш
func (s *Service) DeleteStudent(ctx context.Context, id int) error {
	if err := s.client.DeleteStudent(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}
