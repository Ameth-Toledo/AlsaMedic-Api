package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/suppliers/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeleteSupplierController struct {
	useCase *usecases.DeleteSupplierUseCase
}

func NewDeleteSupplierController(useCase *usecases.DeleteSupplierUseCase) *DeleteSupplierController {
	return &DeleteSupplierController{useCase: useCase}
}

func (c *DeleteSupplierController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
