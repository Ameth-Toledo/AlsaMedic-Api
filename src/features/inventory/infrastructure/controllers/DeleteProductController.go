package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/inventory/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeleteProductController struct {
	useCase *usecases.DeleteProductUseCase
}

func NewDeleteProductController(useCase *usecases.DeleteProductUseCase) *DeleteProductController {
	return &DeleteProductController{useCase: useCase}
}

func (c *DeleteProductController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
