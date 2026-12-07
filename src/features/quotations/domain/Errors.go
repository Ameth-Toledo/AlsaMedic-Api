package domain

import "errors"

var (
	ErrQuotationNotFound  = errors.New("quotation not found")
	ErrQuotationConverted = errors.New("quotation already converted to a sale")
	ErrClientNotFound     = errors.New("quotation client not found")
	ErrProductNotFound    = errors.New("quotation product not found")
	ErrValueOutOfRange    = errors.New("quotation value out of range")
)
