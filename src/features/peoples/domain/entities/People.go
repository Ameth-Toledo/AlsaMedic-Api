package entities

import "time"

type People struct {
	ID             string
	FirstName      string
	LastName       string
	DocumentType   *string
	DocumentNumber *string
	BirthDate      *time.Time
	Gender         *string
	Phone          *string
	Address        *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
