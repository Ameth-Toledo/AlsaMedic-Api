package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/inventory/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListMovementsController struct {
	useCase *usecases.ListMovementsUseCase
}

func NewListMovementsController(useCase *usecases.ListMovementsUseCase) *ListMovementsController {
	return &ListMovementsController{useCase: useCase}
}

// Handle lista todos los movimientos o, con ?product_id=, los de un producto.
func (c *ListMovementsController) Handle(ctx *gin.Context) {
	var productID *string
	if value := ctx.Query("product_id"); value != "" {
		productID = &value
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), productID)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
