package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/suppliers/application/use-cases"
	"AlsaMedic-Api/src/features/suppliers/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrSupplierNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "proveedor no encontrado"})
	case errors.Is(err, domain.ErrSupplierInUse):
		ctx.JSON(http.StatusConflict, gin.H{"error": "el proveedor tiene compras o pagos y no se puede eliminar"})
	case errors.Is(err, usecases.ErrNameRequired),
		errors.Is(err, usecases.ErrInvalidEmail),
		errors.Is(err, usecases.ErrInvalidRFC):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("suppliers controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
