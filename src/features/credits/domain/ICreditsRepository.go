package domain

import (
	"context"

	"AlsaMedic-Api/src/features/credits/domain/entities"
)

type ICreditsRepository interface {
	// Save guarda el crédito con su tabla de amortización y su ingreso "Crédito recibido"
	// en el libro. Asigna id, número y folio.
	Save(ctx context.Context, credit *entities.Credit) (*entities.Movement, error)
	// RegisterPayment bloquea el crédito, deja que build valide el pago contra el saldo y lo
	// reparta, y guarda el pago con su egreso "Pago de crédito". Devuelve el crédito actualizado.
	RegisterPayment(ctx context.Context, identifier string, build func(*entities.Credit) (*entities.Payment, error)) (*entities.Credit, *entities.Movement, error)
	// Delete elimina el crédito con sus pagos y los movimientos que generó en el libro.
	Delete(ctx context.Context, identifier string) error
	// identifier es el id UUID o el folio (CRED-001).
	FindByID(ctx context.Context, identifier string) (*entities.Credit, error)
	FindAll(ctx context.Context) ([]entities.Credit, error)
}
