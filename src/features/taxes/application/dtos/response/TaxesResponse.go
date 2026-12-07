package response

import (
	"AlsaMedic-Api/src/core/calendar"
	"AlsaMedic-Api/src/features/taxes/domain/entities"
)

type PurchaseResponse struct {
	ID          string  `json:"id"`
	Date        string  `json:"date"`
	Supplier    string  `json:"supplier"`
	Concept     string  `json:"concept"`
	Subtotal    float64 `json:"subtotal"`
	Shipping    float64 `json:"shipping"`
	Iva         float64 `json:"iva"`
	IvaWithheld float64 `json:"iva_withheld"`
	IsrWithheld float64 `json:"isr_withheld"`
	Total       float64 `json:"total"`
}

type TotalsResponse struct {
	Subtotal      float64 `json:"subtotal"`
	Shipping      float64 `json:"shipping"`
	Iva           float64 `json:"iva"`
	IvaWithheld   float64 `json:"iva_withheld"`
	IsrWithheld   float64 `json:"isr_withheld"`
	TotalWithheld float64 `json:"total_withheld"`
	Total         float64 `json:"total"`
}

type TaxesResponse struct {
	Period    string             `json:"period"`
	Purchases []PurchaseResponse `json:"purchases"`
	Totals    TotalsResponse     `json:"totals"`
}

func FromEntities(period string, purchases []entities.Purchase) TaxesResponse {
	items := make([]PurchaseResponse, 0, len(purchases))
	for _, purchase := range purchases {
		items = append(items, PurchaseResponse{
			ID:          purchase.ID,
			Date:        purchase.Date.Format(calendar.DateLayout),
			Supplier:    purchase.SupplierName,
			Concept:     purchase.Concept,
			Subtotal:    purchase.Subtotal,
			Shipping:    purchase.Shipping,
			Iva:         purchase.Iva,
			IvaWithheld: purchase.IvaWithheld,
			IsrWithheld: purchase.IsrWithheld,
			Total:       purchase.Total,
		})
	}

	totals := entities.SumTotals(purchases)

	return TaxesResponse{
		Period:    period,
		Purchases: items,
		Totals: TotalsResponse{
			Subtotal:      totals.Subtotal,
			Shipping:      totals.Shipping,
			Iva:           totals.Iva,
			IvaWithheld:   totals.IvaWithheld,
			IsrWithheld:   totals.IsrWithheld,
			TotalWithheld: totals.TotalWithheld,
			Total:         totals.Total,
		},
	}
}
