package adapters

import (
	"context"
	"errors"

	"AlsaMedic-Api/src/features/auth/domain"
	"AlsaMedic-Api/src/features/auth/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

func (p *PostgreSQL) Save(ctx context.Context, user *entities.User) error {
	query := `
		INSERT INTO users (persona_id, email, password)
		VALUES ($1::uuid, $2, $3)
		RETURNING id::text, created_at, updated_at
	`

	err := p.pool.QueryRow(
		ctx,
		query,
		user.PersonaID,
		user.Email,
		user.PasswordHash,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "users_persona_id_key" {
				return domain.ErrPersonaAlreadyHasUser
			}
			return domain.ErrEmailAlreadyExists
		}

		return err
	}

	return nil
}

func (p *PostgreSQL) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	query := `
		SELECT
			u.id::text, u.persona_id::text, u.email, u.password,
			COALESCE(NULLIF(TRIM(p.first_name || ' ' || p.last_name), ''), u.email) AS name,
			u.created_at, u.updated_at
		FROM users u
		JOIN peoples p ON p.id = u.persona_id
		WHERE lower(u.email) = lower($1)
		LIMIT 1
	`

	var user entities.User
	err := p.pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.PersonaID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (p *PostgreSQL) FindByID(ctx context.Context, id string) (*entities.User, error) {
	query := `
		SELECT
			u.id::text, u.persona_id::text, u.email, u.password,
			COALESCE(NULLIF(TRIM(p.first_name || ' ' || p.last_name), ''), u.email) AS name,
			u.created_at, u.updated_at
		FROM users u
		JOIN peoples p ON p.id = u.persona_id
		WHERE u.id = $1::uuid
	`

	var user entities.User
	err := p.pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.PersonaID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (p *PostgreSQL) UpdatePassword(ctx context.Context, id, passwordHash string) error {
	tag, err := p.pool.Exec(ctx, `UPDATE users SET password = $2, updated_at = now() WHERE id = $1::uuid`, id, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}
