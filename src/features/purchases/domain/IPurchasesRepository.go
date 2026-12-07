package domain

import (
	"context"

	"AlsaMedic-Api/src/features/purchases/domain/entities"
)

type IPurchasesRepository interface {
	// SavePurchase guarda la compra, suma las existencias de sus productos y, si viene
	// payment, lo registra con su egreso. Todo ocurre en una transacción o nada.
	SavePurchase(ctx context.Context, purchase *entities.Purchase, payment *entities.SupplierPayment) error
	// DeletePurchase elimina la compra y devuelve las existencias que sumó.
	DeletePurchase(ctx context.Context, id string) error
	FindPurchaseByID(ctx context.Context, id string) (*entities.Purchase, error)
	FindPurchases(ctx context.Context, supplierID *string) ([]entities.Purchase, error)
	// RegisterPayment registra un pago al proveedor (sin pasar del saldo) y su egreso.
	RegisterPayment(ctx context.Context, supplierID string, payment *entities.SupplierPayment) error
	// DeletePayment elimina el pago y con él su egreso del libro.
	DeletePayment(ctx context.Context, id string) error
	FindLedger(ctx context.Context, supplierID string) (*entities.Ledger, error)
}
