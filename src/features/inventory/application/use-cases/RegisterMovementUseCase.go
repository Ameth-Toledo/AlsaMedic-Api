package usecases

import (
	"context"
	"math"
	"time"

	"AlsaMedic-Api/src/features/inventory/application/dtos/request"
	"AlsaMedic-Api/src/features/inventory/application/dtos/response"
	"AlsaMedic-Api/src/features/inventory/domain"
	"AlsaMedic-Api/src/features/inventory/domain/entities"
)

type RegisterMovementUseCase struct {
	repo domain.IInventoryRepository
}

func NewRegisterMovementUseCase(repo domain.IInventoryRepository) *RegisterMovementUseCase {
	return &RegisterMovementUseCase{repo: repo}
}

// Execute registra una entrada o salida y actualiza la existencia del producto.
func (uc *RegisterMovementUseCase) Execute(ctx context.Context, productID string, req request.RegisterMovementRequest) (*response.RegisterMovementResponse, error) {
	if req.Type != entities.MovementEntry && req.Type != entities.MovementExit {
		return nil, ErrInvalidMovement
	}

	if math.IsNaN(req.Quantity) || math.IsInf(req.Quantity, 0) || req.Quantity <= 0 {
		return nil, ErrInvalidQuantity
	}
	if req.Quantity != math.Trunc(req.Quantity) {
		return nil, ErrQuantityNotInteger
	}

	if req.Date == "" {
		return nil, ErrInvalidDate
	}
	date, err := time.Parse(dateLayout, req.Date)
	if err != nil {
		return nil, ErrInvalidDate
	}

	movement := &entities.Movement{
		ProductID: productID,
		Date:      date,
		Type:      req.Type,
		Quantity:  req.Quantity,
		Note:      cleanOptional(req.Note),
	}

	if err := uc.repo.RegisterMovement(ctx, movement); err != nil {
		return nil, err
	}

	product, err := uc.repo.FindProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	return &response.RegisterMovementResponse{
		Movement: response.MovementFromEntity(movement),
		Product:  response.ProductFromEntity(product),
	}, nil
}
