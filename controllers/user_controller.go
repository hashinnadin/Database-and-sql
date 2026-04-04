// controllers/user_controller.go
package controllers

import (
	"gin/config"
	"gin/models"

	"github.com/gin-gonic/gin"
)

// 🔹 Register User
func Register(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input"})
		return
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(500, gin.H{"error": "User creation failed"})
		return
	}

	c.JSON(201, user)
}

// 🔹 Login (basic)
func Login(c *gin.Context) {
	var input models.User
	var user models.User

	c.ShouldBindJSON(&input)

	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}

	if user.Password != input.Password {
		c.JSON(401, gin.H{"error": "Invalid password"})
		return
	}

	c.JSON(200, gin.H{"message": "Login successful"})
}

// 🔹 Get All Users
func GetUsers(c *gin.Context) {
	var users []models.User
	config.DB.Preload("Profile").Find(&users)

	c.JSON(200, users)
}

// 🔹 Get User by ID
func GetUser(c *gin.Context) {
	var user models.User
	id := c.Param("id")

	if err := config.DB.Preload("Profile").First(&user, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}

	c.JSON(200, user)
}

// 🔹 Update User
func UpdateUser(c *gin.Context) {
	var user models.User
	id := c.Param("id")

	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}

	c.ShouldBindJSON(&user)
	config.DB.Save(&user)

	c.JSON(200, user)
}

// 🔹 Delete User
func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	config.DB.Delete(&models.User{}, id)
	c.JSON(200, gin.H{"message": "User deleted"})
}
