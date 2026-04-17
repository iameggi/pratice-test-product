package middleware

import (
	"context"
	"fmt"
	"math/rand"
	"pratice-test/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
)

func TraceId() gin.HandlerFunc {
	return func(c *gin.Context) {
		timestampPart := time.Now().Format("20060102150405")
		randomPart := rand.Intn(90000) + 10000
		traceId := fmt.Sprintf("%s-%d", timestampPart, randomPart)

		c.Header("X-Request-ID", traceId)

		c.Set("traceId", traceId)

		ctx := context.WithValue(c.Request.Context(), logger.TraceIDKey, traceId)
		c.Request = c.Request.WithContext(ctx)

		logger.Info(ctx, "Incoming Request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"client_ip", c.ClientIP(),
		)

		c.Next()
	}
}
