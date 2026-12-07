package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/suppliers/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListSuppliersController struct {
	useCase *usecases.ListSuppliersUseCase
}

func NewListSuppliersController(useCase *usecases.ListSuppliersUseCase) *ListSuppliersController {
	return &ListSuppliersController{useCase: useCase}
}

func (c *ListSuppliersController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
