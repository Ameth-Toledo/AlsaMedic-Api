package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/sales/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListSalesController struct {
	useCase *usecases.ListSalesUseCase
}

func NewListSalesController(useCase *usecases.ListSalesUseCase) *ListSalesController {
	return &ListSalesController{useCase: useCase}
}

func (c *ListSalesController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
