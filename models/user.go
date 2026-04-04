package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string  `json:"name " binding:"required"`
	Email    string  `json:"email" binding:"required,email" gorm:"unique"`
	Password string  `json:"password" binding:"required,min=6"`
	Profile  Profile `json:"profile"`
}

type Profile struct {
	gorm.Model
	UserID  uint
	Age     int    `json:"age"`
	Address string `json:"address"`
}

//👉 Relation: One User → One Profile
