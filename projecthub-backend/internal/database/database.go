package database

import (
	"log"

	"projecthub-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {

	dsn := "host=localhost user=postgres password=123 dbname=projecthub port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Database connection error")
	}

	DB = db

	DB.AutoMigrate(
		&models.User{},
		&models.Project{},
		&models.Application{},
		&models.Message{},
		&models.TeamMember{},
		&models.Skill{},
		&models.Rating{},
		&models.Notification{},
		&models.RefreshToken{},
		&models.ProjectView{},
		&models.FavoriteProject{},
	)

	log.Println("Database connected")
}
