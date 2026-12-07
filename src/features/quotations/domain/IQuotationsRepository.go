package domain

import (
	"context"

	"AlsaMedic-Api/src/features/quotations/domain/entities"
)

type IQuotationsRepository interface {
	// Save crea la cotización con sus líneas y le asigna folio consecutivo.
	Save(ctx context.Context, quotation *entities.Quotation) error
	// Update reemplaza los datos y las líneas; conserva la venta ligada y el folio.
	Update(ctx context.Context, quotation *entities.Quotation) error
	UpdateStatus(ctx context.Context, id string, status string) error
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*entities.Quotation, error)
	FindAll(ctx context.Context) ([]entities.Quotation, error)
}
