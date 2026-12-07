package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/suppliers/application/dtos/request"
	"AlsaMedic-Api/src/features/suppliers/application/dtos/response"
	"AlsaMedic-Api/src/features/suppliers/domain"
)

type CreateSupplierUseCase struct {
	repo domain.ISuppliersRepository
}

func NewCreateSupplierUseCase(repo domain.ISuppliersRepository) *CreateSupplierUseCase {
	return &CreateSupplierUseCase{repo: repo}
}

func (uc *CreateSupplierUseCase) Execute(ctx context.Context, req request.CreateSupplierRequest) (*response.SupplierResponse, error) {
	supplier, err := buildSupplier(req.Name, req.Contact, req.Phone, req.Email, req.RFC, req.Address, req.Notes)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, supplier); err != nil {
		return nil, err
	}

	result := response.FromEntity(supplier)
	return &result, nil
}
