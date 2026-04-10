package main

import (
	"log"
	"rplibrary/config"
	"rplibrary/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env")
	}

	config.ConnectDB()

	r := gin.Default()
	r.Static("/uploads", "./uploads")
	routes.RegisterRoutes(r)
	r.Run(":8080")
}
