package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const loggerKey = "request_logger"

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := uuid.NewString()

		logger := slog.Default().With(
			"request_id", requestID,
		)

		c.Set("request_id", requestID)
		c.Set(loggerKey, logger)
		c.Header("X-Request-ID", requestID)

		c.Next()
	}
}

func FromContext(c *gin.Context) *slog.Logger {
	value, exists := c.Get(loggerKey)
	if !exists {
		return slog.Default()
	}

	logger, ok := value.(*slog.Logger)
	if !ok {
		return slog.Default()
	}

	return logger
}
