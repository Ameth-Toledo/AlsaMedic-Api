package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/purchases/application/dtos/request"
	"AlsaMedic-Api/src/features/purchases/application/dtos/response"
	"AlsaMedic-Api/src/features/purchases/domain"
)

type GetPurchaseByIDUseCase struct{ repo domain.IPurchasesRepository }

func NewGetPurchaseByIDUseCase(repo domain.IPurchasesRepository) *GetPurchaseByIDUseCase {
	return &GetPurchaseByIDUseCase{repo: repo}
}

func (uc *GetPurchaseByIDUseCase) Execute(ctx context.Context, id string) (*response.PurchaseResponse, error) {
	purchase, err := uc.repo.FindPurchaseByID(ctx, id)
	if err != nil {
		return nil, err
	}

	result := response.PurchaseFromEntity(purchase)
	return &result, nil
}

type ListPurchasesUseCase struct{ repo domain.IPurchasesRepository }

func NewListPurchasesUseCase(repo domain.IPurchasesRepository) *ListPurchasesUseCase {
	return &ListPurchasesUseCase{repo: repo}
}

func (uc *ListPurchasesUseCase) Execute(ctx context.Context, query request.ListPurchasesQuery) ([]response.PurchaseResponse, error) {
	var supplierID *string
	if query.SupplierID != "" {
		supplierID = &query.SupplierID
	}

	purchases, err := uc.repo.FindPurchases(ctx, supplierID)
	if err != nil {
		return nil, err
	}

	return response.PurchasesFromEntities(purchases), nil
}

type GetSupplierLedgerUseCase struct{ repo domain.IPurchasesRepository }

func NewGetSupplierLedgerUseCase(repo domain.IPurchasesRepository) *GetSupplierLedgerUseCase {
	return &GetSupplierLedgerUseCase{repo: repo}
}

func (uc *GetSupplierLedgerUseCase) Execute(ctx context.Context, supplierID string) (*response.LedgerResponse, error) {
	ledger, err := uc.repo.FindLedger(ctx, supplierID)
	if err != nil {
		return nil, err
	}

	result := response.LedgerFromEntity(ledger)
	return &result, nil
}

type DeletePurchaseUseCase struct{ repo domain.IPurchasesRepository }

func NewDeletePurchaseUseCase(repo domain.IPurchasesRepository) *DeletePurchaseUseCase {
	return &DeletePurchaseUseCase{repo: repo}
}

func (uc *DeletePurchaseUseCase) Execute(ctx context.Context, id string) error {
	return uc.repo.DeletePurchase(ctx, id)
}

type DeleteSupplierPaymentUseCase struct{ repo domain.IPurchasesRepository }

func NewDeleteSupplierPaymentUseCase(repo domain.IPurchasesRepository) *DeleteSupplierPaymentUseCase {
	return &DeleteSupplierPaymentUseCase{repo: repo}
}

func (uc *DeleteSupplierPaymentUseCase) Execute(ctx context.Context, id string) error {
	return uc.repo.DeletePayment(ctx, id)
}
