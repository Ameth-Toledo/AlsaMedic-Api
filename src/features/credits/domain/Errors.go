package domain

import "errors"

var (
	ErrCreditNotFound       = errors.New("credit not found")
	ErrCreditSettled        = errors.New("credit already settled")
	ErrAmountExceedsBalance = errors.New("payment exceeds credit balance")
	ErrValueOutOfRange      = errors.New("credit value out of range")
)
