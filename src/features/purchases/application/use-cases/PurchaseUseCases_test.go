package usecases

import (
	"context"
	"errors"
	"testing"

	"AlsaMedic-Api/src/features/purchases/application/dtos/request"
	"AlsaMedic-Api/src/features/purchases/domain"
	"AlsaMedic-Api/src/features/purchases/domain/entities"
)

type fakeRepository struct {
	purchase *entities.Purchase
	payment  *entities.SupplierPayment
	err      error
}

func (f *fakeRepository) SavePurchase(_ context.Context, p *entities.Purchase, pay *entities.SupplierPayment) error {
	if f.err != nil {
		return f.err
	}
	p.ID = "pur-1"
	f.purchase, f.payment = p, pay
	if pay != nil {
		pay.ID, pay.TransactionFolio = "pay-1", "MOV-0001"
	}
	return nil
}

func (f *fakeRepository) DeletePurchase(context.Context, string) error { return f.err }

func (f *fakeRepository) FindPurchaseByID(context.Context, string) (*entities.Purchase, error) {
	return nil, f.err
}

func (f *fakeRepository) FindPurchases(context.Context, *string) ([]entities.Purchase, error) {
	return nil, f.err
}

func (f *fakeRepository) RegisterPayment(_ context.Context, _ string, pay *entities.SupplierPayment) error {
	if f.err != nil {
		return f.err
	}
	f.payment = pay
	return nil
}

func (f *fakeRepository) DeletePayment(context.Context, string) error { return f.err }

func (f *fakeRepository) FindLedger(context.Context, string) (*entities.Ledger, error) {
	return nil, f.err
}

func ptr[T any](v T) *T { return &v }

func validPurchase() request.CreatePurchaseRequest {
	return request.CreatePurchaseRequest{
		SupplierID: "5c1c1e0e-7e0b-4a3e-8c0c-1f1e0a1b2c3d",
		Date:       "2026-12-01",
		Items: []request.PurchaseItemRequest{
			{ProductID: ptr("prd-1"), Concept: " Jeringas ", Quantity: 10, UnitCost: ptr(12.5)},
			{Concept: "Flete especial", Quantity: 1.5, UnitCost: ptr(100.0)},
		},
	}
}

func TestCreatePurchaseTotals(t *testing.T) {
	repo := &fakeRepository{}
	req := validPurchase()
	req.Shipping = ptr(50.0)
	req.IncludesTax = true

	result, err := NewCreatePurchaseUseCase(repo).Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	p := repo.purchase
	// 10×12.5 + 1.5×100 = 275 ; IVA 16 % = 44 ; total = 275 + 50 + 44
	if p.Subtotal != 275 || p.Tax != 44 || p.Shipping != 50 || p.Total() != 369 {
		t.Errorf("purchase = %+v total %v", p, p.Total())
	}
	if p.Concept != "Jeringas (10), Flete especial (1.5)" {
		t.Errorf("concept = %q", p.Concept)
	}
	if repo.payment != nil || result.Payment != nil {
		t.Error("a credit purchase must not register a payment")
	}
	if result.Purchase.Total != 369 {
		t.Errorf("response total = %v", result.Purchase.Total)
	}
}

