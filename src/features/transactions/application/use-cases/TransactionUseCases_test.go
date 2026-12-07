package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"AlsaMedic-Api/src/features/transactions/application/dtos/request"
	"AlsaMedic-Api/src/features/transactions/domain"
	"AlsaMedic-Api/src/features/transactions/domain/entities"
)

type fakeRepository struct {
	categories map[string]entities.Category
	stored     *entities.Transaction
	saved      *entities.Transaction
	updated    *entities.Transaction
	deleted    string
	filters    entities.Filters
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{categories: map[string]entities.Category{
		"Ingreso/Anticipo":         {Type: "Ingreso", Name: "Anticipo"},
		"Egreso/Renta":             {Type: "Egreso", Name: "Renta"},
		"Ingreso/Crédito recibido": {Type: "Ingreso", Name: "Crédito recibido", IsSystem: true},
	}}
}

func (f *fakeRepository) Save(_ context.Context, t *entities.Transaction) error {
	f.saved = t
	t.ID, t.Number, t.Folio = "tx-1", 1, "MOV-0001"
	return nil
}

func (f *fakeRepository) Update(_ context.Context, t *entities.Transaction) error {
	f.updated = t
	return nil
}

func (f *fakeRepository) Delete(_ context.Context, id string) error {
	f.deleted = id
	return nil
}

func (f *fakeRepository) FindByID(context.Context, string) (*entities.Transaction, error) {
	if f.stored == nil {
		return nil, domain.ErrTransactionNotFound
	}
	return f.stored, nil
}

func (f *fakeRepository) FindAll(_ context.Context, filters entities.Filters) ([]entities.Transaction, error) {
	f.filters = filters
	return nil, nil
}

func (f *fakeRepository) FindCategory(_ context.Context, kind string, name string) (*entities.Category, error) {
	category, ok := f.categories[kind+"/"+name]
	if !ok {
		return nil, domain.ErrCategoryNotFound
	}
	return &category, nil
}

func (f *fakeRepository) FindCategories(context.Context) ([]entities.Category, error) {
	return nil, nil
}

func ptr[T any](v T) *T { return &v }

func validCreate() request.CreateTransactionRequest {
	return request.CreateTransactionRequest{Type: "Egreso", Amount: 1200.456, Date: "2026-12-01", Category: "Renta"}
}

func TestCreateTransaction(t *testing.T) {
	repo := newFakeRepository()
	req := validCreate()
	req.Concept = ptr("  Renta de diciembre ")
	req.ProjectID = ptr(" ")

	result, err := NewCreateTransactionUseCase(repo).Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.saved.Amount != 1200.46 || repo.saved.Concept != "Renta de diciembre" || repo.saved.ProjectID != nil {
		t.Errorf("saved = %+v", repo.saved)
	}
	if result.Folio != "MOV-0001" || result.Automatic {
		t.Errorf("result = %+v", result)
	}
}

func TestCreateTransactionConceptDefaultsToCategory(t *testing.T) {
	repo := newFakeRepository()
	if _, err := NewCreateTransactionUseCase(repo).Execute(context.Background(), validCreate()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.saved.Concept != "Renta" {
		t.Errorf("concept = %q, want Renta", repo.saved.Concept)
	}
}

func TestCreateTransactionValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*request.CreateTransactionRequest)
		want   error
	}{
		{"tipo inválido", func(r *request.CreateTransactionRequest) { r.Type = "Otro" }, ErrInvalidType},
		{"monto cero", func(r *request.CreateTransactionRequest) { r.Amount = 0 }, ErrInvalidAmount},
		{"monto bajo un centavo", func(r *request.CreateTransactionRequest) { r.Amount = 0.004 }, ErrInvalidAmount},
		{"monto negativo", func(r *request.CreateTransactionRequest) { r.Amount = -1 }, ErrInvalidAmount},
		{"sin fecha", func(r *request.CreateTransactionRequest) { r.Date = "" }, ErrInvalidDate},
		{"fecha inválida", func(r *request.CreateTransactionRequest) { r.Date = "01/12/2026" }, ErrInvalidDate},
		{"sin categoría", func(r *request.CreateTransactionRequest) { r.Category = " " }, ErrCategoryNeeded},
		{"categoría de otro tipo", func(r *request.CreateTransactionRequest) { r.Category = "Anticipo" }, ErrInvalidCategory},
		{"categoría del sistema", func(r *request.CreateTransactionRequest) { r.Type, r.Category = "Ingreso", "Crédito recibido" }, ErrSystemCategory},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newFakeRepository()
			req := validCreate()
			tc.mutate(&req)

			_, err := NewCreateTransactionUseCase(repo).Execute(context.Background(), req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.saved != nil {
				t.Error("must not save an invalid transaction")
			}
		})
	}
}

