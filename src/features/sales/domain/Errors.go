package domain

import "errors"

var (
	ErrSaleNotFound           = errors.New("sale not found")
	ErrClientNotFound         = errors.New("sale client not found")
	ErrProjectNotFound        = errors.New("sale project not found")
	ErrProductNotFound        = errors.New("sale product not found")
	ErrAmountExceedsBalance   = errors.New("amount exceeds sale balance")
	ErrQuotationNotFound      = errors.New("quotation not found")
	ErrQuotationNotAccepted   = errors.New("quotation is not accepted")
	ErrQuotationConverted     = errors.New("quotation already converted")
	ErrQuotationWithoutClient = errors.New("quotation has no registered client")
	ErrValueOutOfRange        = errors.New("sale value out of range")
	ErrInsufficientStock      = errors.New("insufficient stock for a sale product")
	ErrPaymentNotFound        = errors.New("sale payment not found")
	ErrTotalBelowApplied      = errors.New("sale total is below the payments and credit notes already applied")
)
