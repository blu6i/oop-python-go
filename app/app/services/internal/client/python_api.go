package client

import (
	"context"
	"fmt"

	"app.services/internal/models"
)

type API struct {
	client *PythonClient
}

func NewAPI(baseURL string) *API {
	return &API{
		client: NewPythonClient(baseURL),
	}
}

// --- Universities ---

func (a *API) GetUniversities(ctx context.Context) ([]models.PythonUniversity, error) {
	return FetchAll[models.PythonUniversity](a.client, ctx, "/universities/")
}

func (a *API) GetUniversity(ctx context.Context, id int) (*models.PythonUniversity, error) {
	return FetchOne[models.PythonUniversity](a.client, ctx, fmt.Sprintf("/universities/%d", id))
}

// --- Departaments ---

func (a *API) GetDepartaments(ctx context.Context) ([]models.PythonDepartament, error) {
	return FetchAll[models.PythonDepartament](a.client, ctx, "/departaments/")
}

// --- Groups ---

func (a *API) GetGroups(ctx context.Context) ([]models.PythonStudyGroup, error) {
	return FetchAll[models.PythonStudyGroup](a.client, ctx, "/study-groups/")
}

// --- Subjects ---

func (a *API) GetSubjects(ctx context.Context) ([]models.PythonSubject, error) {
	return FetchAll[models.PythonSubject](a.client, ctx, "/subjects/")
}

// --- Persons / Students / Teachers ---

func (a *API) GetPersons(ctx context.Context) ([]models.PythonPerson, error) {
	return FetchAll[models.PythonPerson](a.client, ctx, "/persons/")
}

func (a *API) GetPerson(ctx context.Context, id int) (*models.PythonPerson, error) {
	return FetchOne[models.PythonPerson](a.client, ctx, fmt.Sprintf("/persons/%d", id))
}

func (a *API) GetStudents(ctx context.Context) ([]models.PythonStudent, error) {
	return FetchAll[models.PythonStudent](a.client, ctx, "/students/")
}

func (a *API) GetTeachers(ctx context.Context) ([]models.PythonTeacher, error) {
	return FetchAll[models.PythonTeacher](a.client, ctx, "/teachers/")
}

// --- Projects ---

func (a *API) GetProjects(ctx context.Context) ([]models.PythonProject, error) {
	return FetchAll[models.PythonProject](a.client, ctx, "/projects/")
}

func (a *API) GetProject(ctx context.Context, id int) (*models.PythonProject, error) {
	return FetchOne[models.PythonProject](a.client, ctx, fmt.Sprintf("/projects/%d", id))
}

// --- Associations ---

func (a *API) GetProjectStudents(ctx context.Context) ([]models.PythonProjectStudent, error) {
	return FetchAll[models.PythonProjectStudent](a.client, ctx, "/associations/project-student")
}

func (a *API) GetStudentSubjects(ctx context.Context) ([]any, error) { // Временно any, так как возвращает сырые двойные ключи
	return FetchAll[any](a.client, ctx, "/associations/student-subject")
}

// Пример Create запроса для Person
func (a *API) CreatePerson(ctx context.Context, in models.PythonPersonInput) (*models.PythonPerson, error) {
	return Create[models.PythonPerson](a.client, ctx, "/persons/", in)
}

// Пример Create запроса для Student
func (a *API) CreateStudent(ctx context.Context, in models.PythonStudentInput) (*models.PythonStudent, error) {
	return Create[models.PythonStudent](a.client, ctx, "/students/", in)
}
