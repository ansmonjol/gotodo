package main

import (
	"gotodo/database"
	"gotodo/routes"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Connect to database
	database.Connect()

	// Initialize Gin router
	router := gin.Default()

	// Setup all routes
	routes.SetupRoutes(router, database.DB)

	// Start server
	log.Println("Server starting on :8080")
	router.Run(":8080")
}
