package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/suppliers/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetSupplierByIDController struct {
	useCase *usecases.GetSupplierByIDUseCase
}

func NewGetSupplierByIDController(useCase *usecases.GetSupplierByIDUseCase) *GetSupplierByIDController {
	return &GetSupplierByIDController{useCase: useCase}
}

func (c *GetSupplierByIDController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
