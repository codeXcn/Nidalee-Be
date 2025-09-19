package router

import (
	"my-gin-app/internal/app/handlers"
	"my-gin-app/internal/app/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	// Creates a router without any middleware by default
	r := gin.New()

	// Global middleware
	// Logger middleware will write the logs to gin.DefaultWriter even if you set GIN_MODE=release.
	// By default gin.DefaultWriter = os.Stdout
	r.Use(gin.Logger())

	// Use custom recovery middleware
	r.Use(middleware.Recovery())

	// Simple group: v1
	v1 := r.Group("/v1")
	{
		v1.GET("/ping", handlers.Ping)
		v1.GET("/users", handlers.GetUsers)
	}

	return r
}
