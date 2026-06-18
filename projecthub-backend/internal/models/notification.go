package models

import "gorm.io/gorm"

type Notification struct {
	gorm.Model

	UserID uint

	Title string

	Message string

	IsRead bool
}
