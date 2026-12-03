package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/peoples/application/use-cases"
	"AlsaMedic-Api/src/features/peoples/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrPeopleNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "people not found"})
	case errors.Is(err, usecases.ErrInvalidBirthDate):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("peoples controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
