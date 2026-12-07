package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/credits/application/dtos/request"
	"AlsaMedic-Api/src/features/credits/application/dtos/response"
	"AlsaMedic-Api/src/features/credits/domain"
	"AlsaMedic-Api/src/features/credits/domain/entities"
)

type RegisterCreditPaymentUseCase struct {
	repo domain.ICreditsRepository
}

func NewRegisterCreditPaymentUseCase(repo domain.ICreditsRepository) *RegisterCreditPaymentUseCase {
	return &RegisterCreditPaymentUseCase{repo: repo}
}

func validPaymentMethod(method string) bool {
	switch method {
	case entities.MethodTransfer, entities.MethodCash, entities.MethodCard, entities.MethodCheck:
		return true
	}
	return false
}

// Execute registra un pago. La validación contra el saldo y el reparto entre capital e interés
// ocurren dentro de la transacción del repositorio, con el crédito bloqueado, para que pagos
// simultáneos no se pasen del saldo.
func (uc *RegisterCreditPaymentUseCase) Execute(ctx context.Context, identifier string, req request.RegisterCreditPaymentRequest) (*response.CreditWithMovementResponse, error) {
	amount := entities.RoundMoney(req.Amount)
	if !finite(req.Amount) || !(amount > 0) {
		return nil, ErrInvalidPaymentAmount
	}

	date, err := parseDate(req.Date)
	if err != nil {
		return nil, err
	}

	if !validPaymentMethod(req.Method) {
		return nil, ErrInvalidPaymentMethod
	}

	note := cleanOptional(req.Note)

	credit, movement, err := uc.repo.RegisterPayment(ctx, identifier, func(credit *entities.Credit) (*entities.Payment, error) {
		figures := credit.Figures()
		if figures.IsSettled {
			return nil, domain.ErrCreditSettled
		}
		if amount > figures.Balance {
			return nil, domain.ErrAmountExceedsBalance
		}

		split := entities.SplitPayment(credit, amount)

		return &entities.Payment{
			Date:      date,
			Amount:    amount,
			Principal: split.Principal,
			Interest:  split.Interest,
			Method:    req.Method,
			Note:      note,
		}, nil
	})
	if err != nil {
		return nil, err
	}

	return &response.CreditWithMovementResponse{
		Credit:   response.FromEntity(credit),
		Movement: response.MovementFromEntity(movement),
	}, nil
}
