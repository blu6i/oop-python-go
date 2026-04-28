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

func (a *API) CreateUniversity(ctx context.Context, in models.PythonUniversityInput) (*models.PythonUniversity, error) {
	return Create[models.PythonUniversity](a.client, ctx, "/universities/", in)
}

func (a *API) CreateDepartament(ctx context.Context, in models.PythonDepartamentInput) (*models.PythonDepartament, error) {
	return Create[models.PythonDepartament](a.client, ctx, "/departaments/", in)
}

func (a *API) CreateGroup(ctx context.Context, in models.PythonStudyGroupInput) (*models.PythonStudyGroup, error) {
	return Create[models.PythonStudyGroup](a.client, ctx, "/study-groups/", in)
}

func (a *API) CreateSubject(ctx context.Context, in models.PythonSubjectInput) (*models.PythonSubject, error) {
	return Create[models.PythonSubject](a.client, ctx, "/subjects/", in)
}

func (a *API) CreateTeacher(ctx context.Context, in models.PythonTeacherInput) (*models.PythonTeacher, error) {
	return Create[models.PythonTeacher](a.client, ctx, "/teachers/", in)
}

func (a *API) CreateProject(ctx context.Context, in models.PythonProjectInput) (*models.PythonProject, error) {
	return Create[models.PythonProject](a.client, ctx, "/projects/", in)
}

func (a *API) CreateProjectStudent(ctx context.Context, in models.PythonProjectStudentInput) (*models.PythonProjectStudent, error) {
	return Create[models.PythonProjectStudent](a.client, ctx, "/associations/project-student/", in)
}

// --- Delete Methods ---

func (a *API) DeleteUniversity(ctx context.Context, id int) error {
	return Delete(a.client, ctx, fmt.Sprintf("/universities/%d", id))
}

func (a *API) DeleteStudent(ctx context.Context, id int) error {
	return Delete(a.client, ctx, fmt.Sprintf("/students/%d", id))
}

func (a *API) DeleteTeacher(ctx context.Context, id int) error {
	return Delete(a.client, ctx, fmt.Sprintf("/teachers/%d", id))
}

func (a *API) DeleteProject(ctx context.Context, id int) error {
	return Delete(a.client, ctx, fmt.Sprintf("/projects/%d", id))
}

func (a *API) DeleteDepartament(ctx context.Context, id int) error {
	return Delete(a.client, ctx, fmt.Sprintf("/departaments/%d", id))
}

func (a *API) DeleteGroup(ctx context.Context, id int) error {
	return Delete(a.client, ctx, fmt.Sprintf("/study-groups/%d", id))
}

func (a *API) DeleteSubject(ctx context.Context, id int) error {
	return Delete(a.client, ctx, fmt.Sprintf("/subjects/%d", id))
}

// --- Update Methods ---

func (a *API) UpdateUniversity(ctx context.Context, id int, in any) (*models.PythonUniversity, error) {
	return Update[models.PythonUniversity](a.client, ctx, fmt.Sprintf("/universities/%d", id), in)
}

func (a *API) UpdateStudent(ctx context.Context, id int, in any) (*models.PythonStudent, error) {
	return Update[models.PythonStudent](a.client, ctx, fmt.Sprintf("/students/%d", id), in)
}

func (a *API) UpdateTeacher(ctx context.Context, id int, in any) (*models.PythonTeacher, error) {
	return Update[models.PythonTeacher](a.client, ctx, fmt.Sprintf("/teachers/%d", id), in)
}

func (a *API) UpdateProject(ctx context.Context, id int, in any) (*models.PythonProject, error) {
	return Update[models.PythonProject](a.client, ctx, fmt.Sprintf("/projects/%d", id), in)
}

func (a *API) UpdateDepartament(ctx context.Context, id int, in any) (*models.PythonDepartament, error) {
	return Update[models.PythonDepartament](a.client, ctx, fmt.Sprintf("/departaments/%d", id), in)
}

func (a *API) UpdateGroup(ctx context.Context, id int, in any) (*models.PythonStudyGroup, error) {
	return Update[models.PythonStudyGroup](a.client, ctx, fmt.Sprintf("/study-groups/%d", id), in)
}

func (a *API) UpdateSubject(ctx context.Context, id int, in any) (*models.PythonSubject, error) {
	return Update[models.PythonSubject](a.client, ctx, fmt.Sprintf("/subjects/%d", id), in)
}
