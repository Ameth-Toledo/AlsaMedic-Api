package entities

import "time"

type Supplier struct {
	ID        string
	Number    int
	Code      string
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
