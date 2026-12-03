package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/peoples/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetPeopleByIDController struct {
	useCase *usecases.GetPeopleByIDUseCase
}

func NewGetPeopleByIDController(useCase *usecases.GetPeopleByIDUseCase) *GetPeopleByIDController {
	return &GetPeopleByIDController{useCase: useCase}
}

func (c *GetPeopleByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
