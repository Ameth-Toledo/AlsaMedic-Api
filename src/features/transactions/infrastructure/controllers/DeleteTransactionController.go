package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/transactions/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeleteTransactionController struct {
	useCase *usecases.DeleteTransactionUseCase
}

func NewDeleteTransactionController(useCase *usecases.DeleteTransactionUseCase) *DeleteTransactionController {
	return &DeleteTransactionController{useCase: useCase}
}

func (c *DeleteTransactionController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
