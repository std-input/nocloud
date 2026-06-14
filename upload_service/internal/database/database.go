package database

import (
	"stdinput/upload_service/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect(dsn string) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("Error conectando a la base de datos: " + err.Error())
	}
	DB = db
}

func AutoMigrate() {
	DB.AutoMigrate(&models.File{}, &models.Chunk{})
}
