package usecases

import (
	"context"
	"errors"
	"time"

	"AlsaMedic-Api/src/core/calendar"
	"AlsaMedic-Api/src/features/bank/application/dtos/request"
	"AlsaMedic-Api/src/features/bank/application/dtos/response"
	"AlsaMedic-Api/src/features/bank/domain"
	"AlsaMedic-Api/src/features/bank/domain/entities"
)

const (
	flowMonths  = 6
	recentLimit = 10
)

var ErrInvalidDate = errors.New("today debe tener el formato AAAA-MM-DD")

type GetBankUseCase struct {
	repo domain.IBankRepository
	now  func() time.Time
}

func NewGetBankUseCase(repo domain.IBankRepository) *GetBankUseCase {
	return &GetBankUseCase{repo: repo, now: time.Now}
}

// Execute resume el dinero disponible (ingresos − egresos del libro), el flujo de los últimos
// seis meses y los movimientos más recientes.
func (uc *GetBankUseCase) Execute(ctx context.Context, query request.GetBankQuery) (*response.BankResponse, error) {
	today, err := calendar.ParseToday(query.Today, uc.now())
	if err != nil {
		return nil, ErrInvalidDate
	}

	months := calendar.LastMonths(today, flowMonths)

	income, expense, err := uc.repo.Totals(ctx)
	if err != nil {
		return nil, err
	}

	categories, err := uc.repo.CategoryTotals(ctx, entities.CategoryCreditIncome, entities.CategoryCreditPayment)
	if err != nil {
		return nil, err
	}

	monthly, err := uc.repo.MonthlyTotals(ctx, months[0].Start, months[len(months)-1].End)
	if err != nil {
		return nil, err
	}

	recent, err := uc.repo.Recent(ctx, recentLimit)
	if err != nil {
		return nil, err
	}

	inventoryCost, err := uc.repo.InventoryCost(ctx)
	if err != nil {
		return nil, err
	}

	cashFlow := buildCashFlow(months, monthly)

	return &response.BankResponse{
		Totals: response.TotalsResponse{
			Income:  entities.RoundMoney(income),
			Expense: entities.RoundMoney(expense),
			Balance: entities.RoundMoney(income - expense),
		},
		CreditIncome:   entities.RoundMoney(categories[entities.CategoryCreditIncome]),
		CreditPayments: entities.RoundMoney(categories[entities.CategoryCreditPayment]),
		InventoryCost:  entities.RoundMoney(inventoryCost),
		CashFlow:       cashFlow,
		Trend:          buildTrend(cashFlow),
		Recent:         buildRecent(recent),
	}, nil
}

// buildCashFlow rellena los meses sin movimientos con ceros, para que la serie siempre tenga seis puntos.
func buildCashFlow(months []calendar.Month, totals []entities.MonthTotal) []response.MonthResponse {
	byKey := make(map[string]entities.MonthTotal, len(totals))
	for _, total := range totals {
		byKey[total.Key] = total
	}

	flow := make([]response.MonthResponse, 0, len(months))
	for _, month := range months {
		total := byKey[month.Key]
		flow = append(flow, response.MonthResponse{
			Key:     month.Key,
			Income:  entities.RoundMoney(total.Income),
			Expense: entities.RoundMoney(total.Expense),
		})
	}

	return flow
}

// buildTrend compara el mes actual (el último) con el anterior.
func buildTrend(flow []response.MonthResponse) response.TrendResponse {
	series := make([]float64, 0, len(flow))
	for _, month := range flow {
		series = append(series, entities.RoundMoney(month.Income-month.Expense))
	}

	trend := response.TrendResponse{Series: series}
	if len(flow) == 0 {
		return trend
	}

	current := flow[len(flow)-1]
	trend.Income = current.Income
	trend.Expense = current.Expense
	trend.Net = series[len(series)-1]

	if len(series) >= 2 {
		change := entities.RoundMoney(trend.Net - series[len(series)-2])
		trend.NetChange = &change
	}

	return trend
}

func buildRecent(movements []entities.Movement) []response.MovementResponse {
	recent := make([]response.MovementResponse, 0, len(movements))
	for _, movement := range movements {
		recent = append(recent, response.MovementResponse{
			ID:       movement.ID,
			Number:   movement.Number,
			Folio:    movement.Folio,
			Date:     movement.Date.Format(calendar.DateLayout),
			Type:     movement.Type,
			Amount:   movement.Amount,
			Category: movement.Category,
			Concept:  movement.Concept,
		})
	}

	return recent
}
