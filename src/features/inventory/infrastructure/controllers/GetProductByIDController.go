package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/inventory/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetProductByIDController struct {
	useCase *usecases.GetProductByIDUseCase
}

func NewGetProductByIDController(useCase *usecases.GetProductByIDUseCase) *GetProductByIDController {
	return &GetProductByIDController{useCase: useCase}
}

func (c *GetProductByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
