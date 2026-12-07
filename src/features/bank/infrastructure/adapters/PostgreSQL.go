package adapters

import (
	"context"
	"time"

	"AlsaMedic-Api/src/features/bank/domain/entities"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

func (p *PostgreSQL) Totals(ctx context.Context) (float64, float64, error) {
	var income, expense float64
	err := p.pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(amount) FILTER (WHERE type = 'Ingreso'), 0)::float8,
			COALESCE(SUM(amount) FILTER (WHERE type = 'Egreso'), 0)::float8
		FROM transactions
	`).Scan(&income, &expense)

	return income, expense, err
}

func (p *PostgreSQL) CategoryTotals(ctx context.Context, categories ...string) (map[string]float64, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT category, SUM(amount)::float8 FROM transactions WHERE category = ANY($1) GROUP BY category
	`, categories)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := make(map[string]float64, len(categories))
	for rows.Next() {
		var category string
		var amount float64
		if err := rows.Scan(&category, &amount); err != nil {
			return nil, err
		}
		totals[category] = amount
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

func (p *PostgreSQL) Recent(ctx context.Context, limit int) ([]entities.Movement, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id::text, number, folio, date, type, amount::float8, category, concept
		FROM transactions_ledger
		ORDER BY date DESC, number DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movements := make([]entities.Movement, 0, limit)
	for rows.Next() {
		var movement entities.Movement
		if err := rows.Scan(&movement.ID, &movement.Number, &movement.Folio, &movement.Date, &movement.Type,
			&movement.Amount, &movement.Category, &movement.Concept); err != nil {
			return nil, err
		}
		movements = append(movements, movement)
	}

	return movements, rows.Err()
}

func (p *PostgreSQL) InventoryCost(ctx context.Context) (float64, error) {
	var cost float64
	err := p.pool.QueryRow(ctx, `SELECT COALESCE(SUM(stock * cost), 0)::float8 FROM products`).Scan(&cost)

	return cost, err
}
