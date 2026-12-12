package adapters

import (
	"context"
	"errors"
	"sort"
	"strings"

	"AlsaMedic-Api/src/features/sales/domain"
	"AlsaMedic-Api/src/features/sales/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	foreignKeyViolation = "23503"
	invalidTextFormat   = "22P02"
	numericOutOfRange   = "22003"

	folioPrefix        = "VTA-"
	statusAccepted     = "Aceptada"
	statusConverted    = "Convertida en venta"
	incomeCategory     = "Cobro de venta"
	incomeConceptLabel = "Abono "
)

const selectSale = `
	SELECT
		s.id::text, s.folio, s.date, s.client_id::text, c.name, s.project_id::text, pr.name,
		s.quotation_id::text, qt.folio, s.notes, s.created_at, s.updated_at
	FROM sales s
	JOIN clients c ON c.id = s.client_id
	LEFT JOIN projects pr ON pr.id = s.project_id
	LEFT JOIN quotations qt ON qt.id = s.quotation_id
`

// Del más reciente al más antiguo; en el mismo día, el folio mayor primero.
const orderSales = ` ORDER BY s.date DESC, regexp_replace(s.folio, '\D', '', 'g')::int DESC`

// querier lo cumplen tanto el pool como una transacción.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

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
		switch {
		case strings.Contains(pgErr.ConstraintName, "client"):
			return domain.ErrClientNotFound
		case strings.Contains(pgErr.ConstraintName, "project"):
			return domain.ErrProjectNotFound
		case strings.Contains(pgErr.ConstraintName, "product"):
			return domain.ErrProductNotFound
		case strings.Contains(pgErr.ConstraintName, "quotation"):
			return domain.ErrQuotationNotFound
		}
	case invalidTextFormat:
		return domain.ErrSaleNotFound
	case numericOutOfRange:
		return domain.ErrValueOutOfRange
	}

	return err
}

// saleCondition elige buscar por folio (VTA-0001) o por id UUID.
func saleCondition(identifier string, alias string) (string, string) {
	upper := strings.ToUpper(strings.TrimSpace(identifier))
	if strings.HasPrefix(upper, folioPrefix) {
		return alias + "folio = $1", upper
	}
	return alias + "id = $1::uuid", strings.TrimSpace(identifier)
}

func (p *PostgreSQL) Save(ctx context.Context, sale *entities.Sale) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := insertSale(ctx, tx, sale); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return p.reload(ctx, sale)
}

func (p *PostgreSQL) CreateFromQuotation(ctx context.Context, quotationID string, build func(*entities.QuotationSource) (*entities.Sale, error)) (*entities.Sale, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	source := entities.QuotationSource{}
	err = tx.QueryRow(ctx, `
		SELECT id::text, folio, status, client_id::text, client_name, iva_rate::float8, notes
		FROM quotations
		WHERE id = $1::uuid
		FOR UPDATE
	`, quotationID).Scan(&source.ID, &source.Folio, &source.Status, &source.ClientID, &source.ClientName, &source.IvaRate, &source.Notes)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrQuotationNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == invalidTextFormat {
			return nil, domain.ErrQuotationNotFound
		}
		return nil, err
	}

	rows, err := tx.Query(ctx, `
		SELECT description, quantity::float8, unit_price::float8, product_id::text
		FROM quotation_lines
		WHERE quotation_id = $1::uuid
		ORDER BY position
	`, source.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var line entities.Concept
		if err := rows.Scan(&line.Description, &line.Quantity, &line.UnitPrice, &line.ProductID); err != nil {
			rows.Close()
			return nil, err
		}
		source.Lines = append(source.Lines, line)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sale, err := build(&source)
	if err != nil {
		return nil, err
	}

	if err := insertSale(ctx, tx, sale); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `UPDATE quotations SET status = $2, sale_id = $3::uuid WHERE id = $1::uuid`, source.ID, statusConverted, sale.ID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	if err := p.reload(ctx, sale); err != nil {
		return nil, err
	}

	return sale, nil
}

