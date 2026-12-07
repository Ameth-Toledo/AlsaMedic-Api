package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/quotations/application/use-cases"
	"AlsaMedic-Api/src/features/quotations/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrQuotationNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "cotización no encontrada"})
	case errors.Is(err, domain.ErrQuotationConverted):
		ctx.JSON(http.StatusConflict, gin.H{"error": "la cotización ya se convirtió en venta y no puede cambiar de estado"})
	case errors.Is(err, domain.ErrClientNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el cliente indicado no existe"})
	case errors.Is(err, domain.ErrProductNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "un producto indicado en los conceptos no existe"})
	case errors.Is(err, domain.ErrValueOutOfRange):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "un importe o cantidad excede el máximo permitido"})
	case errors.Is(err, usecases.ErrClientNameRequired),
		errors.Is(err, usecases.ErrInvalidDate),
		errors.Is(err, usecases.ErrInvalidValidity),
		errors.Is(err, usecases.ErrInvalidIVA),
		errors.Is(err, usecases.ErrLinesRequired),
		errors.Is(err, usecases.ErrLineDescription),
		errors.Is(err, usecases.ErrLineQuantity),
		errors.Is(err, usecases.ErrLinePrice),
		errors.Is(err, usecases.ErrInvalidStatus),
		errors.Is(err, usecases.ErrConvertFromSales):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("quotations controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
