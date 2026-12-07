package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/transactions/application/dtos/request"
	"AlsaMedic-Api/src/features/transactions/application/use-cases"

	"github.com/gin-gonic/gin"
)

type UpdateTransactionController struct {
	useCase *usecases.UpdateTransactionUseCase
}

func NewUpdateTransactionController(useCase *usecases.UpdateTransactionUseCase) *UpdateTransactionController {
	return &UpdateTransactionController{useCase: useCase}
}

func (c *UpdateTransactionController) Handle(ctx *gin.Context) {
	var req request.UpdateTransactionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
