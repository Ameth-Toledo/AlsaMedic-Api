package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/quotations/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListQuotationsController struct {
	useCase *usecases.ListQuotationsUseCase
}

func NewListQuotationsController(useCase *usecases.ListQuotationsUseCase) *ListQuotationsController {
	return &ListQuotationsController{useCase: useCase}
}

func (c *ListQuotationsController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
