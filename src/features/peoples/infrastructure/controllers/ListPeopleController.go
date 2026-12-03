package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/peoples/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ListPeopleController struct {
	useCase *usecases.ListPeopleUseCase
}

func NewListPeopleController(useCase *usecases.ListPeopleUseCase) *ListPeopleController {
	return &ListPeopleController{useCase: useCase}
}

func (c *ListPeopleController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
