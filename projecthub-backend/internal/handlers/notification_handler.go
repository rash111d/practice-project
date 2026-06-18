package handlers

import (
	"net/http"

	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
)

func GetNotifications(c *gin.Context) {

	var notifications []models.Notification

	database.DB.Find(&notifications)

	c.JSON(http.StatusOK, notifications)
}

func CreateNotification(c *gin.Context) {

	var notification models.Notification

	if err := c.ShouldBindJSON(&notification); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	database.DB.Create(&notification)

	c.JSON(http.StatusCreated, notification)
}
