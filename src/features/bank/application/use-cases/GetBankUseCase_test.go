package usecases

import (
	"context"
	"testing"
	"time"

	"AlsaMedic-Api/src/features/bank/application/dtos/request"
	"AlsaMedic-Api/src/features/bank/domain/entities"
)

type fakeRepository struct {
	income, expense float64
	categories      map[string]float64
	monthly         []entities.MonthTotal
	recent          []entities.Movement
	inventory       float64
}

func (f *fakeRepository) Totals(context.Context) (float64, float64, error) {
	return f.income, f.expense, nil
}

func (f *fakeRepository) CategoryTotals(context.Context, ...string) (map[string]float64, error) {
	return f.categories, nil
}

func (f *fakeRepository) MonthlyTotals(context.Context, time.Time, time.Time) ([]entities.MonthTotal, error) {
	return f.monthly, nil
}

func (f *fakeRepository) Recent(context.Context, int) ([]entities.Movement, error) {
	return f.recent, nil
}

func (f *fakeRepository) InventoryCost(context.Context) (float64, error) { return f.inventory, nil }

func TestBankOverview(t *testing.T) {
	repo := &fakeRepository{
		income: 5000.505, expense: 1200,
		categories: map[string]float64{"Crédito recibido": 1000},
		monthly: []entities.MonthTotal{
			{Key: "2026-11", Income: 300, Expense: 100},
			{Key: "2026-12", Income: 900, Expense: 250},
		},
		inventory: 321.12,
	}

	uc := NewGetBankUseCase(repo)
	result, err := uc.Execute(context.Background(), request.GetBankQuery{Today: "2026-12-06"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Totals.Income != 5000.51 || result.Totals.Balance != 3800.51 {
		t.Errorf("totals = %+v", result.Totals)
	}
	if result.CreditIncome != 1000 || result.CreditPayments != 0 || result.InventoryCost != 321.12 {
		t.Errorf("credit/inventory = %v %v %v", result.CreditIncome, result.CreditPayments, result.InventoryCost)
	}

	// Siempre seis meses; los que no tienen movimientos van en cero.
	if len(result.CashFlow) != 6 || result.CashFlow[0].Key != "2026-07" || result.CashFlow[5].Key != "2026-12" {
		t.Fatalf("cash flow = %+v", result.CashFlow)
	}
	if result.CashFlow[2].Income != 0 || result.CashFlow[4].Income != 300 {
		t.Errorf("cash flow = %+v", result.CashFlow)
	}

	trend := result.Trend
	if trend.Income != 900 || trend.Expense != 250 || trend.Net != 650 {
		t.Errorf("trend = %+v", trend)
	}
	if trend.NetChange == nil || *trend.NetChange != 450 { // 650 − 200
		t.Errorf("net change = %v", trend.NetChange)
	}
	if len(trend.Series) != 6 || trend.Series[4] != 200 || trend.Series[5] != 650 {
		t.Errorf("series = %v", trend.Series)
	}
}

func TestBankOverviewWithoutData(t *testing.T) {
	result, err := NewGetBankUseCase(&fakeRepository{}).Execute(context.Background(), request.GetBankQuery{Today: "2026-01-31"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Totals.Balance != 0 || result.Recent == nil || len(result.CashFlow) != 6 || result.CashFlow[0].Key != "2025-08" {
		t.Errorf("result = %+v", result)
	}
	if result.Trend.NetChange == nil || *result.Trend.NetChange != 0 {
		t.Errorf("net change = %v", result.Trend.NetChange)
	}
}

func TestBankInvalidDate(t *testing.T) {
	if _, err := NewGetBankUseCase(&fakeRepository{}).Execute(context.Background(), request.GetBankQuery{Today: "31/01/2026"}); err != ErrInvalidDate {
		t.Errorf("err = %v", err)
	}
}
