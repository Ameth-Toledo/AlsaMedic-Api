package adapters

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"AlsaMedic-Api/src/features/credits/domain"
	"AlsaMedic-Api/src/features/credits/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	invalidTextFormat = "22P02"
	numericOutOfRange = "22003"

	folioPrefix     = "CRED-"
	receivedConcept = "Crédito recibido "
	paymentConcept  = "Pago de crédito "
)

const selectCredit = `
	SELECT
		id::text, number, folio, creditor, calculation_method, amount::float8, annual_rate::float8,
		term_months, installment::float8, total_to_pay::float8, total_interest::float8,
		date, notes, created_at, updated_at
	FROM credits
`

// db lo cumplen tanto el pool como una transacción.
type db interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

func mapError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case invalidTextFormat:
		return domain.ErrCreditNotFound
	case numericOutOfRange:
		return domain.ErrValueOutOfRange
	}

	return err
}

// condition elige buscar por folio (CRED-001) o por id UUID.
func condition(identifier string) (string, string) {
	value := strings.TrimSpace(identifier)
	if upper := strings.ToUpper(value); strings.HasPrefix(upper, folioPrefix) {
		return "folio = $1", upper
	}
	return "id = $1::uuid", value
}

func (p *PostgreSQL) Save(ctx context.Context, credit *entities.Credit) (*entities.Movement, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, `
		INSERT INTO credits (creditor, calculation_method, amount, annual_rate, term_months,
			installment, total_to_pay, total_interest, date, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id::text, number, folio
	`, credit.Creditor, credit.Method, credit.Amount, credit.AnnualRate, credit.TermMonths,
		credit.Installment, credit.TotalToPay, credit.Interest, credit.Date, credit.Notes,
	).Scan(&credit.ID, &credit.Number, &credit.Folio)
	if err != nil {
		return nil, mapError(err)
	}

	for _, row := range credit.Schedule {
		_, err := tx.Exec(ctx, `
			INSERT INTO credit_installments (credit_id, number, due_date, amount, principal, interest, balance)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
		`, credit.ID, row.Number, row.DueDate, row.Amount, row.Principal, row.Interest, row.Balance)
		if err != nil {
			return nil, mapError(err)
		}
	}

	movement := &entities.Movement{
		Type:     entities.TypeIncome,
		Category: entities.CategoryReceived,
		Date:     credit.Date,
		Amount:   credit.Amount,
		Concept:  receivedConcept + credit.Folio,
	}
	if err := insertMovement(ctx, tx, movement, `credit_id`, credit.ID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	saved, err := p.FindByID(ctx, credit.ID)
	if err != nil {
		return nil, err
	}
	*credit = *saved

	return movement, nil
}

// insertMovement crea el asiento automático en el libro; linkColumn liga el movimiento a su origen.
func insertMovement(ctx context.Context, tx pgx.Tx, movement *entities.Movement, linkColumn string, linkID string) error {
	query := fmt.Sprintf(`
		INSERT INTO transactions (date, type, amount, category, concept, automatic, %s)
		VALUES ($1, $2, $3, $4, $5, TRUE, $6::uuid)
		RETURNING id::text, number
	`, linkColumn)

	err := tx.QueryRow(ctx, query, movement.Date, movement.Type, movement.Amount, movement.Category, movement.Concept, linkID).
		Scan(&movement.ID, &movement.Number)
	if err != nil {
		return mapError(err)
	}

	movement.Folio = fmt.Sprintf("MOV-%04d", movement.Number)
	return nil
}

