package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/projects/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeleteProjectController struct {
	useCase *usecases.DeleteProjectUseCase
}

func NewDeleteProjectController(useCase *usecases.DeleteProjectUseCase) *DeleteProjectController {
	return &DeleteProjectController{useCase: useCase}
}

func (c *DeleteProjectController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
