package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/purchases/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetSupplierLedgerController struct {
	useCase *usecases.GetSupplierLedgerUseCase
}

func NewGetSupplierLedgerController(useCase *usecases.GetSupplierLedgerUseCase) *GetSupplierLedgerController {
	return &GetSupplierLedgerController{useCase: useCase}
}

func (c *GetSupplierLedgerController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
