package routes

import (
	"crud/controller"
	"github.com/gin-gonic/gin"
)

func AllRoutesItems(r *gin.Engine) {
	api := r.Group("/")
	{
		api.GET("/items", controller.GetAllItem)
		api.POST("/item", controller.CreateItem)
		api.PUT("/item/:id", controller.UpdateItems)
		api.DELETE("/item/:id", controller.DeleteItem)
	}
}