func (p *PostgreSQL) RegisterPayment(ctx context.Context, identifier string, payment *entities.Payment) (*entities.IncomeMovement, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	locked, err := lockSale(ctx, tx, identifier)
	if err != nil {
		return nil, err
	}

	if err := ensureWithinBalance(ctx, tx, locked.id, payment.Amount); err != nil {
		return nil, err
	}

	payment.SaleID = locked.id
	err = tx.QueryRow(ctx, `
		INSERT INTO sale_payments (sale_id, date, amount, method, reference, note)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)
		RETURNING id::text, created_at
	`, payment.SaleID, payment.Date, payment.Amount, payment.Method, payment.Reference, payment.Note).Scan(&payment.ID, &payment.CreatedAt)
	if err != nil {
		return nil, mapWriteError(err)
	}

	// Cada abono genera su ingreso automático en el libro; el folio ABO- lo asigna la base de datos.
	projectID := locked.projectID
	if payment.ProjectID != nil {
		projectID = payment.ProjectID
	}
	income := &entities.IncomeMovement{
		Date:    payment.Date,
		Amount:  payment.Amount,
		Concept: incomeConceptLabel + locked.folio,
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO transactions (date, type, amount, category, concept, automatic, project_id, sale_payment_id)
		VALUES ($1, 'Ingreso', $2, $3, $4, TRUE, $5::uuid, $6::uuid)
		RETURNING id::text, number, code
	`, income.Date, income.Amount, incomeCategory, income.Concept, projectID, payment.ID).Scan(&income.ID, &income.Number, &income.Code)
	if err != nil {
		return nil, mapWriteError(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return income, nil
}

func (p *PostgreSQL) UpdatePayment(ctx context.Context, identifier string, paymentID string, payment *entities.Payment) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	locked, err := lockSale(ctx, tx, identifier)
	if err != nil {
		return err
	}

	var current float64
	err = tx.QueryRow(ctx, `SELECT amount::float8 FROM sale_payments WHERE id = $1::uuid AND sale_id = $2::uuid`, paymentID, locked.id).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrPaymentNotFound
	}
	if err != nil {
		return mapPaymentID(err)
	}

	// El abono actual deja de contar: el nuevo monto compite por el mismo saldo.
	if err := ensureWithinBalance(ctx, tx, locked.id, entities.RoundMoney(payment.Amount-current)); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE sale_payments SET date = $2, amount = $3, method = $4, reference = $5, note = $6
		WHERE id = $1::uuid
	`, paymentID, payment.Date, payment.Amount, payment.Method, payment.Reference, payment.Note); err != nil {
		return mapWriteError(err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE transactions SET date = $2, amount = $3, project_id = $4::uuid
		WHERE sale_payment_id = $1::uuid
	`, paymentID, payment.Date, payment.Amount, payment.ProjectID); err != nil {
		return mapWriteError(err)
	}

	return tx.Commit(ctx)
}

// mapPaymentID traduce un id de abono mal formado a "no encontrado".
func mapPaymentID(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == invalidTextFormat {
		return domain.ErrPaymentNotFound
	}

	return mapWriteError(err)
}

func (p *PostgreSQL) RegisterCreditNote(ctx context.Context, identifier string, note *entities.CreditNote) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	locked, err := lockSale(ctx, tx, identifier)
	if err != nil {
		return err
	}

	if err := ensureWithinBalance(ctx, tx, locked.id, note.Amount); err != nil {
		return err
	}

	note.SaleID = locked.id
	err = tx.QueryRow(ctx, `
		INSERT INTO sale_credit_notes (sale_id, date, amount, reason, note)
		VALUES ($1::uuid, $2, $3, $4, $5)
		RETURNING id::text, created_at
	`, note.SaleID, note.Date, note.Amount, note.Reason, note.Note).Scan(&note.ID, &note.CreatedAt)
	if err != nil {
		return mapWriteError(err)
	}

	return tx.Commit(ctx)
}

func (p *PostgreSQL) Update(ctx context.Context, identifier string, sale *entities.Sale) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	locked, err := lockSale(ctx, tx, identifier)
	if err != nil {
		return err
	}
	sale.ID = locked.id

	// El total nuevo debe cubrir lo ya abonado y acreditado; con la venta bloqueada nadie abona entre la revisión y el cambio.
	var applied float64
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE((SELECT SUM(amount) FROM sale_payments WHERE sale_id = $1::uuid), 0)
			+ COALESCE((SELECT SUM(amount) FROM sale_credit_notes WHERE sale_id = $1::uuid), 0)
	`, locked.id).Scan(&applied); err != nil {
		return mapWriteError(err)
	}
	if sale.Total() < entities.RoundMoney(applied) {
		return domain.ErrTotalBelowApplied
	}

	// Lo descontado antes vuelve a Inventario; lo nuevo se descuenta al final (si no alcanza, todo se revierte).
	if err := restoreStock(ctx, tx, locked.id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE sales SET date = $2, client_id = $3::uuid, project_id = $4::uuid, notes = $5 WHERE id = $1::uuid
	`, locked.id, sale.Date, sale.ClientID, sale.ProjectID, sale.Notes); err != nil {
		return mapWriteError(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sale_concepts WHERE sale_id = $1::uuid`, locked.id); err != nil {
		return mapWriteError(err)
	}
	for position, concept := range sale.Concepts {
		if _, err := tx.Exec(ctx, `
			INSERT INTO sale_concepts (sale_id, position, description, type, quantity, unit_price, product_id)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::uuid)
		`, locked.id, position, concept.Description, concept.Type, concept.Quantity, concept.UnitPrice, concept.ProductID); err != nil {
			return mapWriteError(err)
		}
	}

	// Los ingresos de los abonos siguen a la venta cuando esta cambia de proyecto, pero solo los
	// que seguían el proyecto anterior: un abono asignado a otro proyecto a propósito se respeta.
	if _, err := tx.Exec(ctx, `
		UPDATE transactions SET project_id = $2::uuid
		WHERE sale_payment_id IN (SELECT id FROM sale_payments WHERE sale_id = $1::uuid)
		  AND project_id IS NOT DISTINCT FROM $3::uuid
	`, locked.id, sale.ProjectID, locked.projectID); err != nil {
		return mapWriteError(err)
	}

	if err := discountStock(ctx, tx, sale); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return p.reload(ctx, sale)
}

func (p *PostgreSQL) Delete(ctx context.Context, identifier string) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	locked, err := lockSale(ctx, tx, identifier)
	if err != nil {
		return err
	}

	// La cotización de origen vuelve a Aceptada para poder convertirse de nuevo.
	if _, err := tx.Exec(ctx, `UPDATE quotations SET status = $2, sale_id = NULL WHERE sale_id = $1::uuid`, locked.id, statusAccepted); err != nil {
		return err
	}

	if err := restoreStock(ctx, tx, locked.id); err != nil {
		return err
	}

	// Los abonos se borran en cascada y con ellos los ingresos que generaron en el libro.
	if _, err := tx.Exec(ctx, `DELETE FROM sales WHERE id = $1::uuid`, locked.id); err != nil {
		return mapWriteError(err)
	}

	return tx.Commit(ctx)
}

