package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/auth/application/dtos/request"
	"AlsaMedic-Api/src/features/auth/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ChangePasswordController struct {
	useCase *usecases.ChangePasswordUseCase
}

func NewChangePasswordController(useCase *usecases.ChangePasswordUseCase) *ChangePasswordController {
	return &ChangePasswordController{useCase: useCase}
}

func (c *ChangePasswordController) Handle(ctx *gin.Context) {
	claims, ok := security.ClaimsFromContext(ctx)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "token de autenticación requerido"})
		return
	}

	var req request.ChangePasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "la nueva contraseña debe tener entre 8 y 128 caracteres"})
		return
	}

	if err := c.useCase.Execute(ctx.Request.Context(), claims.UserID, req); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
