package entities

import "time"

type Product struct {
	ID           string
	Number       int
	Name         string
	SKU          *string
	Unit         string
	Stock        float64
	MinimumStock float64
	Cost         float64
	Price        float64
	ProjectID    *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
