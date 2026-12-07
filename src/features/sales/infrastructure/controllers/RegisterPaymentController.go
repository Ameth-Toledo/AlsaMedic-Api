package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/use-cases"

	"github.com/gin-gonic/gin"
)

type RegisterPaymentController struct {
	useCase *usecases.RegisterPaymentUseCase
}

func NewRegisterPaymentController(useCase *usecases.RegisterPaymentUseCase) *RegisterPaymentController {
	return &RegisterPaymentController{useCase: useCase}
}

func (c *RegisterPaymentController) Handle(ctx *gin.Context) {
	var req request.RegisterPaymentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, result)
}
