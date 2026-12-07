package usecases

import (
	"context"
	"errors"
	"testing"

	"AlsaMedic-Api/src/features/suppliers/application/dtos/request"
	"AlsaMedic-Api/src/features/suppliers/domain"
	"AlsaMedic-Api/src/features/suppliers/domain/entities"
)

type fakeRepository struct {
	saved   *entities.Supplier
	updated *entities.Supplier
	err     error
}

func (f *fakeRepository) Save(_ context.Context, supplier *entities.Supplier) error {
	f.saved = supplier
	supplier.ID = "cli-id"
	supplier.Number = 1
	supplier.Code = "PRV-001"
	return f.err
}

func (f *fakeRepository) Update(_ context.Context, supplier *entities.Supplier) error {
	f.updated = supplier
	return f.err
}

func (f *fakeRepository) Delete(context.Context, string) error { return f.err }

func (f *fakeRepository) FindByID(context.Context, string) (*entities.Supplier, error) {
	return nil, f.err
}

func (f *fakeRepository) FindAll(context.Context) ([]entities.Supplier, error) {
	return nil, f.err
}

func ptr(value string) *string { return &value }

func TestCreateSupplierNormalizesFields(t *testing.T) {
	repo := &fakeRepository{}
	uc := NewCreateSupplierUseCase(repo)

	result, err := uc.Execute(context.Background(), request.CreateSupplierRequest{
		Name:    "  Distribuidora Médica del Sur  ",
		Phone:   ptr("   "),
		Email:   ptr(" ventas@dms.mx "),
		RFC:     ptr("abc123456xy1"),
		Address: ptr(""),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.saved.Name != "Distribuidora Médica del Sur" {
		t.Errorf("name = %q", repo.saved.Name)
	}
	if repo.saved.Phone != nil || repo.saved.Address != nil {
		t.Error("blank optional fields must be stored as nil")
	}
	if repo.saved.Email == nil || *repo.saved.Email != "ventas@dms.mx" {
		t.Errorf("email = %v", repo.saved.Email)
	}
	if repo.saved.RFC == nil || *repo.saved.RFC != "ABC123456XY1" {
		t.Errorf("rfc = %v", repo.saved.RFC)
	}
	if result.ID != "cli-id" || result.Number != 1 || result.Code != "PRV-001" {
		t.Errorf("response = %+v", result)
	}
}

func TestCreateSupplierValidation(t *testing.T) {
	cases := []struct {
		name string
		req  request.CreateSupplierRequest
		want error
	}{
		{"nombre vacío", request.CreateSupplierRequest{Name: "   "}, ErrNameRequired},
		{"correo inválido", request.CreateSupplierRequest{Name: "A", Email: ptr("no-es-correo")}, ErrInvalidEmail},
		{"rfc inválido", request.CreateSupplierRequest{Name: "A", RFC: ptr("123")}, ErrInvalidRFC},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			_, err := NewCreateSupplierUseCase(repo).Execute(context.Background(), tc.req)

			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.saved != nil {
				t.Error("must not save an invalid supplier")
			}
		})
	}
}

func TestUpdateSupplierSetsIDAndValidates(t *testing.T) {
	repo := &fakeRepository{}
	uc := NewUpdateSupplierUseCase(repo)

	if _, err := uc.Execute(context.Background(), "abc", request.UpdateSupplierRequest{Name: "Nuevo"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated.ID != "abc" || repo.updated.Name != "Nuevo" {
		t.Errorf("updated = %+v", repo.updated)
	}

	_, err := uc.Execute(context.Background(), "abc", request.UpdateSupplierRequest{Name: ""})
	if !errors.Is(err, ErrNameRequired) {
		t.Errorf("err = %v, want ErrNameRequired", err)
	}
}

func TestDeleteSupplierPropagatesDomainErrors(t *testing.T) {
	for _, want := range []error{domain.ErrSupplierNotFound, domain.ErrSupplierInUse} {
		repo := &fakeRepository{err: want}
		if err := NewDeleteSupplierUseCase(repo).Execute(context.Background(), "x"); !errors.Is(err, want) {
			t.Errorf("err = %v, want %v", err, want)
		}
	}
}
