package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/sales/application/use-cases"
	"AlsaMedic-Api/src/features/sales/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrSaleNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "venta no encontrada"})
	case errors.Is(err, domain.ErrPaymentNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "abono no encontrado"})
	case errors.Is(err, domain.ErrQuotationNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "cotización no encontrada"})
	case errors.Is(err, domain.ErrAmountExceedsBalance):
		ctx.JSON(http.StatusConflict, gin.H{"error": "el monto no puede ser mayor al saldo pendiente"})
	case errors.Is(err, domain.ErrTotalBelowApplied):
		ctx.JSON(http.StatusConflict, gin.H{"error": "el total no puede ser menor a lo ya abonado y acreditado en la venta"})
	case errors.Is(err, domain.ErrQuotationConverted):
		ctx.JSON(http.StatusConflict, gin.H{"error": "la cotización ya se convirtió en venta"})
	case errors.Is(err, domain.ErrQuotationNotAccepted):
		ctx.JSON(http.StatusConflict, gin.H{"error": "solo se puede convertir una cotización aceptada"})
	case errors.Is(err, domain.ErrQuotationWithoutClient):
		ctx.JSON(http.StatusConflict, gin.H{"error": "registra al cliente y asígnalo a la cotización para convertirla"})
	case errors.Is(err, domain.ErrClientNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el cliente indicado no existe"})
	case errors.Is(err, domain.ErrProjectNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el proyecto indicado no existe"})
	case errors.Is(err, domain.ErrProductNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "un producto indicado en los conceptos no existe"})
	case errors.Is(err, domain.ErrInsufficientStock):
		ctx.JSON(http.StatusConflict, gin.H{"error": "no hay existencia suficiente de un producto de la venta"})
	case errors.Is(err, domain.ErrValueOutOfRange):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "un importe o cantidad excede el máximo permitido"})
	case errors.Is(err, usecases.ErrClientRequired),
		errors.Is(err, usecases.ErrInvalidDate),
		errors.Is(err, usecases.ErrConceptsRequired),
		errors.Is(err, usecases.ErrConceptDescription),
		errors.Is(err, usecases.ErrConceptType),
		errors.Is(err, usecases.ErrConceptQuantity),
		errors.Is(err, usecases.ErrConceptPrice),
		errors.Is(err, usecases.ErrInvalidPaymentAmount),
		errors.Is(err, usecases.ErrInvalidPaymentMethod),
		errors.Is(err, usecases.ErrInvalidCreditAmount),
		errors.Is(err, usecases.ErrInvalidCreditReason):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("sales controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
