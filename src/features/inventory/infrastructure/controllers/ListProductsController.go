package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/inventory/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListProductsController struct {
	useCase *usecases.ListProductsUseCase
}

func NewListProductsController(useCase *usecases.ListProductsUseCase) *ListProductsController {
	return &ListProductsController{useCase: useCase}
}

func (c *ListProductsController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
