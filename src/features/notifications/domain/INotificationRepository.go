package domain

import (
	"context"

	"AlsaMedic-Api/src/features/notifications/domain/entities"
)

type INotificationRepository interface {
	// List devuelve las más recientes con su estado de lectura para el usuario y el total sin leer.
	List(ctx context.Context, userID string, unreadOnly bool, limit int) ([]entities.Notification, int, error)
	MarkRead(ctx context.Context, userID, id string) error
	MarkAllRead(ctx context.Context, userID string) error
	// ClaimUnpushed toma, una sola vez, las notificaciones que aún no se han enviado en vivo.
	ClaimUnpushed(ctx context.Context) ([]entities.Notification, error)
}
