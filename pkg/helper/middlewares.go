package helper

import (
	"fmt"
	"log/slog"
	"runtime"

	"github.com/gin-gonic/gin"
	"github.com/lshaofan/go-framework/v2/pkg/api"
)

func PrintStack() {
	var buf [4096]byte
	n := runtime.Stack(buf[:], false)
	fmt.Printf("==> %s\n", string(buf[:n]))
}

// GinException correlates recovered panics without logging request bodies,
// query strings or panic values. It never replaces a committed response.
func GinException() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = api.Begin(c.Writer, c.Request)
		defer func() {
			if cause := recover(); cause != nil {
				ctx := c.Request.Context()
				slog.ErrorContext(ctx, "http handler panic",
					"request_id", api.RequestID(ctx), "type", fmt.Sprintf("%T", cause),
					"method", c.Request.Method, "route", c.FullPath())
				c.Abort()
				if !c.Writer.Written() {
					NewGinActionImpl(c).ThrowError(nil)
				}
			}
		}()
		c.Next()
	}
}
