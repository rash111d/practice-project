package models

import "gorm.io/gorm"

type Message struct {
	gorm.Model

	UserID uint

	ProjectID uint

	Content string
}
