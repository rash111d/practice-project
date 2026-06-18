package models

import "gorm.io/gorm"

type User struct {
	gorm.Model

	FirstName string
	LastName  string

	Email string `gorm:"unique"`

	Password string

	University string

	Course int

	About string

	Skills string
}
