package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/purchases/application/dtos/request"
	"AlsaMedic-Api/src/features/purchases/application/use-cases"

	"github.com/gin-gonic/gin"
)

type RegisterSupplierPaymentController struct {
	useCase *usecases.RegisterSupplierPaymentUseCase
}

func NewRegisterSupplierPaymentController(useCase *usecases.RegisterSupplierPaymentUseCase) *RegisterSupplierPaymentController {
	return &RegisterSupplierPaymentController{useCase: useCase}
}

func (c *RegisterSupplierPaymentController) Handle(ctx *gin.Context) {
	var req request.RegisterSupplierPaymentRequest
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
