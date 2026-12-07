package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/dashboard/application/dtos/request"
	"AlsaMedic-Api/src/features/dashboard/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetDashboardController struct {
	useCase *usecases.GetDashboardUseCase
}

func NewGetDashboardController(useCase *usecases.GetDashboardUseCase) *GetDashboardController {
	return &GetDashboardController{useCase: useCase}
}

func (c *GetDashboardController) Handle(ctx *gin.Context) {
	var query request.GetDashboardQuery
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

		log.Printf("dashboard controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
