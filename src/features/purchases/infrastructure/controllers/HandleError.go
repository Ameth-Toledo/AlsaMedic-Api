package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/purchases/application/use-cases"
	"AlsaMedic-Api/src/features/purchases/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrPurchaseNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "compra no encontrada"})
	case errors.Is(err, domain.ErrSupplierNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "proveedor no encontrado"})
	case errors.Is(err, domain.ErrPaymentNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "pago no encontrado"})
	case errors.Is(err, domain.ErrAmountExceedsBalance):
		ctx.JSON(http.StatusConflict, gin.H{"error": "el monto no puede ser mayor al saldo con el proveedor"})
	case errors.Is(err, domain.ErrPurchaseHasPayments):
		ctx.JSON(http.StatusConflict, gin.H{"error": "primero elimina el pago correspondiente"})
	case errors.Is(err, domain.ErrStockAlreadyUsed):
		ctx.JSON(http.StatusConflict, gin.H{"error": "las existencias de esta compra ya se usaron y no se pueden devolver"})
	case errors.Is(err, domain.ErrPurchaseSupplierNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el proveedor indicado no existe"})
	case errors.Is(err, domain.ErrProductNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "un producto indicado en los artículos no existe"})
	case errors.Is(err, domain.ErrValueOutOfRange):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "un importe o cantidad excede el máximo permitido"})
	case errors.Is(err, usecases.ErrInvalidDate),
		errors.Is(err, usecases.ErrItemsRequired),
		errors.Is(err, usecases.ErrItemConcept),
		errors.Is(err, usecases.ErrItemQuantity),
		errors.Is(err, usecases.ErrItemQuantityInteger),
		errors.Is(err, usecases.ErrItemCost),
		errors.Is(err, usecases.ErrInvalidShipping),
		errors.Is(err, usecases.ErrTotalZero),
		errors.Is(err, usecases.ErrInvalidMethod),
		errors.Is(err, usecases.ErrInvalidAmount):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("purchases controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
