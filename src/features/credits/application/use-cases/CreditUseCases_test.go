package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"AlsaMedic-Api/src/features/credits/application/dtos/request"
	"AlsaMedic-Api/src/features/credits/domain"
	"AlsaMedic-Api/src/features/credits/domain/entities"
)

type fakeRepository struct {
	saved   *entities.Credit
	stored  *entities.Credit
	payment *entities.Payment
}

func (f *fakeRepository) Save(_ context.Context, credit *entities.Credit) (*entities.Movement, error) {
	credit.ID, credit.Number, credit.Folio = "cre-1", 1, "CRED-001"
	f.saved = credit
	return &entities.Movement{ID: "m-1", Number: 1, Folio: "MOV-0001", Type: "Ingreso", Category: "Crédito recibido", Date: credit.Date, Amount: credit.Amount}, nil
}

func (f *fakeRepository) RegisterPayment(_ context.Context, _ string, build func(*entities.Credit) (*entities.Payment, error)) (*entities.Credit, *entities.Movement, error) {
	if f.stored == nil {
		return nil, nil, domain.ErrCreditNotFound
	}
	payment, err := build(f.stored)
	if err != nil {
		return nil, nil, err
	}
	f.payment = payment
	updated := *f.stored
	updated.Payments = append(append([]entities.Payment{}, f.stored.Payments...), *payment)
	return &updated, &entities.Movement{Type: "Egreso", Category: "Pago de crédito", Date: payment.Date, Amount: payment.Amount}, nil
}

func (f *fakeRepository) Delete(context.Context, string) error { return nil }

func (f *fakeRepository) FindByID(context.Context, string) (*entities.Credit, error) {
	return f.stored, nil
}

func (f *fakeRepository) FindAll(context.Context) ([]entities.Credit, error) {
	return nil, nil
}

func ptr[T any](v T) *T { return &v }

func rateRequest() request.CreateCreditRequest {
	return request.CreateCreditRequest{
		Creditor: " Banco Uno ", CalculationMethod: "rate", Amount: 10000, AnnualRate: ptr(12.0),
		TermMonths: 12, Date: "2026-01-15", Notes: ptr(" "),
	}
}

func TestCreateCreditRate(t *testing.T) {
	repo := &fakeRepository{}
	result, err := NewCreateCreditUseCase(repo).Execute(context.Background(), rateRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	c := repo.saved
	if c.Creditor != "Banco Uno" || c.Installment != 888.49 || c.Notes != nil || len(c.Schedule) != 12 {
		t.Errorf("credit = %+v", c)
	}
	if result.Movement.Category != "Crédito recibido" || result.Credit.Figures.Balance != 10000 {
		t.Errorf("result = %+v", result)
	}
}

func TestCreateCreditFixedIgnoresRate(t *testing.T) {
	repo := &fakeRepository{}
	req := request.CreateCreditRequest{
		Creditor: "Socio", CalculationMethod: "fixed", Amount: 1000, AnnualRate: ptr(99.0), FixedTotal: ptr(1200.0),
		TermMonths: 4, Date: "2026-01-15",
	}
	if _, err := NewCreateCreditUseCase(repo).Execute(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.saved.AnnualRate != 0 || repo.saved.TotalToPay != 1200 || repo.saved.Interest != 200 {
		t.Errorf("credit = %+v", repo.saved)
	}
}

func TestCreateCreditValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*request.CreateCreditRequest)
		want   error
	}{
		{"sin acreedor", func(r *request.CreateCreditRequest) { r.Creditor = " " }, ErrCreditorRequired},
		{"método inválido", func(r *request.CreateCreditRequest) { r.CalculationMethod = "otro" }, ErrInvalidMethod},
		{"monto cero", func(r *request.CreateCreditRequest) { r.Amount = 0 }, ErrInvalidAmount},
		{"sin tasa", func(r *request.CreateCreditRequest) { r.AnnualRate = nil }, ErrInvalidRate},
		{"tasa negativa", func(r *request.CreateCreditRequest) { r.AnnualRate = ptr(-1.0) }, ErrInvalidRate},
		{"plazo cero", func(r *request.CreateCreditRequest) { r.TermMonths = 0 }, ErrInvalidTerm},
		{"plazo excesivo", func(r *request.CreateCreditRequest) { r.TermMonths = 601 }, ErrInvalidTerm},
		{"sin fecha", func(r *request.CreateCreditRequest) { r.Date = "" }, ErrInvalidDate},
		{"fecha inválida", func(r *request.CreateCreditRequest) { r.Date = "15/01/2026" }, ErrInvalidDate},
		{"total fijo ausente", func(r *request.CreateCreditRequest) { r.CalculationMethod, r.FixedTotal = "fixed", nil }, ErrFixedTotal},
		{"total fijo menor al monto", func(r *request.CreateCreditRequest) { r.CalculationMethod, r.FixedTotal = "fixed", ptr(9000.0) }, ErrFixedBelowAmount},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			req := rateRequest()
			tc.mutate(&req)

			if _, err := NewCreateCreditUseCase(repo).Execute(context.Background(), req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.saved != nil {
				t.Error("must not save an invalid credit")
			}
		})
	}
}

