package adapters

import (
	"context"
	"errors"
	"time"

	"AlsaMedic-Api/src/features/reports/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultBusinessName = "Alsa Medic"

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

func (p *PostgreSQL) BusinessName(ctx context.Context) (string, error) {
	var name string
	err := p.pool.QueryRow(ctx, `SELECT business_name FROM business_settings WHERE id`).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultBusinessName, nil
	}

	return name, err
}

func (p *PostgreSQL) Totals(ctx context.Context) (float64, float64, int, error) {
	var income, expense float64
	var count int
	err := p.pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(amount) FILTER (WHERE type = 'Ingreso'), 0)::float8,
			COALESCE(SUM(amount) FILTER (WHERE type = 'Egreso'), 0)::float8,
			COUNT(*)
		FROM transactions
	`).Scan(&income, &expense, &count)

	return income, expense, count, err
}

func (p *PostgreSQL) CategoryTotals(ctx context.Context) ([]entities.CategoryTotal, error) {
	// Un cobro de venta cuenta como Productos o Servicios según lo que predomine en sus conceptos
	// (Productos si empatan); una venta sin conceptos cae en "Otros ingresos".
	rows, err := p.pool.Query(ctx, `
		SELECT t.type,
			CASE WHEN t.sale_payment_id IS NULL THEN t.category ELSE COALESCE(d.category, 'Otros ingresos') END,
			SUM(t.amount)::float8
		FROM transactions t
		LEFT JOIN sale_payments sp ON sp.id = t.sale_payment_id
		LEFT JOIN LATERAL (
			SELECT CASE
				WHEN SUM(CASE WHEN c.type = 'Producto' THEN c.quantity * c.unit_price ELSE 0 END)
				  >= SUM(CASE WHEN c.type <> 'Producto' THEN c.quantity * c.unit_price ELSE 0 END)
				THEN 'Productos' ELSE 'Servicios' END AS category
			FROM sale_concepts c
			WHERE c.sale_id = sp.sale_id
			HAVING COUNT(*) > 0
		) d ON TRUE
		GROUP BY 1, 2
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := make([]entities.CategoryTotal, 0)
	for rows.Next() {
		var total entities.CategoryTotal
		if err := rows.Scan(&total.Type, &total.Category, &total.Amount); err != nil {
			return nil, err
		}
		totals = append(totals, total)
	}

	return totals, rows.Err()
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

// Receivables es lo que los clientes deben: por venta, total − abonos − notas de crédito, sin bajar de cero.
func (p *PostgreSQL) Receivables(ctx context.Context) (float64, error) {
	var total float64
	err := p.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(GREATEST(ROUND(total, 2) - credited - paid, 0)), 0)::float8 FROM sales_summary
	`).Scan(&total)

	return total, err
}

// Payables es lo que se debe a proveedores; un saldo a favor de uno no resta deuda con otro.
func (p *PostgreSQL) Payables(ctx context.Context) (float64, error) {
	var total float64
	err := p.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(GREATEST(b.balance, 0)), 0)::float8 FROM (
			SELECT COALESCE(pu.invested, 0) - COALESCE(pa.paid, 0) AS balance
			FROM suppliers s
			LEFT JOIN (
				SELECT supplier_id, SUM(subtotal + shipping + tax - iva_withheld - isr_withheld) AS invested
				FROM purchases GROUP BY supplier_id
			) pu ON pu.supplier_id = s.id
			LEFT JOIN (SELECT supplier_id, SUM(amount) AS paid FROM supplier_payments GROUP BY supplier_id) pa ON pa.supplier_id = s.id
		) b
	`).Scan(&total)

	return total, err
}

func (p *PostgreSQL) InventoryValue(ctx context.Context) (float64, error) {
	var value float64
	err := p.pool.QueryRow(ctx, `SELECT COALESCE(SUM(stock * cost), 0)::float8 FROM products`).Scan(&value)

	return value, err
}

func (p *PostgreSQL) Projects(ctx context.Context) ([]entities.ProjectFigures, error) {
	// Facturado = total de sus ventas; cobrado = sus abonos; gastos = costo del inventario que salió
	// de los productos del proyecto.
	rows, err := p.pool.Query(ctx, `
		SELECT pr.id::text, pr.number, pr.name, pr.kind,
			COALESCE(s.billed, 0)::float8, COALESCE(s.collected, 0)::float8, COALESCE(e.expenses, 0)::float8
		FROM projects pr
		LEFT JOIN (
			SELECT project_id, SUM(ROUND(total, 2)) AS billed, SUM(paid) AS collected
			FROM sales_summary WHERE project_id IS NOT NULL GROUP BY project_id
		) s ON s.project_id = pr.id
		LEFT JOIN (
			SELECT pd.project_id, SUM(pd.cost * m.quantity) AS expenses
			FROM inventory_movements m
			JOIN products pd ON pd.id = m.product_id
			WHERE m.type = 'Salida' AND pd.project_id IS NOT NULL
			GROUP BY pd.project_id
		) e ON e.project_id = pr.id
		ORDER BY pr.number
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := make([]entities.ProjectFigures, 0)
	for rows.Next() {
		var project entities.ProjectFigures
		if err := rows.Scan(&project.ID, &project.Number, &project.Name, &project.Kind,
			&project.Billed, &project.Collected, &project.Expenses); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}

	return projects, rows.Err()
}
