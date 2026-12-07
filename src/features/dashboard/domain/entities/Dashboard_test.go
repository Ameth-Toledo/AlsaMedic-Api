package entities

import "testing"

func TestBuildOverview(t *testing.T) {
	overview := BuildOverview(Position{
		Banks: -3250.5, Receivables: 18400, Payables: 6200, Credits: 4500, Inventory: 22344.16, InvestedHistorical: 19244.41,
	})

	// disponible = −3250.5 + 18400 − 6200 − 4500 = 4449.5 ; patrimonio = + inventario ; utilidades = − invertido
	if overview.ProjectedAvailable != 4449.5 || overview.Patrimony != 26793.66 || overview.Utilities != 7549.25 {
		t.Errorf("overview = %+v", overview)
	}
}

func TestBuildRevenueMix(t *testing.T) {
	cases := []struct {
		products, services float64
		want               RevenueMix
	}{
		{0, 0, RevenueMix{}},
		{680, 320, RevenueMix{Products: 68, Services: 32}},
		{1, 2, RevenueMix{Products: 33.3, Services: 66.7}},
		{100, 0, RevenueMix{Products: 100, Services: 0}},
		{0, 50, RevenueMix{Products: 0, Services: 100}},
	}

	for _, tc := range cases {
		got := BuildRevenueMix(tc.products, tc.services)
		if got != tc.want {
			t.Errorf("BuildRevenueMix(%v, %v) = %+v, want %+v", tc.products, tc.services, got, tc.want)
		}
		if got.Products+got.Services != 0 && got.Products+got.Services != 100 {
			t.Errorf("mix %+v does not add up to 100", got)
		}
	}
}

func TestRecentSaleStatus(t *testing.T) {
	if (RecentSale{Balance: 0.01}).Status() != SaleStatusPending || (RecentSale{Balance: 0}).Status() != SaleStatusPaid {
		t.Error("a sale with balance is Pendiente, one without is Pagado")
	}
}
