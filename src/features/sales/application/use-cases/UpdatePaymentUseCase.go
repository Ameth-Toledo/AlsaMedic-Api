package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/dtos/response"
	"AlsaMedic-Api/src/features/sales/domain"
	"AlsaMedic-Api/src/features/sales/domain/entities"
)

type UpdatePaymentUseCase struct {
	repo domain.ISalesRepository
}

func NewUpdatePaymentUseCase(repo domain.ISalesRepository) *UpdatePaymentUseCase {
	return &UpdatePaymentUseCase{repo: repo}
}

// Execute corrige un abono ya registrado: se valida igual que al crearlo y el repositorio
// mantiene sincronizado su ingreso en el libro y el saldo de la venta.
func (uc *UpdatePaymentUseCase) Execute(ctx context.Context, identifier string, paymentID string, req request.UpdatePaymentRequest) (*response.SaleResponse, error) {
	amount, ok := positiveAmount(req.Amount)
	if !ok {
		return nil, ErrInvalidPaymentAmount
	}
	if !paymentMethods[req.Method] {
		return nil, ErrInvalidPaymentMethod
	}
	date, err := requiredDate(req.Date)
	if err != nil {
		return nil, err
	}

	payment := &entities.Payment{
		Date:      date,
		Amount:    amount,
		Method:    req.Method,
		Reference: cleanOptional(req.Reference),
		Note:      cleanOptional(req.Note),
		ProjectID: cleanOptional(req.ProjectID),
	}
	if err := uc.repo.UpdatePayment(ctx, identifier, paymentID, payment); err != nil {
		return nil, err
	}

	sale, err := uc.repo.FindByID(ctx, identifier)
	if err != nil {
		return nil, err
	}
	result := response.FromEntity(sale)

	return &result, nil
}
