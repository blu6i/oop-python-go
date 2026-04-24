package service

import (
	"context"
	"fmt"

	"app.services/internal/models"
)

func (s *Service) GetGroupsList(ctx context.Context) ([]models.GroupResponse, error) {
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
		result = append(result, models.GroupResponse{
			ID:             g.ID,
			Name:           g.Name,
			UniversityName: uniName,
		})
	}
	return result, nil
}

func (s *Service) GetGroupDetails(ctx context.Context, id int) (*models.GroupResponse, error) {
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
	allPersons, _ := s.client.GetPersons(ctx)

	personMap := make(map[int]models.PythonPerson)
	for _, p := range allPersons {
		personMap[p.ID] = p
	}

	var students []models.NestedItem
	for _, st := range allStudents {
		if st.StudyGroupID == id {
			name := "Unknown"
			if p, ok := personMap[st.PersonID]; ok {
				name = p.LastName + " " + p.FirstName
			}
			students = append(students, models.NestedItem{
				ID:   st.PersonID,
				Name: name,
			})
		}
	}

	return &models.GroupResponse{
		ID:             targetGroup.ID,
		Name:           targetGroup.Name,
		UniversityName: uniName,
		Students:       students,
	}, nil
}
