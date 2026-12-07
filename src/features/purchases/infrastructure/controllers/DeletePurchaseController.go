package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/purchases/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeletePurchaseController struct {
	useCase *usecases.DeletePurchaseUseCase
}

func NewDeletePurchaseController(useCase *usecases.DeletePurchaseUseCase) *DeletePurchaseController {
	return &DeletePurchaseController{useCase: useCase}
}

func (c *DeletePurchaseController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
