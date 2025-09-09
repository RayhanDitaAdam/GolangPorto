package main

import (
	"crud/config"
	"crud/models"
	"crud/routes"

	"github.com/gin-gonic/gin"
)

func main () {
	config.ConnectWithDatabase()
	models.AutoMigrate()
	r := gin.Default()
	routes.AllRoutesItems(r)
	r.Run(":8001")
}
