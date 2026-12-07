package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/clients/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeleteClientController struct {
	useCase *usecases.DeleteClientUseCase
}

func NewDeleteClientController(useCase *usecases.DeleteClientUseCase) *DeleteClientController {
	return &DeleteClientController{useCase: useCase}
}

func (c *DeleteClientController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
