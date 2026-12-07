package domain

import "errors"

var (
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrAutomaticLocked     = errors.New("automatic transactions cannot be changed")
	ErrCategoryNotFound    = errors.New("transaction category not found")
	ErrProjectNotFound     = errors.New("transaction project not found")
	ErrValueOutOfRange     = errors.New("transaction amount out of range")
)
