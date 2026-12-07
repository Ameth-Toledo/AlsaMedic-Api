package response

import "AlsaMedic-Api/src/features/purchases/domain/entities"

const dateLayout = "2006-01-02"

func PurchaseFromEntity(purchase *entities.Purchase) PurchaseResponse {
	items := make([]PurchaseItemResponse, 0, len(purchase.Items))
	for _, item := range purchase.Items {
		items = append(items, PurchaseItemResponse{
			ProductID: item.ProductID,
			Product:   item.ProductName,
			Concept:   item.Concept,
			Quantity:  item.Quantity,
		})
	}

	return PurchaseResponse{
		ID:         purchase.ID,
		SupplierID: purchase.SupplierID,
		Supplier:   purchase.SupplierName,
		Date:       purchase.Date.Format(dateLayout),
		Concept:    purchase.Concept,
		Subtotal:   purchase.Subtotal,
		Shipping:   purchase.Shipping,
		Tax:        purchase.Tax,
		Total:      purchase.Total(),
		Items:      items,
		CreatedAt:  purchase.CreatedAt,
	}
}

func PaymentFromEntity(payment *entities.SupplierPayment) PaymentResponse {
	return PaymentResponse{
		ID:            payment.ID,
		SupplierID:    payment.SupplierID,
		Supplier:      payment.SupplierName,
		Date:          payment.Date.Format(dateLayout),
		Amount:        payment.Amount,
		Method:        payment.Method,
		Reference:     payment.Reference,
		TransactionID: payment.TransactionID,
		ExpenseFolio:  payment.TransactionFolio,
		CreatedAt:     payment.CreatedAt,
	}
}

func PurchasesFromEntities(purchases []entities.Purchase) []PurchaseResponse {
	results := make([]PurchaseResponse, 0, len(purchases))
	for i := range purchases {
		results = append(results, PurchaseFromEntity(&purchases[i]))
	}
	return results
}

func PaymentsFromEntities(payments []entities.SupplierPayment) []PaymentResponse {
	results := make([]PaymentResponse, 0, len(payments))
	for i := range payments {
		results = append(results, PaymentFromEntity(&payments[i]))
	}
	return results
}

func LedgerFromEntity(ledger *entities.Ledger) LedgerResponse {
	return LedgerResponse{
		SupplierID: ledger.SupplierID,
		Supplier:   ledger.SupplierName,
		Invested:   ledger.Invested(),
		Paid:       ledger.Paid(),
		Balance:    ledger.Balance(),
		Purchases:  PurchasesFromEntities(ledger.Purchases),
		Payments:   PaymentsFromEntities(ledger.Payments),
	}
}
