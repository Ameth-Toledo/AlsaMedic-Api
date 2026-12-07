package domain

import (
	"context"
	"time"

	"AlsaMedic-Api/src/features/taxes/domain/entities"
)

type ITaxesRepository interface {
	// FindPurchases devuelve las compras con IVA o retenciones, de la más reciente a la más
	// antigua. from es inclusivo y to exclusivo; nil deja el extremo abierto.
	FindPurchases(ctx context.Context, from *time.Time, to *time.Time) ([]entities.Purchase, error)
}
