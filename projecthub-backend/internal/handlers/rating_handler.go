package handlers

import (
	"net/http"

	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
)

func CreateRating(c *gin.Context) {

	var rating models.Rating

	if err := c.ShouldBindJSON(&rating); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	database.DB.Create(&rating)

	c.JSON(http.StatusCreated, rating)
}

func GetRatings(c *gin.Context) {

	var ratings []models.Rating

	database.DB.Find(&ratings)

	c.JSON(http.StatusOK, ratings)
}
