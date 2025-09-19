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

// Recovery is a middleware that recovers from any panics and writes a 500 if there was one.
// It returns a standardized JSON error response.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Check for a broken connection, as it is not really a server error.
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
					// If the connection is dead, we can't write a status to it.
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
