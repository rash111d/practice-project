package handlers

import (
	"net/http"
	"strconv"

	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
)

func CreateProject(c *gin.Context) {

	var project models.Project

	if err := c.ShouldBindJSON(&project); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	database.DB.Create(&project)

	c.JSON(http.StatusCreated, project)
}

func GetProjects(c *gin.Context) {

	search := c.Query("search")

	var projects []models.Project

	if search != "" {

		database.DB.Where(
			"title ILIKE ?",
			"%"+search+"%",
		).Find(&projects)

	} else {

		database.DB.Find(&projects)
	}

	c.JSON(http.StatusOK, projects)
}

func GetProjectByID(c *gin.Context) {

	id := c.Param("id")

	projectID, _ := strconv.Atoi(id)

	var project models.Project

	database.DB.First(&project, projectID)

	if project.ID == 0 {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Project not found",
		})

		return
	}

	c.JSON(http.StatusOK, project)
}
