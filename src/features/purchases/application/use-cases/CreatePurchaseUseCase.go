package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/purchases/application/dtos/request"
	"AlsaMedic-Api/src/features/purchases/application/dtos/response"
	"AlsaMedic-Api/src/features/purchases/domain"
)

type CreatePurchaseUseCase struct {
	repo domain.IPurchasesRepository
}

func NewCreatePurchaseUseCase(repo domain.IPurchasesRepository) *CreatePurchaseUseCase {
	return &CreatePurchaseUseCase{repo: repo}
}

// Execute registra la compra. Solo el dinero pagado genera egreso, para no contar dos veces
// una compra a crédito: sin pay_now la compra solo aumenta el saldo con el proveedor.
func (uc *CreatePurchaseUseCase) Execute(ctx context.Context, req request.CreatePurchaseRequest) (*response.CreatePurchaseResponse, error) {
	purchase, payment, err := buildPurchase(req)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.SavePurchase(ctx, purchase, payment); err != nil {
		return nil, err
	}

	result := &response.CreatePurchaseResponse{Purchase: response.PurchaseFromEntity(purchase)}
	if payment != nil {
		paymentResponse := response.PaymentFromEntity(payment)
		result.Payment = &paymentResponse
	}

	return result, nil
}
