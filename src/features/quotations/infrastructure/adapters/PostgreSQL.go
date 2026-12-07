package adapters

import (
	"context"
	"errors"
	"strings"

	"AlsaMedic-Api/src/features/quotations/domain"
	"AlsaMedic-Api/src/features/quotations/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	foreignKeyViolation = "23503"
	invalidTextFormat   = "22P02"
	numericOutOfRange   = "22003"
)

const selectQuotation = `
	SELECT
		q.id::text, q.folio, q.date, q.client_id::text, q.client_name, q.validity_days,
		q.iva_rate::float8, q.status, q.notes, s.folio, q.created_at, q.updated_at
	FROM quotations q
	LEFT JOIN sales s ON s.id = q.sale_id
`

// Del más reciente al más antiguo; en el mismo día, el folio mayor primero.
const orderQuotations = ` ORDER BY q.date DESC, regexp_replace(q.folio, '\D', '', 'g')::int DESC`

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

// mapWriteError traduce los errores de restricción al dominio.
func mapWriteError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case foreignKeyViolation:
		if strings.Contains(pgErr.ConstraintName, "product") {
			return domain.ErrProductNotFound
		}
		return domain.ErrClientNotFound
	case invalidTextFormat:
		return domain.ErrQuotationNotFound
	case numericOutOfRange:
		return domain.ErrValueOutOfRange
	}

	return err
}

func (p *PostgreSQL) Save(ctx context.Context, quotation *entities.Quotation) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	query := `
		INSERT INTO quotations (date, client_id, client_name, validity_days, iva_rate, status, notes)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7)
		RETURNING id::text, folio, created_at, updated_at
	`

	err = tx.QueryRow(
		ctx,
		query,
		quotation.Date,
		quotation.ClientID,
		quotation.ClientName,
		quotation.ValidityDays,
		quotation.IvaRate,
		quotation.Status,
		quotation.Notes,
	).Scan(&quotation.ID, &quotation.Folio, &quotation.CreatedAt, &quotation.UpdatedAt)
	if err != nil {
		return mapWriteError(err)
	}

	if err := insertLines(ctx, tx, quotation.ID, quotation.Lines); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (p *PostgreSQL) Update(ctx context.Context, quotation *entities.Quotation) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	query := `
		UPDATE quotations
		SET
			date = $2,
			client_id = $3::uuid,
			client_name = $4,
			validity_days = $5,
			iva_rate = $6,
			status = $7,
			notes = $8
		WHERE id = $1::uuid
		RETURNING folio, created_at, updated_at
	`

	err = tx.QueryRow(
		ctx,
		query,
		quotation.ID,
		quotation.Date,
		quotation.ClientID,
		quotation.ClientName,
		quotation.ValidityDays,
		quotation.IvaRate,
		quotation.Status,
		quotation.Notes,
	).Scan(&quotation.Folio, &quotation.CreatedAt, &quotation.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrQuotationNotFound
	}
	if err != nil {
		return mapWriteError(err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM quotation_lines WHERE quotation_id = $1::uuid`, quotation.ID); err != nil {
		return err
	}
	if err := insertLines(ctx, tx, quotation.ID, quotation.Lines); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	// Completa el folio de la venta ligada, que la actualización no toca.
	saved, err := p.FindByID(ctx, quotation.ID)
	if err != nil {
		return err
	}
	quotation.SaleFolio = saved.SaleFolio

	return nil
}

func (p *PostgreSQL) UpdateStatus(ctx context.Context, id string, status string) error {
	tag, err := p.pool.Exec(ctx, `UPDATE quotations SET status = $2 WHERE id = $1::uuid`, id, status)
	if err != nil {
		return mapWriteError(err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrQuotationNotFound
	}

	return nil
}

// Delete elimina la cotización y sus líneas; la venta que originó, si hay, se conserva.
func (p *PostgreSQL) Delete(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM quotations WHERE id = $1::uuid`, id)
	if err != nil {
		return mapWriteError(err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrQuotationNotFound
	}

	return nil
}

func (p *PostgreSQL) FindByID(ctx context.Context, id string) (*entities.Quotation, error) {
	quotation, err := scanQuotation(p.pool.QueryRow(ctx, selectQuotation+` WHERE q.id = $1::uuid`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrQuotationNotFound
	}
	if err != nil {
		return nil, mapWriteError(err)
	}

	lines, err := p.findLines(ctx, []string{quotation.ID})
	if err != nil {
		return nil, err
	}
	quotation.Lines = lines[quotation.ID]

	return quotation, nil
}

func (p *PostgreSQL) FindAll(ctx context.Context) ([]entities.Quotation, error) {
	rows, err := p.pool.Query(ctx, selectQuotation+orderQuotations)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	quotations := make([]entities.Quotation, 0)
	ids := make([]string, 0)
	for rows.Next() {
		quotation, err := scanQuotation(rows)
		if err != nil {
			return nil, err
		}
		quotations = append(quotations, *quotation)
		ids = append(ids, quotation.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	lines, err := p.findLines(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range quotations {
		quotations[i].Lines = lines[quotations[i].ID]
	}

	return quotations, nil
}

// findLines trae las líneas de varias cotizaciones en una sola consulta.
func (p *PostgreSQL) findLines(ctx context.Context, ids []string) (map[string][]entities.QuotationLine, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT quotation_id::text, description, quantity::float8, unit_price::float8, product_id::text
		FROM quotation_lines
		WHERE quotation_id = ANY($1::uuid[])
		ORDER BY quotation_id, position
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lines := make(map[string][]entities.QuotationLine, len(ids))
	for rows.Next() {
		var quotationID string
		var line entities.QuotationLine
		if err := rows.Scan(&quotationID, &line.Description, &line.Quantity, &line.UnitPrice, &line.ProductID); err != nil {
			return nil, err
		}
		lines[quotationID] = append(lines[quotationID], line)
	}

	return lines, rows.Err()
}

func insertLines(ctx context.Context, tx pgx.Tx, quotationID string, lines []entities.QuotationLine) error {
	for position, line := range lines {
		_, err := tx.Exec(ctx, `
			INSERT INTO quotation_lines (quotation_id, position, description, quantity, unit_price, product_id)
			VALUES ($1::uuid, $2, $3, $4, $5, $6::uuid)
		`, quotationID, position, line.Description, line.Quantity, line.UnitPrice, line.ProductID)
		if err != nil {
			return mapWriteError(err)
		}
	}

	return nil
}

func scanQuotation(row pgx.Row) (*entities.Quotation, error) {
	var quotation entities.Quotation
	err := row.Scan(
		&quotation.ID,
		&quotation.Folio,
		&quotation.Date,
		&quotation.ClientID,
		&quotation.ClientName,
		&quotation.ValidityDays,
		&quotation.IvaRate,
		&quotation.Status,
		&quotation.Notes,
		&quotation.SaleFolio,
		&quotation.CreatedAt,
		&quotation.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &quotation, nil
}
