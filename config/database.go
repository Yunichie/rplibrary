package config

import (
	"fmt"
	"log"
	"os"

	"rplibrary/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=require",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Error connecting to DB:", err)
	}

	log.Println("Connected to DB")
	DB = db

	db.AutoMigrate(
		&models.User{},
		&models.Book{},
		&models.Loan{},
		&models.Tag{},
	)

	log.Println("Database has been migrated")
}
