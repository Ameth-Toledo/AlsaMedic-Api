package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/peoples/application/dtos/request"
	"AlsaMedic-Api/src/features/peoples/application/use-cases"

	"github.com/gin-gonic/gin"
)

type CreatePeopleController struct {
	useCase *usecases.CreatePeopleUseCase
}

func NewCreatePeopleController(useCase *usecases.CreatePeopleUseCase) *CreatePeopleController {
	return &CreatePeopleController{useCase: useCase}
}

func (c *CreatePeopleController) Handle(ctx *gin.Context) {
	var req request.CreatePeopleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, result)
}
