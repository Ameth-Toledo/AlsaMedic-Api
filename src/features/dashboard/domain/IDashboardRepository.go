package domain

import (
	"context"
	"time"

	"AlsaMedic-Api/src/features/dashboard/domain/entities"
)

type IDashboardRepository interface {
	Position(ctx context.Context) (entities.Position, error)
	MonthlyTotals(ctx context.Context, from time.Time, to time.Time) ([]entities.MonthTotal, error)
	// SalesByType suma lo vendido en conceptos de productos y de servicios.
	SalesByType(ctx context.Context) (products float64, services float64, err error)
	// AccountsReceivable lista los clientes con saldo, del mayor al menor.
	AccountsReceivable(ctx context.Context, limit int) ([]entities.AccountReceivable, error)
	// RecentSales devuelve las ventas más recientes primero.
	RecentSales(ctx context.Context, limit int) ([]entities.RecentSale, error)
	// LowStock lista los productos con existencias en el mínimo o por debajo, los más escasos primero.
	LowStock(ctx context.Context, limit int) ([]entities.LowStockItem, error)
}
