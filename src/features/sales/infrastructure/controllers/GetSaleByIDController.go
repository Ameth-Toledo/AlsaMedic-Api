package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/sales/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetSaleByIDController struct {
	useCase *usecases.GetSaleByIDUseCase
}

func NewGetSaleByIDController(useCase *usecases.GetSaleByIDUseCase) *GetSaleByIDController {
	return &GetSaleByIDController{useCase: useCase}
}

func (c *GetSaleByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
