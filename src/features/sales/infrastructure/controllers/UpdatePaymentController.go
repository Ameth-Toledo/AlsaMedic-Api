package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/use-cases"

	"github.com/gin-gonic/gin"
)

type UpdatePaymentController struct {
	useCase *usecases.UpdatePaymentUseCase
}

func NewUpdatePaymentController(useCase *usecases.UpdatePaymentUseCase) *UpdatePaymentController {
	return &UpdatePaymentController{useCase: useCase}
}

func (c *UpdatePaymentController) Handle(ctx *gin.Context) {
	var req request.UpdatePaymentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"), ctx.Param("paymentId"), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
