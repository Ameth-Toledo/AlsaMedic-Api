package entities

import (
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func newCredit(method string, amount, annualRate, fixedTotal float64, months int) *Credit {
	calc := CalculateCredit(amount, method, annualRate, fixedTotal, months)
	credit := &Credit{
		Method: method, Amount: amount, AnnualRate: annualRate, TermMonths: months,
		Installment: calc.Installment, TotalToPay: calc.TotalToPay, Interest: calc.TotalInterest,
		Date: date(2026, 1, 15),
	}
	credit.Schedule = BuildSchedule(credit)
	return credit
}

func TestCalculateCreditRate(t *testing.T) {
	calc := CalculateCredit(10000, MethodRate, 12, 0, 12)
	if calc.Installment != 888.49 {
		t.Errorf("installment = %v, want 888.49", calc.Installment)
	}
	if calc.TotalInterest <= 0 || calc.TotalToPay <= 10000 {
		t.Errorf("calc = %+v", calc)
	}
}

func TestCalculateCreditZeroRate(t *testing.T) {
	calc := CalculateCredit(1200, MethodRate, 0, 0, 12)
	if calc.Installment != 100 || calc.TotalToPay != 1200 || calc.TotalInterest != 0 {
		t.Errorf("calc = %+v", calc)
	}
}

func TestCalculateCreditFixed(t *testing.T) {
	calc := CalculateCredit(1000, MethodFixed, 0, 1200, 4)
	if calc.Installment != 300 || calc.TotalToPay != 1200 || calc.TotalInterest != 200 {
		t.Errorf("calc = %+v", calc)
	}
}

func TestCalculateCreditInvalidInputs(t *testing.T) {
	if calc := CalculateCredit(0, MethodRate, 10, 0, 12); calc != (Calculation{}) {
		t.Errorf("zero amount: %+v", calc)
	}
	if calc := CalculateCredit(1000, MethodRate, 10, 0, 0); calc != (Calculation{}) {
		t.Errorf("zero term: %+v", calc)
	}
}

func TestScheduleInvariants(t *testing.T) {
	cases := []*Credit{
		newCredit(MethodRate, 10000, 12, 0, 12),
		newCredit(MethodRate, 55555.55, 23.45, 0, 36),
		newCredit(MethodRate, 1000, 0, 0, 7),
		newCredit(MethodFixed, 1000, 0, 1200, 4),
		newCredit(MethodFixed, 1000, 0, 1000, 3),
		newCredit(MethodFixed, 99999.99, 0, 130000, 18),
	}

	for _, credit := range cases {
		if len(credit.Schedule) != credit.TermMonths {
			t.Fatalf("schedule has %d rows, want %d", len(credit.Schedule), credit.TermMonths)
		}

		principal, interest := 0.0, 0.0
		for _, row := range credit.Schedule {
			principal += row.Principal
			interest += row.Interest
			if RoundMoney(row.Principal+row.Interest) != row.Amount {
				t.Errorf("row %d amount %v != %v + %v", row.Number, row.Amount, row.Principal, row.Interest)
			}
		}

		if RoundMoney(principal) != credit.Amount {
			t.Errorf("%s: principal sum = %v, want %v", credit.Method, RoundMoney(principal), credit.Amount)
		}
		if last := credit.Schedule[len(credit.Schedule)-1]; last.Balance != 0 {
			t.Errorf("last balance = %v, want 0", last.Balance)
		}
	}
}

func TestScheduleFixedHasEvenInterest(t *testing.T) {
	credit := newCredit(MethodFixed, 1000, 0, 1200, 4)
	for _, row := range credit.Schedule {
		if row.Principal != 250 || row.Interest != 50 || row.Amount != 300 {
			t.Errorf("row = %+v", row)
		}
	}
}

func TestScheduleDueDates(t *testing.T) {
	credit := newCredit(MethodRate, 1000, 10, 0, 3)
	credit.Date = date(2026, 1, 31)
	credit.Schedule = BuildSchedule(credit)

	// 31 de enero + 1 mes no existe en febrero: pasa al 3 de marzo, como en el frontend.
	want := []time.Time{date(2026, 3, 3), date(2026, 3, 31), date(2026, 5, 1)}
	for i, row := range credit.Schedule {
		if !row.DueDate.Equal(want[i]) {
			t.Errorf("due date %d = %v, want %v", i+1, row.DueDate, want[i])
		}
	}
}

func TestFiguresAndSummary(t *testing.T) {
	credit := newCredit(MethodFixed, 1000, 0, 1200, 4)
	credit.Payments = []Payment{
		{Amount: 300, Principal: 250, Interest: 50},
		{Amount: 100, Principal: 80, Interest: 20},
	}

	f := credit.Figures()
	if f.Paid != 400 || f.PrincipalPaid != 330 || f.InterestPaid != 70 || f.Balance != 670 || f.IsSettled {
		t.Errorf("figures = %+v", f)
	}

	settled := &Credit{Amount: 500, Payments: []Payment{{Amount: 500, Principal: 500}}}
	if !settled.Figures().IsSettled {
		t.Error("credit with full principal paid must be settled")
	}

	s := Summarize([]Credit{*credit, *settled})
	if s.Total != 2 || s.Active != 1 || s.Payable != 670 || s.InterestPaid != 70 {
		t.Errorf("summary = %+v", s)
	}
}

func TestSplitPaymentFollowsSchedule(t *testing.T) {
	credit := newCredit(MethodFixed, 1000, 0, 1200, 4) // cuota 300 = 250 capital + 50 interés

	// Un pago de una cuota completa: 50 de interés y 250 de capital.
	if split := SplitPayment(credit, 300); split != (Split{Principal: 250, Interest: 50}) {
		t.Errorf("split = %+v", split)
	}

	// Un pago menor cubre primero el interés.
	if split := SplitPayment(credit, 30); split != (Split{Principal: 0, Interest: 30}) {
		t.Errorf("split = %+v", split)
	}
}

func TestSplitPaymentSequenceKeepsInvariants(t *testing.T) {
	credit := newCredit(MethodRate, 10000, 18, 0, 12)

	payments := []float64{500, 1200.35, 77.77, 3000, 640.64, 1000}
	for _, amount := range payments {
		split := SplitPayment(credit, amount)
		if RoundMoney(split.Principal+split.Interest) != amount {
			t.Fatalf("payment %v split into %+v does not add up", amount, split)
		}
		if split.Principal < 0 || split.Interest < 0 {
			t.Fatalf("negative split %+v", split)
		}
		credit.Payments = append(credit.Payments, Payment{Amount: amount, Principal: split.Principal, Interest: split.Interest})
	}

	balance := credit.Figures().Balance
	if balance <= 0 || balance >= credit.Amount {
		t.Fatalf("balance = %v, expected partial payoff", balance)
	}

	// El pago que liquida el saldo va completo a capital y deja el crédito liquidado.
	final := SplitPayment(credit, balance)
	if final.Principal != balance || final.Interest != 0 {
		t.Fatalf("final split = %+v, balance %v", final, balance)
	}
	credit.Payments = append(credit.Payments, Payment{Amount: balance, Principal: final.Principal, Interest: final.Interest})
	if !credit.Figures().IsSettled {
		t.Errorf("credit not settled: %+v", credit.Figures())
	}
}

func TestSplitPaymentZeroOrNegative(t *testing.T) {
	credit := newCredit(MethodRate, 1000, 10, 0, 6)
	if split := SplitPayment(credit, 0); split != (Split{}) {
		t.Errorf("split = %+v", split)
	}
	if split := SplitPayment(credit, -5); split != (Split{}) {
		t.Errorf("split = %+v", split)
	}
}
