package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/suppliers/application/dtos/request"
	"AlsaMedic-Api/src/features/suppliers/application/dtos/response"
	"AlsaMedic-Api/src/features/suppliers/domain"
)

type UpdateSupplierUseCase struct {
	repo domain.ISuppliersRepository
}

func NewUpdateSupplierUseCase(repo domain.ISuppliersRepository) *UpdateSupplierUseCase {
	return &UpdateSupplierUseCase{repo: repo}
}

func (uc *UpdateSupplierUseCase) Execute(ctx context.Context, id string, req request.UpdateSupplierRequest) (*response.SupplierResponse, error) {
	supplier, err := buildSupplier(req.Name, req.Contact, req.Phone, req.Email, req.RFC, req.Address, req.Notes)
	if err != nil {
		return nil, err
	}
	supplier.ID = id

	if err := uc.repo.Update(ctx, supplier); err != nil {
		return nil, err
	}

	result := response.FromEntity(supplier)
	return &result, nil
}
