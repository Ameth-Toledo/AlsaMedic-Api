package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/reports/application/dtos/request"
	"AlsaMedic-Api/src/features/reports/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetReportsController struct {
	useCase *usecases.GetReportsUseCase
}

func NewGetReportsController(useCase *usecases.GetReportsUseCase) *GetReportsController {
	return &GetReportsController{useCase: useCase}
}

func (c *GetReportsController) Handle(ctx *gin.Context) {
	var query request.GetReportsQuery
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "filtros inválidos"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), query)
	if err != nil {
		if errors.Is(err, usecases.ErrInvalidDate) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		log.Printf("reports controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
