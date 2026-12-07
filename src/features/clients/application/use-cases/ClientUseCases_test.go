package usecases

import (
	"context"
	"errors"
	"testing"

	"AlsaMedic-Api/src/features/clients/application/dtos/request"
	"AlsaMedic-Api/src/features/clients/domain"
	"AlsaMedic-Api/src/features/clients/domain/entities"
)

type fakeRepository struct {
	saved   *entities.Client
	updated *entities.Client
	err     error
}

func (f *fakeRepository) Save(_ context.Context, client *entities.Client) error {
	f.saved = client
	client.ID = "cli-id"
	client.Number = 1
	return f.err
}

func (f *fakeRepository) Update(_ context.Context, client *entities.Client) error {
	f.updated = client
	return f.err
}

func (f *fakeRepository) Delete(context.Context, string) error { return f.err }

func (f *fakeRepository) FindByID(context.Context, string) (*entities.Client, error) {
	return nil, f.err
}

func (f *fakeRepository) FindAll(context.Context) ([]entities.Client, error) {
	return nil, f.err
}

func ptr(value string) *string { return &value }

func TestCreateClientNormalizesFields(t *testing.T) {
	repo := &fakeRepository{}
	uc := NewCreateClientUseCase(repo)

	result, err := uc.Execute(context.Background(), request.CreateClientRequest{
		Name:    "  Clínica San Rafael  ",
		Phone:   ptr("   "),
		Email:   ptr(" contacto@clinica.mx "),
		RFC:     ptr("abc123456xy1"),
		Address: ptr(""),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.saved.Name != "Clínica San Rafael" {
		t.Errorf("name = %q", repo.saved.Name)
	}
	if repo.saved.Phone != nil || repo.saved.Address != nil {
		t.Error("blank optional fields must be stored as nil")
	}
	if repo.saved.Email == nil || *repo.saved.Email != "contacto@clinica.mx" {
		t.Errorf("email = %v", repo.saved.Email)
	}
	if repo.saved.RFC == nil || *repo.saved.RFC != "ABC123456XY1" {
		t.Errorf("rfc = %v", repo.saved.RFC)
	}
	if result.ID != "cli-id" || result.Number != 1 {
		t.Errorf("response = %+v", result)
	}
}

func TestCreateClientValidation(t *testing.T) {
	cases := []struct {
		name string
		req  request.CreateClientRequest
		want error
	}{
		{"nombre vacío", request.CreateClientRequest{Name: "   "}, ErrNameRequired},
		{"correo inválido", request.CreateClientRequest{Name: "A", Email: ptr("no-es-correo")}, ErrInvalidEmail},
		{"rfc inválido", request.CreateClientRequest{Name: "A", RFC: ptr("123")}, ErrInvalidRFC},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			_, err := NewCreateClientUseCase(repo).Execute(context.Background(), tc.req)

			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.saved != nil {
				t.Error("must not save an invalid client")
			}
		})
	}
}

func TestUpdateClientSetsIDAndValidates(t *testing.T) {
	repo := &fakeRepository{}
	uc := NewUpdateClientUseCase(repo)

	if _, err := uc.Execute(context.Background(), "abc", request.UpdateClientRequest{Name: "Nuevo"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated.ID != "abc" || repo.updated.Name != "Nuevo" {
		t.Errorf("updated = %+v", repo.updated)
	}

	_, err := uc.Execute(context.Background(), "abc", request.UpdateClientRequest{Name: ""})
	if !errors.Is(err, ErrNameRequired) {
		t.Errorf("err = %v, want ErrNameRequired", err)
	}
}

func TestDeleteClientPropagatesDomainErrors(t *testing.T) {
	for _, want := range []error{domain.ErrClientNotFound, domain.ErrClientInUse} {
		repo := &fakeRepository{err: want}
		if err := NewDeleteClientUseCase(repo).Execute(context.Background(), "x"); !errors.Is(err, want) {
			t.Errorf("err = %v, want %v", err, want)
		}
	}
}
