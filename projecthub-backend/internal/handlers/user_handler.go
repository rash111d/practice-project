package handlers

import (
	"net/http"
	"strconv"

	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func GetMe(c *gin.Context) {

	tokenValue, _ := c.Get("token")

	token := tokenValue.(*jwt.Token)

	claims := token.Claims.(jwt.MapClaims)

	userID := uint(claims["user_id"].(float64))

	var user models.User

	database.DB.First(&user, userID)

	c.JSON(http.StatusOK, user)
}

func UpdateMe(c *gin.Context) {

	tokenValue, _ := c.Get("token")

	token := tokenValue.(*jwt.Token)

	claims := token.Claims.(jwt.MapClaims)

	userID := uint(claims["user_id"].(float64))

	var user models.User

	database.DB.First(&user, userID)

	var input models.User

	if err := c.ShouldBindJSON(&input); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	user.FirstName = input.FirstName
	user.LastName = input.LastName
	user.University = input.University
	user.Course = input.Course
	user.About = input.About
	user.Skills = input.Skills

	database.DB.Save(&user)

	c.JSON(http.StatusOK, user)
}

func GetUsers(c *gin.Context) {

	course := c.Query("course")
	skill := c.Query("skill")

	var users []models.User

	query := database.DB

	if course != "" {

		courseInt, _ := strconv.Atoi(course)

		query = query.Where(
			"course = ?",
			courseInt,
		)
	}

	if skill != "" {

		query = query.Where(
			"skills ILIKE ?",
			"%"+skill+"%",
		)
	}

	query.Find(&users)

	c.JSON(http.StatusOK, users)
}
