package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/transactions/application/dtos/request"
	"AlsaMedic-Api/src/features/transactions/application/use-cases"

	"github.com/gin-gonic/gin"
)

type CreateTransactionController struct {
	useCase *usecases.CreateTransactionUseCase
}

func NewCreateTransactionController(useCase *usecases.CreateTransactionUseCase) *CreateTransactionController {
	return &CreateTransactionController{useCase: useCase}
}

func (c *CreateTransactionController) Handle(ctx *gin.Context) {
	var req request.CreateTransactionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, result)
}
