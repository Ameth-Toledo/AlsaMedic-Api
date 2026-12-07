package adapters

import (
	"context"
	"errors"

	"AlsaMedic-Api/src/features/suppliers/domain"
	"AlsaMedic-Api/src/features/suppliers/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	foreignKeyViolation = "23503"
	invalidTextFormat   = "22P02"
)

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

// hasPgCode indica si el error viene de PostgreSQL con ese código SQLSTATE.
func hasPgCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

func (p *PostgreSQL) Save(ctx context.Context, supplier *entities.Supplier) error {
	query := `
		INSERT INTO suppliers (name, contact, phone, email, rfc, address, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id::text, number, code, created_at, updated_at
	`

	return p.pool.QueryRow(
		ctx,
		query,
		supplier.Name,
		supplier.Contact,
		supplier.Phone,
		supplier.Email,
		supplier.RFC,
		supplier.Address,
		supplier.Notes,
	).Scan(&supplier.ID, &supplier.Number, &supplier.Code, &supplier.CreatedAt, &supplier.UpdatedAt)
}

func (p *PostgreSQL) Update(ctx context.Context, supplier *entities.Supplier) error {
	query := `
		UPDATE suppliers
		SET
			name = $2,
			contact = $3,
			phone = $4,
			email = $5,
			rfc = $6,
			address = $7,
			notes = $8
		WHERE id = $1::uuid
		RETURNING id::text, number, code, created_at, updated_at
	`

	err := p.pool.QueryRow(
		ctx,
		query,
		supplier.ID,
		supplier.Name,
		supplier.Contact,
		supplier.Phone,
		supplier.Email,
		supplier.RFC,
		supplier.Address,
		supplier.Notes,
	).Scan(&supplier.ID, &supplier.Number, &supplier.Code, &supplier.CreatedAt, &supplier.UpdatedAt)

	// Un id que no es UUID no puede existir: se trata como no encontrado.
	if errors.Is(err, pgx.ErrNoRows) || hasPgCode(err, invalidTextFormat) {
		return domain.ErrSupplierNotFound
	}

	return err
}

func (p *PostgreSQL) Delete(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM suppliers WHERE id = $1::uuid`, id)
	if err != nil {
		switch {
		case hasPgCode(err, foreignKeyViolation):
			return domain.ErrSupplierInUse
		case hasPgCode(err, invalidTextFormat):
			return domain.ErrSupplierNotFound
		}
		return err
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrSupplierNotFound
	}

	return nil
}

func (p *PostgreSQL) FindByID(ctx context.Context, id string) (*entities.Supplier, error) {
	query := `
		SELECT
			id::text, number, code, name, contact, phone, email, rfc, address, notes,
			created_at, updated_at
		FROM suppliers
		WHERE id = $1::uuid
	`

	var supplier entities.Supplier
	err := p.pool.QueryRow(ctx, query, id).Scan(
		&supplier.ID,
		&supplier.Number,
		&supplier.Code,
		&supplier.Name,
		&supplier.Contact,
		&supplier.Phone,
		&supplier.Email,
		&supplier.RFC,
		&supplier.Address,
		&supplier.Notes,
		&supplier.CreatedAt,
		&supplier.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) || hasPgCode(err, invalidTextFormat) {
		return nil, domain.ErrSupplierNotFound
	}
	if err != nil {
		return nil, err
	}

	return &supplier, nil
}

func (p *PostgreSQL) FindAll(ctx context.Context) ([]entities.Supplier, error) {
	query := `
		SELECT
			id::text, number, code, name, contact, phone, email, rfc, address, notes,
			created_at, updated_at
		FROM suppliers
		ORDER BY lower(name), number
	`

	rows, err := p.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	suppliers := make([]entities.Supplier, 0)
	for rows.Next() {
		var supplier entities.Supplier
		if err := rows.Scan(
			&supplier.ID,
			&supplier.Number,
			&supplier.Code,
			&supplier.Name,
			&supplier.Contact,
			&supplier.Phone,
			&supplier.Email,
			&supplier.RFC,
			&supplier.Address,
			&supplier.Notes,
			&supplier.CreatedAt,
			&supplier.UpdatedAt,
		); err != nil {
			return nil, err
		}
		suppliers = append(suppliers, supplier)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return suppliers, nil
}
