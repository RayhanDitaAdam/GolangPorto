package controller

import (
	"crud/config"
	"crud/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetAllItem (c *gin.Context) {
	var items []models.Item
	if err := config.DB.Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error" : err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func CreateItem (c *gin.Context) {
	var item models.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error" : "Invalid input"})
		return
	}
	if err := config.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error" : err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func UpdateItems (c *gin.Context) {
	var item models.Item
	id, _ := strconv.Atoi(c.Param("id"))
	if err := config.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error" : "Item tidak di temukan"})
		return
	}

	var input models.Item
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error" : err.Error()})
		return
	}
	item.Title = input.Title
	item.Desc = input.Desc
	config.DB.Save(&item)
	c.JSON(http.StatusOK, gin.H{"error" : item})

}

func DeleteItem (c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.Item
	result := config.DB.Delete(&item, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error" : "Item tidak di temukan"})
		return
	}
	c.JSON(http.StatusOK, item)
}