package domain

import "errors"

var (
	ErrPurchaseNotFound         = errors.New("purchase not found")
	ErrSupplierNotFound         = errors.New("supplier not found")
	ErrPurchaseSupplierNotFound = errors.New("purchase supplier not found")
	ErrPaymentNotFound          = errors.New("supplier payment not found")
	ErrProductNotFound          = errors.New("purchase product not found")
	ErrAmountExceedsBalance     = errors.New("amount exceeds supplier balance")
	ErrPurchaseHasPayments      = errors.New("purchase is covered by payments")
	ErrStockAlreadyUsed         = errors.New("purchased stock was already used")
	ErrValueOutOfRange          = errors.New("purchase value out of range")
)
