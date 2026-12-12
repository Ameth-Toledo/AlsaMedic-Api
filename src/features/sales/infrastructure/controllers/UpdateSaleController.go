package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/use-cases"

	"github.com/gin-gonic/gin"
)

type UpdateSaleController struct {
	useCase *usecases.UpdateSaleUseCase
}

func NewUpdateSaleController(useCase *usecases.UpdateSaleUseCase) *UpdateSaleController {
	return &UpdateSaleController{useCase: useCase}
}

func (c *UpdateSaleController) Handle(ctx *gin.Context) {
	var req request.UpdateSaleRequest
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