func (p *PostgreSQL) RegisterPayment(ctx context.Context, identifier string, build func(*entities.Credit) (*entities.Payment, error)) (*entities.Credit, *entities.Movement, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// El bloqueo serializa los pagos del mismo crédito: cada uno ve el saldo que dejó el anterior.
	clause, arg := condition(identifier)
	var id string
	err = tx.QueryRow(ctx, `SELECT id::text FROM credits WHERE `+clause+` FOR UPDATE`, arg).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, domain.ErrCreditNotFound
	}
	if err != nil {
		return nil, nil, mapError(err)
	}

	credit, err := scanCredit(tx.QueryRow(ctx, selectCredit+` WHERE id = $1::uuid`, id))
	if err != nil {
		return nil, nil, mapError(err)
	}
	if err := loadDetails(ctx, tx, []*entities.Credit{credit}); err != nil {
		return nil, nil, err
	}

	payment, err := build(credit)
	if err != nil {
		return nil, nil, err
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO credit_payments (credit_id, date, amount, principal, interest, method, note)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
		RETURNING id::text
	`, id, payment.Date, payment.Amount, payment.Principal, payment.Interest, payment.Method, payment.Note).Scan(&payment.ID)
	if err != nil {
		return nil, nil, mapError(err)
	}

	movement := &entities.Movement{
		Type:     entities.TypeExpense,
		Category: entities.CategoryPayment,
		Date:     payment.Date,
		Amount:   payment.Amount,
		Concept:  paymentConcept + credit.Folio,
	}
	if err := insertMovement(ctx, tx, movement, `credit_payment_id`, payment.ID); err != nil {
		return nil, nil, err
	}

	if _, err := tx.Exec(ctx, `UPDATE credits SET updated_at = now() WHERE id = $1::uuid`, id); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	updated, err := p.FindByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	return updated, movement, nil
}

func (p *PostgreSQL) Delete(ctx context.Context, identifier string) error {
	// Pagos, calendario y movimientos del libro se eliminan en cascada.
	clause, arg := condition(identifier)
	tag, err := p.pool.Exec(ctx, `DELETE FROM credits WHERE `+clause, arg)
	if err != nil {
		return mapError(err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrCreditNotFound
	}

	return nil
}

func (p *PostgreSQL) FindByID(ctx context.Context, identifier string) (*entities.Credit, error) {
	clause, arg := condition(identifier)
	credit, err := scanCredit(p.pool.QueryRow(ctx, selectCredit+` WHERE `+clause, arg))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCreditNotFound
	}
	if err != nil {
		return nil, mapError(err)
	}

	if err := loadDetails(ctx, p.pool, []*entities.Credit{credit}); err != nil {
		return nil, err
	}

	return credit, nil
}

func (p *PostgreSQL) FindAll(ctx context.Context) ([]entities.Credit, error) {
	rows, err := p.pool.Query(ctx, selectCredit+` ORDER BY number DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	credits := make([]entities.Credit, 0)
	for rows.Next() {
		credit, err := scanCredit(rows)
		if err != nil {
			return nil, err
		}
		credits = append(credits, *credit)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	pointers := make([]*entities.Credit, len(credits))
	for i := range credits {
		pointers[i] = &credits[i]
	}
	if err := loadDetails(ctx, p.pool, pointers); err != nil {
		return nil, err
	}

	return credits, nil
}

// loadDetails trae calendario y pagos de varios créditos, una consulta por cada uno.
func loadDetails(ctx context.Context, q db, credits []*entities.Credit) error {
	if len(credits) == 0 {
		return nil
	}

	byID := make(map[string]*entities.Credit, len(credits))
	ids := make([]string, 0, len(credits))
	for _, credit := range credits {
		byID[credit.ID] = credit
		ids = append(ids, credit.ID)
	}

	rows, err := q.Query(ctx, `
		SELECT credit_id::text, number, due_date, amount::float8, principal::float8, interest::float8, balance::float8
		FROM credit_installments
		WHERE credit_id = ANY($1::uuid[])
		ORDER BY credit_id, number
	`, ids)
	if err != nil {
		return err
	}
	for rows.Next() {
		var creditID string
		var row entities.Installment
		if err := rows.Scan(&creditID, &row.Number, &row.DueDate, &row.Amount, &row.Principal, &row.Interest, &row.Balance); err != nil {
			rows.Close()
			return err
		}
		byID[creditID].Schedule = append(byID[creditID].Schedule, row)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	rows, err = q.Query(ctx, `
		SELECT credit_id::text, id::text, date, amount::float8, principal::float8, interest::float8, method, note
		FROM credit_payments
		WHERE credit_id = ANY($1::uuid[])
		ORDER BY credit_id, date, created_at
	`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var creditID string
		var payment entities.Payment
		if err := rows.Scan(&creditID, &payment.ID, &payment.Date, &payment.Amount, &payment.Principal, &payment.Interest, &payment.Method, &payment.Note); err != nil {
			return err
		}
		byID[creditID].Payments = append(byID[creditID].Payments, payment)
	}

	return rows.Err()
}

func scanCredit(row pgx.Row) (*entities.Credit, error) {
	var credit entities.Credit
	err := row.Scan(
		&credit.ID, &credit.Number, &credit.Folio, &credit.Creditor, &credit.Method, &credit.Amount,
		&credit.AnnualRate, &credit.TermMonths, &credit.Installment, &credit.TotalToPay, &credit.Interest,
		&credit.Date, &credit.Notes, &credit.CreatedAt, &credit.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &credit, nil
}
