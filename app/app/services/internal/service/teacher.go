package service

import (
	"context"
	"fmt"
	"strings"

	"app.services/internal/models"
)

// GetTeachersList возвращает отсортированный список всех преподавателей с поддержкой фильтрации и поиска
func (s *Service) GetTeachersList(ctx context.Context, sortBy, order string, universityID, departmentID int, search string) ([]models.TeacherResponse, error) {
	teachers, err := s.client.GetTeachers(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список преподавателей: %w", err)
	}

	depts, _ := s.client.GetDepartaments(ctx)
	unis, _ := s.client.GetUniversities(ctx)

	deptMap := make(map[int]string)
	for _, d := range depts {
		deptMap[d.ID] = d.Name
	}
	uniMap := make(map[int]string)
	for _, u := range unis {
		uniMap[u.ID] = u.Name
	}

	var result []models.TeacherResponse
	for _, t := range teachers {
		fullname := t.LastName + " " + t.FirstName

		deptName := "Unknown"
		if name, ok := deptMap[t.DepartamentID]; ok {
			deptName = name
		}

		uniName := "Unknown"
		if name, ok := uniMap[t.UniversityID]; ok {
			uniName = name
		}

		var subs []string
		for _, s := range t.Subjects {
			subs = append(subs, s.Name)
		}

		mid := ""
		if t.MiddleName != nil {
			mid = *t.MiddleName
		}

		// Фильтрация
		if universityID > 0 && t.UniversityID != universityID {
			continue
		}
		if departmentID > 0 && t.DepartamentID != departmentID {
			continue
		}
		if search != "" {
			search = strings.ToLower(search)
			if !strings.Contains(strings.ToLower(fullname), search) {
				continue
			}
		}

		result = append(result, models.TeacherResponse{
			ID:              t.ID,
			FirstName:       t.FirstName,
			LastName:        t.LastName,
			MiddleName:      mid,
			FullName:        fullname,
			UniversityID:    t.UniversityID,
			UniversityName:  uniName,
			DepartamentID:   t.DepartamentID,
			DepartamentName: deptName,
			Subjects:        subs,
		})
	}

	// Сортировка
	switch sortBy {
	case "id":
		SortSlices(result, func(t models.TeacherResponse) int { return t.ID }, order)
	case "fullName":
		SortSlices(result, func(t models.TeacherResponse) string { return t.FullName }, order)
	case "universityName":
		SortSlices(result, func(t models.TeacherResponse) string { return t.UniversityName }, order)
	case "departmentName":
		SortSlices(result, func(t models.TeacherResponse) string { return t.DepartamentName }, order)
	}

	return result, nil
}

// GetTeacherDetails возвращает детальную информацию о преподавателе по ID, включая проекты и кафедру
func (s *Service) GetTeacherDetails(ctx context.Context, personID int) (*models.TeacherResponse, error) {
	teachers, err := s.client.GetTeachers(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список преподавателей: %w", err)
	}

	var teacher *models.PythonTeacher
	for _, t := range teachers {
		if t.ID == personID {
			teacher = &t
			break
		}
	}
	if teacher == nil {
		return nil, nil
	}

	fullname := teacher.LastName + " " + teacher.FirstName
	if teacher.MiddleName != nil {
		fullname += " " + *teacher.MiddleName
	}

	// 2. Университет
	uni, _ := s.client.GetUniversity(ctx, teacher.UniversityID)
	uniName := "Unknown"
	if uni != nil {
		uniName = uni.Name
	}

	// 3. Кафедра
	depts, _ := s.client.GetDepartaments(ctx)
	deptName := "Unknown"
	for _, d := range depts {
		if d.ID == teacher.DepartamentID {
			deptName = d.Name
			break
		}
	}

	// 4. Проекты, которыми руководит (OwnerID == personID)
	allProjects, _ := s.client.GetProjects(ctx)
	var projects []models.NestedItem
	for _, p := range allProjects {
		if p.OwnerID == personID {
			projects = append(projects, models.NestedItem{
				ID:   p.ID,
				Name: p.Title,
			})
		}
	}

	var subs []string
	for _, s := range teacher.Subjects {
		subs = append(subs, s.Name)
	}

	mid := ""
	if teacher.MiddleName != nil {
		mid = *teacher.MiddleName
	}

	return &models.TeacherResponse{
		ID:              personID,
		FirstName:       teacher.FirstName,
		LastName:        teacher.LastName,
		MiddleName:      mid,
		FullName:        fullname,
		UniversityID:    teacher.UniversityID,
		UniversityName:  uniName,
		DepartamentID:   teacher.DepartamentID,
		DepartamentName: deptName,
		Projects:        projects,
		Subjects:        subs,
	}, nil
}

// CreateTeacher создает нового преподавателя с предварительной валидацией данных
func (s *Service) CreateTeacher(ctx context.Context, lastName, firstName, middleName string, uniID int, uniName string, deptID int, deptName string) (*models.PythonTeacher, error) {
	if err := s.validateString(lastName, "Last name"); err != nil {
		return nil, err
	}
	if err := s.validateString(firstName, "First name"); err != nil {
		return nil, err
	}

	// 1. Валидация University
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
		return nil, fmt.Errorf("университет обязателен для заполнения")
	}

	// 2. Валидация Department
	if deptID == 0 && deptName != "" {
		if cached, ok := s.cache.Get("dept_list_id_asc"); ok {
			depts := cached.([]models.DepartamentResponse)
			for _, d := range depts {
				if d.Name == deptName && (uniName == "" || d.UniversityName == uniName) {
					deptID = d.ID
					break
				}
			}
		}
		if deptID == 0 {
			depts, _ := s.client.GetDepartaments(ctx)
			for _, d := range depts {
				if d.Name == deptName && d.UniversityID == uniID {
					deptID = d.ID
					break
				}
			}
		}
	}
	if deptID == 0 {
		return nil, fmt.Errorf("кафедра обязательна для заполнения")
	}

	// 3. Create Teacher directly (includes Person in Python backend)
	teacher, err := s.client.CreateTeacher(ctx, models.PythonTeacherInput{
		LastName:      lastName,
		FirstName:     firstName,
		MiddleName:    &middleName,
		UniversityID:  uniID,
		DepartamentID: deptID,
	})
	if err != nil {
		return nil, fmt.Errorf("не удалось создать преподавателя: %w", err)
	}

	s.cache.Clear()
	return teacher, nil
}

// UpdateTeacher обновляет данные существующего преподавателя
func (s *Service) UpdateTeacher(ctx context.Context, id int, in any) (*models.PythonTeacher, error) {
	resp, err := s.client.UpdateTeacher(ctx, id, in)
	if err != nil {
		return nil, err
	}
	s.cache.Clear()
	return resp, nil
}

// DeleteTeacher удаляет запись о преподавателе и очищает кэш
func (s *Service) DeleteTeacher(ctx context.Context, id int) error {
	if err := s.client.DeleteTeacher(ctx, id); err != nil {
		return err
	}
	s.cache.Clear()
	return nil
}
