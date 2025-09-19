package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response is a standard JSON response structure.
type Response struct {
	Code int         `json:"code"` // Business status code
	Data interface{} `json:"data"` // Response data
	Msg  string      `json:"msg"`  // Response message
}

// Business status codes
const (
	SUCCESS        = 0    // Success
	ERROR          = 7    // General error
	INVALID_PARAMS = 4001 // Invalid request parameters
	UNAUTHORIZED   = 4002 // Unauthorized
	FORBIDDEN      = 4003 // Forbidden
	NOT_FOUND      = 4004 // Resource not found
)

// Result is a helper function to send a JSON response.
func Result(code int, data interface{}, msg string, c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}

// Success sends a success response with data.
func Success(data interface{}, c *gin.Context) {
	Result(SUCCESS, data, "操作成功", c)
}

// Error sends an error response.
func Error(code int, msg string, c *gin.Context) {
	Result(code, map[string]interface{}{}, msg, c)
}
