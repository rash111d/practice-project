package models

import "gorm.io/gorm"

type Application struct {
	gorm.Model

	ProjectID uint

	UserID uint

	Status string
}
