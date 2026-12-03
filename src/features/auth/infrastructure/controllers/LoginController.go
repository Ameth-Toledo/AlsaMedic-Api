package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/auth/application/dtos/request"
	"AlsaMedic-Api/src/features/auth/application/use-cases"

	"github.com/gin-gonic/gin"
)

type LoginController struct {
	useCase *usecases.LoginUseCase
}

func NewLoginController(useCase *usecases.LoginUseCase) *LoginController {
	return &LoginController{useCase: useCase}
}

func (c *LoginController) Handle(ctx *gin.Context) {
	var req request.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
