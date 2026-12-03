package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/peoples/application/use-cases"

	"github.com/gin-gonic/gin"
)

type DeletePeopleController struct {
	useCase *usecases.DeletePeopleUseCase
}

func NewDeletePeopleController(useCase *usecases.DeletePeopleUseCase) *DeletePeopleController {
	return &DeletePeopleController{useCase: useCase}
}

func (c *DeletePeopleController) Handle(ctx *gin.Context) {
	if err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id")); err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
