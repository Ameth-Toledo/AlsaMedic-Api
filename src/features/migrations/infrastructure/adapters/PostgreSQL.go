package adapters

import (
	"context"
	"errors"
	"fmt"

	"AlsaMedic-Api/src/features/migrations/domain"
	"AlsaMedic-Api/src/features/migrations/domain/entities"
	"AlsaMedic-Api/src/features/migrations/domain/legacy"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Clases de error de PostgreSQL que son culpa de los datos: 22 (valor fuera de rango o con mal formato)
// y 23 (llave foránea, UNIQUE, CHECK, NOT NULL).
const (
	dataExceptionClass = "22"
	integrityClass     = "23"
)

// businessTables se vacían al reemplazar; no incluye usuarios, personas ni notificaciones.
const businessTables = `transactions, inventory_movements, credit_payments, credit_installments, credits,
	supplier_payments, purchase_items, purchases, sale_credit_notes, sale_payments, sale_concepts, sales,
	quotation_lines, quotations, products, projects, suppliers, clients`

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

// rowQuerier lo cumplen tanto el pool como una transacción.
type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func hasBusinessData(ctx context.Context, db rowQuerier) (bool, error) {
	var exists bool
	err := db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM clients) OR EXISTS (SELECT 1 FROM suppliers) OR EXISTS (SELECT 1 FROM projects)
			OR EXISTS (SELECT 1 FROM products) OR EXISTS (SELECT 1 FROM quotations) OR EXISTS (SELECT 1 FROM sales)
			OR EXISTS (SELECT 1 FROM purchases) OR EXISTS (SELECT 1 FROM credits) OR EXISTS (SELECT 1 FROM transactions)
	`).Scan(&exists)

	return exists, err
}

func (p *PostgreSQL) HasBusinessData(ctx context.Context) (bool, error) {
	return hasBusinessData(ctx, p.pool)
}

// migrationLock evita que dos migraciones corran a la vez (el candado se libera al terminar la transacción).
const migrationLock = 7311209

// Apply guarda el plan en el orden de las llaves foráneas y dentro de una sola transacción.
func (p *PostgreSQL) Apply(ctx context.Context, plan *entities.Plan, replace bool) (bool, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := exec(ctx, tx, `SELECT pg_advisory_xact_lock($1)`, int64(migrationLock)); err != nil {
		return false, err
	}
	// La revisión va dentro de la transacción y con el candado: nadie crea datos entre ella y la carga.
	existing, err := hasBusinessData(ctx, tx)
	if err != nil {
		return false, err
	}
	if existing && !replace {
		return false, domain.ErrDataExists
	}

	if existing {
		// Sin CASCADE: si una migración futura agrega una tabla que apunta a estas y no está en la lista,
		// Postgres falla en voz alta en lugar de vaciarla en silencio.
		if _, err := tx.Exec(ctx, "TRUNCATE TABLE "+businessTables); err != nil {
			return false, mapError(err)
		}
	}
	steps := []func(context.Context, pgx.Tx, *entities.Plan) error{
		saveSettings, saveCategories, saveClients, saveSuppliers, saveProjects, saveProducts,
		saveQuotations, saveSales, linkQuotations, savePurchases, saveCredits, saveInventory, saveTransactions, resetSequences,
	}
	for _, step := range steps {
		if err := step(ctx, tx, plan); err != nil {
			return false, mapError(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	return existing, nil
}

// mapError convierte un rechazo de la base en un motivo legible; el resto se propaga.
func mapError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && len(pgErr.Code) >= 2 && (pgErr.Code[:2] == integrityClass || pgErr.Code[:2] == dataExceptionClass) {
		return &domain.BlockedError{Issues: []string{fmt.Sprintf(
			"La base de datos rechazó los datos (%s en %s): %s. No se guardó nada.", pgErr.Message, pgErr.TableName, pgErr.Detail)}}
	}

	return err
}

func exec(ctx context.Context, tx pgx.Tx, sql string, args ...any) error {
	_, err := tx.Exec(ctx, sql, args...)

	return err
}

func saveSettings(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	if plan.Settings == nil {
		return nil
	}

	return exec(ctx, tx, `
		UPDATE business_settings SET
			business_name = COALESCE(NULLIF($1, ''), business_name), slogan = COALESCE(NULLIF($2, ''), slogan),
			currency = COALESCE(NULLIF($3, ''), currency), theme = COALESCE(NULLIF($4, ''), theme)
		WHERE id`, plan.Settings.BusinessName, plan.Settings.Slogan, plan.Settings.Currency, plan.Settings.Theme)
}

func saveCategories(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, category := range plan.Categories {
		if err := exec(ctx, tx, `INSERT INTO transaction_categories (type, name) VALUES ($1, $2) ON CONFLICT DO NOTHING`, category.Type, category.Name); err != nil {
			return err
		}
	}

	return nil
}

func saveClients(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Clients {
		if err := exec(ctx, tx, `
			INSERT INTO clients (id, number, name, contact, phone, email, rfc, address, notes, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, COALESCE($10, now()))`,
			row.ID, row.Number, row.Name, row.Contact, row.Phone, row.Email, row.RFC, row.Address, row.Notes, row.CreatedAt); err != nil {
			return err
		}
	}

	return nil
}

func saveSuppliers(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Suppliers {
		if err := exec(ctx, tx, `
			INSERT INTO suppliers (id, number, name, contact, phone, email, rfc, notes, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, COALESCE($9, now()))`,
			row.ID, row.Number, row.Name, row.Contact, row.Phone, row.Email, row.RFC, row.Notes, row.CreatedAt); err != nil {
			return err
		}
	}

	return nil
}

func saveProjects(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Projects {
		if err := exec(ctx, tx, `
			INSERT INTO projects (id, number, name, kind, status, client_id, income_goal, start_date, target_date, notes, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, COALESCE($11, now()))`,
			row.ID, row.Number, row.Name, row.Kind, row.Status, row.ClientID, row.IncomeGoal, row.StartDate, row.TargetDate, row.Notes, row.CreatedAt); err != nil {
			return err
		}
	}

	return nil
}

func saveProducts(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Products {
		if err := exec(ctx, tx, `
			INSERT INTO products (id, number, name, sku, unit, stock, minimum_stock, cost, price, project_id, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, COALESCE($11, now()))`,
			row.ID, row.Number, row.Name, row.SKU, row.Unit, row.Stock, row.MinimumStock, row.Cost, row.Price, row.ProjectID, row.CreatedAt); err != nil {
			return err
		}
	}

	return nil
}

func saveQuotations(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Quotations {
		if err := exec(ctx, tx, `
			INSERT INTO quotations (id, folio, date, client_id, client_name, validity_days, iva_rate, status, notes, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, COALESCE($10, now()))`,
			row.ID, row.Folio, row.Date, row.ClientID, row.ClientName, row.ValidityDays, row.IVARate, row.Status, row.Notes, row.CreatedAt); err != nil {
			return err
		}
		for position, line := range row.Lines {
			if err := exec(ctx, tx, `
				INSERT INTO quotation_lines (quotation_id, position, description, quantity, unit_price, product_id)
				VALUES ($1, $2, $3, $4, $5, $6)`, row.ID, position, line.Description, line.Quantity, line.UnitPrice, line.ProductID); err != nil {
				return err
			}
		}
	}

	return nil
}

func saveSales(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Sales {
		if err := exec(ctx, tx, `
			INSERT INTO sales (id, folio, date, client_id, project_id, quotation_id, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, row.ID, row.Folio, row.Date, row.ClientID, row.ProjectID, row.QuotationID, row.Notes); err != nil {
			return err
		}
		for position, concept := range row.Concepts {
			if err := exec(ctx, tx, `
				INSERT INTO sale_concepts (sale_id, position, description, type, quantity, unit_price, product_id)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				row.ID, position, concept.Description, concept.Type, concept.Quantity, concept.UnitPrice, concept.ProductID); err != nil {
				return err
			}
		}
		for _, payment := range row.Payments {
			if err := exec(ctx, tx, `
				INSERT INTO sale_payments (id, sale_id, date, amount, method, reference, note)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				payment.ID, row.ID, payment.Date, payment.Amount, payment.Method, payment.Reference, payment.Note); err != nil {
				return err
			}
		}
	}

	return nil
}

