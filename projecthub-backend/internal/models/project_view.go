package models

import "gorm.io/gorm"

type ProjectView struct {
	gorm.Model

	UserID uint

	ProjectID uint
}
