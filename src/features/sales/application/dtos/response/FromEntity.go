package response

import "AlsaMedic-Api/src/features/sales/domain/entities"

const dateLayout = "2006-01-02"

func FromEntity(sale *entities.Sale) SaleResponse {
	concepts := make([]SaleConceptResponse, 0, len(sale.Concepts))
	for _, concept := range sale.Concepts {
		concepts = append(concepts, SaleConceptResponse{
			Description: concept.Description,
			Type:        concept.Type,
			Quantity:    concept.Quantity,
			UnitPrice:   concept.UnitPrice,
			ProductID:   concept.ProductID,
		})
	}

	payments := make([]PaymentResponse, 0, len(sale.Payments))
	for i := range sale.Payments {
		payments = append(payments, PaymentFromEntity(&sale.Payments[i]))
	}

	notes := make([]CreditNoteResponse, 0, len(sale.CreditNotes))
	for i := range sale.CreditNotes {
		notes = append(notes, CreditNoteFromEntity(&sale.CreditNotes[i]))
	}

	return SaleResponse{
		ID:             sale.ID,
		Folio:          sale.Folio,
		QuotationFolio: sale.QuotationFolio,
		Date:           sale.Date.Format(dateLayout),
		ClientID:       sale.ClientID,
		Client:         sale.ClientName,
		ProjectID:      sale.ProjectID,
		Project:        sale.ProjectName,
		Notes:          sale.Notes,
		Concepts:       concepts,
		Payments:       payments,
		CreditNotes:    notes,
		Total:          sale.Total(),
		Paid:           sale.Paid(),
		Credited:       sale.Credited(),
		Balance:        sale.Balance(),
		Status:         sale.Status(),
		CreatedAt:      sale.CreatedAt,
		UpdatedAt:      sale.UpdatedAt,
	}
}

func FromEntities(sales []entities.Sale) []SaleResponse {
	results := make([]SaleResponse, 0, len(sales))
	for i := range sales {
		results = append(results, FromEntity(&sales[i]))
	}
	return results
}

func PaymentFromEntity(payment *entities.Payment) PaymentResponse {
	return PaymentResponse{
		ID:        payment.ID,
		Date:      payment.Date.Format(dateLayout),
		Amount:    payment.Amount,
		Method:    payment.Method,
		Reference: payment.Reference,
		Note:      payment.Note,
		ProjectID: payment.ProjectID,
		Project:   payment.ProjectName,
	}
}

func CreditNoteFromEntity(note *entities.CreditNote) CreditNoteResponse {
	return CreditNoteResponse{
		ID:     note.ID,
		Date:   note.Date.Format(dateLayout),
		Amount: note.Amount,
		Reason: note.Reason,
		Note:   note.Note,
	}
}

func IncomeFromEntity(income *entities.IncomeMovement) IncomeResponse {
	return IncomeResponse{
		ID:      income.ID,
		Number:  income.Number,
		Folio:   income.Code,
		Date:    income.Date.Format(dateLayout),
		Amount:  income.Amount,
		Concept: income.Concept,
	}
}
