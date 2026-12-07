package response

import "time"

type ProductResponse struct {
	ID           string    `json:"id"`
	Number       int       `json:"number"`
	Name         string    `json:"name"`
	SKU          *string   `json:"sku,omitempty"`
	Unit         string    `json:"unit"`
	Stock        float64   `json:"stock"`
	MinimumStock float64   `json:"minimum_stock"`
	Cost         float64   `json:"cost"`
	Price        float64   `json:"price"`
	ProjectID    *string   `json:"project_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
