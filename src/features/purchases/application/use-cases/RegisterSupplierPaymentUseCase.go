package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/purchases/application/dtos/request"
	"AlsaMedic-Api/src/features/purchases/application/dtos/response"
	"AlsaMedic-Api/src/features/purchases/domain"
	"AlsaMedic-Api/src/features/purchases/domain/entities"
)

type RegisterSupplierPaymentUseCase struct {
	repo domain.IPurchasesRepository
}

func NewRegisterSupplierPaymentUseCase(repo domain.IPurchasesRepository) *RegisterSupplierPaymentUseCase {
	return &RegisterSupplierPaymentUseCase{repo: repo}
}

// Execute registra un pago al proveedor. El repositorio rechaza montos mayores al saldo.
func (uc *RegisterSupplierPaymentUseCase) Execute(ctx context.Context, supplierID string, req request.RegisterSupplierPaymentRequest) (*response.PaymentResponse, error) {
	amount := entities.RoundMoney(req.Amount)
	if !finite(req.Amount) || !(amount > 0) {
		return nil, ErrInvalidAmount
	}

	date, err := parseDate(req.Date)
	if err != nil {
		return nil, err
	}

	if !validMethod(req.Method) {
		return nil, ErrInvalidMethod
	}

	payment := &entities.SupplierPayment{
		Date:      date,
		Amount:    amount,
		Method:    req.Method,
		Reference: cleanOptional(req.Reference),
	}

	if err := uc.repo.RegisterPayment(ctx, supplierID, payment); err != nil {
		return nil, err
	}

	result := response.PaymentFromEntity(payment)
	return &result, nil
}
