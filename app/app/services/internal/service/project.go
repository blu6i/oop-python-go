package service

import (
	"context"
	"fmt"
	"strconv"

	"app.services/internal/models"
)

func (s *Service) GetProjectsList(ctx context.Context) ([]models.ProjectResponse, error) {
	projects, err := s.client.GetProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch projects: %w", err)
	}

	persons, _ := s.client.GetPersons(ctx)
	personMap := make(map[int]string)
	for _, p := range persons {
		personMap[p.ID] = p.LastName + " " + p.FirstName
	}

	var result []models.ProjectResponse
	for _, p := range projects {
		ownerName := "Unknown"
		if name, ok := personMap[p.OwnerID]; ok {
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

		result = append(result, models.ProjectResponse{
			ID:          p.ID,
			Title:       p.Title,
			Description: desc,
			Status:      p.Status,
			OwnerName:   ownerName,
			Deadline:    dl,
		})
	}
	return result, nil
}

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
