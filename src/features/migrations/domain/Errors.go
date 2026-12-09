package domain

import (
	"errors"
	"strings"
)

var (
	// ErrInvalidBackup: el archivo no es un respaldo del sistema anterior.
	ErrInvalidBackup = errors.New("el archivo no es un respaldo del sistema anterior")
	// ErrDataExists: la base ya tiene datos del negocio y no se pidió reemplazarlos.
	ErrDataExists = errors.New("la base ya tiene datos del negocio")
)

// InvalidBackupError explica por qué el archivo no es un respaldo; cuenta como ErrInvalidBackup.
type InvalidBackupError struct {
	Reason string
}

func (e *InvalidBackupError) Error() string { return e.Reason }

func (e *InvalidBackupError) Is(target error) bool { return target == ErrInvalidBackup }

// BlockedError es una migración que no se aplicó porque dejaría datos distintos a los del respaldo.
type BlockedError struct {
	Issues []string
}

func (e *BlockedError) Error() string {
	return "migración bloqueada: " + strings.Join(e.Issues, "; ")
}
