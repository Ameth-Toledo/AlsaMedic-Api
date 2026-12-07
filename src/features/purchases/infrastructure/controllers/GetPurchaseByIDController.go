package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/purchases/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetPurchaseByIDController struct {
	useCase *usecases.GetPurchaseByIDUseCase
}

func NewGetPurchaseByIDController(useCase *usecases.GetPurchaseByIDUseCase) *GetPurchaseByIDController {
	return &GetPurchaseByIDController{useCase: useCase}
}

func (c *GetPurchaseByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
