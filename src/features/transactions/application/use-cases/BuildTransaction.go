package usecases

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"AlsaMedic-Api/src/features/transactions/domain"
	"AlsaMedic-Api/src/features/transactions/domain/entities"
)

const dateLayout = "2006-01-02"

// transactionFields son los datos editables de un movimiento manual, iguales al crear y al actualizar.
type transactionFields struct {
	Type      string
	Amount    float64
	Date      string
	Category  string
	Concept   *string
	ProjectID *string
}

// buildTransaction aplica las reglas de negocio de un movimiento manual: tipo válido,
// monto mayor a 0 con dos decimales, fecha, categoría existente para ese tipo y que no
// sea del sistema, y concepto igual a la categoría si no se escribe.
func buildTransaction(ctx context.Context, repo domain.ITransactionsRepository, fields transactionFields) (*entities.Transaction, error) {
	if fields.Type != entities.TypeIncome && fields.Type != entities.TypeExpense {
		return nil, ErrInvalidType
	}

	amount := math.Round(fields.Amount*100) / 100
	if math.IsNaN(fields.Amount) || math.IsInf(fields.Amount, 0) || !(amount > 0) {
		return nil, ErrInvalidAmount
	}

	date, err := time.Parse(dateLayout, strings.TrimSpace(fields.Date))
	if err != nil {
		return nil, ErrInvalidDate
	}

	categoryName := strings.TrimSpace(fields.Category)
	if categoryName == "" {
		return nil, ErrCategoryNeeded
	}
	category, err := repo.FindCategory(ctx, fields.Type, categoryName)
	if errors.Is(err, domain.ErrCategoryNotFound) {
		return nil, ErrInvalidCategory
	}
	if err != nil {
		return nil, err
	}
	if category.IsSystem {
		return nil, ErrSystemCategory
	}

	concept := category.Name
	if fields.Concept != nil {
		if trimmed := strings.TrimSpace(*fields.Concept); trimmed != "" {
			concept = trimmed
		}
	}

	var projectID *string
	if fields.ProjectID != nil {
		if trimmed := strings.TrimSpace(*fields.ProjectID); trimmed != "" {
			projectID = &trimmed
		}
	}

	return &entities.Transaction{
		Date:      date,
		Type:      fields.Type,
		Amount:    amount,
		Category:  category.Name,
		Concept:   concept,
		ProjectID: projectID,
	}, nil
}
