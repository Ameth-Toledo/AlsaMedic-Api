package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/sales/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeleteSaleController struct {
	useCase *usecases.DeleteSaleUseCase
}

func NewDeleteSaleController(useCase *usecases.DeleteSaleUseCase) *DeleteSaleController {
	return &DeleteSaleController{useCase: useCase}
}

func (c *DeleteSaleController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
