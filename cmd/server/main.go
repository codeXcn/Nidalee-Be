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
		log.Println("未找到 .env 文件，将使用默认配置")
	}

	// Load configuration file
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AutomaticEnv() // Read environment variables

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("读取配置文件失败, %s", err)
	}

	// Initialize database
	database.InitDB()

	// Auto migrate database schema
	err := database.DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("自动迁移失败: %v", err)
	}

	// Set up routes
	r := router.SetupRouter()

	// Start server
	port := viper.GetString("server.port")
	if port == "" {
		port = "8080" // Default port
	}

	log.Printf("服务启动于端口 %s", port)

	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
