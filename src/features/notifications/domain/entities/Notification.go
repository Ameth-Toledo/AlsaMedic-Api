package entities

import "time"

type Notification struct {
	ID         string
	Type       string
	Title      string
	Body       string
	EntityType *string
	EntityID   *string
	Read       bool
	CreatedAt  time.Time
}
