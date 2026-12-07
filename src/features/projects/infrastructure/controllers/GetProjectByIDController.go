package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/projects/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetProjectByIDController struct {
	useCase *usecases.GetProjectByIDUseCase
}

func NewGetProjectByIDController(useCase *usecases.GetProjectByIDUseCase) *GetProjectByIDController {
	return &GetProjectByIDController{useCase: useCase}
}

func (c *GetProjectByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
