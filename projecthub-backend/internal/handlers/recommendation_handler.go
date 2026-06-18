package handlers

import (
	"net/http"

	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
)

func GetRecommendedProjects(c *gin.Context) {

	var projects []models.Project

	database.DB.Limit(5).Find(&projects)

	c.JSON(http.StatusOK, projects)
}
