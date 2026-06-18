package handlers

import (
	"net/http"
	"time"

	"projecthub-backend/internal/config"
	"projecthub-backend/internal/database"
	"projecthub-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func Refresh(c *gin.Context) {

	var request struct {
		RefreshToken string `json:"refreshToken"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

		return
	}

	var storedToken models.RefreshToken

	database.DB.Where(
		"token = ?",
		request.RefreshToken,
	).First(&storedToken)

	if storedToken.ID == 0 {

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid refresh token",
		})

		return
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": storedToken.UserID,
			"exp": time.Now().
				Add(time.Hour * 24).
				Unix(),
		},
	)

	accessToken, _ := token.SignedString(
		config.JwtSecret,
	)

	c.JSON(http.StatusOK, gin.H{
		"token": accessToken,
	})
}
