package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/taxes/application/dtos/request"
	"AlsaMedic-Api/src/features/taxes/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetTaxesController struct {
	useCase *usecases.GetTaxesUseCase
}

func NewGetTaxesController(useCase *usecases.GetTaxesUseCase) *GetTaxesController {
	return &GetTaxesController{useCase: useCase}
}

func (c *GetTaxesController) Handle(ctx *gin.Context) {
	var query request.GetTaxesQuery
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "filtros inválidos"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), query)
	if err != nil {
		if errors.Is(err, usecases.ErrInvalidPeriod) || errors.Is(err, usecases.ErrInvalidDate) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		log.Printf("taxes controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
