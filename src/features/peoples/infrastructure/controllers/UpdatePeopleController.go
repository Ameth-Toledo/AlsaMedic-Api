package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/peoples/application/dtos/request"
	"AlsaMedic-Api/src/features/peoples/application/use-cases"

	"github.com/gin-gonic/gin"
)

type UpdatePeopleController struct {
	useCase *usecases.UpdatePeopleUseCase
}

func NewUpdatePeopleController(useCase *usecases.UpdatePeopleUseCase) *UpdatePeopleController {
	return &UpdatePeopleController{useCase: useCase}
}

func (c *UpdatePeopleController) Handle(ctx *gin.Context) {
	var req request.UpdatePeopleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
