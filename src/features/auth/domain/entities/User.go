package entities

import "time"

type User struct {
	ID           string
	PersonaID    string
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
