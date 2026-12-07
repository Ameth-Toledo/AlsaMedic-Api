package adapters

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"AlsaMedic-Api/src/features/purchases/domain"
	"AlsaMedic-Api/src/features/purchases/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	invalidTextFormat = "22P02"
	numericOutOfRange = "22003"

	expenseCategory = "Pago a proveedor"
	expensePrefix   = "Pago a "
	entryNotePrefix = "Compra a "
)

const selectPurchase = `
	SELECT
		p.id::text, p.supplier_id::text, s.name, p.date, p.concept,
		p.subtotal::float8, p.shipping::float8, p.tax::float8,
		p.iva_withheld::float8, p.isr_withheld::float8, p.created_at
	FROM purchases p
	JOIN suppliers s ON s.id = p.supplier_id
`

const selectPayment = `
	SELECT
		sp.id::text, sp.supplier_id::text, s.name, sp.date, sp.amount::float8, sp.method, sp.reference,
		sp.created_at, t.id::text, COALESCE(t.code, 'MOV-' || lpad(t.number::text, 4, '0'))
	FROM supplier_payments sp
	JOIN suppliers s ON s.id = sp.supplier_id
	JOIN transactions t ON t.supplier_payment_id = sp.id
`

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

// mapError traduce los errores de Postgres al dominio; notFound es lo que significa
// un id con formato inválido en la operación en curso.
func mapError(err error, notFound error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case invalidTextFormat:
		return notFound
	case numericOutOfRange:
		return domain.ErrValueOutOfRange
	}

	return err
}

// lockSupplier bloquea la fila del proveedor hasta el fin de la transacción: serializa
// compras, pagos y borrados que calculan su saldo.
func lockSupplier(ctx context.Context, tx pgx.Tx, supplierID string, notFound error) (string, error) {
	var name string
	err := tx.QueryRow(ctx, `SELECT name FROM suppliers WHERE id = $1::uuid FOR UPDATE`, supplierID).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", notFound
	}
	if err != nil {
		return "", mapError(err, notFound)
	}

	return name, nil
}

const balanceSQL = `
	COALESCE((SELECT SUM(subtotal + shipping + tax - iva_withheld - isr_withheld) FROM purchases WHERE supplier_id = $1::uuid), 0)
	- COALESCE((SELECT SUM(amount) FROM supplier_payments WHERE supplier_id = $1::uuid), 0)
`

// ensurePaymentWithinBalance rechaza un pago mayor al saldo: comprado − pagado.
func ensurePaymentWithinBalance(ctx context.Context, tx pgx.Tx, supplierID string, amount float64) error {
	var exceeds bool
	err := tx.QueryRow(ctx, `SELECT $2::numeric > GREATEST(`+balanceSQL+`, 0)`, supplierID, amount).Scan(&exceeds)
	if err != nil {
		return mapError(err, domain.ErrSupplierNotFound)
	}

	if exceeds {
		return domain.ErrAmountExceedsBalance
	}

	return nil
}

// insertPayment guarda el pago y su egreso automático en el libro, en la misma transacción.
func insertPayment(ctx context.Context, tx pgx.Tx, supplierID string, supplierName string, payment *entities.SupplierPayment) error {
	payment.SupplierID = supplierID
	payment.SupplierName = supplierName

	err := tx.QueryRow(ctx, `
		INSERT INTO supplier_payments (supplier_id, date, amount, method, reference)
		VALUES ($1::uuid, $2, $3, $4, $5)
		RETURNING id::text, created_at
	`, supplierID, payment.Date, payment.Amount, payment.Method, payment.Reference).Scan(&payment.ID, &payment.CreatedAt)
	if err != nil {
		return mapError(err, domain.ErrSupplierNotFound)
	}

	var number int
	err = tx.QueryRow(ctx, `
		INSERT INTO transactions (date, type, amount, category, concept, automatic, supplier_payment_id)
		VALUES ($1, 'Egreso', $2, $3, $4, TRUE, $5::uuid)
		RETURNING id::text, number
	`, payment.Date, payment.Amount, expenseCategory, expensePrefix+supplierName, payment.ID).Scan(&payment.TransactionID, &number)
	if err != nil {
		return mapError(err, domain.ErrSupplierNotFound)
	}

	payment.TransactionFolio = fmt.Sprintf("MOV-%04d", number)
	return nil
}

