package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/use-cases"

	"github.com/gin-gonic/gin"
)

type CreateSaleController struct {
	useCase *usecases.CreateSaleUseCase
}

func NewCreateSaleController(useCase *usecases.CreateSaleUseCase) *CreateSaleController {
	return &CreateSaleController{useCase: useCase}
}

func (c *CreateSaleController) Handle(ctx *gin.Context) {
	var req request.CreateSaleRequest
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
