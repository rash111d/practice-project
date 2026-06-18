package handlers

import (
	"net/http"
	"strconv"

	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func ApplyToProject(c *gin.Context) {

	tokenValue, _ := c.Get("token")

	token := tokenValue.(*jwt.Token)

	claims := token.Claims.(jwt.MapClaims)

	userID := uint(claims["user_id"].(float64))

	projectID, _ := strconv.Atoi(c.Param("id"))

	application := models.Application{
		ProjectID: uint(projectID),
		UserID:    userID,
		Status:    "pending",
	}

	database.DB.Create(&application)

	c.JSON(http.StatusCreated, application)
}

func GetApplications(c *gin.Context) {

	var applications []models.Application

	database.DB.Find(&applications)

	c.JSON(http.StatusOK, applications)
}

func AcceptApplication(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	var application models.Application

	database.DB.First(&application, id)

	application.Status = "accepted"

	database.DB.Save(&application)

	c.JSON(http.StatusOK, application)
}

func RejectApplication(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	var application models.Application

	database.DB.First(&application, id)

	application.Status = "rejected"

	database.DB.Save(&application)

	c.JSON(http.StatusOK, application)
}
