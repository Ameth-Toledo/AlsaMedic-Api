package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/transactions/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListCategoriesController struct {
	useCase *usecases.ListCategoriesUseCase
}

func NewListCategoriesController(useCase *usecases.ListCategoriesUseCase) *ListCategoriesController {
	return &ListCategoriesController{useCase: useCase}
}

func (c *ListCategoriesController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
