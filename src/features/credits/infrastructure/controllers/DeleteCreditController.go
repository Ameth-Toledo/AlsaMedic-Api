package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/credits/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeleteCreditController struct {
	useCase *usecases.DeleteCreditUseCase
}

func NewDeleteCreditController(useCase *usecases.DeleteCreditUseCase) *DeleteCreditController {
	return &DeleteCreditController{useCase: useCase}
}

func (c *DeleteCreditController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
