package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/auth/application/use-cases"

	"github.com/gin-gonic/gin"
)

type MeController struct {
	useCase *usecases.GetMeUseCase
}

func NewMeController(useCase *usecases.GetMeUseCase) *MeController {
	return &MeController{useCase: useCase}
}

func (c *MeController) Handle(ctx *gin.Context) {
	claims, ok := security.ClaimsFromContext(ctx)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "token de autenticación requerido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), claims.UserID)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
