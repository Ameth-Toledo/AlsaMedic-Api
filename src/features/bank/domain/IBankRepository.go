package domain

import (
	"context"
	"time"

	"AlsaMedic-Api/src/features/bank/domain/entities"
)

type IBankRepository interface {
	// Totals suma todo el libro: ingresos y egresos.
	Totals(ctx context.Context) (income float64, expense float64, err error)
	// CategoryTotals suma el libro por categoría; las categorías sin movimientos no aparecen.
	CategoryTotals(ctx context.Context, categories ...string) (map[string]float64, error)
	// MonthlyTotals agrupa por mes los movimientos con from <= fecha < to.
	MonthlyTotals(ctx context.Context, from time.Time, to time.Time) ([]entities.MonthTotal, error)
	// Recent devuelve los movimientos más recientes primero.
	Recent(ctx context.Context, limit int) ([]entities.Movement, error)
	// InventoryCost es el valor del inventario a costo: existencias × costo.
	InventoryCost(ctx context.Context) (float64, error)
}