func (p *PostgreSQL) FindByID(ctx context.Context, identifier string) (*entities.Sale, error) {
	clause, arg := saleCondition(identifier, "s.")
	sale, err := scanSale(p.pool.QueryRow(ctx, selectSale+` WHERE `+clause, arg))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSaleNotFound
	}
	if err != nil {
		return nil, mapWriteError(err)
	}

	if err := loadDetails(ctx, p.pool, []*entities.Sale{sale}); err != nil {
		return nil, err
	}

	return sale, nil
}

func (p *PostgreSQL) FindAll(ctx context.Context) ([]entities.Sale, error) {
	rows, err := p.pool.Query(ctx, selectSale+orderSales)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sales := make([]entities.Sale, 0)
	for rows.Next() {
		sale, err := scanSale(rows)
		if err != nil {
			return nil, err
		}
		sales = append(sales, *sale)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	pointers := make([]*entities.Sale, len(sales))
	for i := range sales {
		pointers[i] = &sales[i]
	}
	if err := loadDetails(ctx, p.pool, pointers); err != nil {
		return nil, err
	}

	return sales, nil
}

// reload completa la venta recién guardada (folio, nombres, fechas) leyéndola de nuevo.
func (p *PostgreSQL) reload(ctx context.Context, sale *entities.Sale) error {
	saved, err := p.FindByID(ctx, sale.ID)
	if err != nil {
		return err
	}

	*sale = *saved
	return nil
}

func insertSale(ctx context.Context, tx pgx.Tx, sale *entities.Sale) error {
	err := tx.QueryRow(ctx, `
		INSERT INTO sales (date, client_id, project_id, quotation_id, notes)
		VALUES ($1, $2::uuid, $3::uuid, $4::uuid, $5)
		RETURNING id::text
	`, sale.Date, sale.ClientID, sale.ProjectID, sale.QuotationID, sale.Notes).Scan(&sale.ID)
	if err != nil {
		return mapWriteError(err)
	}

	for position, concept := range sale.Concepts {
		_, err := tx.Exec(ctx, `
			INSERT INTO sale_concepts (sale_id, position, description, type, quantity, unit_price, product_id)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::uuid)
		`, sale.ID, position, concept.Description, concept.Type, concept.Quantity, concept.UnitPrice, concept.ProductID)
		if err != nil {
			return mapWriteError(err)
		}
	}

	return discountStock(ctx, tx, sale)
}

// discountStock descuenta de Inventario lo vendido con producto y deja una salida por cada uno,
// ligada a la venta. Los productos se bloquean en orden fijo para que ventas simultáneas no se crucen.
func discountStock(ctx context.Context, tx pgx.Tx, sale *entities.Sale) error {
	totals := map[string]float64{}
	for _, concept := range sale.Concepts {
		if concept.ProductID != nil {
			totals[*concept.ProductID] += concept.Quantity
		}
	}
	if len(totals) == 0 {
		return nil
	}

	productIDs := make([]string, 0, len(totals))
	for id := range totals {
		productIDs = append(productIDs, id)
	}
	sort.Strings(productIDs)

	var folio string
	if err := tx.QueryRow(ctx, `SELECT folio FROM sales WHERE id = $1::uuid`, sale.ID).Scan(&folio); err != nil {
		return err
	}

	for _, productID := range productIDs {
		quantity := totals[productID]
		tag, err := tx.Exec(ctx, `UPDATE products SET stock = stock - $2 WHERE id = $1::uuid AND stock >= $2`, productID, quantity)
		if err != nil {
			return mapWriteError(err)
		}
		if tag.RowsAffected() == 0 {
			var exists bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM products WHERE id = $1::uuid)`, productID).Scan(&exists); err != nil {
				return mapWriteError(err)
			}
			if !exists {
				return domain.ErrProductNotFound
			}
			return domain.ErrInsufficientStock
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO inventory_movements (product_id, date, type, quantity, note, sale_id)
			VALUES ($1::uuid, $2, 'Salida', $3, $4, $5::uuid)
		`, productID, sale.Date, quantity, "Venta "+folio, sale.ID); err != nil {
			return mapWriteError(err)
		}
	}

	return nil
}

