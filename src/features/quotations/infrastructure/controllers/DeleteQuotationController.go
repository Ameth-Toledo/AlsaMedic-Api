package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/quotations/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeleteQuotationController struct {
	useCase *usecases.DeleteQuotationUseCase
}

func NewDeleteQuotationController(useCase *usecases.DeleteQuotationUseCase) *DeleteQuotationController {
	return &DeleteQuotationController{useCase: useCase}
}

func (c *DeleteQuotationController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
