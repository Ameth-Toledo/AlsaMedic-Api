package adapters

import (
	"context"
	"errors"

	"AlsaMedic-Api/src/features/transactions/domain"
	"AlsaMedic-Api/src/features/transactions/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	foreignKeyViolation = "23503"
	invalidTextFormat   = "22P02"
	numericOutOfRange   = "22003"
)

// La vista transactions_ledger agrega el folio visible (ABO- o MOV-), el nombre del
// proyecto y el folio de la venta que originó el cobro.
const selectTransaction = `
	SELECT
		id::text, number, folio, date, type, amount::float8, category, concept, automatic,
		project_id::text, project_name, sale_folio, sale_payment_id::text, created_at, updated_at
	FROM transactions_ledger
`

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
		return domain.ErrProjectNotFound
	case invalidTextFormat:
		return domain.ErrTransactionNotFound
	case numericOutOfRange:
		return domain.ErrValueOutOfRange
	}

	return err
}

func (p *PostgreSQL) Save(ctx context.Context, transaction *entities.Transaction) error {
	var id string
	err := p.pool.QueryRow(ctx, `
		INSERT INTO transactions (date, type, amount, category, concept, automatic, project_id)
		VALUES ($1, $2, $3, $4, $5, FALSE, $6::uuid)
		RETURNING id::text
	`, transaction.Date, transaction.Type, transaction.Amount, transaction.Category, transaction.Concept, transaction.ProjectID).Scan(&id)
	if err != nil {
		return mapWriteError(err)
	}

	return p.reload(ctx, id, transaction)
}

func (p *PostgreSQL) Update(ctx context.Context, transaction *entities.Transaction) error {
	var id string
	err := p.pool.QueryRow(ctx, `
		UPDATE transactions
		SET date = $2, type = $3, amount = $4, category = $5, concept = $6, project_id = $7::uuid
		WHERE id = $1::uuid AND NOT automatic
		RETURNING id::text
	`, transaction.ID, transaction.Date, transaction.Type, transaction.Amount, transaction.Category, transaction.Concept, transaction.ProjectID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrTransactionNotFound
	}
	if err != nil {
		return mapWriteError(err)
	}

	return p.reload(ctx, id, transaction)
}

func (p *PostgreSQL) Delete(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM transactions WHERE id = $1::uuid AND NOT automatic`, id)
	if err != nil {
		return mapWriteError(err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrTransactionNotFound
	}

	return nil
}

func (p *PostgreSQL) FindByID(ctx context.Context, id string) (*entities.Transaction, error) {
	transaction, err := scanTransaction(p.pool.QueryRow(ctx, selectTransaction+` WHERE id = $1::uuid`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrTransactionNotFound
	}
	if err != nil {
		return nil, mapWriteError(err)
	}

	return transaction, nil
}

func (p *PostgreSQL) FindAll(ctx context.Context, filters entities.Filters) ([]entities.Transaction, error) {
	query := selectTransaction + `
		WHERE ($1::text = '' OR type = $1)
		  AND ($2::text = '' OR category = $2)
		  AND ($3::uuid IS NULL OR project_id = $3::uuid)
		  AND ($4::date IS NULL OR date >= $4::date)
		  AND ($5::date IS NULL OR date <= $5::date)
		ORDER BY date DESC, number DESC
	`

	rows, err := p.pool.Query(ctx, query, filters.Type, filters.Category, filters.ProjectID, filters.DateFrom, filters.DateTo)
	if err != nil {
		return nil, mapWriteError(err)
	}
	defer rows.Close()

	transactions := make([]entities.Transaction, 0)
	for rows.Next() {
		transaction, err := scanTransaction(rows)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, *transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, mapWriteError(err)
	}

	return transactions, nil
}

func (p *PostgreSQL) FindCategory(ctx context.Context, transactionType string, name string) (*entities.Category, error) {
	var category entities.Category
	err := p.pool.QueryRow(ctx, `
		SELECT type, name, is_system FROM transaction_categories WHERE type = $1 AND name = $2
	`, transactionType, name).Scan(&category.Type, &category.Name, &category.IsSystem)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}

	return &category, nil
}

func (p *PostgreSQL) FindCategories(ctx context.Context) ([]entities.Category, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT type, name, is_system FROM transaction_categories ORDER BY type DESC, is_system, name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]entities.Category, 0)
	for rows.Next() {
		var category entities.Category
		if err := rows.Scan(&category.Type, &category.Name, &category.IsSystem); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, rows.Err()
}

// reload completa el movimiento guardado (folio, proyecto, fechas) leyéndolo de nuevo.
func (p *PostgreSQL) reload(ctx context.Context, id string, transaction *entities.Transaction) error {
	saved, err := p.FindByID(ctx, id)
	if err != nil {
		return err
	}

	*transaction = *saved
	return nil
}

func scanTransaction(row pgx.Row) (*entities.Transaction, error) {
	var transaction entities.Transaction
	err := row.Scan(
		&transaction.ID,
		&transaction.Number,
		&transaction.Folio,
		&transaction.Date,
		&transaction.Type,
		&transaction.Amount,
		&transaction.Category,
		&transaction.Concept,
		&transaction.Automatic,
		&transaction.ProjectID,
		&transaction.ProjectName,
		&transaction.SaleFolio,
		&transaction.SalePaymentID,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &transaction, nil
}
