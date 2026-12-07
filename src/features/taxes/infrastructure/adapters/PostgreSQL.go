package adapters

import (
	"context"
	"time"

	"AlsaMedic-Api/src/features/taxes/domain/entities"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

func (p *PostgreSQL) FindPurchases(ctx context.Context, from *time.Time, to *time.Time) ([]entities.Purchase, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id::text, date, supplier_name, concept, subtotal::float8, shipping::float8,
			iva::float8, iva_withheld::float8, isr_withheld::float8, total::float8
		FROM tax_purchases
		WHERE (iva > 0 OR iva_withheld > 0 OR isr_withheld > 0)
		  AND ($1::date IS NULL OR date >= $1::date)
		  AND ($2::date IS NULL OR date < $2::date)
		ORDER BY date DESC, id
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	purchases := make([]entities.Purchase, 0)
	for rows.Next() {
		var purchase entities.Purchase
		if err := rows.Scan(&purchase.ID, &purchase.Date, &purchase.SupplierName, &purchase.Concept,
			&purchase.Subtotal, &purchase.Shipping, &purchase.Iva, &purchase.IvaWithheld,
			&purchase.IsrWithheld, &purchase.Total); err != nil {
			return nil, err
		}
		purchases = append(purchases, purchase)
	}

	return purchases, rows.Err()
}
