package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/inventory/application/use-cases"
	"AlsaMedic-Api/src/features/inventory/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrProductNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "producto no encontrado"})
	case errors.Is(err, domain.ErrSKUTaken):
		ctx.JSON(http.StatusConflict, gin.H{"error": "ya existe un producto con ese SKU"})
	case errors.Is(err, domain.ErrInsufficientStock):
		ctx.JSON(http.StatusConflict, gin.H{"error": "la salida supera la existencia disponible"})
	case errors.Is(err, domain.ErrProjectNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el proyecto indicado no existe"})
	case errors.Is(err, usecases.ErrNameRequired),
		errors.Is(err, usecases.ErrInvalidStock),
		errors.Is(err, usecases.ErrInvalidMinimum),
		errors.Is(err, usecases.ErrInvalidCost),
		errors.Is(err, usecases.ErrInvalidPrice),
		errors.Is(err, usecases.ErrInvalidDate),
		errors.Is(err, usecases.ErrInvalidMovement),
		errors.Is(err, usecases.ErrInvalidQuantity),
		errors.Is(err, usecases.ErrQuantityNotInteger):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("inventory controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
