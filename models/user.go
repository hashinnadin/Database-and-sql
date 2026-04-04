package models

type User struct {
	ID       uint   `json:"id" gorm:"primarykey"`
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email" gorm:"unique"`
	Password string `json:"password" binding:"required,min=6"`
}
