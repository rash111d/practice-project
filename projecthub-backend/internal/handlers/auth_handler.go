package handlers

import (
	"net/http"
	"time"

	"projecthub-backend/internal/config"
	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {

	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword(
		[]byte(user.Password),
		bcrypt.DefaultCost,
	)

	user.Password = string(hashedPassword)

	database.DB.Create(&user)

	c.JSON(http.StatusCreated, gin.H{
		"message": "User created",
	})
}

func Login(c *gin.Context) {

	var request models.User

	c.ShouldBindJSON(&request)

	var user models.User

	database.DB.Where(
		"email = ?",
		request.Email,
	).First(&user)

	if user.ID == 0 {

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not found",
		})

		return
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(request.Password),
	)

	if err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Wrong password",
		})

		return
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": user.ID,
			"exp":     time.Now().Add(time.Hour * 24).Unix(),
		},
	)

	tokenString, _ := token.SignedString(config.JwtSecret)

	c.JSON(http.StatusOK, gin.H{
		"token": tokenString,
	})
}