func (p *PostgreSQL) SavePurchase(ctx context.Context, purchase *entities.Purchase, payment *entities.SupplierPayment) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	supplierName, err := lockSupplier(ctx, tx, purchase.SupplierID, domain.ErrPurchaseSupplierNotFound)
	if err != nil {
		return err
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO purchases (supplier_id, date, concept, subtotal, shipping, tax)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)
		RETURNING id::text
	`, purchase.SupplierID, purchase.Date, purchase.Concept, purchase.Subtotal, purchase.Shipping, purchase.Tax).Scan(&purchase.ID)
	if err != nil {
		return mapError(err, domain.ErrPurchaseSupplierNotFound)
	}

	// Los productos se actualizan en orden de id: dos compras simultáneas con los mismos
	// productos no se bloquean entre sí en orden cruzado.
	stocked := make([]entities.PurchaseItem, 0, len(purchase.Items))
	for _, item := range purchase.Items {
		if item.ProductID != nil {
			stocked = append(stocked, item)
		}
	}
	sort.SliceStable(stocked, func(i, j int) bool { return *stocked[i].ProductID < *stocked[j].ProductID })

	for _, item := range stocked {
		tag, err := tx.Exec(ctx, `UPDATE products SET stock = stock + $2 WHERE id = $1::uuid`, *item.ProductID, item.Quantity)
		if err != nil {
			return mapError(err, domain.ErrProductNotFound)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrProductNotFound
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO inventory_movements (product_id, date, type, quantity, note, purchase_id)
			VALUES ($1::uuid, $2, 'Entrada', $3, $4, $5::uuid)
		`, *item.ProductID, purchase.Date, item.Quantity, entryNotePrefix+supplierName, purchase.ID)
		if err != nil {
			return mapError(err, domain.ErrProductNotFound)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO purchase_items (purchase_id, product_id, quantity, detail)
			VALUES ($1::uuid, $2::uuid, $3, $4)
		`, purchase.ID, *item.ProductID, item.Quantity, item.Concept)
		if err != nil {
			return mapError(err, domain.ErrProductNotFound)
		}
	}

	if payment != nil {
		// La compra ya cuenta en el saldo, así que pagar su total cabe siempre que no haya saldo negativo.
		if err := ensurePaymentWithinBalance(ctx, tx, purchase.SupplierID, payment.Amount); err != nil {
			return err
		}
		if err := insertPayment(ctx, tx, purchase.SupplierID, supplierName, payment); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	saved, err := p.FindPurchaseByID(ctx, purchase.ID)
	if err != nil {
		return err
	}
	*purchase = *saved

	return nil
}

func (p *PostgreSQL) DeletePurchase(ctx context.Context, id string) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Se bloquea primero al proveedor de la compra para que el saldo no cambie durante la revisión.
	var supplierID string
	err = tx.QueryRow(ctx, `
		SELECT s.id::text FROM suppliers s
		JOIN purchases p ON p.supplier_id = s.id
		WHERE p.id = $1::uuid
		FOR UPDATE OF s
	`, id).Scan(&supplierID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrPurchaseNotFound
	}
	if err != nil {
		return mapError(err, domain.ErrPurchaseNotFound)
	}

	var total float64
	err = tx.QueryRow(ctx, `SELECT ROUND(subtotal + shipping + tax - iva_withheld - isr_withheld, 2)::float8 FROM purchases WHERE id = $1::uuid`, id).Scan(&total)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrPurchaseNotFound
	}
	if err != nil {
		return err
	}

	// Una compra no se elimina si lo pagado quedaría por encima de lo comprado.
	var covered bool
	if err := tx.QueryRow(ctx, `SELECT (`+balanceSQL+`) >= $2::numeric`, supplierID, total).Scan(&covered); err != nil {
		return err
	}
	if !covered {
		return domain.ErrPurchaseHasPayments
	}

	if err := revertStock(ctx, tx, id); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM inventory_movements WHERE purchase_id = $1::uuid`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM purchases WHERE id = $1::uuid`, id); err != nil {
		return mapError(err, domain.ErrPurchaseNotFound)
	}

	return tx.Commit(ctx)
}

// revertStock devuelve las existencias que sumó la compra; si ya se usaron, no se puede eliminar.
func revertStock(ctx context.Context, tx pgx.Tx, purchaseID string) error {
	rows, err := tx.Query(ctx, `
		SELECT product_id::text, quantity::float8 FROM inventory_movements
		WHERE purchase_id = $1::uuid ORDER BY product_id
	`, purchaseID)
	if err != nil {
		return err
	}

	type entry struct {
		productID string
		quantity  float64
	}
	var entries []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.productID, &e.quantity); err != nil {
			rows.Close()
			return err
		}
		entries = append(entries, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, e := range entries {
		tag, err := tx.Exec(ctx, `UPDATE products SET stock = stock - $2 WHERE id = $1::uuid AND stock >= $2`, e.productID, e.quantity)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrStockAlreadyUsed
		}
	}

	return nil
}

func (p *PostgreSQL) FindPurchaseByID(ctx context.Context, id string) (*entities.Purchase, error) {
	purchase, err := scanPurchase(p.pool.QueryRow(ctx, selectPurchase+` WHERE p.id = $1::uuid`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPurchaseNotFound
	}
	if err != nil {
		return nil, mapError(err, domain.ErrPurchaseNotFound)
	}

	if err := loadItems(ctx, p.pool, []*entities.Purchase{purchase}); err != nil {
		return nil, err
	}

	return purchase, nil
}

func (p *PostgreSQL) FindPurchases(ctx context.Context, supplierID *string) ([]entities.Purchase, error) {
	rows, err := p.pool.Query(ctx, selectPurchase+`
		WHERE ($1::uuid IS NULL OR p.supplier_id = $1::uuid)
		ORDER BY p.date DESC, p.created_at DESC
	`, supplierID)
	if err != nil {
		return nil, mapError(err, domain.ErrSupplierNotFound)
	}
	defer rows.Close()

	purchases := make([]entities.Purchase, 0)
	for rows.Next() {
		purchase, err := scanPurchase(rows)
		if err != nil {
			return nil, err
		}
		purchases = append(purchases, *purchase)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	pointers := make([]*entities.Purchase, len(purchases))
	for i := range purchases {
		pointers[i] = &purchases[i]
	}
	if err := loadItems(ctx, p.pool, pointers); err != nil {
		return nil, err
	}

	return purchases, nil
}

func (p *PostgreSQL) RegisterPayment(ctx context.Context, supplierID string, payment *entities.SupplierPayment) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	supplierName, err := lockSupplier(ctx, tx, supplierID, domain.ErrSupplierNotFound)
	if err != nil {
		return err
	}

	if err := ensurePaymentWithinBalance(ctx, tx, supplierID, payment.Amount); err != nil {
		return err
	}

	if err := insertPayment(ctx, tx, supplierID, supplierName, payment); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (p *PostgreSQL) DeletePayment(ctx context.Context, id string) error {
	// El egreso del libro se elimina en cascada con el pago.
	tag, err := p.pool.Exec(ctx, `DELETE FROM supplier_payments WHERE id = $1::uuid`, id)
	if err != nil {
		return mapError(err, domain.ErrPaymentNotFound)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrPaymentNotFound
	}

	return nil
}

func (p *PostgreSQL) FindLedger(ctx context.Context, supplierID string) (*entities.Ledger, error) {
	ledger := entities.Ledger{SupplierID: supplierID}
	err := p.pool.QueryRow(ctx, `SELECT name FROM suppliers WHERE id = $1::uuid`, supplierID).Scan(&ledger.SupplierName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSupplierNotFound
	}
	if err != nil {
		return nil, mapError(err, domain.ErrSupplierNotFound)
	}

	purchases, err := p.FindPurchases(ctx, &supplierID)
	if err != nil {
		return nil, err
	}
	ledger.Purchases = purchases

	rows, err := p.pool.Query(ctx, selectPayment+` WHERE sp.supplier_id = $1::uuid ORDER BY sp.date DESC, sp.created_at DESC`, supplierID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ledger.Payments = make([]entities.SupplierPayment, 0)
	for rows.Next() {
		var payment entities.SupplierPayment
		if err := rows.Scan(
			&payment.ID, &payment.SupplierID, &payment.SupplierName, &payment.Date, &payment.Amount,
			&payment.Method, &payment.Reference, &payment.CreatedAt, &payment.TransactionID, &payment.TransactionFolio,
		); err != nil {
			return nil, err
		}
		ledger.Payments = append(ledger.Payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &ledger, nil
}

// loadItems trae los productos recibidos de varias compras en una sola consulta.
func loadItems(ctx context.Context, q querier, purchases []*entities.Purchase) error {
	if len(purchases) == 0 {
		return nil
	}

	byID := make(map[string]*entities.Purchase, len(purchases))
	ids := make([]string, 0, len(purchases))
	for _, purchase := range purchases {
		byID[purchase.ID] = purchase
		ids = append(ids, purchase.ID)
	}

	rows, err := q.Query(ctx, `
		SELECT pi.purchase_id::text, pi.product_id::text, pr.name, pi.detail, pi.quantity::float8
		FROM purchase_items pi
		JOIN products pr ON pr.id = pi.product_id
		WHERE pi.purchase_id = ANY($1::uuid[])
		ORDER BY pi.purchase_id, pi.id
	`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var purchaseID string
		var item entities.PurchaseItem
		var detail *string
		if err := rows.Scan(&purchaseID, &item.ProductID, &item.ProductName, &detail, &item.Quantity); err != nil {
			return err
		}
		if detail != nil {
			item.Concept = *detail
		}
		byID[purchaseID].Items = append(byID[purchaseID].Items, item)
	}

	return rows.Err()
}

func scanPurchase(row pgx.Row) (*entities.Purchase, error) {
	var purchase entities.Purchase
	err := row.Scan(
		&purchase.ID, &purchase.SupplierID, &purchase.SupplierName, &purchase.Date, &purchase.Concept,
		&purchase.Subtotal, &purchase.Shipping, &purchase.Tax, &purchase.IvaWithheld, &purchase.IsrWithheld,
		&purchase.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &purchase, nil
}
