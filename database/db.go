package database

import (
	"log"
	"ecohub/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "root:@tcp(127.0.0.1:3306)/ecohub_db?charset=utf8mb4&parseTime=True&loc=Local"
	
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal(err)
	}

	db.AutoMigrate(&models.SafePoint{}, &models.Shagym{}, &models.EcoIscara{}, &models.Janaq{}, &models.User{})

	DB = db
}
