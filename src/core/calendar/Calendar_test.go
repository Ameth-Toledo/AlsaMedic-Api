package calendar

import (
	"testing"
	"time"
)

func TestLastMonthsCrossesYear(t *testing.T) {
	months := LastMonths(time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC), 6)

	want := []string{"2025-09", "2025-10", "2025-11", "2025-12", "2026-01", "2026-02"}
	for i, month := range months {
		if month.Key != want[i] {
			t.Errorf("month %d = %s, want %s", i, month.Key, want[i])
		}
	}

	if months[3].Label != "Dic" || months[5].Label != "Feb" {
		t.Errorf("labels = %s / %s", months[3].Label, months[5].Label)
	}
	if !months[5].End.Equal(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("end = %v", months[5].End)
	}
}

func TestLastMonthsFromEndOfMonth(t *testing.T) {
	// El 31 no debe desbordar al mes siguiente al restar meses.
	months := LastMonths(time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC), 3)
	if months[0].Key != "2026-01" || months[1].Key != "2026-02" || months[2].Key != "2026-03" {
		t.Errorf("months = %+v", months)
	}
}

func TestParseToday(t *testing.T) {
	now := time.Date(2026, 12, 6, 23, 30, 0, 0, time.FixedZone("x", -6*3600))

	got, err := ParseToday("", now)
	if err != nil || got.Format(DateLayout) != "2026-12-06" {
		t.Errorf("default = %v, %v", got, err)
	}

	got, err = ParseToday(" 2026-01-15 ", now)
	if err != nil || got.Format(DateLayout) != "2026-01-15" {
		t.Errorf("explicit = %v, %v", got, err)
	}

	if _, err := ParseToday("ayer", now); err == nil {
		t.Error("expected an error for an invalid date")
	}
}
