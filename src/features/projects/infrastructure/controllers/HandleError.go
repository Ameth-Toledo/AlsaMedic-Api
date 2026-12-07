package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/projects/application/use-cases"
	"AlsaMedic-Api/src/features/projects/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrProjectNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "proyecto no encontrado"})
	case errors.Is(err, domain.ErrProjectNameTaken):
		ctx.JSON(http.StatusConflict, gin.H{"error": "ya existe un proyecto con ese nombre"})
	case errors.Is(err, domain.ErrProjectClientNotFound):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el cliente indicado no existe"})
	case errors.Is(err, usecases.ErrNameRequired),
		errors.Is(err, usecases.ErrInvalidKind),
		errors.Is(err, usecases.ErrInvalidStatus),
		errors.Is(err, usecases.ErrInvalidIncomeGoal),
		errors.Is(err, usecases.ErrInvalidDate),
		errors.Is(err, usecases.ErrTargetBeforeStart):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("projects controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
