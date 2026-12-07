package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/quotations/application/dtos/request"
	"AlsaMedic-Api/src/features/quotations/application/use-cases"

	"github.com/gin-gonic/gin"
)

type ChangeQuotationStatusController struct {
	useCase *usecases.ChangeQuotationStatusUseCase
}

func NewChangeQuotationStatusController(useCase *usecases.ChangeQuotationStatusUseCase) *ChangeQuotationStatusController {
	return &ChangeQuotationStatusController{useCase: useCase}
}

func (c *ChangeQuotationStatusController) Handle(ctx *gin.Context) {
	var req request.ChangeQuotationStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
