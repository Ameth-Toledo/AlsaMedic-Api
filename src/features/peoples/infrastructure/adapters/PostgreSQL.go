package adapters

import (
	"context"
	"errors"

	"AlsaMedic-Api/src/features/peoples/domain"
	"AlsaMedic-Api/src/features/peoples/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

func (p *PostgreSQL) Save(ctx context.Context, people *entities.People) error {
	query := `
		INSERT INTO peoples (
			first_name, last_name, document_type, document_number,
			birth_date, gender, phone, address
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id::text, created_at, updated_at
	`

	return p.pool.QueryRow(
		ctx,
		query,
		people.FirstName,
		people.LastName,
		people.DocumentType,
		people.DocumentNumber,
		people.BirthDate,
		people.Gender,
		people.Phone,
		people.Address,
	).Scan(&people.ID, &people.CreatedAt, &people.UpdatedAt)
}

func (p *PostgreSQL) Update(ctx context.Context, people *entities.People) error {
	query := `
		UPDATE peoples
		SET
			first_name = $2,
			last_name = $3,
			document_type = $4,
			document_number = $5,
			birth_date = $6,
			gender = $7,
			phone = $8,
			address = $9
		WHERE id = $1::uuid
		RETURNING id::text, created_at, updated_at
	`

	err := p.pool.QueryRow(
		ctx,
		query,
		people.ID,
		people.FirstName,
		people.LastName,
		people.DocumentType,
		people.DocumentNumber,
		people.BirthDate,
		people.Gender,
		people.Phone,
		people.Address,
	).Scan(&people.ID, &people.CreatedAt, &people.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrPeopleNotFound
	}

	return err
}

func (p *PostgreSQL) Delete(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM peoples WHERE id = $1::uuid`, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrPeopleNotFound
	}

	return nil
}

func (p *PostgreSQL) FindByID(ctx context.Context, id string) (*entities.People, error) {
	query := `
		SELECT
			id::text, first_name, last_name, document_type, document_number,
			birth_date, gender, phone, address, created_at, updated_at
		FROM peoples
		WHERE id = $1::uuid
	`

	var people entities.People
	err := p.pool.QueryRow(ctx, query, id).Scan(
		&people.ID,
		&people.FirstName,
		&people.LastName,
		&people.DocumentType,
		&people.DocumentNumber,
		&people.BirthDate,
		&people.Gender,
		&people.Phone,
		&people.Address,
		&people.CreatedAt,
		&people.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPeopleNotFound
	}
	if err != nil {
		return nil, err
	}

	return &people, nil
}

func (p *PostgreSQL) FindAll(ctx context.Context) ([]entities.People, error) {
	query := `
		SELECT
			id::text, first_name, last_name, document_type, document_number,
			birth_date, gender, phone, address, created_at, updated_at
		FROM peoples
		ORDER BY last_name, first_name
	`

	rows, err := p.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	peoples := make([]entities.People, 0)
	for rows.Next() {
		var people entities.People
		if err := rows.Scan(
			&people.ID,
			&people.FirstName,
			&people.LastName,
			&people.DocumentType,
			&people.DocumentNumber,
			&people.BirthDate,
			&people.Gender,
			&people.Phone,
			&people.Address,
			&people.CreatedAt,
			&people.UpdatedAt,
		); err != nil {
			return nil, err
		}
		peoples = append(peoples, people)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return peoples, nil
}
