package service

import (
	"context"
	"fmt"
	"strconv"

	"app.services/internal/models"
)

// GetStudentDetails собирает полную DTO для пользователя, комбинируя Persons, Students, Groups, Universities
func (s *Service) GetStudentDetails(ctx context.Context, personID int) (*models.StudentResponse, error) {
	// 1. Получаем роль студента
	var students []models.PythonStudent
	students, err := s.client.GetStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch students: %w", err)
	}
	var student *models.PythonStudent
	for _, st := range students {
		if st.PersonID == personID {
			student = &st
			break
		}
	}
	if student == nil {
		return nil, nil // Not a student or doesn't exist
	}

	// 2. Анкета Person
	person, err := s.client.GetPerson(ctx, personID)
	if err != nil || person == nil {
		return nil, fmt.Errorf("fetch person: %w", err)
	}

	fullname := person.LastName + " " + person.FirstName
	if person.MiddleName != nil {
		fullname += " " + *person.MiddleName
	}

	// 3. Университет
	uni, err := s.client.GetUniversity(ctx, person.UniversityID)
	uniName := "Unknown"
	if uni != nil {
		uniName = uni.Name
	}

	// 4. Группа
	groups, _ := s.client.GetGroups(ctx)
	groupName := "Unknown"
	for _, g := range groups {
		if g.ID == student.StudyGroupID {
			groupName = g.Name
			break
		}
	}

	// Предметы и прочее будем доставать потом

	res := &models.StudentResponse{
		ID:             personID,
		FullName:       fullname,
		UniversityName: uniName,
		GroupName:      groupName,
		AddedAt:        person.AddedAt.Format("2006-01-02"),
	}
	return res, nil
}

// GetStudentGPA вычисляет средний балл по списку ProjectStudents
func (s *Service) GetStudentGPA(ctx context.Context, personID int) (*models.StudentGPAResponse, error) {
	ps, err := s.client.GetProjectStudents(ctx)
	if err != nil {
		return nil, err
	}

	var sum float64
	var count float64
	for _, assoc := range ps {
		if assoc.StudentID == personID && assoc.Grade != nil {
			// Допустим, оценка конвертируется к float
			if val, errParse := strconv.ParseFloat(*assoc.Grade, 64); errParse == nil {
				sum += val
				count++
			}
		}
	}

	gpa := 0.0
	if count > 0 {
		gpa = sum / count
	}

	person, _ := s.client.GetPerson(ctx, personID)
	name := "Unknown"
	if person != nil {
		name = person.LastName + " " + person.FirstName
	}

	return &models.StudentGPAResponse{
		StudentID: personID,
		FullName:  name,
		GPA:       gpa,
	}, nil
}
