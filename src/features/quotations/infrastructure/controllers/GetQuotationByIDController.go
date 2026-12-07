package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/quotations/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetQuotationByIDController struct {
	useCase *usecases.GetQuotationByIDUseCase
}

func NewGetQuotationByIDController(useCase *usecases.GetQuotationByIDUseCase) *GetQuotationByIDController {
	return &GetQuotationByIDController{useCase: useCase}
}

func (c *GetQuotationByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
