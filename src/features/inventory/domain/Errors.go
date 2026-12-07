package domain

import "errors"

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrSKUTaken          = errors.New("sku already exists")
	ErrProjectNotFound   = errors.New("product project not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)
