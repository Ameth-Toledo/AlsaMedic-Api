package adapters

import (
	"context"

	"AlsaMedic-Api/src/features/notifications/domain"
	"AlsaMedic-Api/src/features/notifications/domain/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgreSQL struct{ pool *pgxpool.Pool }

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL { return &PostgreSQL{pool: pool} }

func (r *PostgreSQL) List(ctx context.Context, userID string, unreadOnly bool, limit int) ([]entities.Notification, int, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT n.id::text, n.type, n.title, n.body, n.entity_type, n.entity_id::text,
		       (r.notification_id IS NOT NULL) AS read, n.created_at
		FROM notifications n
		LEFT JOIN notification_reads r ON r.notification_id = n.id AND r.user_id = $1::uuid
		WHERE NOT ($2 AND r.notification_id IS NOT NULL)
		ORDER BY n.created_at DESC, n.id
		LIMIT $3`, userID, unreadOnly, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []entities.Notification
	for rows.Next() {
		var n entities.Notification
		if err := rows.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &n.EntityType, &n.EntityID, &n.Read, &n.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, n)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var unread int
	err = r.pool.QueryRow(ctx, `
		SELECT count(*) FROM notifications n
		WHERE NOT EXISTS (SELECT 1 FROM notification_reads r WHERE r.notification_id = n.id AND r.user_id = $1::uuid)`,
		userID).Scan(&unread)

	return items, unread, err
}

func (r *PostgreSQL) MarkRead(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO notification_reads (notification_id, user_id)
		SELECT id, $2::uuid FROM notifications WHERE id = $1::uuid
		ON CONFLICT DO NOTHING`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		// Ya estaba leída, o no existe: solo el segundo caso es un error.
		var exists bool
		if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM notifications WHERE id = $1::uuid)`, id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return domain.ErrNotificationNotFound
		}
	}

	return nil
}

func (r *PostgreSQL) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO notification_reads (notification_id, user_id)
		SELECT id, $1::uuid FROM notifications
		ON CONFLICT DO NOTHING`, userID)

	return err
}

func (r *PostgreSQL) ClaimUnpushed(ctx context.Context) ([]entities.Notification, error) {
	rows, err := r.pool.Query(ctx, `
		UPDATE notifications SET pushed_at = now()
		WHERE pushed_at IS NULL
		RETURNING id::text, type, title, body, entity_type, entity_id::text, created_at`)
	if err != nil {
		return nil, err
	}

	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (entities.Notification, error) {
		var n entities.Notification
		err := row.Scan(&n.ID, &n.Type, &n.Title, &n.Body, &n.EntityType, &n.EntityID, &n.CreatedAt)

		return n, err
	})

	return items, err
}
