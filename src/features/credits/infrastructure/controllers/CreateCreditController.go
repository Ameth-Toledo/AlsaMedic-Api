package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/credits/application/dtos/request"
	"AlsaMedic-Api/src/features/credits/application/use-cases"

	"github.com/gin-gonic/gin"
)

type CreateCreditController struct {
	useCase *usecases.CreateCreditUseCase
}

func NewCreateCreditController(useCase *usecases.CreateCreditUseCase) *CreateCreditController {
	return &CreateCreditController{useCase: useCase}
}

func (c *CreateCreditController) Handle(ctx *gin.Context) {
	var req request.CreateCreditRequest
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
