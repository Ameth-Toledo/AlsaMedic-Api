package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/clients/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListClientsController struct {
	useCase *usecases.ListClientsUseCase
}

func NewListClientsController(useCase *usecases.ListClientsUseCase) *ListClientsController {
	return &ListClientsController{useCase: useCase}
}

func (c *ListClientsController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