// restoreStock devuelve a Inventario lo que descontó la venta y borra sus salidas.
func restoreStock(ctx context.Context, tx pgx.Tx, saleID string) error {
	if _, err := tx.Exec(ctx, `
		UPDATE products p SET stock = p.stock + m.total
		FROM (
			SELECT product_id, SUM(quantity) AS total
			FROM inventory_movements
			WHERE sale_id = $1::uuid AND type = 'Salida'
			GROUP BY product_id
		) m
		WHERE p.id = m.product_id
	`, saleID); err != nil {
		return err
	}

	_, err := tx.Exec(ctx, `DELETE FROM inventory_movements WHERE sale_id = $1::uuid`, saleID)

	return err
}

type lockedSale struct {
	id        string
	folio     string
	projectID *string
}

// lockSale bloquea la fila de la venta hasta el fin de la transacción: serializa abonos y notas.
func lockSale(ctx context.Context, tx pgx.Tx, identifier string) (*lockedSale, error) {
	clause, arg := saleCondition(identifier, "")

	var locked lockedSale
	err := tx.QueryRow(ctx, `SELECT id::text, folio, project_id::text FROM sales WHERE `+clause+` FOR UPDATE`, arg).
		Scan(&locked.id, &locked.folio, &locked.projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSaleNotFound
	}
	if err != nil {
		return nil, mapWriteError(err)
	}

	return &locked, nil
}

