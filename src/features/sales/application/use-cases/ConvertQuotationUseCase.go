package usecases

import (
	"context"
	"fmt"
	"math"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/dtos/response"
	"AlsaMedic-Api/src/features/sales/domain"
	"AlsaMedic-Api/src/features/sales/domain/entities"
)

const statusAccepted = "Aceptada"
const statusConverted = "Convertida en venta"

type ConvertQuotationUseCase struct {
	repo domain.ISalesRepository
}

func NewConvertQuotationUseCase(repo domain.ISalesRepository) *ConvertQuotationUseCase {
	return &ConvertQuotationUseCase{repo: repo}
}

// Execute convierte una cotización aceptada, de un cliente registrado, en una venta
// pendiente de cobro con los mismos conceptos (más un concepto de IVA si lo lleva).
func (uc *ConvertQuotationUseCase) Execute(ctx context.Context, req request.ConvertQuotationRequest) (*response.SaleResponse, error) {
	date, err := optionalDate(req.Date)
	if err != nil {
		return nil, err
	}

	sale, err := uc.repo.CreateFromQuotation(ctx, req.QuotationID, func(source *entities.QuotationSource) (*entities.Sale, error) {
		switch {
		case source.Status == statusConverted:
			return nil, domain.ErrQuotationConverted
		case source.Status != statusAccepted:
			return nil, domain.ErrQuotationNotAccepted
		case source.ClientID == nil:
			return nil, domain.ErrQuotationWithoutClient
		}

		quotationID := source.ID
		return &entities.Sale{
			Date:        date,
			ClientID:    *source.ClientID,
			QuotationID: &quotationID,
			Notes:       source.Notes,
			Concepts:    conceptsFromQuotation(source),
		}, nil
	})
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(sale)
	return &result, nil
}

// conceptsFromQuotation copia los renglones: con producto del inventario son "Producto",
// escritos a mano "Servicio". Las ventas no manejan IVA, así que se agrega como un
// concepto más para que el total coincida con lo cotizado.
func conceptsFromQuotation(source *entities.QuotationSource) []entities.Concept {
	concepts := make([]entities.Concept, 0, len(source.Lines)+1)
	subtotal := 0.0

	for _, line := range source.Lines {
		conceptType := entities.ConceptService
		if line.ProductID != nil {
			conceptType = entities.ConceptProduct
		}

		concepts = append(concepts, entities.Concept{
			Description: line.Description,
			Type:        conceptType,
			Quantity:    line.Quantity,
			UnitPrice:   line.UnitPrice,
			ProductID:   line.ProductID,
		})
		subtotal += line.Quantity * line.UnitPrice
	}

	iva := entities.RoundMoney(entities.RoundMoney(subtotal) * math.Max(0, source.IvaRate) / 100)
	if iva > 0 {
		concepts = append(concepts, entities.Concept{
			Description: fmt.Sprintf("IVA %g%%", source.IvaRate),
			Type:        entities.ConceptService,
			Quantity:    1,
			UnitPrice:   iva,
		})
	}

	return concepts
}
