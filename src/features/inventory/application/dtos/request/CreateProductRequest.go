package request

type CreateProductRequest struct {
	Name         string   `json:"name"`
	SKU          *string  `json:"sku"`
	Unit         string   `json:"unit"`
	Stock        *float64 `json:"stock"`
	MinimumStock *float64 `json:"minimum_stock"`
	Cost         *float64 `json:"cost"`
	Price        *float64 `json:"price"`
	ProjectID    *string  `json:"project_id" binding:"omitempty,uuid"`
	// MovementDate es la fecha (AAAA-MM-DD) del movimiento de existencia que genera el
	// guardado; si no viene se usa la fecha del servidor.
	MovementDate *string `json:"movement_date"`
}
