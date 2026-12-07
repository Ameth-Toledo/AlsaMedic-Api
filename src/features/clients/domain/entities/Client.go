package entities

import "time"

type Client struct {
	ID        string
	Number    int
	Name      string
	Contact   *string
	Phone     *string
	Email     *string
	RFC       *string
	Address   *string
	Notes     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}
