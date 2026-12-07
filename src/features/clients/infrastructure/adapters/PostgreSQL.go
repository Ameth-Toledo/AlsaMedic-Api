package adapters

import (
	"context"
	"errors"

	"AlsaMedic-Api/src/features/clients/domain"
	"AlsaMedic-Api/src/features/clients/domain/entities"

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

func (p *PostgreSQL) Save(ctx context.Context, client *entities.Client) error {
	query := `
		INSERT INTO clients (name, contact, phone, email, rfc, address, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id::text, number, created_at, updated_at
	`

	return p.pool.QueryRow(
		ctx,
		query,
		client.Name,
		client.Contact,
		client.Phone,
		client.Email,
		client.RFC,
		client.Address,
		client.Notes,
	).Scan(&client.ID, &client.Number, &client.CreatedAt, &client.UpdatedAt)
}

func (p *PostgreSQL) Update(ctx context.Context, client *entities.Client) error {
	query := `
		UPDATE clients
		SET
			name = $2,
			contact = $3,
			phone = $4,
			email = $5,
			rfc = $6,
			address = $7,
			notes = $8
		WHERE id = $1::uuid
		RETURNING id::text, number, created_at, updated_at
	`

	err := p.pool.QueryRow(
		ctx,
		query,
		client.ID,
		client.Name,
		client.Contact,
		client.Phone,
		client.Email,
		client.RFC,
		client.Address,
		client.Notes,
	).Scan(&client.ID, &client.Number, &client.CreatedAt, &client.UpdatedAt)

	// Un id que no es UUID no puede existir: se trata como no encontrado.
	if errors.Is(err, pgx.ErrNoRows) || hasPgCode(err, invalidTextFormat) {
		return domain.ErrClientNotFound
	}

	return err
}

func (p *PostgreSQL) Delete(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM clients WHERE id = $1::uuid`, id)
	if err != nil {
		switch {
		case hasPgCode(err, foreignKeyViolation):
			return domain.ErrClientInUse
		case hasPgCode(err, invalidTextFormat):
			return domain.ErrClientNotFound
		}
		return err
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrClientNotFound
	}

	return nil
}

func (p *PostgreSQL) FindByID(ctx context.Context, id string) (*entities.Client, error) {
	query := `
		SELECT
			id::text, number, name, contact, phone, email, rfc, address, notes,
			created_at, updated_at
		FROM clients
		WHERE id = $1::uuid
	`

	var client entities.Client
	err := p.pool.QueryRow(ctx, query, id).Scan(
		&client.ID,
		&client.Number,
		&client.Name,
		&client.Contact,
		&client.Phone,
		&client.Email,
		&client.RFC,
		&client.Address,
		&client.Notes,
		&client.CreatedAt,
		&client.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) || hasPgCode(err, invalidTextFormat) {
		return nil, domain.ErrClientNotFound
	}
	if err != nil {
		return nil, err
	}

	return &client, nil
}

func (p *PostgreSQL) FindAll(ctx context.Context) ([]entities.Client, error) {
	query := `
		SELECT
			id::text, number, name, contact, phone, email, rfc, address, notes,
			created_at, updated_at
		FROM clients
		ORDER BY lower(name), number
	`

	rows, err := p.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	clients := make([]entities.Client, 0)
	for rows.Next() {
		var client entities.Client
		if err := rows.Scan(
			&client.ID,
			&client.Number,
			&client.Name,
			&client.Contact,
			&client.Phone,
			&client.Email,
			&client.RFC,
			&client.Address,
			&client.Notes,
			&client.CreatedAt,
			&client.UpdatedAt,
		); err != nil {
			return nil, err
		}
		clients = append(clients, client)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return clients, nil
}
