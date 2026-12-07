package usecases

import (
	"math"
	"strings"
	"time"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/domain/entities"
)

const dateLayout = "2006-01-02"

var (
	paymentMethods = map[string]bool{
		"Efectivo": true, "Transferencia": true, "Tarjeta": true,
		"Depósito": true, "Cheque": true, "Otro": true,
	}
	creditReasons = map[string]bool{"Descuento": true, "Devolución": true, "Ajuste": true}
)

// buildConcepts valida los conceptos: descripción, tipo Producto o Servicio,
// cantidad mayor a 0 y precio no negativo. Debe haber al menos uno.
func buildConcepts(requested []request.SaleConceptRequest) ([]entities.Concept, error) {
	if len(requested) == 0 {
		return nil, ErrConceptsRequired
	}

	concepts := make([]entities.Concept, 0, len(requested))
	for _, item := range requested {
		description := strings.TrimSpace(item.Description)
		if description == "" {
			return nil, ErrConceptDescription
		}
		if item.Type != entities.ConceptProduct && item.Type != entities.ConceptService {
			return nil, ErrConceptType
		}
		if math.IsNaN(item.Quantity) || math.IsInf(item.Quantity, 0) || item.Quantity <= 0 {
			return nil, ErrConceptQuantity
		}
		if item.UnitPrice == nil || math.IsNaN(*item.UnitPrice) || math.IsInf(*item.UnitPrice, 0) || *item.UnitPrice < 0 {
			return nil, ErrConceptPrice
		}

		concepts = append(concepts, entities.Concept{
			Description: description,
			Type:        item.Type,
			Quantity:    math.Round(item.Quantity*1000) / 1000,
			UnitPrice:   entities.RoundMoney(*item.UnitPrice),
			ProductID:   cleanOptional(item.ProductID),
		})
	}

	return concepts, nil
}

// requiredDate lee una fecha obligatoria AAAA-MM-DD.
func requiredDate(value string) (time.Time, error) {
	parsed, err := time.Parse(dateLayout, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return parsed, nil
}

// optionalDate lee la fecha indicada o, si no hay, la de hoy.
func optionalDate(value *string) (time.Time, error) {
	cleaned := cleanOptional(value)
	if cleaned == nil {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), nil
	}
	return requiredDate(*cleaned)
}

func positiveAmount(value float64) (float64, bool) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	amount := entities.RoundMoney(value)
	return amount, amount > 0
}

func cleanOptional(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
