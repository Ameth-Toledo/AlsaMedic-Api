package adapters

import (
	"context"
	"errors"

	"AlsaMedic-Api/src/features/inventory/domain"
	"AlsaMedic-Api/src/features/inventory/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	invalidTextFormat   = "22P02"
)

const selectProduct = `
	SELECT
		id::text, number, name, sku, unit, stock::float8, minimum_stock::float8,
		cost::float8, price::float8, project_id::text, created_at, updated_at
	FROM products
`

const selectMovement = `
	SELECT
		m.id::text, m.number, m.product_id::text, m.date, m.type, m.quantity::float8,
		m.note, s.folio, m.created_at
	FROM inventory_movements m
	LEFT JOIN sales s ON s.id = m.sale_id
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
		return domain.ErrSKUTaken
	case hasPgCode(err, foreignKeyViolation):
		return domain.ErrProjectNotFound
	case hasPgCode(err, invalidTextFormat):
		return domain.ErrProductNotFound
	}
	return err
}

func (p *PostgreSQL) SaveProduct(ctx context.Context, product *entities.Product, initial *entities.Movement) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	query := `
		INSERT INTO products (
			name, sku, unit, stock, minimum_stock, cost, price, project_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::uuid)
		RETURNING id::text, number, created_at, updated_at
	`

	err = tx.QueryRow(
		ctx,
		query,
		product.Name,
		product.SKU,
		product.Unit,
		product.Stock,
		product.MinimumStock,
		product.Cost,
		product.Price,
		product.ProjectID,
	).Scan(&product.ID, &product.Number, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		return mapWriteError(err)
	}

	if initial != nil {
		initial.ProductID = product.ID
		if err := insertMovement(ctx, tx, initial); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (p *PostgreSQL) UpdateProduct(ctx context.Context, product *entities.Product, adjustment func(previousStock float64) *entities.Movement) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var previousStock float64
	err = tx.QueryRow(ctx, `SELECT stock::float8 FROM products WHERE id = $1::uuid FOR UPDATE`, product.ID).Scan(&previousStock)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProductNotFound
	}
	if err != nil {
		return mapWriteError(err)
	}

	query := `
		UPDATE products
		SET
			name = $2,
			sku = $3,
			unit = $4,
			stock = $5,
			minimum_stock = $6,
			cost = $7,
			price = $8,
			project_id = $9::uuid
		WHERE id = $1::uuid
		RETURNING number, created_at, updated_at
	`

	err = tx.QueryRow(
		ctx,
		query,
		product.ID,
		product.Name,
		product.SKU,
		product.Unit,
		product.Stock,
		product.MinimumStock,
		product.Cost,
		product.Price,
		product.ProjectID,
	).Scan(&product.Number, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		return mapWriteError(err)
	}

	if movement := adjustment(previousStock); movement != nil {
		movement.ProductID = product.ID
		if err := insertMovement(ctx, tx, movement); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// DeleteProduct elimina el producto; sus movimientos se borran en cascada.
func (p *PostgreSQL) DeleteProduct(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM products WHERE id = $1::uuid`, id)
	if err != nil {
		return mapWriteError(err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrProductNotFound
	}

	return nil
}

func (p *PostgreSQL) FindProductByID(ctx context.Context, id string) (*entities.Product, error) {
	product, err := scanProduct(p.pool.QueryRow(ctx, selectProduct+` WHERE id = $1::uuid`, id))
	if errors.Is(err, pgx.ErrNoRows) || hasPgCode(err, invalidTextFormat) {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (p *PostgreSQL) FindAllProducts(ctx context.Context) ([]entities.Product, error) {
	rows, err := p.pool.Query(ctx, selectProduct+` ORDER BY number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]entities.Product, 0)
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, *product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (p *PostgreSQL) RegisterMovement(ctx context.Context, movement *entities.Movement) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// La condición stock >= cantidad hace atómica la validación de existencia.
	query := `UPDATE products SET stock = stock + $2 WHERE id = $1::uuid`
	if movement.Type == entities.MovementExit {
		query = `UPDATE products SET stock = stock - $2 WHERE id = $1::uuid AND stock >= $2`
	}

	tag, err := tx.Exec(ctx, query, movement.ProductID, movement.Quantity)
	if err != nil {
		return mapWriteError(err)
	}

	if tag.RowsAffected() == 0 {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM products WHERE id = $1::uuid)`, movement.ProductID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return domain.ErrProductNotFound
		}
		return domain.ErrInsufficientStock
	}

	if err := insertMovement(ctx, tx, movement); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (p *PostgreSQL) FindMovements(ctx context.Context, productID *string) ([]entities.Movement, error) {
	query := selectMovement + ` WHERE ($1::uuid IS NULL OR m.product_id = $1::uuid) ORDER BY m.date DESC, m.number DESC`

	rows, err := p.pool.Query(ctx, query, productID)
	if err != nil {
		return nil, mapWriteError(err)
	}
	defer rows.Close()

	movements := make([]entities.Movement, 0)
	for rows.Next() {
		var movement entities.Movement
		if err := rows.Scan(
			&movement.ID,
			&movement.Number,
			&movement.ProductID,
			&movement.Date,
			&movement.Type,
			&movement.Quantity,
			&movement.Note,
			&movement.SaleFolio,
			&movement.CreatedAt,
		); err != nil {
			return nil, err
		}
		movements = append(movements, movement)
	}

	if err := rows.Err(); err != nil {
		return nil, mapWriteError(err)
	}

	return movements, nil
}

func insertMovement(ctx context.Context, tx pgx.Tx, movement *entities.Movement) error {
	query := `
		INSERT INTO inventory_movements (product_id, date, type, quantity, note)
		VALUES ($1::uuid, $2, $3, $4, $5)
		RETURNING id::text, number, created_at
	`

	return tx.QueryRow(
		ctx,
		query,
		movement.ProductID,
		movement.Date,
		movement.Type,
		movement.Quantity,
		movement.Note,
	).Scan(&movement.ID, &movement.Number, &movement.CreatedAt)
}

func scanProduct(row pgx.Row) (*entities.Product, error) {
	var product entities.Product
	err := row.Scan(
		&product.ID,
		&product.Number,
		&product.Name,
		&product.SKU,
		&product.Unit,
		&product.Stock,
		&product.MinimumStock,
		&product.Cost,
		&product.Price,
		&product.ProjectID,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &product, nil
}
