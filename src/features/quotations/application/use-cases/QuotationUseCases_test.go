package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"AlsaMedic-Api/src/features/quotations/application/dtos/request"
	"AlsaMedic-Api/src/features/quotations/domain"
	"AlsaMedic-Api/src/features/quotations/domain/entities"
)

type fakeRepository struct {
	current       *entities.Quotation
	saved         *entities.Quotation
	updated       *entities.Quotation
	statusChanged string
	err           error
}

func (f *fakeRepository) Save(_ context.Context, quotation *entities.Quotation) error {
	f.saved = quotation
	quotation.ID = "cot-id"
	quotation.Folio = "COT-01"
	return f.err
}

func (f *fakeRepository) Update(_ context.Context, quotation *entities.Quotation) error {
	f.updated = quotation
	return f.err
}

func (f *fakeRepository) UpdateStatus(_ context.Context, _ string, status string) error {
	f.statusChanged = status
	return f.err
}

func (f *fakeRepository) Delete(context.Context, string) error { return f.err }

func (f *fakeRepository) FindByID(context.Context, string) (*entities.Quotation, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.current == nil {
		return nil, domain.ErrQuotationNotFound
	}
	copy := *f.current
	return &copy, nil
}

func (f *fakeRepository) FindAll(context.Context) ([]entities.Quotation, error) { return nil, f.err }

func ptr[T any](value T) *T { return &value }

func validCreate() request.CreateQuotationRequest {
	return request.CreateQuotationRequest{
		Date:       "2026-12-01",
		ClientName: "Clínica San Rafael",
		Lines: []request.QuotationLineRequest{
			{Description: "Jeringas", Quantity: 2, UnitPrice: ptr(100.0)},
			{Description: "Instalación", Quantity: 1, UnitPrice: ptr(300.0)},
		},
	}
}

func TestCreateQuotationAppliesDefaultsAndTotals(t *testing.T) {
	repo := &fakeRepository{}
	req := validCreate()
	req.ClientName = "  Clínica San Rafael "
	req.IvaRate = ptr(16.0)
	req.Notes = ptr("  ")
	req.Lines[0].ProductID = ptr(" 5c1c1e0e-7e0b-4a3e-8c0c-1f1e0a1b2c3d ")

	result, err := NewCreateQuotationUseCase(repo).Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	quotation := repo.saved
	if quotation.ClientName != "Clínica San Rafael" || quotation.Status != "Borrador" || quotation.ValidityDays != 15 {
		t.Errorf("quotation = %+v", quotation)
	}
	if quotation.Notes != nil {
		t.Error("blank notes must be nil")
	}
	if *quotation.Lines[0].ProductID != "5c1c1e0e-7e0b-4a3e-8c0c-1f1e0a1b2c3d" || quotation.Lines[1].ProductID != nil {
		t.Errorf("product ids = %v / %v", quotation.Lines[0].ProductID, quotation.Lines[1].ProductID)
	}
	if result.Folio != "COT-01" || result.Subtotal != 500 || result.Iva != 80 || result.Total != 580 {
		t.Errorf("response = %+v", result)
	}
}

func TestCreateQuotationValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*request.CreateQuotationRequest)
		want   error
	}{
		{"cliente vacío", func(r *request.CreateQuotationRequest) { r.ClientName = " " }, ErrClientNameRequired},
		{"sin fecha", func(r *request.CreateQuotationRequest) { r.Date = "" }, ErrInvalidDate},
		{"fecha inválida", func(r *request.CreateQuotationRequest) { r.Date = "01/12/2026" }, ErrInvalidDate},
		{"vigencia cero", func(r *request.CreateQuotationRequest) { r.ValidityDays = ptr(0) }, ErrInvalidValidity},
		{"IVA negativo", func(r *request.CreateQuotationRequest) { r.IvaRate = ptr(-1.0) }, ErrInvalidIVA},
		{"IVA mayor a 100", func(r *request.CreateQuotationRequest) { r.IvaRate = ptr(101.0) }, ErrInvalidIVA},
		{"sin conceptos", func(r *request.CreateQuotationRequest) { r.Lines = nil }, ErrLinesRequired},
		{"concepto sin descripción", func(r *request.CreateQuotationRequest) { r.Lines[0].Description = " " }, ErrLineDescription},
		{"cantidad cero", func(r *request.CreateQuotationRequest) { r.Lines[0].Quantity = 0 }, ErrLineQuantity},
		{"sin precio", func(r *request.CreateQuotationRequest) { r.Lines[0].UnitPrice = nil }, ErrLinePrice},
		{"precio negativo", func(r *request.CreateQuotationRequest) { r.Lines[0].UnitPrice = ptr(-5.0) }, ErrLinePrice},
		{"estado inválido", func(r *request.CreateQuotationRequest) { r.Status = "Hecha" }, ErrInvalidStatus},
		{"convertida a mano", func(r *request.CreateQuotationRequest) { r.Status = "Convertida en venta" }, ErrConvertFromSales},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			req := validCreate()
			tc.mutate(&req)

			_, err := NewCreateQuotationUseCase(repo).Execute(context.Background(), req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.saved != nil {
				t.Error("must not save an invalid quotation")
			}
		})
	}
}

func TestUpdateQuotation(t *testing.T) {
	repo := &fakeRepository{current: &entities.Quotation{ID: "abc", Status: "Enviada"}}
	req := request.UpdateQuotationRequest(validCreate())
	req.Status = "Aceptada"

	if _, err := NewUpdateQuotationUseCase(repo).Execute(context.Background(), "abc", req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated.ID != "abc" || repo.updated.Status != "Aceptada" {
		t.Errorf("updated = %+v", repo.updated)
	}
}

func TestUpdateQuotationNotFound(t *testing.T) {
	repo := &fakeRepository{}
	_, err := NewUpdateQuotationUseCase(repo).Execute(context.Background(), "x", request.UpdateQuotationRequest(validCreate()))
	if !errors.Is(err, domain.ErrQuotationNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestUpdateConvertedQuotationKeepsStatus(t *testing.T) {
	repo := &fakeRepository{current: &entities.Quotation{ID: "abc", Status: "Convertida en venta"}}
	uc := NewUpdateQuotationUseCase(repo)

	req := request.UpdateQuotationRequest(validCreate())
	req.Status = "Convertida en venta"
	if _, err := uc.Execute(context.Background(), "abc", req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated.Status != "Convertida en venta" {
		t.Errorf("status = %q, want it kept", repo.updated.Status)
	}

	req.Status = "Borrador"
	if _, err := uc.Execute(context.Background(), "abc", req); !errors.Is(err, domain.ErrQuotationConverted) {
		t.Errorf("err = %v, want ErrQuotationConverted", err)
	}
}

func TestChangeQuotationStatus(t *testing.T) {
	repo := &fakeRepository{current: &entities.Quotation{ID: "abc", Status: "Borrador", Date: validDate()}}
	uc := NewChangeQuotationStatusUseCase(repo)

	result, err := uc.Execute(context.Background(), "abc", request.ChangeQuotationStatusRequest{Status: "Enviada"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.statusChanged != "Enviada" || result.Status != "Enviada" {
		t.Errorf("status = %q / %q", repo.statusChanged, result.Status)
	}

	if _, err := uc.Execute(context.Background(), "abc", request.ChangeQuotationStatusRequest{Status: "Convertida en venta"}); !errors.Is(err, ErrConvertFromSales) {
		t.Errorf("err = %v, want ErrConvertFromSales", err)
	}
	if _, err := uc.Execute(context.Background(), "abc", request.ChangeQuotationStatusRequest{Status: "Otro"}); !errors.Is(err, ErrInvalidStatus) {
		t.Errorf("err = %v, want ErrInvalidStatus", err)
	}

	repo.current.Status = "Convertida en venta"
	if _, err := uc.Execute(context.Background(), "abc", request.ChangeQuotationStatusRequest{Status: "Borrador"}); !errors.Is(err, domain.ErrQuotationConverted) {
		t.Errorf("err = %v, want ErrQuotationConverted", err)
	}
}

func validDate() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }
