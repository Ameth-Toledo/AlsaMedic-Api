package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/credits/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetCreditByIDController struct {
	useCase *usecases.GetCreditByIDUseCase
}

func NewGetCreditByIDController(useCase *usecases.GetCreditByIDUseCase) *GetCreditByIDController {
	return &GetCreditByIDController{useCase: useCase}
}

func (c *GetCreditByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
