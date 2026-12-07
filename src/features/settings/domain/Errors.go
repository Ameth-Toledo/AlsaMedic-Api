package domain

import "errors"

var (
	ErrCategoryReserved  = errors.New("category name reserved by the system")
	ErrCategoryProtected = errors.New("category is required by other modules")
	ErrCategoryInUse     = errors.New("category has transactions")
)

// CategoryError indica a qué categoría se refiere el error.
type CategoryError struct {
	Err  error
	Name string
}

func (e *CategoryError) Error() string { return e.Err.Error() + ": " + e.Name }
func (e *CategoryError) Unwrap() error { return e.Err }
