package entities

import "testing"

func sale(total float64, paid []float64, credited []float64) *Sale {
	s := &Sale{Concepts: []Concept{{Quantity: 1, UnitPrice: total}}}
	for _, amount := range paid {
		s.Payments = append(s.Payments, Payment{Amount: amount})
	}
	for _, amount := range credited {
		s.CreditNotes = append(s.CreditNotes, CreditNote{Amount: amount})
	}
	return s
}

func TestSaleBalanceAndStatus(t *testing.T) {
	cases := []struct {
		name        string
		sale        *Sale
		wantBalance float64
		wantStatus  string
	}{
		{"sin movimientos", sale(1000, nil, nil), 1000, StatusPending},
		{"abono parcial", sale(1000, []float64{300}, nil), 700, StatusPartial},
		{"solo nota de crédito es parcial", sale(1000, nil, []float64{200}), 800, StatusPartial},
		{"abono y nota", sale(1000, []float64{300}, []float64{100}), 600, StatusPartial},
		{"pagada con abonos", sale(1000, []float64{400, 600}, nil), 0, StatusPaid},
		{"pagada con abono y nota", sale(1000, []float64{900}, []float64{100}), 0, StatusPaid},
		{"total cero queda pagada", sale(0, nil, nil), 0, StatusPaid},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.sale.Balance(); got != tc.wantBalance {
				t.Errorf("balance = %v, want %v", got, tc.wantBalance)
			}
			if got := tc.sale.Status(); got != tc.wantStatus {
				t.Errorf("status = %q, want %q", got, tc.wantStatus)
			}
		})
	}
}

func TestSaleTotalRoundsToCents(t *testing.T) {
	s := &Sale{Concepts: []Concept{
		{Quantity: 2.5, UnitPrice: 100.46},
		{Quantity: 1, UnitPrice: 300},
	}}

	if got := s.Total(); got != 551.15 {
		t.Errorf("total = %v, want 551.15", got)
	}
	if got := s.Paid(); got != 0 {
		t.Errorf("paid = %v", got)
	}
}

func TestSaleBalanceNeverNegative(t *testing.T) {
	if got := sale(100, []float64{150}, nil).Balance(); got != 0 {
		t.Errorf("balance = %v, want 0", got)
	}
}