// ensureWithinBalance rechaza un monto mayor al saldo: total − abonos − notas de crédito.
func ensureWithinBalance(ctx context.Context, tx pgx.Tx, saleID string, amount float64) error {
	var exceeds bool
	err := tx.QueryRow(ctx, `
		SELECT $2::numeric > GREATEST(
			COALESCE((SELECT ROUND(SUM(quantity * unit_price), 2) FROM sale_concepts WHERE sale_id = $1::uuid), 0)
			- COALESCE((SELECT SUM(amount) FROM sale_payments WHERE sale_id = $1::uuid), 0)
			- COALESCE((SELECT SUM(amount) FROM sale_credit_notes WHERE sale_id = $1::uuid), 0),
			0
		)
	`, saleID, amount).Scan(&exceeds)
	if err != nil {
		return mapWriteError(err)
	}

	if exceeds {
		return domain.ErrAmountExceedsBalance
	}

	return nil
}

// loadDetails trae conceptos, abonos y notas de crédito de varias ventas, una consulta por tipo.
func loadDetails(ctx context.Context, q querier, sales []*entities.Sale) error {
	if len(sales) == 0 {
		return nil
	}

	byID := make(map[string]*entities.Sale, len(sales))
	ids := make([]string, 0, len(sales))
	for _, sale := range sales {
		byID[sale.ID] = sale
		ids = append(ids, sale.ID)
	}

	rows, err := q.Query(ctx, `
		SELECT sale_id::text, description, type, quantity::float8, unit_price::float8, product_id::text
		FROM sale_concepts
		WHERE sale_id = ANY($1::uuid[])
		ORDER BY sale_id, position
	`, ids)
	if err != nil {
		return err
	}
	for rows.Next() {
		var saleID string
		var concept entities.Concept
		if err := rows.Scan(&saleID, &concept.Description, &concept.Type, &concept.Quantity, &concept.UnitPrice, &concept.ProductID); err != nil {
			rows.Close()
			return err
		}
		byID[saleID].Concepts = append(byID[saleID].Concepts, concept)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	rows, err = q.Query(ctx, `
		SELECT sp.sale_id::text, sp.id::text, sp.date, sp.amount::float8, sp.method, sp.reference, sp.note,
			t.project_id::text, pr.name, sp.created_at
		FROM sale_payments sp
		LEFT JOIN transactions t ON t.sale_payment_id = sp.id
		LEFT JOIN projects pr ON pr.id = t.project_id
		WHERE sp.sale_id = ANY($1::uuid[])
		ORDER BY sp.sale_id, sp.date, sp.created_at
	`, ids)
	if err != nil {
		return err
	}
	for rows.Next() {
		var payment entities.Payment
		if err := rows.Scan(&payment.SaleID, &payment.ID, &payment.Date, &payment.Amount, &payment.Method, &payment.Reference, &payment.Note, &payment.ProjectID, &payment.ProjectName, &payment.CreatedAt); err != nil {
			rows.Close()
			return err
		}
		byID[payment.SaleID].Payments = append(byID[payment.SaleID].Payments, payment)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	rows, err = q.Query(ctx, `
		SELECT sale_id::text, id::text, date, amount::float8, reason, note, created_at
		FROM sale_credit_notes
		WHERE sale_id = ANY($1::uuid[])
		ORDER BY sale_id, date, created_at
	`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var note entities.CreditNote
		if err := rows.Scan(&note.SaleID, &note.ID, &note.Date, &note.Amount, &note.Reason, &note.Note, &note.CreatedAt); err != nil {
			return err
		}
		byID[note.SaleID].CreditNotes = append(byID[note.SaleID].CreditNotes, note)
	}

	return rows.Err()
}

func scanSale(row pgx.Row) (*entities.Sale, error) {
	var sale entities.Sale
	err := row.Scan(
		&sale.ID,
		&sale.Folio,
		&sale.Date,
		&sale.ClientID,
		&sale.ClientName,
		&sale.ProjectID,
		&sale.ProjectName,
		&sale.QuotationID,
		&sale.QuotationFolio,
		&sale.Notes,
		&sale.CreatedAt,
		&sale.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &sale, nil
}
