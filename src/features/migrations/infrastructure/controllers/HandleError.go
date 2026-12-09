package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/migrations/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	var blocked *domain.BlockedError

	switch {
	case errors.Is(err, domain.ErrInvalidBackup):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el archivo no es un respaldo válido del sistema anterior: " + err.Error()})
	case errors.As(err, &blocked):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "la migración no se aplicó porque dejaría datos distintos a los del respaldo", "issues": blocked.Issues})
	case errors.Is(err, domain.ErrDataExists):
		ctx.JSON(http.StatusConflict, gin.H{"error": "la base ya tiene datos del negocio; usa ?replace=true para reemplazarlos o ?dry_run=true para solo revisar el archivo"})
	default:
		log.Printf("migrations controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
