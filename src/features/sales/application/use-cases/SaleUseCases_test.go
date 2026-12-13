package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/domain"
	"AlsaMedic-Api/src/features/sales/domain/entities"
)

type fakeRepository struct {
	saved            *entities.Sale
	payment          *entities.Payment
	creditNote       *entities.CreditNote
	source           *entities.QuotationSource
	updatedID        string
	updatedPaymentID string
	err              error
}

func (f *fakeRepository) Save(_ context.Context, sale *entities.Sale) error {
	f.saved = sale
	sale.ID = "sale-id"
	sale.Folio = "VTA-0001"
	return f.err
}

func (f *fakeRepository) CreateFromQuotation(_ context.Context, _ string, build func(*entities.QuotationSource) (*entities.Sale, error)) (*entities.Sale, error) {
	if f.err != nil {
		return nil, f.err
	}
	sale, err := build(f.source)
	if err != nil {
		return nil, err
	}
	sale.ID = "sale-id"
	sale.Folio = "VTA-0002"
	f.saved = sale
	return sale, nil
}

func (f *fakeRepository) RegisterPayment(_ context.Context, _ string, payment *entities.Payment) (*entities.IncomeMovement, error) {
	if f.err != nil {
		return nil, f.err
	}
	payment.SaleID = "sale-id"
	f.payment = payment
	return &entities.IncomeMovement{Number: 1, Code: "ABO-0001", Date: payment.Date, Amount: payment.Amount, Concept: "Abono VTA-0001"}, nil
}

func (f *fakeRepository) UpdatePayment(_ context.Context, _ string, paymentID string, payment *entities.Payment) error {
	if f.err != nil {
		return f.err
	}
	f.updatedPaymentID = paymentID
	f.payment = payment
	return nil
}

func (f *fakeRepository) RegisterCreditNote(_ context.Context, _ string, note *entities.CreditNote) error {
	if f.err != nil {
		return f.err
	}
	note.SaleID = "sale-id"
	f.creditNote = note
	return nil
}

func (f *fakeRepository) Update(_ context.Context, identifier string, sale *entities.Sale) error {
	if f.err != nil {
		return f.err
	}
	f.updatedID = identifier
	sale.ID = "sale-id"
	sale.Folio = "VTA-0001"
	f.saved = sale
	return nil
}

func (f *fakeRepository) Delete(context.Context, string) error { return f.err }

func (f *fakeRepository) FindByID(context.Context, string) (*entities.Sale, error) {
	return &entities.Sale{
		ID: "sale-id", Folio: "VTA-0001", Date: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		Concepts: []entities.Concept{{Quantity: 1, UnitPrice: 1000}},
	}, f.err
}

func (f *fakeRepository) FindAll(context.Context) ([]entities.Sale, error) { return nil, f.err }

func ptr[T any](value T) *T { return &value }

func validSale() request.CreateSaleRequest {
	return request.CreateSaleRequest{
		ClientID: "5c1c1e0e-7e0b-4a3e-8c0c-1f1e0a1b2c3d",
		Date:     "2026-12-01",
		Concepts: []request.SaleConceptRequest{
			{Description: "Guantes", Type: "Producto", Quantity: 2, UnitPrice: ptr(50.5)},
		},
	}
}

func TestCreateSale(t *testing.T) {
	repo := &fakeRepository{}
	req := validSale()
	req.Notes = ptr("  ")
	req.Concepts[0].Description = "  Guantes  "

	result, err := NewCreateSaleUseCase(repo).Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.saved.Concepts[0].Description != "Guantes" || repo.saved.Notes != nil {
		t.Errorf("saved = %+v", repo.saved)
	}
	if result.Folio != "VTA-0001" {
		t.Errorf("folio = %q", result.Folio)
	}
}

func TestCreateSaleValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*request.CreateSaleRequest)
		want   error
	}{
		{"sin cliente", func(r *request.CreateSaleRequest) { r.ClientID = "" }, ErrClientRequired},
		{"sin fecha", func(r *request.CreateSaleRequest) { r.Date = "" }, ErrInvalidDate},
		{"fecha inválida", func(r *request.CreateSaleRequest) { r.Date = "1/12/2026" }, ErrInvalidDate},
		{"sin conceptos", func(r *request.CreateSaleRequest) { r.Concepts = nil }, ErrConceptsRequired},
		{"sin descripción", func(r *request.CreateSaleRequest) { r.Concepts[0].Description = " " }, ErrConceptDescription},
		{"tipo inválido", func(r *request.CreateSaleRequest) { r.Concepts[0].Type = "Otro" }, ErrConceptType},
		{"cantidad cero", func(r *request.CreateSaleRequest) { r.Concepts[0].Quantity = 0 }, ErrConceptQuantity},
		{"sin precio", func(r *request.CreateSaleRequest) { r.Concepts[0].UnitPrice = nil }, ErrConceptPrice},
		{"precio negativo", func(r *request.CreateSaleRequest) { r.Concepts[0].UnitPrice = ptr(-1.0) }, ErrConceptPrice},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			req := validSale()
			tc.mutate(&req)

			_, err := NewCreateSaleUseCase(repo).Execute(context.Background(), req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.saved != nil {
				t.Error("must not save an invalid sale")
			}
		})
	}
}

