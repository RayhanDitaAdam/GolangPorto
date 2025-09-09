package models

import (
	"crud/config"

	"gorm.io/gorm"
)

type Item struct {
	gorm.Model
	Title string `json:"Judul" binding:"required"`
	Desc string `json:"Deskripsi" binding:"required"`
}

func AutoMigrate() {
	config.DB.AutoMigrate(&Item{})
}