func TestCreatePurchaseWithoutTaxOrShipping(t *testing.T) {
	repo := &fakeRepository{}
	if _, err := NewCreatePurchaseUseCase(repo).Execute(context.Background(), validPurchase()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.purchase.Tax != 0 || repo.purchase.Shipping != 0 || repo.purchase.Total() != 275 {
		t.Errorf("purchase = %+v", repo.purchase)
	}
}

func TestCreatePurchasePayNow(t *testing.T) {
	repo := &fakeRepository{}
	req := validPurchase()
	req.PayNow, req.Method, req.Reference = true, "Transferencia", ptr(" ref ")

	result, err := NewCreatePurchaseUseCase(repo).Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.payment.Amount != 275 || *repo.payment.Reference != "ref" || repo.payment.Method != "Transferencia" {
		t.Errorf("payment = %+v", repo.payment)
	}
	if result.Payment == nil || result.Payment.ExpenseFolio != "MOV-0001" {
		t.Errorf("response payment = %+v", result.Payment)
	}
}

func TestCreatePurchaseValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*request.CreatePurchaseRequest)
		want   error
	}{
		{"sin fecha", func(r *request.CreatePurchaseRequest) { r.Date = "" }, ErrInvalidDate},
		{"fecha inválida", func(r *request.CreatePurchaseRequest) { r.Date = "1/12/2026" }, ErrInvalidDate},
		{"sin artículos", func(r *request.CreatePurchaseRequest) { r.Items = nil }, ErrItemsRequired},
		{"artículo sin concepto", func(r *request.CreatePurchaseRequest) { r.Items[0].Concept = "  " }, ErrItemConcept},
		{"cantidad cero", func(r *request.CreatePurchaseRequest) { r.Items[0].Quantity = 0 }, ErrItemQuantity},
		{"cantidad decimal en producto", func(r *request.CreatePurchaseRequest) { r.Items[0].Quantity = 2.5 }, ErrItemQuantityInteger},
		{"sin costo", func(r *request.CreatePurchaseRequest) { r.Items[0].UnitCost = nil }, ErrItemCost},
		{"costo negativo", func(r *request.CreatePurchaseRequest) { r.Items[0].UnitCost = ptr(-1.0) }, ErrItemCost},
		{"envío negativo", func(r *request.CreatePurchaseRequest) { r.Shipping = ptr(-5.0) }, ErrInvalidShipping},
		{"total cero", func(r *request.CreatePurchaseRequest) {
			r.Items = []request.PurchaseItemRequest{{Concept: "Muestra", Quantity: 1, UnitCost: ptr(0.0)}}
		}, ErrTotalZero},
		{"pago sin método válido", func(r *request.CreatePurchaseRequest) { r.PayNow, r.Method = true, "Oro" }, ErrInvalidMethod},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			req := validPurchase()
			tc.mutate(&req)

			_, err := NewCreatePurchaseUseCase(repo).Execute(context.Background(), req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.purchase != nil {
				t.Error("must not save an invalid purchase")
			}
		})
	}
}

func TestCreatePurchasePropagatesRepositoryError(t *testing.T) {
	repo := &fakeRepository{err: domain.ErrPurchaseSupplierNotFound}
	_, err := NewCreatePurchaseUseCase(repo).Execute(context.Background(), validPurchase())
	if !errors.Is(err, domain.ErrPurchaseSupplierNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestRegisterSupplierPayment(t *testing.T) {
	repo := &fakeRepository{}
	uc := NewRegisterSupplierPaymentUseCase(repo)

	result, err := uc.Execute(context.Background(), "sup-1", request.RegisterSupplierPaymentRequest{
		Amount: 100.456, Date: "2026-12-02", Method: "Cheque", Reference: ptr(""),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.payment.Amount != 100.46 || repo.payment.Reference != nil || result.Method != "Cheque" {
		t.Errorf("payment = %+v", repo.payment)
	}

	cases := []struct {
		name string
		req  request.RegisterSupplierPaymentRequest
		want error
	}{
		{"monto cero", request.RegisterSupplierPaymentRequest{Amount: 0, Date: "2026-12-02", Method: "Efectivo"}, ErrInvalidAmount},
		{"monto menor a un centavo", request.RegisterSupplierPaymentRequest{Amount: 0.004, Date: "2026-12-02", Method: "Efectivo"}, ErrInvalidAmount},
		{"sin fecha", request.RegisterSupplierPaymentRequest{Amount: 5, Method: "Efectivo"}, ErrInvalidDate},
		{"método inválido", request.RegisterSupplierPaymentRequest{Amount: 5, Date: "2026-12-02", Method: "Depósito"}, ErrInvalidMethod},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := uc.Execute(context.Background(), "sup-1", tc.req); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestLedgerTotals(t *testing.T) {
	ledger := &entities.Ledger{
		Purchases: []entities.Purchase{
			{Subtotal: 100, Shipping: 10, Tax: 16},
			{Subtotal: 200, IvaWithheld: 5, IsrWithheld: 3},
		},
		Payments: []entities.SupplierPayment{{Amount: 50.5}, {Amount: 100}},
	}

	if ledger.Invested() != 318 || ledger.Paid() != 150.5 || ledger.Balance() != 167.5 {
		t.Errorf("invested %v paid %v balance %v", ledger.Invested(), ledger.Paid(), ledger.Balance())
	}
}
