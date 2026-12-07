package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/credits/application/use-cases"
	"AlsaMedic-Api/src/features/credits/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrCreditNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "crédito no encontrado"})
	case errors.Is(err, domain.ErrCreditSettled):
		ctx.JSON(http.StatusConflict, gin.H{"error": "este crédito ya está liquidado"})
	case errors.Is(err, domain.ErrAmountExceedsBalance):
		ctx.JSON(http.StatusConflict, gin.H{"error": "el pago no puede ser mayor al saldo pendiente"})
	case errors.Is(err, domain.ErrValueOutOfRange):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "un importe o la tasa excede el máximo permitido"})
	case errors.Is(err, usecases.ErrCreditorRequired),
		errors.Is(err, usecases.ErrInvalidMethod),
		errors.Is(err, usecases.ErrInvalidAmount),
		errors.Is(err, usecases.ErrFixedTotal),
		errors.Is(err, usecases.ErrFixedBelowAmount),
		errors.Is(err, usecases.ErrInvalidRate),
		errors.Is(err, usecases.ErrInvalidTerm),
		errors.Is(err, usecases.ErrInvalidDate),
		errors.Is(err, usecases.ErrInvalidPaymentAmount),
		errors.Is(err, usecases.ErrInvalidPaymentMethod):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("credits controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
