package main

import (
	"log"

	"projecthub-backend/internal/database"
	"projecthub-backend/internal/routes"
	"projecthub-backend/internal/websocket"

	"github.com/gin-gonic/gin"
)

func main() {

	database.Connect()

	go websocket.StartBroadcast()

	router := gin.Default()

	routes.RegisterRoutes(router)

	router.GET("/ws", websocket.HandleWebSocket)

	log.Println("Server started on :8080")

	router.Run(":8080")
}