func TestUpdateTransaction(t *testing.T) {
	repo := newFakeRepository()
	repo.stored = &entities.Transaction{ID: "tx-9", Automatic: false}

	_, err := NewUpdateTransactionUseCase(repo).Execute(context.Background(), "tx-9", request.UpdateTransactionRequest(validCreate()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated.ID != "tx-9" {
		t.Errorf("updated = %+v", repo.updated)
	}
}

func TestUpdateAndDeleteRejectAutomatic(t *testing.T) {
	repo := newFakeRepository()
	repo.stored = &entities.Transaction{ID: "tx-9", Automatic: true}

	_, err := NewUpdateTransactionUseCase(repo).Execute(context.Background(), "tx-9", request.UpdateTransactionRequest(validCreate()))
	if !errors.Is(err, domain.ErrAutomaticLocked) || repo.updated != nil {
		t.Errorf("update err = %v, updated = %v", err, repo.updated)
	}

	err = NewDeleteTransactionUseCase(repo).Execute(context.Background(), "tx-9")
	if !errors.Is(err, domain.ErrAutomaticLocked) || repo.deleted != "" {
		t.Errorf("delete err = %v, deleted = %q", err, repo.deleted)
	}
}

func TestUpdateAndDeleteNotFound(t *testing.T) {
	repo := newFakeRepository()

	if _, err := NewUpdateTransactionUseCase(repo).Execute(context.Background(), "x", request.UpdateTransactionRequest(validCreate())); !errors.Is(err, domain.ErrTransactionNotFound) {
		t.Errorf("update err = %v", err)
	}
	if err := NewDeleteTransactionUseCase(repo).Execute(context.Background(), "x"); !errors.Is(err, domain.ErrTransactionNotFound) {
		t.Errorf("delete err = %v", err)
	}
}

func TestDeleteManual(t *testing.T) {
	repo := newFakeRepository()
	repo.stored = &entities.Transaction{ID: "tx-9"}

	if err := NewDeleteTransactionUseCase(repo).Execute(context.Background(), "tx-9"); err != nil || repo.deleted != "tx-9" {
		t.Errorf("err = %v, deleted = %q", err, repo.deleted)
	}
}

func TestListTransactionsFilters(t *testing.T) {
	repo := newFakeRepository()
	_, err := NewListTransactionsUseCase(repo).Execute(context.Background(), request.ListTransactionsQuery{
		Type: "Egreso", Category: " Renta ", ProjectID: "p-1", DateFrom: "2026-12-01", DateTo: "2026-12-31",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	f := repo.filters
	if f.Type != "Egreso" || f.Category != "Renta" || *f.ProjectID != "p-1" {
		t.Errorf("filters = %+v", f)
	}
	if !f.DateFrom.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) || f.DateTo.Day() != 31 {
		t.Errorf("dates = %v / %v", f.DateFrom, f.DateTo)
	}
}

func TestListTransactionsInvalidFilters(t *testing.T) {
	uc := NewListTransactionsUseCase(newFakeRepository())

	if _, err := uc.Execute(context.Background(), request.ListTransactionsQuery{Type: "Otro"}); !errors.Is(err, ErrInvalidType) {
		t.Errorf("err = %v", err)
	}
	if _, err := uc.Execute(context.Background(), request.ListTransactionsQuery{DateFrom: "ayer"}); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("err = %v", err)
	}
}
