package handlers

import (
	"net/http"

	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
)

func GetTeamMembers(c *gin.Context) {

	var members []models.TeamMember

	database.DB.Find(&members)

	c.JSON(http.StatusOK, members)
}

func AddTeamMember(c *gin.Context) {

	var member models.TeamMember

	if err := c.ShouldBindJSON(&member); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	database.DB.Create(&member)

	c.JSON(http.StatusCreated, member)
}
