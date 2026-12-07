package usecases

import (
	"context"
	"math"

	"AlsaMedic-Api/src/features/inventory/application/dtos/request"
	"AlsaMedic-Api/src/features/inventory/application/dtos/response"
	"AlsaMedic-Api/src/features/inventory/domain"
	"AlsaMedic-Api/src/features/inventory/domain/entities"
)

type UpdateProductUseCase struct {
	repo domain.IInventoryRepository
}

func NewUpdateProductUseCase(repo domain.IInventoryRepository) *UpdateProductUseCase {
	return &UpdateProductUseCase{repo: repo}
}

// Execute actualiza el producto; si cambia la existencia registra un "Ajuste de existencia"
// de entrada o salida por la diferencia.
func (uc *UpdateProductUseCase) Execute(ctx context.Context, id string, req request.UpdateProductRequest) (*response.ProductResponse, error) {
	product, err := buildProduct(productFields(req))
	if err != nil {
		return nil, err
	}
	product.ID = id

	date, err := movementDate(req.MovementDate)
	if err != nil {
		return nil, err
	}

	adjustment := func(previousStock float64) *entities.Movement {
		difference := product.Stock - previousStock
		if difference == 0 {
			return nil
		}

		movementType := entities.MovementEntry
		if difference < 0 {
			movementType = entities.MovementExit
		}

		return &entities.Movement{
			Date:     date,
			Type:     movementType,
			Quantity: math.Abs(difference),
			Note:     textPtr("Ajuste de existencia"),
		}
	}

	if err := uc.repo.UpdateProduct(ctx, product, adjustment); err != nil {
		return nil, err
	}

	result := response.ProductFromEntity(product)
	return &result, nil
}
