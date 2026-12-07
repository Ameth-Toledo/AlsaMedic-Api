package usecases

import (
	"fmt"
	"math"
	"strings"
	"time"

	"AlsaMedic-Api/src/features/purchases/application/dtos/request"
	"AlsaMedic-Api/src/features/purchases/domain/entities"
)

const dateLayout = "2006-01-02"

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func parseDate(value string) (time.Time, error) {
	date, err := time.Parse(dateLayout, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return date, nil
}

func cleanOptional(value *string) *string {
	if value == nil {
		return nil
	}
	if trimmed := strings.TrimSpace(*value); trimmed != "" {
		return &trimmed
	}
	return nil
}

func validMethod(method string) bool {
	switch method {
	case entities.MethodTransfer, entities.MethodCash, entities.MethodCard, entities.MethodCheck:
		return true
	}
	return false
}

// buildPurchase valida el formulario y calcula los totales: subtotal = Σ cantidad × costo,
// IVA = 16 % del subtotal si el proveedor lo incluye, total = subtotal + envío + IVA.
// Si se paga al registrar, devuelve también el pago por el total de la compra.
func buildPurchase(req request.CreatePurchaseRequest) (*entities.Purchase, *entities.SupplierPayment, error) {
	date, err := parseDate(req.Date)
	if err != nil {
		return nil, nil, err
	}

	if len(req.Items) == 0 {
		return nil, nil, ErrItemsRequired
	}

	items := make([]entities.PurchaseItem, 0, len(req.Items))
	parts := make([]string, 0, len(req.Items))
	subtotal := 0.0

	for _, raw := range req.Items {
		concept := strings.TrimSpace(raw.Concept)
		if concept == "" {
			return nil, nil, ErrItemConcept
		}
		if !finite(raw.Quantity) || !(raw.Quantity > 0) {
			return nil, nil, ErrItemQuantity
		}
		productID := cleanOptional(raw.ProductID)
		if productID != nil && raw.Quantity != math.Trunc(raw.Quantity) {
			return nil, nil, ErrItemQuantityInteger
		}
		if raw.UnitCost == nil || !finite(*raw.UnitCost) || *raw.UnitCost < 0 {
			return nil, nil, ErrItemCost
		}

		subtotal += raw.Quantity * *raw.UnitCost
		parts = append(parts, fmt.Sprintf("%s (%g)", concept, raw.Quantity))
		items = append(items, entities.PurchaseItem{
			ProductID: productID,
			Concept:   concept,
			Quantity:  raw.Quantity,
			UnitCost:  *raw.UnitCost,
		})
	}

	shipping := 0.0
	if req.Shipping != nil {
		if !finite(*req.Shipping) || *req.Shipping < 0 {
			return nil, nil, ErrInvalidShipping
		}
		shipping = entities.RoundMoney(*req.Shipping)
	}

	subtotal = entities.RoundMoney(subtotal)
	tax := 0.0
	if req.IncludesTax {
		tax = entities.RoundMoney(subtotal * entities.TaxRate)
	}

	purchase := &entities.Purchase{
		SupplierID: req.SupplierID,
		Date:       date,
		Concept:    strings.Join(parts, ", "),
		Subtotal:   subtotal,
		Shipping:   shipping,
		Tax:        tax,
		Items:      items,
	}

	total := purchase.Total()
	if !(total > 0) {
		return nil, nil, ErrTotalZero
	}

	if !req.PayNow {
		return purchase, nil, nil
	}

	if !validMethod(req.Method) {
		return nil, nil, ErrInvalidMethod
	}

	payment := &entities.SupplierPayment{
		SupplierID: req.SupplierID,
		Date:       date,
		Amount:     total,
		Method:     req.Method,
		Reference:  cleanOptional(req.Reference),
	}

	return purchase, payment, nil
}
