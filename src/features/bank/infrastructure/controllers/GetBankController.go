package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/bank/application/dtos/request"
	"AlsaMedic-Api/src/features/bank/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetBankController struct {
	useCase *usecases.GetBankUseCase
}

func NewGetBankController(useCase *usecases.GetBankUseCase) *GetBankController {
	return &GetBankController{useCase: useCase}
}

func (c *GetBankController) Handle(ctx *gin.Context) {
	var query request.GetBankQuery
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

		log.Printf("bank controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
