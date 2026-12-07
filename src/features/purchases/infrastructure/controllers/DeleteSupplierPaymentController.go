package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/purchases/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeleteSupplierPaymentController struct {
	useCase *usecases.DeleteSupplierPaymentUseCase
}

func NewDeleteSupplierPaymentController(useCase *usecases.DeleteSupplierPaymentUseCase) *DeleteSupplierPaymentController {
	return &DeleteSupplierPaymentController{useCase: useCase}
}

func (c *DeleteSupplierPaymentController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
