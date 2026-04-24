package service

import (
	"context"
	"fmt"

	"app.services/internal/models"
)

func (s *Service) GetTeachersList(ctx context.Context) ([]models.TeacherResponse, error) {
	teachers, err := s.client.GetTeachers(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch teachers: %w", err)
	}

	persons, _ := s.client.GetPersons(ctx)
	depts, _ := s.client.GetDepartaments(ctx)
	unis, _ := s.client.GetUniversities(ctx)

	personMap := make(map[int]models.PythonPerson)
	for _, p := range persons {
		personMap[p.ID] = p
	}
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
		person := personMap[t.PersonID]
		fullname := person.LastName + " " + person.FirstName

		deptName := "Unknown"
		if name, ok := deptMap[t.DepartamentID]; ok {
			deptName = name
		}

		uniName := "Unknown"
		if name, ok := uniMap[person.UniversityID]; ok {
			uniName = name
		}

		result = append(result, models.TeacherResponse{
			ID:              t.PersonID,
			FullName:        fullname,
			UniversityName:  uniName,
			DepartamentName: deptName,
		})
	}
	return result, nil
}
