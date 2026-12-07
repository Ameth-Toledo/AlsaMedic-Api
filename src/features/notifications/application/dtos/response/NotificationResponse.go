package response

import (
	"time"

	"AlsaMedic-Api/src/features/notifications/domain/entities"
)

type NotificationResponse struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	EntityType *string   `json:"entity_type"`
	EntityID   *string   `json:"entity_id"`
	Read       bool      `json:"read"`
	CreatedAt  time.Time `json:"created_at"`
}

type NotificationListResponse struct {
	Notifications []NotificationResponse `json:"notifications"`
	Unread        int                    `json:"unread"`
}

func FromEntity(n entities.Notification) NotificationResponse {
	return NotificationResponse{
		ID: n.ID, Type: n.Type, Title: n.Title, Body: n.Body,
		EntityType: n.EntityType, EntityID: n.EntityID, Read: n.Read, CreatedAt: n.CreatedAt,
	}
}
