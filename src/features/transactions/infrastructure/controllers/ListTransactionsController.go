package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/transactions/application/dtos/request"
	"AlsaMedic-Api/src/features/transactions/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListTransactionsController struct {
	useCase *usecases.ListTransactionsUseCase
}

func NewListTransactionsController(useCase *usecases.ListTransactionsUseCase) *ListTransactionsController {
	return &ListTransactionsController{useCase: useCase}
}

// Handle lista los movimientos; admite los filtros opcionales de ListTransactionsQuery.
func (c *ListTransactionsController) Handle(ctx *gin.Context) {
	var query request.ListTransactionsQuery
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "filtros inválidos"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), query)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
