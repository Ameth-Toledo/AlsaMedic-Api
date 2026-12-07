package usecases

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"time"

	"AlsaMedic-Api/src/core/calendar"
	"AlsaMedic-Api/src/features/reports/application/dtos/request"
	"AlsaMedic-Api/src/features/reports/application/dtos/response"
	"AlsaMedic-Api/src/features/reports/domain"
	"AlsaMedic-Api/src/features/reports/domain/entities"
)

const flowMonths = 6

var ErrInvalidDate = errors.New("today debe tener el formato AAAA-MM-DD")

type GetReportsUseCase struct {
	repo domain.IReportsRepository
	now  func() time.Time
}

func NewGetReportsUseCase(repo domain.IReportsRepository) *GetReportsUseCase {
	return &GetReportsUseCase{repo: repo, now: time.Now}
}

// Execute arma el estado de resultados, la posición financiera, el flujo mensual, el desglose
// por categoría y el desempeño por proyecto, todo del libro de ingresos y egresos.
func (uc *GetReportsUseCase) Execute(ctx context.Context, query request.GetReportsQuery) (*response.ReportsResponse, error) {
	today, err := calendar.ParseToday(query.Today, uc.now())
	if err != nil {
		return nil, ErrInvalidDate
	}

	months := calendar.LastMonths(today, flowMonths)

	businessName, err := uc.repo.BusinessName(ctx)
	if err != nil {
		return nil, err
	}

	income, expense, count, err := uc.repo.Totals(ctx)
	if err != nil {
		return nil, err
	}

	categories, err := uc.repo.CategoryTotals(ctx)
	if err != nil {
		return nil, err
	}

	monthly, err := uc.repo.MonthlyTotals(ctx, months[0].Start, months[len(months)-1].End)
	if err != nil {
		return nil, err
	}

	receivables, err := uc.repo.Receivables(ctx)
	if err != nil {
		return nil, err
	}

	payables, err := uc.repo.Payables(ctx)
	if err != nil {
		return nil, err
	}

	inventory, err := uc.repo.InventoryValue(ctx)
	if err != nil {
		return nil, err
	}

	projects, err := uc.repo.Projects(ctx)
	if err != nil {
		return nil, err
	}

	flow, maximum := buildFlow(months, monthly)
	incomeRounded := entities.RoundMoney(income)
	profit := entities.RoundMoney(income - expense)

	return &response.ReportsResponse{
		BusinessName: businessName,
		IncomeStatement: response.IncomeStatementResponse{
			Income:        incomeRounded,
			Expenses:      entities.RoundMoney(expense),
			Profit:        profit,
			Margin:        entities.NetMargin(incomeRounded, profit),
			MovementCount: count,
		},
		FinancialPosition: response.FinancialPositionResponse{
			Receivables: entities.RoundMoney(receivables),
			Payables:    entities.RoundMoney(payables),
			Inventory:   entities.RoundMoney(inventory),
			Net:         entities.RoundMoney(receivables - payables),
		},
		MonthlyFlow:        flow,
		FlowTicks:          entities.FlowAxisTicks(maximum),
		IncomeCategories:   breakdown(categories, entities.TypeIncome),
		ExpenseCategories:  breakdown(categories, entities.TypeExpense),
		ProjectPerformance: buildProjects(projects),
	}, nil
}

// buildFlow rellena los meses sin movimientos y devuelve el valor más alto de la serie.
func buildFlow(months []calendar.Month, totals []entities.MonthTotal) ([]response.FlowPointResponse, float64) {
	byKey := make(map[string]entities.MonthTotal, len(totals))
	for _, total := range totals {
		byKey[total.Key] = total
	}

	flow := make([]response.FlowPointResponse, 0, len(months))
	maximum := 0.0

	for _, month := range months {
		total := byKey[month.Key]
		point := response.FlowPointResponse{
			Key:      month.Key,
			Month:    month.Label,
			Income:   entities.RoundMoney(total.Income),
			Expenses: entities.RoundMoney(total.Expense),
		}
		maximum = math.Max(maximum, math.Max(point.Income, point.Expenses))
		flow = append(flow, point)
	}

	return flow, maximum
}

// breakdown suma por categoría las del tipo dado: de mayor a menor monto y, si empatan, por nombre.
func breakdown(totals []entities.CategoryTotal, kind string) []response.CategoryResponse {
	sums := make(map[string]float64)
	for _, total := range totals {
		if total.Type == kind {
			sums[total.Category] += total.Amount
		}
	}

	result := make([]response.CategoryResponse, 0, len(sums))
	for category, amount := range sums {
		result = append(result, response.CategoryResponse{Category: category, Amount: entities.RoundMoney(amount)})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Amount != result[j].Amount {
			return result[i].Amount > result[j].Amount
		}
		return strings.ToLower(result[i].Category) < strings.ToLower(result[j].Category)
	})

	return result
}

func buildProjects(projects []entities.ProjectFigures) []response.ProjectResponse {
	result := make([]response.ProjectResponse, 0, len(projects))

	for _, project := range projects {
		collected := entities.RoundMoney(project.Collected)
		expenses := entities.RoundMoney(project.Expenses)

		result = append(result, response.ProjectResponse{
			ProjectID: project.ID,
			Number:    project.Number,
			Name:      project.Name,
			Kind:      project.Kind,
			Billed:    entities.RoundMoney(project.Billed),
			Collected: collected,
			Expenses:  expenses,
			Profit:    entities.RoundMoney(collected - expenses),
		})
	}

	return result
}
