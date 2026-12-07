package usecases

import (
	"context"
	"errors"
	"time"

	"AlsaMedic-Api/src/core/calendar"
	"AlsaMedic-Api/src/features/taxes/application/dtos/request"
	"AlsaMedic-Api/src/features/taxes/application/dtos/response"
	"AlsaMedic-Api/src/features/taxes/domain"
	"AlsaMedic-Api/src/features/taxes/domain/entities"
)

var (
	ErrInvalidPeriod = errors.New("el periodo debe ser historic, month o year")
	ErrInvalidDate   = errors.New("today debe tener el formato AAAA-MM-DD")
)

type GetTaxesUseCase struct {
	repo domain.ITaxesRepository
	now  func() time.Time
}

func NewGetTaxesUseCase(repo domain.ITaxesRepository) *GetTaxesUseCase {
	return &GetTaxesUseCase{repo: repo, now: time.Now}
}

// Execute resume el IVA y las retenciones de las compras del periodo. El mes y el año se
// toman de la fecha de referencia (today), no de la compra más reciente.
func (uc *GetTaxesUseCase) Execute(ctx context.Context, query request.GetTaxesQuery) (*response.TaxesResponse, error) {
	period := query.Period
	if period == "" {
		period = entities.PeriodHistoric
	}

	today, err := calendar.ParseToday(query.Today, uc.now())
	if err != nil {
		return nil, ErrInvalidDate
	}

	var from, to *time.Time
	switch period {
	case entities.PeriodHistoric:
	case entities.PeriodMonth:
		start := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
		end := start.AddDate(0, 1, 0)
		from, to = &start, &end
	case entities.PeriodYear:
		start := time.Date(today.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
		end := start.AddDate(1, 0, 0)
		from, to = &start, &end
	default:
		return nil, ErrInvalidPeriod
	}

	purchases, err := uc.repo.FindPurchases(ctx, from, to)
	if err != nil {
		return nil, err
	}

	result := response.FromEntities(period, purchases)
	return &result, nil
}
