package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/transactions/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetTransactionByIDController struct {
	useCase *usecases.GetTransactionByIDUseCase
}

func NewGetTransactionByIDController(useCase *usecases.GetTransactionByIDUseCase) *GetTransactionByIDController {
	return &GetTransactionByIDController{useCase: useCase}
}

func (c *GetTransactionByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
