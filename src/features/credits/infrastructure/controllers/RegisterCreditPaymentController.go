package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/credits/application/dtos/request"
	"AlsaMedic-Api/src/features/credits/application/use-cases"

	"github.com/gin-gonic/gin"
)

type RegisterCreditPaymentController struct {
	useCase *usecases.RegisterCreditPaymentUseCase
}

func NewRegisterCreditPaymentController(useCase *usecases.RegisterCreditPaymentUseCase) *RegisterCreditPaymentController {
	return &RegisterCreditPaymentController{useCase: useCase}
}

func (c *RegisterCreditPaymentController) Handle(ctx *gin.Context) {
	var req request.RegisterCreditPaymentRequest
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
