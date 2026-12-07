package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/quotations/application/dtos/request"
	"AlsaMedic-Api/src/features/quotations/application/use-cases"

	"github.com/gin-gonic/gin"
)

type UpdateQuotationController struct {
	useCase *usecases.UpdateQuotationUseCase
}

func NewUpdateQuotationController(useCase *usecases.UpdateQuotationUseCase) *UpdateQuotationController {
	return &UpdateQuotationController{useCase: useCase}
}

func (c *UpdateQuotationController) Handle(ctx *gin.Context) {
	var req request.UpdateQuotationRequest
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
