package main

import (
	"fmt"
	"log"

	"my-gin-app/internal/app/models"
	"my-gin-app/internal/app/router"
	"my-gin-app/pkg/database"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Load configuration
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AutomaticEnv() // Read environment variables

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	// Initialize Database
	database.InitDB()

	// Auto-migrate the schema
	err := database.DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("Failed to auto-migrate database: %v", err)
	}

	// Set up router
	r := router.SetupRouter()

	// Start server
	port := viper.GetString("server.port")
	if port == "" {
		port = "8080" // Default port
	}

	log.Printf("Server starting on port %s", port)

	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