func storedCredit() *entities.Credit {
	credit := &entities.Credit{
		ID: "cre-1", Folio: "CRED-001", Method: entities.MethodFixed, Amount: 1000, TermMonths: 4,
		Installment: 300, TotalToPay: 1200, Interest: 200, Date: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
	}
	credit.Schedule = entities.BuildSchedule(credit)
	return credit
}

func TestRegisterCreditPaymentSplitsAndValidates(t *testing.T) {
	repo := &fakeRepository{stored: storedCredit()}
	uc := NewRegisterCreditPaymentUseCase(repo)

	result, err := uc.Execute(context.Background(), "CRED-001", request.RegisterCreditPaymentRequest{
		Amount: 300, Date: "2026-02-15", Method: "Transferencia", Note: ptr(" cuota 1 "),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.payment.Principal != 250 || repo.payment.Interest != 50 || *repo.payment.Note != "cuota 1" {
		t.Errorf("payment = %+v", repo.payment)
	}
	if result.Credit.Figures.Balance != 750 || result.Movement.Category != "Pago de crédito" {
		t.Errorf("result = %+v", result)
	}
}

func TestRegisterCreditPaymentRules(t *testing.T) {
	valid := request.RegisterCreditPaymentRequest{Amount: 100, Date: "2026-02-15", Method: "Efectivo"}

	cases := []struct {
		name   string
		mutate func(*request.RegisterCreditPaymentRequest)
		want   error
	}{
		{"monto cero", func(r *request.RegisterCreditPaymentRequest) { r.Amount = 0 }, ErrInvalidPaymentAmount},
		{"monto bajo un centavo", func(r *request.RegisterCreditPaymentRequest) { r.Amount = 0.004 }, ErrInvalidPaymentAmount},
		{"sin fecha", func(r *request.RegisterCreditPaymentRequest) { r.Date = "" }, ErrInvalidDate},
		{"método inválido", func(r *request.RegisterCreditPaymentRequest) { r.Method = "Depósito" }, ErrInvalidPaymentMethod},
		{"mayor al saldo", func(r *request.RegisterCreditPaymentRequest) { r.Amount = 1000.01 }, domain.ErrAmountExceedsBalance},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{stored: storedCredit()}
			req := valid
			tc.mutate(&req)

			if _, err := NewRegisterCreditPaymentUseCase(repo).Execute(context.Background(), "CRED-001", req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.payment != nil {
				t.Error("must not register an invalid payment")
			}
		})
	}
}

func TestRegisterCreditPaymentOnSettledCredit(t *testing.T) {
	credit := storedCredit()
	credit.Payments = []entities.Payment{{Amount: 1000, Principal: 1000}}
	repo := &fakeRepository{stored: credit}

	_, err := NewRegisterCreditPaymentUseCase(repo).Execute(context.Background(), "CRED-001", request.RegisterCreditPaymentRequest{
		Amount: 1, Date: "2026-02-15", Method: "Efectivo",
	})
	if !errors.Is(err, domain.ErrCreditSettled) {
		t.Errorf("err = %v, want ErrCreditSettled", err)
	}
}

func TestRegisterCreditPaymentNotFound(t *testing.T) {
	_, err := NewRegisterCreditPaymentUseCase(&fakeRepository{}).Execute(context.Background(), "x", request.RegisterCreditPaymentRequest{
		Amount: 1, Date: "2026-02-15", Method: "Efectivo",
	})
	if !errors.Is(err, domain.ErrCreditNotFound) {
		t.Errorf("err = %v", err)
	}
}
