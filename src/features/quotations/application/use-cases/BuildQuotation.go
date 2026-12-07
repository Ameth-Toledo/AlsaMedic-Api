package usecases

import (
	"math"
	"strings"
	"time"

	"AlsaMedic-Api/src/features/quotations/application/dtos/request"
	"AlsaMedic-Api/src/features/quotations/domain/entities"
)

const (
	dateLayout          = "2006-01-02"
	defaultValidityDays = 15
	maxIvaRate          = 100
)

var manualStatuses = map[string]bool{
	entities.StatusDraft:    true,
	entities.StatusSent:     true,
	entities.StatusAccepted: true,
	entities.StatusRejected: true,
}

// quotationFields son los datos editables de una cotización, iguales al crear y al actualizar.
type quotationFields struct {
	Date         string
	ClientID     *string
	ClientName   string
	ValidityDays *int
	IvaRate      *float64
	Status       string
	Notes        *string
	Lines        []request.QuotationLineRequest
}

// buildQuotation aplica las reglas de negocio de una cotización: cliente, fecha,
// vigencia (15 días por defecto), IVA entre 0 y 100 y al menos un concepto válido.
// El estado vacío es Borrador; "Convertida en venta" no se acepta aquí.
func buildQuotation(fields quotationFields) (*entities.Quotation, error) {
	clientName := strings.TrimSpace(fields.ClientName)
	if clientName == "" {
		return nil, ErrClientNameRequired
	}

	date, err := time.Parse(dateLayout, strings.TrimSpace(fields.Date))
	if err != nil {
		return nil, ErrInvalidDate
	}

	validity := defaultValidityDays
	if fields.ValidityDays != nil {
		validity = *fields.ValidityDays
	}
	if validity <= 0 {
		return nil, ErrInvalidValidity
	}

	iva := 0.0
	if fields.IvaRate != nil {
		iva = *fields.IvaRate
	}
	if math.IsNaN(iva) || iva < 0 || iva > maxIvaRate {
		return nil, ErrInvalidIVA
	}

	status := fields.Status
	if status == "" {
		status = entities.StatusDraft
	}
	if status == entities.StatusConverted {
		return nil, ErrConvertFromSales
	}
	if !manualStatuses[status] {
		return nil, ErrInvalidStatus
	}

	lines, err := buildLines(fields.Lines)
	if err != nil {
		return nil, err
	}

	return &entities.Quotation{
		Date:         date,
		ClientID:     cleanOptional(fields.ClientID),
		ClientName:   clientName,
		ValidityDays: validity,
		IvaRate:      math.Round(iva*100) / 100,
		Status:       status,
		Notes:        cleanOptional(fields.Notes),
		Lines:        lines,
	}, nil
}

func buildLines(requested []request.QuotationLineRequest) ([]entities.QuotationLine, error) {
	if len(requested) == 0 {
		return nil, ErrLinesRequired
	}

	lines := make([]entities.QuotationLine, 0, len(requested))
	for _, line := range requested {
		description := strings.TrimSpace(line.Description)
		if description == "" {
			return nil, ErrLineDescription
		}
		if math.IsNaN(line.Quantity) || math.IsInf(line.Quantity, 0) || line.Quantity <= 0 {
			return nil, ErrLineQuantity
		}
		if line.UnitPrice == nil || math.IsNaN(*line.UnitPrice) || math.IsInf(*line.UnitPrice, 0) || *line.UnitPrice < 0 {
			return nil, ErrLinePrice
		}

		lines = append(lines, entities.QuotationLine{
			Description: description,
			Quantity:    math.Round(line.Quantity*1000) / 1000,
			UnitPrice:   math.Round(*line.UnitPrice*100) / 100,
			ProductID:   cleanOptional(line.ProductID),
		})
	}

	return lines, nil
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
