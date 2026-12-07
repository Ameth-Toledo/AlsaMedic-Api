package usecases

import (
	"context"
	"errors"
	"time"

	"AlsaMedic-Api/src/core/calendar"
	"AlsaMedic-Api/src/features/dashboard/application/dtos/request"
	"AlsaMedic-Api/src/features/dashboard/application/dtos/response"
	"AlsaMedic-Api/src/features/dashboard/domain"
	"AlsaMedic-Api/src/features/dashboard/domain/entities"
)

const (
	flowMonths = 6
	// Cuántos renglones muestra cada panel del tablero.
	panelLimit = 5
	stockLimit = 10
)

var ErrInvalidDate = errors.New("today debe tener el formato AAAA-MM-DD")

type GetDashboardUseCase struct {
	repo domain.IDashboardRepository
	now  func() time.Time
}

func NewGetDashboardUseCase(repo domain.IDashboardRepository) *GetDashboardUseCase {
	return &GetDashboardUseCase{repo: repo, now: time.Now}
}

func (uc *GetDashboardUseCase) Execute(ctx context.Context, query request.GetDashboardQuery) (*response.DashboardResponse, error) {
	today, err := calendar.ParseToday(query.Today, uc.now())
	if err != nil {
		return nil, ErrInvalidDate
	}

	months := calendar.LastMonths(today, flowMonths)

	position, err := uc.repo.Position(ctx)
	if err != nil {
		return nil, err
	}

	monthly, err := uc.repo.MonthlyTotals(ctx, months[0].Start, months[len(months)-1].End)
	if err != nil {
		return nil, err
	}

	products, services, err := uc.repo.SalesByType(ctx)
	if err != nil {
		return nil, err
	}

	accounts, err := uc.repo.AccountsReceivable(ctx, panelLimit)
	if err != nil {
		return nil, err
	}

	sales, err := uc.repo.RecentSales(ctx, panelLimit)
	if err != nil {
		return nil, err
	}

	lowStock, err := uc.repo.LowStock(ctx, stockLimit)
	if err != nil {
		return nil, err
	}

	overview := entities.BuildOverview(position)
	mix := entities.BuildRevenueMix(products, services)

	return &response.DashboardResponse{
		Overview: response.OverviewResponse{
			Banks:              entities.RoundMoney(overview.Banks),
			Receivables:        entities.RoundMoney(overview.Receivables),
			Payables:           entities.RoundMoney(overview.Payables),
			Credits:            entities.RoundMoney(overview.Credits),
			Inventory:          entities.RoundMoney(overview.Inventory),
			InvestedHistorical: entities.RoundMoney(overview.InvestedHistorical),
			ClientsCount:       overview.ClientsCount,
			SuppliersCount:     overview.SuppliersCount,
			ProjectedAvailable: overview.ProjectedAvailable,
			Patrimony:          overview.Patrimony,
			Utilities:          overview.Utilities,
		},
		MonthlyFlow: buildFlow(months, monthly),
		RevenueMix: []response.RevenueMixResponse{
			{Category: "Productos", Value: mix.Products},
			{Category: "Servicios", Value: mix.Services},
		},
		AccountsReceivable: buildAccounts(accounts),
		RecentSales:        buildSales(sales),
		LowStock:           buildLowStock(lowStock),
	}, nil
}

func buildFlow(months []calendar.Month, totals []entities.MonthTotal) []response.MonthResponse {
	byKey := make(map[string]entities.MonthTotal, len(totals))
	for _, total := range totals {
		byKey[total.Key] = total
	}

	flow := make([]response.MonthResponse, 0, len(months))
	for _, month := range months {
		total := byKey[month.Key]
		flow = append(flow, response.MonthResponse{
			Key:      month.Key,
			Month:    month.Label,
			Income:   entities.RoundMoney(total.Income),
			Expenses: entities.RoundMoney(total.Expense),
		})
	}

	return flow
}

func buildAccounts(accounts []entities.AccountReceivable) []response.AccountReceivableResponse {
	result := make([]response.AccountReceivableResponse, 0, len(accounts))
	for _, account := range accounts {
		result = append(result, response.AccountReceivableResponse{
			ClientID: account.ClientID,
			Client:   account.Client,
			Balance:  entities.RoundMoney(account.Balance),
		})
	}

	return result
}

func buildSales(sales []entities.RecentSale) []response.RecentSaleResponse {
	result := make([]response.RecentSaleResponse, 0, len(sales))
	for _, sale := range sales {
		balance := entities.RoundMoney(sale.Balance)
		result = append(result, response.RecentSaleResponse{
			Folio:   sale.Folio,
			Client:  sale.Client,
			Total:   entities.RoundMoney(sale.Total),
			Balance: balance,
			Status:  entities.RecentSale{Balance: balance}.Status(),
		})
	}

	return result
}

func buildLowStock(items []entities.LowStockItem) []response.LowStockResponse {
	result := make([]response.LowStockResponse, 0, len(items))
	for _, item := range items {
		result = append(result, response.LowStockResponse{ID: item.ID, Name: item.Name, Stock: item.Stock, Minimum: item.Minimum})
	}

	return result
}
