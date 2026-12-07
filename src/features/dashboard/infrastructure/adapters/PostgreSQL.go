package adapters

import (
	"context"
	"time"

	"AlsaMedic-Api/src/features/dashboard/domain/entities"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

// Position reúne las cifras base del balance en una sola consulta.
func (p *PostgreSQL) Position(ctx context.Context) (entities.Position, error) {
	var position entities.Position

	err := p.pool.QueryRow(ctx, `
		SELECT
			(SELECT COALESCE(SUM(CASE WHEN type = 'Ingreso' THEN amount ELSE -amount END), 0) FROM transactions)::float8,
			(SELECT COALESCE(SUM(GREATEST(ROUND(total, 2) - credited - paid, 0)), 0) FROM sales_summary)::float8,
			(SELECT COALESCE(SUM(GREATEST(b.balance, 0)), 0) FROM (
				SELECT COALESCE(pu.invested, 0) - COALESCE(pa.paid, 0) AS balance
				FROM suppliers s
				LEFT JOIN (
					SELECT supplier_id, SUM(subtotal + shipping + tax - iva_withheld - isr_withheld) AS invested
					FROM purchases GROUP BY supplier_id
				) pu ON pu.supplier_id = s.id
				LEFT JOIN (SELECT supplier_id, SUM(amount) AS paid FROM supplier_payments GROUP BY supplier_id) pa ON pa.supplier_id = s.id
			) b)::float8,
			(SELECT COALESCE(SUM(GREATEST(c.amount - COALESCE(cp.principal, 0), 0)), 0)
				FROM credits c
				LEFT JOIN (SELECT credit_id, SUM(principal) AS principal FROM credit_payments GROUP BY credit_id) cp ON cp.credit_id = c.id)::float8,
			(SELECT COALESCE(SUM(stock * cost), 0) FROM products)::float8,
			(SELECT COALESCE(SUM(subtotal + shipping + tax - iva_withheld - isr_withheld), 0) FROM purchases)::float8,
			(SELECT COUNT(*) FROM clients),
			(SELECT COUNT(*) FROM suppliers)
	`).Scan(&position.Banks, &position.Receivables, &position.Payables, &position.Credits, &position.Inventory,
		&position.InvestedHistorical, &position.ClientsCount, &position.SuppliersCount)

	return position, err
}

func (p *PostgreSQL) MonthlyTotals(ctx context.Context, from time.Time, to time.Time) ([]entities.MonthTotal, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT to_char(date, 'YYYY-MM'),
			COALESCE(SUM(amount) FILTER (WHERE type = 'Ingreso'), 0)::float8,
			COALESCE(SUM(amount) FILTER (WHERE type = 'Egreso'), 0)::float8
		FROM transactions
		WHERE date >= $1::date AND date < $2::date
		GROUP BY 1
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := make([]entities.MonthTotal, 0)
	for rows.Next() {
		var total entities.MonthTotal
		if err := rows.Scan(&total.Key, &total.Income, &total.Expense); err != nil {
			return nil, err
		}
		totals = append(totals, total)
	}

	return totals, rows.Err()
}

func (p *PostgreSQL) SalesByType(ctx context.Context) (float64, float64, error) {
	var products, services float64
	err := p.pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(quantity * unit_price) FILTER (WHERE type = 'Producto'), 0)::float8,
			COALESCE(SUM(quantity * unit_price) FILTER (WHERE type <> 'Producto'), 0)::float8
		FROM sale_concepts
	`).Scan(&products, &services)

	return products, services, err
}

func (p *PostgreSQL) AccountsReceivable(ctx context.Context, limit int) ([]entities.AccountReceivable, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT c.id::text, c.name, SUM(GREATEST(ROUND(s.total, 2) - s.credited - s.paid, 0))::float8 AS balance
		FROM sales_summary s
		JOIN clients c ON c.id = s.client_id
		GROUP BY c.id, c.name
		HAVING SUM(GREATEST(ROUND(s.total, 2) - s.credited - s.paid, 0)) > 0
		ORDER BY balance DESC, c.name
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	accounts := make([]entities.AccountReceivable, 0, limit)
	for rows.Next() {
		var account entities.AccountReceivable
		if err := rows.Scan(&account.ClientID, &account.Client, &account.Balance); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	return accounts, rows.Err()
}

func (p *PostgreSQL) RecentSales(ctx context.Context, limit int) ([]entities.RecentSale, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT s.folio, c.name, ROUND(s.total, 2)::float8,
			GREATEST(ROUND(s.total, 2) - s.credited - s.paid, 0)::float8
		FROM sales_summary s
		JOIN clients c ON c.id = s.client_id
		ORDER BY s.date DESC, regexp_replace(s.folio, '\D', '', 'g')::int DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sales := make([]entities.RecentSale, 0, limit)
	for rows.Next() {
		var sale entities.RecentSale
		if err := rows.Scan(&sale.Folio, &sale.Client, &sale.Total, &sale.Balance); err != nil {
			return nil, err
		}
		sales = append(sales, sale)
	}

	return sales, rows.Err()
}

func (p *PostgreSQL) LowStock(ctx context.Context, limit int) ([]entities.LowStockItem, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id::text, name, stock::float8, minimum_stock::float8
		FROM products
		WHERE stock <= minimum_stock
		ORDER BY stock - minimum_stock, name
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]entities.LowStockItem, 0, limit)
	for rows.Next() {
		var item entities.LowStockItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Stock, &item.Minimum); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
