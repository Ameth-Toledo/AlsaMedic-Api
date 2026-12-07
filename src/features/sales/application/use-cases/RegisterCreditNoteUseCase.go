package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/dtos/response"
	"AlsaMedic-Api/src/features/sales/domain"
	"AlsaMedic-Api/src/features/sales/domain/entities"
)

type RegisterCreditNoteUseCase struct {
	repo domain.ISalesRepository
}

func NewRegisterCreditNoteUseCase(repo domain.ISalesRepository) *RegisterCreditNoteUseCase {
	return &RegisterCreditNoteUseCase{repo: repo}
}

// Execute registra una nota de crédito que baja el saldo. No puede superar el saldo pendiente.
func (uc *RegisterCreditNoteUseCase) Execute(ctx context.Context, identifier string, req request.RegisterCreditNoteRequest) (*response.RegisterCreditNoteResponse, error) {
	amount, ok := positiveAmount(req.Amount)
	if !ok {
		return nil, ErrInvalidCreditAmount
	}
	if !creditReasons[req.Reason] {
		return nil, ErrInvalidCreditReason
	}
	date, err := requiredDate(req.Date)
	if err != nil {
		return nil, err
	}

	note := &entities.CreditNote{
		Date:   date,
		Amount: amount,
		Reason: req.Reason,
		Note:   cleanOptional(req.Note),
	}

	if err := uc.repo.RegisterCreditNote(ctx, identifier, note); err != nil {
		return nil, err
	}

	sale, err := uc.repo.FindByID(ctx, note.SaleID)
	if err != nil {
		return nil, err
	}

	return &response.RegisterCreditNoteResponse{
		Sale:       response.FromEntity(sale),
		CreditNote: response.CreditNoteFromEntity(note),
	}, nil
}
