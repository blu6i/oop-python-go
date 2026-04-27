package service

import (
	"context"
	"fmt"

	"app.services/internal/models"
)

func (s *Service) GetTeachersList(ctx context.Context, sortBy, order string) ([]models.TeacherResponse, error) {
	teachers, err := s.client.GetTeachers(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch teachers: %w", err)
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

		result = append(result, models.TeacherResponse{
			ID:              t.ID,
			FullName:        fullname,
			UniversityName:  uniName,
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
func (s *Service) GetTeacherDetails(ctx context.Context, personID int) (*models.TeacherResponse, error) {
	teachers, err := s.client.GetTeachers(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch teachers: %w", err)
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

	return &models.TeacherResponse{
		ID:              personID,
		FullName:        fullname,
		UniversityName:  uniName,
		DepartamentName: deptName,
		Projects:        projects,
		Subjects:        subs,
	}, nil
}
