package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"AlsaMedic-Api/src/features/projects/application/dtos/request"
	"AlsaMedic-Api/src/features/projects/domain"
	"AlsaMedic-Api/src/features/projects/domain/entities"
)

type fakeRepository struct {
	saved   *entities.Project
	updated *entities.Project
	err     error
}

func (f *fakeRepository) Save(_ context.Context, project *entities.Project) error {
	f.saved = project
	project.ID = "pro-id"
	project.Number = 1
	return f.err
}

func (f *fakeRepository) Update(_ context.Context, project *entities.Project) error {
	f.updated = project
	return f.err
}

func (f *fakeRepository) Delete(context.Context, string) error { return f.err }

func (f *fakeRepository) FindByID(context.Context, string) (*entities.Project, error) {
	return nil, f.err
}

func (f *fakeRepository) FindAll(context.Context) ([]entities.Project, error) {
	return nil, f.err
}

func ptr[T any](value T) *T { return &value }

func validRequest() request.CreateProjectRequest {
	return request.CreateProjectRequest{Name: "Campaña Norte", Kind: "Servicios"}
}

func TestCreateProjectAppliesDefaultsAndNormalizes(t *testing.T) {
	repo := &fakeRepository{}
	req := validRequest()
	req.Name = "  Campaña Norte  "
	req.IncomeGoal = ptr(1500.456)
	req.StartDate = ptr("2026-01-10")
	req.TargetDate = ptr("2026-03-01")
	req.Notes = ptr("   ")

	result, err := NewCreateProjectUseCase(repo).Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.saved.Name != "Campaña Norte" {
		t.Errorf("name = %q", repo.saved.Name)
	}
	if repo.saved.Status != "Activo" {
		t.Errorf("status = %q, want Activo por defecto", repo.saved.Status)
	}
	if repo.saved.IncomeGoal != 1500.46 {
		t.Errorf("income goal = %v, want 1500.46", repo.saved.IncomeGoal)
	}
	if repo.saved.Notes != nil {
		t.Error("blank notes must be stored as nil")
	}
	want := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	if !repo.saved.StartDate.Equal(want) {
		t.Errorf("start date = %v", repo.saved.StartDate)
	}
	if result.ID != "pro-id" || result.StartDate == nil || *result.StartDate != "2026-01-10" {
		t.Errorf("response = %+v", result)
	}
}

func TestCreateProjectValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*request.CreateProjectRequest)
		want   error
	}{
		{"nombre vacío", func(r *request.CreateProjectRequest) { r.Name = "  " }, ErrNameRequired},
		{"sin clasificación", func(r *request.CreateProjectRequest) { r.Kind = "" }, ErrInvalidKind},
		{"clasificación inválida", func(r *request.CreateProjectRequest) { r.Kind = "Otro" }, ErrInvalidKind},
		{"estado inválido", func(r *request.CreateProjectRequest) { r.Status = "Hecho" }, ErrInvalidStatus},
		{"meta negativa", func(r *request.CreateProjectRequest) { r.IncomeGoal = ptr(-1.0) }, ErrInvalidIncomeGoal},
		{"fecha inválida", func(r *request.CreateProjectRequest) { r.StartDate = ptr("10/01/2026") }, ErrInvalidDate},
		{"objetivo antes del inicio", func(r *request.CreateProjectRequest) {
			r.StartDate = ptr("2026-03-01")
			r.TargetDate = ptr("2026-01-01")
		}, ErrTargetBeforeStart},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			req := validRequest()
			tc.mutate(&req)

			_, err := NewCreateProjectUseCase(repo).Execute(context.Background(), req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.saved != nil {
				t.Error("must not save an invalid project")
			}
		})
	}
}

func TestUpdateProjectSetsIDAndValidates(t *testing.T) {
	repo := &fakeRepository{}
	uc := NewUpdateProjectUseCase(repo)

	req := request.UpdateProjectRequest{Name: "Nuevo", Kind: "Productos", Status: "Pausado"}
	if _, err := uc.Execute(context.Background(), "abc", req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated.ID != "abc" || repo.updated.Status != "Pausado" {
		t.Errorf("updated = %+v", repo.updated)
	}

	_, err := uc.Execute(context.Background(), "abc", request.UpdateProjectRequest{Name: "x", Kind: "Otro"})
	if !errors.Is(err, ErrInvalidKind) {
		t.Errorf("err = %v, want ErrInvalidKind", err)
	}
}

func TestProjectRepositoryErrorsPropagate(t *testing.T) {
	for _, want := range []error{domain.ErrProjectNameTaken, domain.ErrProjectClientNotFound} {
		repo := &fakeRepository{err: want}
		_, err := NewCreateProjectUseCase(repo).Execute(context.Background(), validRequest())
		if !errors.Is(err, want) {
			t.Errorf("err = %v, want %v", err, want)
		}
	}

	repo := &fakeRepository{err: domain.ErrProjectNotFound}
	if err := NewDeleteProjectUseCase(repo).Execute(context.Background(), "x"); !errors.Is(err, domain.ErrProjectNotFound) {
		t.Errorf("delete err = %v", err)
	}
}
