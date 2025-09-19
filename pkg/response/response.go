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
	SUCCESS        = 0    // 成功
	ERROR          = 7    // 通用错误
	INVALID_PARAMS = 4001 // 请求参数错误
	UNAUTHORIZED   = 4002 // 未授权
	FORBIDDEN      = 4003 // 权限不足
	NOT_FOUND      = 4004 // 资源未找到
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
