package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/purchases/application/dtos/request"
	"AlsaMedic-Api/src/features/purchases/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListPurchasesController struct {
	useCase *usecases.ListPurchasesUseCase
}

func NewListPurchasesController(useCase *usecases.ListPurchasesUseCase) *ListPurchasesController {
	return &ListPurchasesController{useCase: useCase}
}

// Handle lista las compras; ?supplier_id= limita el resultado a un proveedor.
func (c *ListPurchasesController) Handle(ctx *gin.Context) {
	var query request.ListPurchasesQuery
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
