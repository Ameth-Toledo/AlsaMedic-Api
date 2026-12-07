package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/credits/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListCreditsController struct {
	useCase *usecases.ListCreditsUseCase
}

func NewListCreditsController(useCase *usecases.ListCreditsUseCase) *ListCreditsController {
	return &ListCreditsController{useCase: useCase}
}

func (c *ListCreditsController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
