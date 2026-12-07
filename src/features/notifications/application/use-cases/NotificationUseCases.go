package usecases

import (
	"context"
	"errors"
	"regexp"

	"AlsaMedic-Api/src/features/notifications/application/dtos/response"
	"AlsaMedic-Api/src/features/notifications/domain"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

var (
	ErrInvalidID = errors.New("identificador inválido")
	uuidPattern  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

type ListNotificationsUseCase struct {
	repo domain.INotificationRepository
}

func NewListNotificationsUseCase(repo domain.INotificationRepository) *ListNotificationsUseCase {
	return &ListNotificationsUseCase{repo: repo}
}

func (uc *ListNotificationsUseCase) Execute(ctx context.Context, userID string, unreadOnly bool, limit int) (*response.NotificationListResponse, error) {
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	items, unread, err := uc.repo.List(ctx, userID, unreadOnly, limit)
	if err != nil {
		return nil, err
	}

	result := response.NotificationListResponse{Notifications: make([]response.NotificationResponse, 0, len(items)), Unread: unread}
	for _, item := range items {
		result.Notifications = append(result.Notifications, response.FromEntity(item))
	}

	return &result, nil
}

type MarkNotificationReadUseCase struct {
	repo domain.INotificationRepository
}

func NewMarkNotificationReadUseCase(repo domain.INotificationRepository) *MarkNotificationReadUseCase {
	return &MarkNotificationReadUseCase{repo: repo}
}

func (uc *MarkNotificationReadUseCase) Execute(ctx context.Context, userID, id string) error {
	if !uuidPattern.MatchString(id) {
		return ErrInvalidID
	}

	return uc.repo.MarkRead(ctx, userID, id)
}

type MarkAllNotificationsReadUseCase struct {
	repo domain.INotificationRepository
}

func NewMarkAllNotificationsReadUseCase(repo domain.INotificationRepository) *MarkAllNotificationsReadUseCase {
	return &MarkAllNotificationsReadUseCase{repo: repo}
}

func (uc *MarkAllNotificationsReadUseCase) Execute(ctx context.Context, userID string) error {
	return uc.repo.MarkAllRead(ctx, userID)
}

// PushPendingUseCase envía en vivo las notificaciones nuevas a quien esté conectado.
type PushPendingUseCase struct {
	repo      domain.INotificationRepository
	broadcast func(response.NotificationResponse)
}

func NewPushPendingUseCase(repo domain.INotificationRepository, broadcast func(response.NotificationResponse)) *PushPendingUseCase {
	return &PushPendingUseCase{repo: repo, broadcast: broadcast}
}

func (uc *PushPendingUseCase) Execute(ctx context.Context) error {
	items, err := uc.repo.ClaimUnpushed(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		uc.broadcast(response.FromEntity(item))
	}

	return nil
}
