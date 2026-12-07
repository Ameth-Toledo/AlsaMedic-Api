package response

import (
	"math"

	"AlsaMedic-Api/src/features/quotations/domain/entities"
)

const dateLayout = "2006-01-02"

func round2(value float64) float64 { return math.Round(value*100) / 100 }

// FromEntity arma la respuesta con los totales: subtotal = Σ cantidad × precio,
// IVA = subtotal × IVA %, total = subtotal + IVA.
func FromEntity(quotation *entities.Quotation) QuotationResponse {
	lines := make([]QuotationLineResponse, 0, len(quotation.Lines))
	sum := 0.0
	for _, line := range quotation.Lines {
		lines = append(lines, QuotationLineResponse{
			Description: line.Description,
			Quantity:    line.Quantity,
			UnitPrice:   line.UnitPrice,
			ProductID:   line.ProductID,
		})
		sum += line.Quantity * line.UnitPrice
	}

	subtotal := round2(sum)
	iva := round2(subtotal * math.Max(0, quotation.IvaRate) / 100)

	return QuotationResponse{
		ID:           quotation.ID,
		Folio:        quotation.Folio,
		Date:         quotation.Date.Format(dateLayout),
		ClientID:     quotation.ClientID,
		ClientName:   quotation.ClientName,
		ValidityDays: quotation.ValidityDays,
		IvaRate:      quotation.IvaRate,
		Status:       quotation.Status,
		Notes:        quotation.Notes,
		SaleFolio:    quotation.SaleFolio,
		Lines:        lines,
		Subtotal:     subtotal,
		Iva:          iva,
		Total:        round2(subtotal + iva),
		CreatedAt:    quotation.CreatedAt,
		UpdatedAt:    quotation.UpdatedAt,
	}
}

func FromEntities(quotations []entities.Quotation) []QuotationResponse {
	results := make([]QuotationResponse, 0, len(quotations))
	for i := range quotations {
		results = append(results, FromEntity(&quotations[i]))
	}
	return results
}
