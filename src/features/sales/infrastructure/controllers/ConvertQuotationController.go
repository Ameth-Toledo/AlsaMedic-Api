package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ConvertQuotationController struct {
	useCase *usecases.ConvertQuotationUseCase
}

func NewConvertQuotationController(useCase *usecases.ConvertQuotationUseCase) *ConvertQuotationController {
	return &ConvertQuotationController{useCase: useCase}
}

func (c *ConvertQuotationController) Handle(ctx *gin.Context) {
	var req request.ConvertQuotationRequest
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
