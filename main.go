package main

import (
	"log"
	"rplibrary/config"
	"rplibrary/routes"
	"rplibrary/utils"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env")
	}

	utils.ValidateEnv()

	config.ConnectDB()

	r := gin.Default()
	r.MaxMultipartMemory = 2 << 20
	r.Static("/uploads", "./uploads")
	routes.RegisterRoutes(r)
	r.Run(":8080")
}
