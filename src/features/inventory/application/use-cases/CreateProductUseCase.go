package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/inventory/application/dtos/request"
	"AlsaMedic-Api/src/features/inventory/application/dtos/response"
	"AlsaMedic-Api/src/features/inventory/domain"
	"AlsaMedic-Api/src/features/inventory/domain/entities"
)

type CreateProductUseCase struct {
	repo domain.IInventoryRepository
}

func NewCreateProductUseCase(repo domain.IInventoryRepository) *CreateProductUseCase {
	return &CreateProductUseCase{repo: repo}
}

// Execute crea el producto; con existencia inicial registra la entrada "Existencia inicial".
func (uc *CreateProductUseCase) Execute(ctx context.Context, req request.CreateProductRequest) (*response.ProductResponse, error) {
	product, err := buildProduct(productFields(req))
	if err != nil {
		return nil, err
	}

	date, err := movementDate(req.MovementDate)
	if err != nil {
		return nil, err
	}

	var initial *entities.Movement
	if product.Stock > 0 {
		initial = &entities.Movement{
			Date:     date,
			Type:     entities.MovementEntry,
			Quantity: product.Stock,
			Note:     textPtr("Existencia inicial"),
		}
	}

	if err := uc.repo.SaveProduct(ctx, product, initial); err != nil {
		return nil, err
	}

	result := response.ProductFromEntity(product)
	return &result, nil
}
