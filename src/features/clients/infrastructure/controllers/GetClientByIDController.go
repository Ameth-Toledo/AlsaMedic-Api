package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/clients/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetClientByIDController struct {
	useCase *usecases.GetClientByIDUseCase
}

func NewGetClientByIDController(useCase *usecases.GetClientByIDUseCase) *GetClientByIDController {
	return &GetClientByIDController{useCase: useCase}
}

func (c *GetClientByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
