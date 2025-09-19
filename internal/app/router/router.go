package router

import (
	"my-gin-app/internal/app/handlers"
	"my-gin-app/internal/app/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter initializes and returns the Gin engine with all routes configured.
func SetupRouter() *gin.Engine {
	// Create a router without any default middleware
	r := gin.New()

	// Global middleware
	r.Use(gin.Logger())        // Logging middleware
	r.Use(middleware.Recovery()) // Custom recovery middleware

	// v1 API group
	v1 := r.Group("/v1")
	// Apply specific middleware to the entire v1 group (example)
	// v1.Use(middleware.Auth())
	{
		v1.GET("/ping", handlers.Ping)

		// User routes
		// Apply specific middleware to the user route group (example)
		// userGroup := v1.Group("/users", middleware.Auth())
		// {
		//	userGroup.GET("", handlers.GetUsers)
		//	userGroup.POST("", handlers.RegisterUser)
		// }
		// Or apply to a single route
		v1.GET("/users", handlers.GetUsers) // middleware.Auth() can be added here
		v1.POST("/users", handlers.RegisterUser)
	}

	return r
}
