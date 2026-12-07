package adapters

import (
	"context"
	"errors"
	"strings"

	"AlsaMedic-Api/src/features/settings/domain"
	"AlsaMedic-Api/src/features/settings/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{pool: pool}
}

func (p *PostgreSQL) Get(ctx context.Context) (*entities.Settings, error) {
	settings := entities.Settings{
		BusinessName: "Alsa Medic",
		Slogan:       "Soluciones médicas confiables",
		Currency:     "MXN",
		Theme:        "dark",
	}

	err := p.pool.QueryRow(ctx, `
		SELECT business_name, slogan, phone, rfc, address, currency, theme, updated_at
		FROM business_settings WHERE id
	`).Scan(&settings.BusinessName, &settings.Slogan, &settings.Phone, &settings.RFC, &settings.Address,
		&settings.Currency, &settings.Theme, &settings.UpdatedAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	rows, err := p.pool.Query(ctx, `SELECT type, name FROM transaction_categories WHERE NOT is_system ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var kind, name string
		if err := rows.Scan(&kind, &name); err != nil {
			return nil, err
		}
		if kind == entities.TypeIncome {
			settings.IncomeCategories = append(settings.IncomeCategories, name)
		} else {
			settings.ExpenseCategories = append(settings.ExpenseCategories, name)
		}
	}

	return &settings, rows.Err()
}

func (p *PostgreSQL) Save(ctx context.Context, settings *entities.Settings) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// El upsert bloquea la fila única: dos guardados simultáneos se aplican uno tras otro.
	_, err = tx.Exec(ctx, `
		INSERT INTO business_settings (id, business_name, slogan, phone, rfc, address, currency, theme)
		VALUES (TRUE, $1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			business_name = EXCLUDED.business_name, slogan = EXCLUDED.slogan, phone = EXCLUDED.phone,
			rfc = EXCLUDED.rfc, address = EXCLUDED.address, currency = EXCLUDED.currency, theme = EXCLUDED.theme
	`, settings.BusinessName, settings.Slogan, settings.Phone, settings.RFC, settings.Address, settings.Currency, settings.Theme)
	if err != nil {
		return err
	}

	if err := syncCategories(ctx, tx, entities.TypeIncome, settings.IncomeCategories); err != nil {
		return err
	}
	if err := syncCategories(ctx, tx, entities.TypeExpense, settings.ExpenseCategories); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// syncCategories deja las categorías manuales del tipo exactamente como la lista recibida.
// Las del sistema no se tocan, las que usan otros módulos no se quitan, y una categoría con
// movimientos tampoco: dejaría el libro apuntando a un nombre que ya no existe.
func syncCategories(ctx context.Context, tx pgx.Tx, kind string, desired []string) error {
	rows, err := tx.Query(ctx, `SELECT name, is_system FROM transaction_categories WHERE type = $1`, kind)
	if err != nil {
		return err
	}

	manual := make(map[string]bool)
	system := make(map[string]bool)
	for rows.Next() {
		var name string
		var isSystem bool
		if err := rows.Scan(&name, &isSystem); err != nil {
			rows.Close()
			return err
		}
		if isSystem {
			system[strings.ToLower(name)] = true
		} else {
			manual[name] = true
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	wanted := make(map[string]bool, len(desired))
	for _, name := range desired {
		if system[strings.ToLower(name)] {
			return &domain.CategoryError{Err: domain.ErrCategoryReserved, Name: name}
		}
		wanted[name] = true
	}

	for name := range manual {
		if wanted[name] {
			continue
		}

		if entities.ProtectedCategories[kind][name] {
			return &domain.CategoryError{Err: domain.ErrCategoryProtected, Name: name}
		}

		var used bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM transactions WHERE type = $1 AND category = $2)`, kind, name).Scan(&used); err != nil {
			return err
		}
		if used {
			return &domain.CategoryError{Err: domain.ErrCategoryInUse, Name: name}
		}

		if _, err := tx.Exec(ctx, `DELETE FROM transaction_categories WHERE type = $1 AND name = $2`, kind, name); err != nil {
			return err
		}
	}

	for _, name := range desired {
		if manual[name] {
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO transaction_categories (type, name, is_system) VALUES ($1, $2, FALSE) ON CONFLICT DO NOTHING`, kind, name); err != nil {
			return err
		}
	}

	return nil
}
