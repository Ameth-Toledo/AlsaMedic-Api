package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/projects/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListProjectsController struct {
	useCase *usecases.ListProjectsUseCase
}

func NewListProjectsController(useCase *usecases.ListProjectsUseCase) *ListProjectsController {
	return &ListProjectsController{useCase: useCase}
}

func (c *ListProjectsController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
