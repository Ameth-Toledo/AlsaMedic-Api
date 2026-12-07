package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"AlsaMedic-Api/src/features/taxes/application/dtos/request"
	"AlsaMedic-Api/src/features/taxes/domain/entities"
)

type fakeRepository struct {
	from, to *time.Time
	items    []entities.Purchase
}

func (f *fakeRepository) FindPurchases(_ context.Context, from *time.Time, to *time.Time) ([]entities.Purchase, error) {
	f.from, f.to = from, to
	return f.items, nil
}

func newUseCase(repo *fakeRepository) *GetTaxesUseCase {
	uc := NewGetTaxesUseCase(repo)
	uc.now = func() time.Time { return time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC) }
	return uc
}

func TestPeriodsUseTheReferenceDate(t *testing.T) {
	cases := []struct {
		period, today, wantFrom, wantTo string
	}{
		{"", "", "", ""},
		{"historic", "2026-12-06", "", ""},
		{"month", "2026-12-06", "2026-12-01", "2027-01-01"},
		{"month", "2026-02-15", "2026-02-01", "2026-03-01"},
		{"year", "2026-12-06", "2026-01-01", "2027-01-01"},
		{"month", "", "2026-12-01", "2027-01-01"}, // sin today usa la fecha del servidor
	}

	for _, tc := range cases {
		t.Run(tc.period+"/"+tc.today, func(t *testing.T) {
			repo := &fakeRepository{}
			if _, err := newUseCase(repo).Execute(context.Background(), request.GetTaxesQuery{Period: tc.period, Today: tc.today}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			check := func(name string, got *time.Time, want string) {
				switch {
				case want == "" && got != nil:
					t.Errorf("%s = %v, want open", name, got)
				case want != "" && (got == nil || got.Format("2006-01-02") != want):
					t.Errorf("%s = %v, want %s", name, got, want)
				}
			}
			check("from", repo.from, tc.wantFrom)
			check("to", repo.to, tc.wantTo)
		})
	}
}

func TestInvalidInputs(t *testing.T) {
	uc := newUseCase(&fakeRepository{})

	if _, err := uc.Execute(context.Background(), request.GetTaxesQuery{Period: "decade"}); !errors.Is(err, ErrInvalidPeriod) {
		t.Errorf("err = %v", err)
	}
	if _, err := uc.Execute(context.Background(), request.GetTaxesQuery{Today: "ayer"}); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("err = %v", err)
	}
}

func TestTotals(t *testing.T) {
	repo := &fakeRepository{items: []entities.Purchase{
		{ID: "a", Date: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Subtotal: 100.10, Shipping: 10, Iva: 16.02, IvaWithheld: 1.5, IsrWithheld: 2.25, Total: 122.37},
		{ID: "b", Date: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), Subtotal: 200, Iva: 32, Total: 232},
	}}

	result, err := newUseCase(repo).Execute(context.Background(), request.GetTaxesQuery{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	totals := result.Totals
	if totals.Subtotal != 300.10 || totals.Shipping != 10 || totals.Iva != 48.02 || totals.IvaWithheld != 1.5 ||
		totals.IsrWithheld != 2.25 || totals.TotalWithheld != 3.75 || totals.Total != 354.37 {
		t.Errorf("totals = %+v", totals)
	}
	if result.Period != "historic" || len(result.Purchases) != 2 || result.Purchases[0].Date != "2026-12-01" {
		t.Errorf("result = %+v", result)
	}
}

func TestEmptyListIsNotNull(t *testing.T) {
	result, _ := newUseCase(&fakeRepository{}).Execute(context.Background(), request.GetTaxesQuery{})
	if result.Purchases == nil {
		t.Error("purchases must be an empty list, not null")
	}
}
