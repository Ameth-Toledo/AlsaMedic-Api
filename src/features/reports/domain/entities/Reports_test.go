package entities

import (
	"reflect"
	"testing"
)

func TestNetMargin(t *testing.T) {
	cases := []struct{ income, profit, want float64 }{
		{0, 0, 0},
		{-5, 10, 0},
		{1000, 250, 25},
		{3000, 1072.5, 35.8}, // 35.75 exacto: el frontend redondea hacia arriba
		{3, 1, 33.3},
		{3, 2, 66.7},
		{1000, -250, -25},
		{8, -1, -12.5}, // −12.5 exacto: Math.round del frontend lo deja en −12.5, no en −13
	}

	for _, tc := range cases {
		if got := NetMargin(tc.income, tc.profit); got != tc.want {
			t.Errorf("NetMargin(%v, %v) = %v, want %v", tc.income, tc.profit, got, tc.want)
		}
	}
}

func TestFlowAxisTicks(t *testing.T) {
	cases := []struct {
		maximum float64
		want    []float64
	}{
		{0, []float64{0, 1000}},
		{999, []float64{0, 1000}},
		{1500, []float64{0, 1000, 2000}},
		{4200, []float64{0, 3000, 5000}},
		// Tope 47 000; su mitad, 23 500, redondea a 24 000.
		{47000, []float64{0, 24000, 47000}},
		{20000, []float64{0, 10000, 20000}},
		{2400, []float64{0, 2000, 3000}},
	}

	for _, tc := range cases {
		if got := FlowAxisTicks(tc.maximum); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("FlowAxisTicks(%v) = %v, want %v", tc.maximum, got, tc.want)
		}
	}
}