func TestRegisterPayment(t *testing.T) {
	repo := &fakeRepository{}
	result, err := NewRegisterPaymentUseCase(repo).Execute(context.Background(), "VTA-0001", request.RegisterPaymentRequest{
		Amount: 300.456, Date: "2026-12-02", Method: "Transferencia", Reference: ptr(" ref-1 "), Note: ptr(""),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.payment.Amount != 300.46 || *repo.payment.Reference != "ref-1" || repo.payment.Note != nil {
		t.Errorf("payment = %+v", repo.payment)
	}
	if result.Income.Folio != "ABO-0001" || result.Sale.Folio != "VTA-0001" {
		t.Errorf("response = %+v", result)
	}
}

func TestRegisterPaymentValidation(t *testing.T) {
	valid := request.RegisterPaymentRequest{Amount: 10, Date: "2026-12-02", Method: "Efectivo"}
	cases := []struct {
		name   string
		mutate func(*request.RegisterPaymentRequest)
		want   error
	}{
		{"monto cero", func(r *request.RegisterPaymentRequest) { r.Amount = 0 }, ErrInvalidPaymentAmount},
		{"monto menor a un centavo", func(r *request.RegisterPaymentRequest) { r.Amount = 0.004 }, ErrInvalidPaymentAmount},
		{"monto negativo", func(r *request.RegisterPaymentRequest) { r.Amount = -5 }, ErrInvalidPaymentAmount},
		{"método inválido", func(r *request.RegisterPaymentRequest) { r.Method = "Bitcoin" }, ErrInvalidPaymentMethod},
		{"sin fecha", func(r *request.RegisterPaymentRequest) { r.Date = "" }, ErrInvalidDate},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			req := valid
			tc.mutate(&req)

			_, err := NewRegisterPaymentUseCase(repo).Execute(context.Background(), "VTA-0001", req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.payment != nil {
				t.Error("must not register an invalid payment")
			}
		})
	}
}

func TestRegisterPaymentPropagatesBalanceError(t *testing.T) {
	repo := &fakeRepository{err: domain.ErrAmountExceedsBalance}
	_, err := NewRegisterPaymentUseCase(repo).Execute(context.Background(), "VTA-0001", request.RegisterPaymentRequest{
		Amount: 9999, Date: "2026-12-02", Method: "Efectivo",
	})
	if !errors.Is(err, domain.ErrAmountExceedsBalance) {
		t.Errorf("err = %v", err)
	}
}

func TestRegisterCreditNote(t *testing.T) {
	repo := &fakeRepository{}
	uc := NewRegisterCreditNoteUseCase(repo)

	result, err := uc.Execute(context.Background(), "VTA-0001", request.RegisterCreditNoteRequest{
		Amount: 100, Date: "2026-12-02", Reason: "Descuento",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.creditNote.Reason != "Descuento" || result.CreditNote.Amount != 100 {
		t.Errorf("credit note = %+v / %+v", repo.creditNote, result)
	}

	if _, err := uc.Execute(context.Background(), "VTA-0001", request.RegisterCreditNoteRequest{Amount: 100, Date: "2026-12-02", Reason: "Regalo"}); !errors.Is(err, ErrInvalidCreditReason) {
		t.Errorf("err = %v, want ErrInvalidCreditReason", err)
	}
	if _, err := uc.Execute(context.Background(), "VTA-0001", request.RegisterCreditNoteRequest{Amount: 0, Date: "2026-12-02", Reason: "Ajuste"}); !errors.Is(err, ErrInvalidCreditAmount) {
		t.Errorf("err = %v, want ErrInvalidCreditAmount", err)
	}
}

func quotationSource(status string, clientID *string, iva float64) *entities.QuotationSource {
	return &entities.QuotationSource{
		ID:         "cot-id",
		Folio:      "COT-01",
		Status:     status,
		ClientID:   clientID,
		ClientName: "Clínica",
		IvaRate:    iva,
		Notes:      ptr("Entrega 5 días"),
		Lines: []entities.Concept{
			{Description: "Jeringas", Quantity: 2, UnitPrice: 100, ProductID: ptr("prd-1")},
			{Description: "Instalación", Quantity: 1, UnitPrice: 300},
		},
	}
}

func TestConvertQuotation(t *testing.T) {
	repo := &fakeRepository{source: quotationSource("Aceptada", ptr("cli-1"), 16)}

	result, err := NewConvertQuotationUseCase(repo).Execute(context.Background(), request.ConvertQuotationRequest{
		QuotationID: "cot-id", Date: ptr("2026-12-05"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sale := repo.saved
	if sale.ClientID != "cli-1" || *sale.QuotationID != "cot-id" || *sale.Notes != "Entrega 5 días" {
		t.Errorf("sale = %+v", sale)
	}
	if sale.Date.Format("2006-01-02") != "2026-12-05" {
		t.Errorf("date = %v", sale.Date)
	}
	if len(sale.Concepts) != 3 {
		t.Fatalf("concepts = %+v", sale.Concepts)
	}
	if sale.Concepts[0].Type != "Producto" || sale.Concepts[1].Type != "Servicio" {
		t.Errorf("types = %q / %q", sale.Concepts[0].Type, sale.Concepts[1].Type)
	}
	if iva := sale.Concepts[2]; iva.Description != "IVA 16%" || iva.UnitPrice != 80 || iva.Quantity != 1 {
		t.Errorf("iva concept = %+v", iva)
	}
	if result.Total != 580 || result.Status != "Pendiente" && result.Status != "Pagada" {
		t.Errorf("response total/status = %v/%q", result.Total, result.Status)
	}
}

func TestConvertQuotationWithoutIVAHasNoIVAConcept(t *testing.T) {
	repo := &fakeRepository{source: quotationSource("Aceptada", ptr("cli-1"), 0)}
	if _, err := NewConvertQuotationUseCase(repo).Execute(context.Background(), request.ConvertQuotationRequest{QuotationID: "cot-id"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.saved.Concepts) != 2 {
		t.Errorf("concepts = %d, want 2", len(repo.saved.Concepts))
	}
}

func TestConvertQuotationRules(t *testing.T) {
	cases := []struct {
		name   string
		source *entities.QuotationSource
		want   error
	}{
		{"borrador", quotationSource("Borrador", ptr("cli-1"), 0), domain.ErrQuotationNotAccepted},
		{"rechazada", quotationSource("Rechazada", ptr("cli-1"), 0), domain.ErrQuotationNotAccepted},
		{"ya convertida", quotationSource("Convertida en venta", ptr("cli-1"), 0), domain.ErrQuotationConverted},
		{"prospecto sin cliente", quotationSource("Aceptada", nil, 0), domain.ErrQuotationWithoutClient},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{source: tc.source}
			_, err := NewConvertQuotationUseCase(repo).Execute(context.Background(), request.ConvertQuotationRequest{QuotationID: "cot-id"})

			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.saved != nil {
				t.Error("must not create a sale")
			}
		})
	}
}

func TestConvertQuotationInvalidDate(t *testing.T) {
	repo := &fakeRepository{source: quotationSource("Aceptada", ptr("cli-1"), 0)}
	_, err := NewConvertQuotationUseCase(repo).Execute(context.Background(), request.ConvertQuotationRequest{QuotationID: "cot-id", Date: ptr("5/12/2026")})
	if !errors.Is(err, ErrInvalidDate) {
		t.Errorf("err = %v, want ErrInvalidDate", err)
	}
}

func updatedSale() request.UpdateSaleRequest {
	return request.UpdateSaleRequest{
		ClientID: "5c1c1e0e-7e0b-4a3e-8c0c-1f1e0a1b2c3d",
		Date:     "2026-12-05",
		Notes:    ptr("  ajuste de precio  "),
		Concepts: []request.SaleConceptRequest{
			{Description: " Guantes ", Type: "Producto", Quantity: 3, UnitPrice: ptr(60.505)},
		},
	}
}

func TestUpdateSaleReplacesTheEditableData(t *testing.T) {
	repo := &fakeRepository{}
	result, err := NewUpdateSaleUseCase(repo).Execute(context.Background(), "VTA-0001", updatedSale())
	if err != nil {
		t.Fatal(err)
	}

	if repo.updatedID != "VTA-0001" || repo.saved.Date.Format("2006-01-02") != "2026-12-05" {
		t.Errorf("no se guardó la venta indicada: %q %v", repo.updatedID, repo.saved.Date)
	}
	concept := repo.saved.Concepts[0]
	if concept.Description != "Guantes" || concept.UnitPrice != 60.51 || concept.Quantity != 3 {
		t.Errorf("el concepto debe limpiarse y redondearse: %+v", concept)
	}
	if repo.saved.Notes == nil || *repo.saved.Notes != "ajuste de precio" || result.Folio != "VTA-0001" {
		t.Errorf("notas o respuesta incorrectas: %v %+v", repo.saved.Notes, result)
	}
}

func TestUpdateSaleValidatesLikeCreate(t *testing.T) {
	cases := map[string]struct {
		mutate func(*request.UpdateSaleRequest)
		want   error
	}{
		"sin cliente":    {func(r *request.UpdateSaleRequest) { r.ClientID = " " }, ErrClientRequired},
		"fecha inválida": {func(r *request.UpdateSaleRequest) { r.Date = "05/12/2026" }, ErrInvalidDate},
		"sin conceptos":  {func(r *request.UpdateSaleRequest) { r.Concepts = nil }, ErrConceptsRequired},
		"precio negativo": {func(r *request.UpdateSaleRequest) {
			r.Concepts[0].UnitPrice = ptr(-1.0)
		}, ErrConceptPrice},
	}

	for name, testCase := range cases {
		req := updatedSale()
		testCase.mutate(&req)
		repo := &fakeRepository{}
		if _, err := NewUpdateSaleUseCase(repo).Execute(context.Background(), "VTA-0001", req); !errors.Is(err, testCase.want) || repo.saved != nil {
			t.Errorf("%s: err=%v guardado=%v", name, err, repo.saved)
		}
	}
}

func TestUpdateSalePropagatesRepositoryRules(t *testing.T) {
	for _, rule := range []error{domain.ErrTotalBelowApplied, domain.ErrInsufficientStock, domain.ErrSaleNotFound} {
		if _, err := NewUpdateSaleUseCase(&fakeRepository{err: rule}).Execute(context.Background(), "VTA-0001", updatedSale()); !errors.Is(err, rule) {
			t.Errorf("debe propagar %v, devolvió %v", rule, err)
		}
	}
}

func TestRegisterPaymentKeepsTheChosenProject(t *testing.T) {
	repo := &fakeRepository{}
	_, err := NewRegisterPaymentUseCase(repo).Execute(context.Background(), "VTA-0001", request.RegisterPaymentRequest{
		Amount: 10, Date: "2026-12-02", Method: "Efectivo", ProjectID: ptr(" 6b1f1c1e-0000-4000-8000-000000000001 "),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.payment.ProjectID == nil || *repo.payment.ProjectID != "6b1f1c1e-0000-4000-8000-000000000001" {
		t.Errorf("project = %v", repo.payment.ProjectID)
	}
}

func TestUpdatePaymentReplacesTheData(t *testing.T) {
	repo := &fakeRepository{}
	result, err := NewUpdatePaymentUseCase(repo).Execute(context.Background(), "VTA-0001", "pay-1", request.UpdatePaymentRequest{
		Amount: 120.5, Date: "2026-12-03", Method: "Tarjeta", Reference: ptr(" r-2 "), ProjectID: ptr(""),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.updatedPaymentID != "pay-1" || repo.payment.Amount != 120.5 || repo.payment.Method != "Tarjeta" || *repo.payment.Reference != "r-2" || repo.payment.ProjectID != nil {
		t.Errorf("payment = %+v id=%s", repo.payment, repo.updatedPaymentID)
	}
	if result.Folio != "VTA-0001" {
		t.Errorf("sale = %+v", result)
	}
}

func TestUpdatePaymentValidatesLikeRegister(t *testing.T) {
	valid := request.UpdatePaymentRequest{Amount: 10, Date: "2026-12-02", Method: "Efectivo"}
	cases := []struct {
		name   string
		mutate func(*request.UpdatePaymentRequest)
		want   error
	}{
		{"monto cero", func(r *request.UpdatePaymentRequest) { r.Amount = 0 }, ErrInvalidPaymentAmount},
		{"monto negativo", func(r *request.UpdatePaymentRequest) { r.Amount = -5 }, ErrInvalidPaymentAmount},
		{"método inválido", func(r *request.UpdatePaymentRequest) { r.Method = "Bitcoin" }, ErrInvalidPaymentMethod},
		{"fecha inválida", func(r *request.UpdatePaymentRequest) { r.Date = "mañana" }, ErrInvalidDate},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := valid
			c.mutate(&req)
			repo := &fakeRepository{}
			if _, err := NewUpdatePaymentUseCase(repo).Execute(context.Background(), "VTA-0001", "pay-1", req); !errors.Is(err, c.want) {
				t.Errorf("err = %v, want %v", err, c.want)
			}
			if repo.payment != nil {
				t.Error("no debía llegar al repositorio")
			}
		})
	}
}

func TestUpdatePaymentPropagatesRepositoryRules(t *testing.T) {
	for _, want := range []error{domain.ErrAmountExceedsBalance, domain.ErrPaymentNotFound, domain.ErrProjectNotFound} {
		repo := &fakeRepository{err: want}
		if _, err := NewUpdatePaymentUseCase(repo).Execute(context.Background(), "VTA-0001", "pay-1", request.UpdatePaymentRequest{Amount: 10, Date: "2026-12-02", Method: "Efectivo"}); !errors.Is(err, want) {
			t.Errorf("err = %v, want %v", err, want)
		}
	}
}
