package controllers

import (
	"errors"
	"net/http"

	"AlsaMedic-Api/src/features/auth/application/use-cases"
	"AlsaMedic-Api/src/features/auth/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		ctx.JSON(http.StatusConflict, gin.H{"error": "el email ya está registrado"})
	case errors.Is(err, domain.ErrPersonaAlreadyHasUser):
		ctx.JSON(http.StatusConflict, gin.H{"error": "la persona ya tiene un usuario"})
	case errors.Is(err, usecases.ErrInvalidCredentials):
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "credenciales inválidas"})
	case errors.Is(err, usecases.ErrWrongCurrentPassword), errors.Is(err, usecases.ErrSamePassword):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrUserNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "usuario no encontrado"})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
