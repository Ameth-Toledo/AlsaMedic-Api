// Package calendar reúne el manejo de fechas que comparten las lecturas calculadas.
package calendar

import (
	"fmt"
	"strings"
	"time"
)

const DateLayout = "2006-01-02"

var monthLabels = [...]string{"Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"}

// Month es un mes calendario: Start es su primer día y End el primer día del mes siguiente.
type Month struct {
	Key   string // AAAA-MM
	Label string // Ene, Feb, ...
	Start time.Time
	End   time.Time
}

// Date devuelve solo la fecha (sin hora) en UTC, para comparar días sin zonas horarias.
func Date(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

// ParseToday interpreta el "hoy" que manda el cliente (AAAA-MM-DD). El servidor no conoce la
// zona horaria del usuario, así que el cliente puede fijarlo; si no viene se usa now.
func ParseToday(value string, now time.Time) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return Date(now), nil
	}

	parsed, err := time.Parse(DateLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q: %w", value, err)
	}

	return parsed, nil
}

// LastMonths devuelve los últimos n meses, del más antiguo al de today (incluido).
func LastMonths(today time.Time, n int) []Month {
	months := make([]Month, 0, n)

	for index := 0; index < n; index++ {
		start := time.Date(today.Year(), today.Month()-time.Month(n-1-index), 1, 0, 0, 0, 0, time.UTC)
		months = append(months, Month{
			Key:   start.Format("2006-01"),
			Label: monthLabels[start.Month()-1],
			Start: start,
			End:   start.AddDate(0, 1, 0),
		})
	}

	return months
}
