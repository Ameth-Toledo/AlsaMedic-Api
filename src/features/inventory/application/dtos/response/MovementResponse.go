package response

import "time"

type MovementResponse struct {
	ID        string    `json:"id"`
	Number    int       `json:"number"`
	ProductID string    `json:"product_id"`
	Date      string    `json:"date"`
	Type      string    `json:"type"`
	Quantity  float64   `json:"quantity"`
	Note      *string   `json:"note,omitempty"`
	SaleFolio *string   `json:"sale_folio,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// RegisterMovementResponse devuelve el movimiento y el producto con su existencia ya actualizada.
type RegisterMovementResponse struct {
	Movement MovementResponse `json:"movement"`
	Product  ProductResponse  `json:"product"`
}
