package usecases

import (
	"context"
	"testing"
	"time"

	"AlsaMedic-Api/src/features/reports/application/dtos/request"
	"AlsaMedic-Api/src/features/reports/domain/entities"
)

type fakeRepository struct {
	income, expense float64
	count           int
	categories      []entities.CategoryTotal
	monthly         []entities.MonthTotal
	projects        []entities.ProjectFigures
}

func (f *fakeRepository) BusinessName(context.Context) (string, error) { return "Alsa", nil }
func (f *fakeRepository) Totals(context.Context) (float64, float64, int, error) {
	return f.income, f.expense, f.count, nil
}
func (f *fakeRepository) CategoryTotals(context.Context) ([]entities.CategoryTotal, error) {
	return f.categories, nil
}
func (f *fakeRepository) MonthlyTotals(context.Context, time.Time, time.Time) ([]entities.MonthTotal, error) {
	return f.monthly, nil
}
func (f *fakeRepository) Receivables(context.Context) (float64, error)    { return 1000, nil }
func (f *fakeRepository) Payables(context.Context) (float64, error)       { return 400.25, nil }
func (f *fakeRepository) InventoryValue(context.Context) (float64, error) { return 99.5, nil }
func (f *fakeRepository) Projects(context.Context) ([]entities.ProjectFigures, error) {
	return f.projects, nil
}

func TestReports(t *testing.T) {
	repo := &fakeRepository{
		income: 2000, expense: 500, count: 7,
		categories: []entities.CategoryTotal{
			{Type: "Ingreso", Category: "Servicios", Amount: 500},
			{Type: "Ingreso", Category: "Productos", Amount: 1500},
			{Type: "Egreso", Category: "Renta", Amount: 200},
			{Type: "Egreso", Category: "Nómina", Amount: 200},
			{Type: "Egreso", Category: "Servicios", Amount: 100},
		},
		monthly: []entities.MonthTotal{{Key: "2026-12", Income: 1800.4, Expense: 300}},
		projects: []entities.ProjectFigures{
			{ID: "p1", Number: 1, Name: "Alpha", Kind: "Productos", Billed: 1000, Collected: 600, Expenses: 250.5},
			{ID: "p2", Number: 2, Name: "Beta", Kind: "Servicios", Billed: 0, Collected: 0, Expenses: 80},
		},
	}

	result, err := NewGetReportsUseCase(repo).Execute(context.Background(), request.GetReportsQuery{Today: "2026-12-15"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s := result.IncomeStatement; s.Income != 2000 || s.Expenses != 500 || s.Profit != 1500 || s.Margin != 75 || s.MovementCount != 7 {
		t.Errorf("statement = %+v", s)
	}
	if p := result.FinancialPosition; p.Receivables != 1000 || p.Payables != 400.25 || p.Inventory != 99.5 || p.Net != 599.75 {
		t.Errorf("position = %+v", p)
	}

	if len(result.MonthlyFlow) != 6 || result.MonthlyFlow[5].Month != "Dic" || result.MonthlyFlow[5].Income != 1800.4 || result.MonthlyFlow[0].Income != 0 {
		t.Errorf("flow = %+v", result.MonthlyFlow)
	}
	// El máximo de la serie es 1 800.40 → tope 2 000 y mitad 1 000.
	if got := result.FlowTicks; len(got) != 3 || got[1] != 1000 || got[2] != 2000 {
		t.Errorf("ticks = %v", got)
	}

	// Mayor monto primero; en empate, por nombre.
	if c := result.IncomeCategories; len(c) != 2 || c[0].Category != "Productos" || c[1].Category != "Servicios" {
		t.Errorf("income categories = %+v", c)
	}
	if c := result.ExpenseCategories; len(c) != 3 || c[0].Category != "Nómina" || c[1].Category != "Renta" || c[2].Category != "Servicios" {
		t.Errorf("expense categories = %+v", c)
	}

	if pr := result.ProjectPerformance; len(pr) != 2 || pr[0].Profit != 349.5 || pr[1].Profit != -80 || pr[1].Billed != 0 {
		t.Errorf("projects = %+v", pr)
	}
}

func TestReportsEmpty(t *testing.T) {
	result, err := NewGetReportsUseCase(&fakeRepository{}).Execute(context.Background(), request.GetReportsQuery{Today: "2026-12-15"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IncomeStatement.Margin != 0 || len(result.FlowTicks) != 2 || result.IncomeCategories == nil || result.ProjectPerformance == nil {
		t.Errorf("result = %+v", result)
	}
}

func TestReportsInvalidDate(t *testing.T) {
	if _, err := NewGetReportsUseCase(&fakeRepository{}).Execute(context.Background(), request.GetReportsQuery{Today: "x"}); err != ErrInvalidDate {
		t.Errorf("err = %v", err)
	}
}
