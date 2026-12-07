package domain

import (
	"context"
	"time"

	"AlsaMedic-Api/src/features/reports/domain/entities"
)

type IReportsRepository interface {
	BusinessName(ctx context.Context) (string, error)
	// Totals suma todo el libro: ingresos, egresos y cuántos movimientos hay.
	Totals(ctx context.Context) (income float64, expense float64, count int, err error)
	// CategoryTotals agrupa el libro por tipo y categoría. Los cobros de venta se reparten en
	// Productos o Servicios según lo que predomine en la venta.
	CategoryTotals(ctx context.Context) ([]entities.CategoryTotal, error)
	MonthlyTotals(ctx context.Context, from time.Time, to time.Time) ([]entities.MonthTotal, error)
	Receivables(ctx context.Context) (float64, error)
	Payables(ctx context.Context) (float64, error)
	InventoryValue(ctx context.Context) (float64, error)
	// Projects devuelve el desempeño de cada proyecto, por número.
	Projects(ctx context.Context) ([]entities.ProjectFigures, error)
}
