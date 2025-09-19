package handlers

import (
	"my-gin-app/pkg/response"

	"github.com/gin-gonic/gin"
)

// Ping is a simple health check handler.
func Ping(c *gin.Context) {
	response.Success("pong", c)
}
