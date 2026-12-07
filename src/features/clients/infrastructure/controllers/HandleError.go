package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/clients/application/use-cases"
	"AlsaMedic-Api/src/features/clients/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrClientNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "cliente no encontrado"})
	case errors.Is(err, domain.ErrClientInUse):
		ctx.JSON(http.StatusConflict, gin.H{"error": "el cliente tiene ventas o cotizaciones y no se puede eliminar"})
	case errors.Is(err, usecases.ErrNameRequired),
		errors.Is(err, usecases.ErrInvalidEmail),
		errors.Is(err, usecases.ErrInvalidRFC):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("clients controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
