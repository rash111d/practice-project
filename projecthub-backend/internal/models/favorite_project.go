package models

import "gorm.io/gorm"

type FavoriteProject struct {
	gorm.Model

	UserID uint

	ProjectID uint
}
