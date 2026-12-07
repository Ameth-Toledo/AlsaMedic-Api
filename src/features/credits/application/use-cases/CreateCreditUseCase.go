package usecases

import (
	"context"
	"math"
	"strings"
	"time"

	"AlsaMedic-Api/src/features/credits/application/dtos/request"
	"AlsaMedic-Api/src/features/credits/application/dtos/response"
	"AlsaMedic-Api/src/features/credits/domain"
	"AlsaMedic-Api/src/features/credits/domain/entities"
)

const (
	dateLayout = "2006-01-02"
	// maxTermMonths acota la tabla de amortización: 50 años.
	maxTermMonths = 600
)

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func parseDate(value string) (time.Time, error) {
	date, err := time.Parse(dateLayout, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return date, nil
}

func cleanOptional(value *string) *string {
	if value == nil {
		return nil
	}
	if trimmed := strings.TrimSpace(*value); trimmed != "" {
		return &trimmed
	}
	return nil
}

type CreateCreditUseCase struct {
	repo domain.ICreditsRepository
}

func NewCreateCreditUseCase(repo domain.ICreditsRepository) *CreateCreditUseCase {
	return &CreateCreditUseCase{repo: repo}
}

// Execute valida el crédito, calcula cuota, total e intereses, arma la tabla de amortización y
// lo guarda junto con su ingreso "Crédito recibido" en el libro.
func (uc *CreateCreditUseCase) Execute(ctx context.Context, req request.CreateCreditRequest) (*response.CreditWithMovementResponse, error) {
	credit, err := buildCredit(req)
	if err != nil {
		return nil, err
	}

	movement, err := uc.repo.Save(ctx, credit)
	if err != nil {
		return nil, err
	}

	return &response.CreditWithMovementResponse{
		Credit:   response.FromEntity(credit),
		Movement: response.MovementFromEntity(movement),
	}, nil
}

func buildCredit(req request.CreateCreditRequest) (*entities.Credit, error) {
	creditor := strings.TrimSpace(req.Creditor)
	if creditor == "" {
		return nil, ErrCreditorRequired
	}

	if req.CalculationMethod != entities.MethodRate && req.CalculationMethod != entities.MethodFixed {
		return nil, ErrInvalidMethod
	}

	amount := entities.RoundMoney(req.Amount)
	if !finite(req.Amount) || !(amount > 0) {
		return nil, ErrInvalidAmount
	}

	annualRate, fixedTotal := 0.0, 0.0
	if req.CalculationMethod == entities.MethodFixed {
		if req.FixedTotal == nil || !finite(*req.FixedTotal) || !(*req.FixedTotal > 0) {
			return nil, ErrFixedTotal
		}
		fixedTotal = entities.RoundMoney(*req.FixedTotal)
		if fixedTotal < amount {
			return nil, ErrFixedBelowAmount
		}
	} else {
		if req.AnnualRate == nil || !finite(*req.AnnualRate) || *req.AnnualRate < 0 {
			return nil, ErrInvalidRate
		}
		annualRate = *req.AnnualRate
	}

	if req.TermMonths <= 0 || req.TermMonths > maxTermMonths {
		return nil, ErrInvalidTerm
	}

	date, err := parseDate(req.Date)
	if err != nil {
		return nil, err
	}

	calculation := entities.CalculateCredit(amount, req.CalculationMethod, annualRate, fixedTotal, req.TermMonths)

	credit := &entities.Credit{
		Creditor:    creditor,
		Method:      req.CalculationMethod,
		Amount:      amount,
		AnnualRate:  annualRate,
		TermMonths:  req.TermMonths,
		Installment: calculation.Installment,
		TotalToPay:  calculation.TotalToPay,
		Interest:    calculation.TotalInterest,
		Date:        date,
		Notes:       cleanOptional(req.Notes),
	}
	credit.Schedule = entities.BuildSchedule(credit)

	return credit, nil
}
