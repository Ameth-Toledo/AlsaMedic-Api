package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/dtos/response"
	"AlsaMedic-Api/src/features/sales/domain"
	"AlsaMedic-Api/src/features/sales/domain/entities"
)

type RegisterPaymentUseCase struct {
	repo domain.ISalesRepository
}

func NewRegisterPaymentUseCase(repo domain.ISalesRepository) *RegisterPaymentUseCase {
	return &RegisterPaymentUseCase{repo: repo}
}

// Execute registra un abono y su ingreso automático en el libro. El monto no puede
// superar el saldo pendiente: lo verifica el repositorio con la venta bloqueada.
func (uc *RegisterPaymentUseCase) Execute(ctx context.Context, identifier string, req request.RegisterPaymentRequest) (*response.RegisterPaymentResponse, error) {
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

	income, err := uc.repo.RegisterPayment(ctx, identifier, payment)
	if err != nil {
		return nil, err
	}

	sale, err := uc.repo.FindByID(ctx, payment.SaleID)
	if err != nil {
		return nil, err
	}

	return &response.RegisterPaymentResponse{
		Sale:   response.FromEntity(sale),
		Income: response.IncomeFromEntity(income),
	}, nil
}
