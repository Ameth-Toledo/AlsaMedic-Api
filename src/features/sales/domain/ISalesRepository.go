package domain

import (
	"context"

	"AlsaMedic-Api/src/features/sales/domain/entities"
)

// En los métodos con identifier se acepta el id UUID de la venta o su folio (VTA-0001).
type ISalesRepository interface {
	// Save crea la venta con sus conceptos y le asigna folio consecutivo.
	Save(ctx context.Context, sale *entities.Sale) error
	// CreateFromQuotation bloquea la cotización, deja que build arme la venta a partir de ella
	// y, en la misma transacción, guarda la venta y marca la cotización como convertida.
	CreateFromQuotation(ctx context.Context, quotationID string, build func(*entities.QuotationSource) (*entities.Sale, error)) (*entities.Sale, error)
	// RegisterPayment guarda el abono y su ingreso en el libro. Con la venta bloqueada,
	// rechaza (ErrAmountExceedsBalance) un monto mayor al saldo pendiente.
	RegisterPayment(ctx context.Context, identifier string, payment *entities.Payment) (*entities.IncomeMovement, error)
	// RegisterCreditNote guarda la nota de crédito; rechaza un monto mayor al saldo pendiente.
	RegisterCreditNote(ctx context.Context, identifier string, note *entities.CreditNote) error
	// Delete elimina la venta con sus abonos y los ingresos que generaron; la cotización de
	// origen, si hay, vuelve a Aceptada para poder convertirse de nuevo.
	Delete(ctx context.Context, identifier string) error
	FindByID(ctx context.Context, identifier string) (*entities.Sale, error)
	FindAll(ctx context.Context) ([]entities.Sale, error)
}
