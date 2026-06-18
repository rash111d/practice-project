package handlers

import (
	"net/http"

	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
)

func GetMessages(c *gin.Context) {

	var messages []models.Message

	database.DB.Find(&messages)

	c.JSON(http.StatusOK, messages)
}

func CreateMessage(c *gin.Context) {

	var message models.Message

	if err := c.ShouldBindJSON(&message); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	database.DB.Create(&message)

	c.JSON(http.StatusCreated, message)
}
