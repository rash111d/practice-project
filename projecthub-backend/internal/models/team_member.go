package models

import "gorm.io/gorm"

type TeamMember struct {
	gorm.Model

	UserID uint

	ProjectID uint
}
