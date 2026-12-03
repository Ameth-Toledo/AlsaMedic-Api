package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/auth/application/dtos/request"
	"AlsaMedic-Api/src/features/auth/application/use-cases"

	"github.com/gin-gonic/gin"
)

type RegisterController struct {
	useCase *usecases.RegisterUseCase
}

func NewRegisterController(useCase *usecases.RegisterUseCase) *RegisterController {
	return &RegisterController{useCase: useCase}
}

func (c *RegisterController) Handle(ctx *gin.Context) {
	var req request.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, result)
}
