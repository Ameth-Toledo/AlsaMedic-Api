package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/transactions/application/use-cases"
	"AlsaMedic-Api/src/features/transactions/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrTransactionNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "movimiento no encontrado"})
	case errors.Is(err, domain.ErrAutomaticLocked):
		ctx.JSON(http.StatusConflict, gin.H{"error": "los movimientos automáticos no se editan ni se eliminan desde aquí"})
	case errors.Is(err, domain.ErrProjectNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el proyecto indicado no existe"})
	case errors.Is(err, domain.ErrValueOutOfRange):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el monto excede el máximo permitido"})
	case errors.Is(err, usecases.ErrInvalidType),
		errors.Is(err, usecases.ErrInvalidAmount),
		errors.Is(err, usecases.ErrInvalidDate),
		errors.Is(err, usecases.ErrCategoryNeeded),
		errors.Is(err, usecases.ErrInvalidCategory),
		errors.Is(err, usecases.ErrSystemCategory):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("transactions controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
