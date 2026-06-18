package routes

import (
	"projecthub-backend/internal/handlers"
	"projecthub-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {

	api := router.Group("/api")

	api.POST("/register", handlers.Register)
	api.POST("/login", handlers.Login)
	api.POST("/refresh", handlers.Refresh)

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())

	protected.GET("/me", handlers.GetMe)
	protected.PUT("/me", handlers.UpdateMe)

	protected.POST("/projects", handlers.CreateProject)
	protected.GET("/projects", handlers.GetProjects)
	protected.GET("/projects/:id", handlers.GetProjectByID)

	protected.POST("/projects/:id/apply", handlers.ApplyToProject)

	protected.GET("/applications", handlers.GetApplications)
	protected.PUT("/applications/:id/accept", handlers.AcceptApplication)
	protected.PUT("/applications/:id/reject", handlers.RejectApplication)

	protected.GET("/users", handlers.GetUsers)

	protected.GET("/recommended-projects", handlers.GetRecommendedProjects)

	protected.GET("/messages", handlers.GetMessages)
	protected.POST("/messages", handlers.CreateMessage)

	protected.GET("/team-members", handlers.GetTeamMembers)
	protected.POST("/team-members", handlers.AddTeamMember)

	protected.GET("/notifications", handlers.GetNotifications)
	protected.POST("/notifications", handlers.CreateNotification)

	protected.GET("/ratings", handlers.GetRatings)
	protected.POST("/ratings", handlers.CreateRating)
}
