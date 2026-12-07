package usecases

import (
	"math"
	"strings"
	"time"

	"AlsaMedic-Api/src/features/inventory/domain/entities"
)

const (
	dateLayout  = "2006-01-02"
	defaultUnit = "pza"
)

// productFields son los datos editables de un producto, iguales al crear y al actualizar.
type productFields struct {
	Name         string
	SKU          *string
	Unit         string
	Stock        *float64
	MinimumStock *float64
	Cost         *float64
	Price        *float64
	ProjectID    *string
	MovementDate *string
}

// buildProduct aplica las reglas de negocio de un producto: nombre obligatorio, SKU
// en mayúsculas, unidad "pza" por defecto, existencias enteras y no negativas,
// costo y precio no negativos con dos decimales. Los números son obligatorios para
// que una omisión no deje el inventario en cero.
func buildProduct(fields productFields) (*entities.Product, error) {
	name := strings.TrimSpace(fields.Name)
	if name == "" {
		return nil, ErrNameRequired
	}

	stock, ok := nonNegativeInteger(fields.Stock)
	if !ok {
		return nil, ErrInvalidStock
	}
	minimum, ok := nonNegativeInteger(fields.MinimumStock)
	if !ok {
		return nil, ErrInvalidMinimum
	}
	cost, ok := nonNegativeAmount(fields.Cost)
	if !ok {
		return nil, ErrInvalidCost
	}
	price, ok := nonNegativeAmount(fields.Price)
	if !ok {
		return nil, ErrInvalidPrice
	}

	unit := strings.TrimSpace(fields.Unit)
	if unit == "" {
		unit = defaultUnit
	}

	product := &entities.Product{
		Name:         name,
		Unit:         unit,
		Stock:        stock,
		MinimumStock: minimum,
		Cost:         cost,
		Price:        price,
		ProjectID:    cleanOptional(fields.ProjectID),
	}

	if sku := cleanOptional(fields.SKU); sku != nil {
		upper := strings.ToUpper(*sku)
		product.SKU = &upper
	}

	return product, nil
}

func nonNegativeInteger(value *float64) (float64, bool) {
	if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0 || *value != math.Trunc(*value) {
		return 0, false
	}
	return *value, true
}

func nonNegativeAmount(value *float64) (float64, bool) {
	if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0 {
		return 0, false
	}
	return math.Round(*value*100) / 100, true
}

// movementDate lee la fecha indicada o, si no hay, la de hoy.
func movementDate(value *string) (time.Time, error) {
	cleaned := cleanOptional(value)
	if cleaned == nil {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), nil
	}

	parsed, err := time.Parse(dateLayout, *cleaned)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}

	return parsed, nil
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

func textPtr(value string) *string { return &value }
