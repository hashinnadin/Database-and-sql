package main

import (
	"gin/config"
	"gin/models"
	"gin/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDB()

	config.DB.AutoMigrate(&models.User{}, &models.Profile{})
	r := gin.Default()
	routes.SetupRoutes(r)
	r.Run(":8080")
}
