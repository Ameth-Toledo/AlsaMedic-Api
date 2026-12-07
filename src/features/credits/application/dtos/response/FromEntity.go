package response

import "AlsaMedic-Api/src/features/credits/domain/entities"

const dateLayout = "2006-01-02"

func FromEntity(credit *entities.Credit) CreditResponse {
	schedule := make([]InstallmentResponse, 0, len(credit.Schedule))
	for _, row := range credit.Schedule {
		schedule = append(schedule, InstallmentResponse{
			Number:    row.Number,
			DueDate:   row.DueDate.Format(dateLayout),
			Amount:    row.Amount,
			Principal: row.Principal,
			Interest:  row.Interest,
			Balance:   row.Balance,
		})
	}

	payments := make([]PaymentResponse, 0, len(credit.Payments))
	for _, payment := range credit.Payments {
		payments = append(payments, PaymentResponse{
			ID:        payment.ID,
			Date:      payment.Date.Format(dateLayout),
			Amount:    payment.Amount,
			Principal: payment.Principal,
			Interest:  payment.Interest,
			Method:    payment.Method,
			Note:      payment.Note,
		})
	}

	figures := credit.Figures()

	return CreditResponse{
		ID:                credit.ID,
		Number:            credit.Number,
		Folio:             credit.Folio,
		Creditor:          credit.Creditor,
		CalculationMethod: credit.Method,
		Amount:            credit.Amount,
		AnnualRate:        credit.AnnualRate,
		TermMonths:        credit.TermMonths,
		Installment:       credit.Installment,
		TotalToPay:        credit.TotalToPay,
		TotalInterest:     credit.Interest,
		Date:              credit.Date.Format(dateLayout),
		Notes:             credit.Notes,
		Schedule:          schedule,
		Payments:          payments,
		Figures: FiguresResponse{
			Paid:          figures.Paid,
			PrincipalPaid: figures.PrincipalPaid,
			InterestPaid:  figures.InterestPaid,
			Balance:       figures.Balance,
			Settled:       figures.IsSettled,
		},
		CreatedAt: credit.CreatedAt,
		UpdatedAt: credit.UpdatedAt,
	}
}

func MovementFromEntity(movement *entities.Movement) MovementResponse {
	return MovementResponse{
		ID:       movement.ID,
		Number:   movement.Number,
		Folio:    movement.Folio,
		Type:     movement.Type,
		Category: movement.Category,
		Date:     movement.Date.Format(dateLayout),
		Amount:   movement.Amount,
		Concept:  movement.Concept,
	}
}

func OverviewFromEntities(credits []entities.Credit) OverviewResponse {
	results := make([]CreditResponse, 0, len(credits))
	for i := range credits {
		results = append(results, FromEntity(&credits[i]))
	}

	summary := entities.Summarize(credits)

	return OverviewResponse{
		Summary: SummaryResponse{
			Total:        summary.Total,
			Active:       summary.Active,
			Payable:      summary.Payable,
			InterestPaid: summary.InterestPaid,
		},
		Credits: results,
	}
}