// linkQuotations enlaza cada cotización con su venta (las ventas se crearon después que ellas).
func linkQuotations(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Quotations {
		if row.SaleID == nil {
			continue
		}
		if err := exec(ctx, tx, `UPDATE quotations SET sale_id = $2 WHERE id = $1`, row.ID, row.SaleID); err != nil {
			return err
		}
	}

	return nil
}

func savePurchases(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Purchases {
		if err := exec(ctx, tx, `
			INSERT INTO purchases (id, supplier_id, date, concept, subtotal, shipping, tax, iva_withheld, isr_withheld)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			row.ID, row.SupplierID, row.Date, row.Concept, row.Subtotal, row.Shipping, row.Tax, row.IVAWithheld, row.ISRWithheld); err != nil {
			return err
		}
		for _, item := range row.Items {
			if err := exec(ctx, tx, `
				INSERT INTO purchase_items (purchase_id, product_id, quantity, detail) VALUES ($1, $2, $3, $4)`,
				row.ID, item.ProductID, item.Quantity, item.Detail); err != nil {
				return err
			}
		}
	}
	for _, row := range plan.SupplierPayments {
		if err := exec(ctx, tx, `
			INSERT INTO supplier_payments (id, supplier_id, date, amount, method) VALUES ($1, $2, $3, $4, $5)`,
			row.ID, row.SupplierID, row.Date, row.Amount, row.Method); err != nil {
			return err
		}
	}

	return nil
}

func saveCredits(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Credits {
		if err := exec(ctx, tx, `
			INSERT INTO credits (id, number, creditor, calculation_method, amount, annual_rate, term_months, installment,
				total_to_pay, total_interest, date, notes, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, COALESCE($13, now()))`,
			row.ID, row.Number, row.Creditor, row.Method, row.Amount, row.AnnualRate, row.TermMonths, row.Installment,
			row.TotalToPay, row.TotalInterest, row.Date, row.Notes, row.CreatedAt); err != nil {
			return err
		}
		for _, installment := range row.Installments {
			if err := exec(ctx, tx, `
				INSERT INTO credit_installments (credit_id, number, due_date, amount, principal, interest, balance)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				row.ID, installment.Number, installment.DueDate, installment.Amount, installment.Principal, installment.Interest, installment.Balance); err != nil {
				return err
			}
		}
		for _, payment := range row.Payments {
			if err := exec(ctx, tx, `
				INSERT INTO credit_payments (id, credit_id, date, amount, principal, interest, method, note)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				payment.ID, row.ID, payment.Date, payment.Amount, payment.Principal, payment.Interest, payment.Method, payment.Note); err != nil {
				return err
			}
		}
	}

	return nil
}

func saveInventory(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.InventoryMovements {
		if err := exec(ctx, tx, `
			INSERT INTO inventory_movements (number, product_id, date, type, quantity, note, sale_id, purchase_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			row.Number, row.ProductID, row.Date, row.Type, row.Quantity, row.Note, row.SaleID, row.PurchaseID); err != nil {
			return err
		}
	}

	return nil
}

func saveTransactions(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	for _, row := range plan.Transactions {
		if err := exec(ctx, tx, `
			INSERT INTO transactions (number, date, type, amount, category, concept, automatic, project_id,
				sale_payment_id, supplier_payment_id, credit_id, credit_payment_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			row.Number, row.Date, row.Type, row.Amount, row.Category, row.Concept, row.Automatic, row.ProjectID,
			row.SalePaymentID, row.SupplierPaymentID, row.CreditID, row.CreditPaymentID); err != nil {
			return err
		}
	}

	return nil
}

// resetSequences deja cada consecutivo en el mayor número usado, para que lo nuevo siga a lo migrado.
func resetSequences(ctx context.Context, tx pgx.Tx, plan *entities.Plan) error {
	highest := func(count int, number func(int) int) int {
		top := 0
		for index := 0; index < count; index++ {
			top = max(top, number(index))
		}

		return top
	}
	folio := func(value string) int {
		number, _ := legacy.FolioNumber(value)

		return number
	}

	values := map[string]int{
		"clients_number_seq":             highest(len(plan.Clients), func(i int) int { return plan.Clients[i].Number }),
		"suppliers_number_seq":           highest(len(plan.Suppliers), func(i int) int { return plan.Suppliers[i].Number }),
		"projects_number_seq":            highest(len(plan.Projects), func(i int) int { return plan.Projects[i].Number }),
		"products_number_seq":            highest(len(plan.Products), func(i int) int { return plan.Products[i].Number }),
		"inventory_movements_number_seq": highest(len(plan.InventoryMovements), func(i int) int { return plan.InventoryMovements[i].Number }),
		"transactions_number_seq":        highest(len(plan.Transactions), func(i int) int { return plan.Transactions[i].Number }),
		"credits_number_seq":             highest(len(plan.Credits), func(i int) int { return plan.Credits[i].Number }),
		"sales_folio_seq":                highest(len(plan.Sales), func(i int) int { return folio(plan.Sales[i].Folio) }),
		"quotations_folio_seq":           highest(len(plan.Quotations), func(i int) int { return folio(plan.Quotations[i].Folio) }),
	}
	for sequence, value := range values {
		if value > 0 {
			if err := exec(ctx, tx, `SELECT setval($1::regclass, $2, true)`, sequence, int64(value)); err != nil {
				return err
			}
		} else if err := exec(ctx, tx, `SELECT setval($1::regclass, 1, false)`, sequence); err != nil {
			return err
		}
	}

	return nil
}
