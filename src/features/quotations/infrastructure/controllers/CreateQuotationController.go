package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/quotations/application/dtos/request"
	"AlsaMedic-Api/src/features/quotations/application/use-cases"

	"github.com/gin-gonic/gin"
)

type CreateQuotationController struct {
	useCase *usecases.CreateQuotationUseCase
}

func NewCreateQuotationController(useCase *usecases.CreateQuotationUseCase) *CreateQuotationController {
	return &CreateQuotationController{useCase: useCase}
}

func (c *CreateQuotationController) Handle(ctx *gin.Context) {
	var req request.CreateQuotationRequest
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
