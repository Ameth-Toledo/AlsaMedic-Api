package response

import "AlsaMedic-Api/src/features/transactions/domain/entities"

const dateLayout = "2006-01-02"

func FromEntity(transaction *entities.Transaction) TransactionResponse {
	return TransactionResponse{
		ID:            transaction.ID,
		Number:        transaction.Number,
		Folio:         transaction.Folio,
		Date:          transaction.Date.Format(dateLayout),
		Type:          transaction.Type,
		Amount:        transaction.Amount,
		Category:      transaction.Category,
		Concept:       transaction.Concept,
		Automatic:     transaction.Automatic,
		ProjectID:     transaction.ProjectID,
		Project:       transaction.ProjectName,
		SaleFolio:     transaction.SaleFolio,
		SalePaymentID: transaction.SalePaymentID,
		CreatedAt:     transaction.CreatedAt,
		UpdatedAt:     transaction.UpdatedAt,
	}
}

func FromEntities(transactions []entities.Transaction) []TransactionResponse {
	results := make([]TransactionResponse, 0, len(transactions))
	for i := range transactions {
		results = append(results, FromEntity(&transactions[i]))
	}
	return results
}

func CategoriesFromEntities(categories []entities.Category) []CategoryResponse {
	results := make([]CategoryResponse, 0, len(categories))
	for _, category := range categories {
		results = append(results, CategoryResponse{Type: category.Type, Name: category.Name, System: category.IsSystem})
	}
	return results
}
