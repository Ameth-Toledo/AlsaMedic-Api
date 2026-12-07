package adapters

import (
	"context"
	"errors"

	"AlsaMedic-Api/src/features/projects/domain"
	"AlsaMedic-Api/src/features/projects/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	invalidTextFormat   = "22P02"
)

const selectProject = `
	SELECT
		p.id::text, p.number, p.name, p.kind, p.status, p.client_id::text, c.name,
		p.income_goal::float8, p.start_date, p.target_date, p.notes,
		p.created_at, p.updated_at
	FROM projects p
	LEFT JOIN clients c ON c.id = p.client_id
`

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

// mapWriteError traduce los errores de restricción al dominio.
func mapWriteError(err error) error {
	switch {
	case hasPgCode(err, uniqueViolation):
		return domain.ErrProjectNameTaken
	case hasPgCode(err, foreignKeyViolation):
		return domain.ErrProjectClientNotFound
	case hasPgCode(err, invalidTextFormat):
		return domain.ErrProjectNotFound
	}
	return err
}

func (p *PostgreSQL) Save(ctx context.Context, project *entities.Project) error {
	query := `
		INSERT INTO projects (
			name, kind, status, client_id, income_goal, start_date, target_date, notes
		)
		VALUES ($1, $2, $3, $4::uuid, $5, $6, $7, $8)
		RETURNING id::text
	`

	var id string
	err := p.pool.QueryRow(
		ctx,
		query,
		project.Name,
		project.Kind,
		project.Status,
		project.ClientID,
		project.IncomeGoal,
		project.StartDate,
		project.TargetDate,
		project.Notes,
	).Scan(&id)
	if err != nil {
		return mapWriteError(err)
	}

	return p.reload(ctx, id, project)
}

func (p *PostgreSQL) Update(ctx context.Context, project *entities.Project) error {
	query := `
		UPDATE projects
		SET
			name = $2,
			kind = $3,
			status = $4,
			client_id = $5::uuid,
			income_goal = $6,
			start_date = $7,
			target_date = $8,
			notes = $9
		WHERE id = $1::uuid
		RETURNING id::text
	`

	var id string
	err := p.pool.QueryRow(
		ctx,
		query,
		project.ID,
		project.Name,
		project.Kind,
		project.Status,
		project.ClientID,
		project.IncomeGoal,
		project.StartDate,
		project.TargetDate,
		project.Notes,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProjectNotFound
	}
	if err != nil {
		return mapWriteError(err)
	}

	return p.reload(ctx, id, project)
}

// reload lee el proyecto guardado para completar número, nombre del cliente y fechas de auditoría.
func (p *PostgreSQL) reload(ctx context.Context, id string, project *entities.Project) error {
	saved, err := p.FindByID(ctx, id)
	if err != nil {
		return err
	}

	*project = *saved
	return nil
}

// Delete conserva las ventas, movimientos y productos del proyecto: el esquema les quita el enlace.
func (p *PostgreSQL) Delete(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1::uuid`, id)
	if err != nil {
		return mapWriteError(err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrProjectNotFound
	}

	return nil
}

func (p *PostgreSQL) FindByID(ctx context.Context, id string) (*entities.Project, error) {
	row := p.pool.QueryRow(ctx, selectProject+` WHERE p.id = $1::uuid`, id)

	project, err := scanProject(row)
	if errors.Is(err, pgx.ErrNoRows) || hasPgCode(err, invalidTextFormat) {
		return nil, domain.ErrProjectNotFound
	}
	if err != nil {
		return nil, err
	}

	return project, nil
}

func (p *PostgreSQL) FindAll(ctx context.Context) ([]entities.Project, error) {
	rows, err := p.pool.Query(ctx, selectProject+` ORDER BY p.number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := make([]entities.Project, 0)
	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, *project)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projects, nil
}

func scanProject(row pgx.Row) (*entities.Project, error) {
	var project entities.Project
	err := row.Scan(
		&project.ID,
		&project.Number,
		&project.Name,
		&project.Kind,
		&project.Status,
		&project.ClientID,
		&project.ClientName,
		&project.IncomeGoal,
		&project.StartDate,
		&project.TargetDate,
		&project.Notes,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &project, nil
}
