package service

import (
	"context"
	"fmt"
	"strconv"

	"app.services/internal/models"
)

// GetStudentDetails собирает полную DTO для пользователя, комбинируя Persons, Students, Groups, Universities
func (s *Service) GetStudentDetails(ctx context.Context, personID int) (*models.StudentResponse, error) {
	// 1. Получаем список студентов (вместе с данными о человеке)
	students, err := s.client.GetStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch students: %w", err)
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

	return &models.StudentResponse{
		ID:             personID,
		FullName:       fullname,
		UniversityName: uniName,
		GroupName:      groupName,
		AddedAt:        addedAt,
		Subjects:       subjects,
	}, nil
}

// GetStudentGPA вычисляет средний балл студента на основе оценок в проектах
func (s *Service) GetStudentGPA(ctx context.Context, personID int) (*models.StudentGPAResponse, error) {
	// 1. Получаем данные студента (имя)
	st, err := s.GetStudentDetails(ctx, personID)
	if err != nil || st == nil {
		return nil, fmt.Errorf("student not found")
	}

	// 2. Получаем все связи студент-проект
	allPS, err := s.client.GetProjectStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch grades: %w", err)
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
func (s *Service) GetStudentsList(ctx context.Context, sortBy, order string) ([]models.StudentResponse, error) {
	students, err := s.client.GetStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch students: %w", err)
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

		result = append(result, models.StudentResponse{
			ID:             st.ID,
			FullName:       fullname,
			UniversityName: uniName,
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
