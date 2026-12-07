package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/clients/application/dtos/request"
	"AlsaMedic-Api/src/features/clients/application/use-cases"

	"github.com/gin-gonic/gin"
)

type CreateClientController struct {
	useCase *usecases.CreateClientUseCase
}

func NewCreateClientController(useCase *usecases.CreateClientUseCase) *CreateClientController {
	return &CreateClientController{useCase: useCase}
}

func (c *CreateClientController) Handle(ctx *gin.Context) {
	var req request.CreateClientRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, result)
}
