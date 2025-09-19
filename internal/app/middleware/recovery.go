package middleware

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	"my-gin-app/pkg/response"

	"github.com/gin-gonic/gin"
)

// Recovery recovers from panics and returns a standard JSON error response.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Check if the connection is broken, which is not a real server error.
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") || strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				log.Printf("[Recovery] panic recovered: %s", fmt.Sprintf("%v", err))

				if brokenPipe {
					// If the connection is broken, we cannot write a status to it.
					c.Error(err.(error))
					c.Abort()
				} else {
					response.Error(response.ERROR, "服务器内部错误", c)
					c.Abort()
				}
			}
		}()
		c.Next()
	}
}
