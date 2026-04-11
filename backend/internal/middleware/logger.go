// internal/middleware/logger.go
package middleware

import (
	"time"

	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func NewZapLogger() *zap.Logger {
	logger, _ := zap.NewProduction()
	return logger
}

func LoggingMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return ginzap.Ginzap(logger, time.RFC3339, true)
}

func RecoveryMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return ginzap.RecoveryWithZap(logger, true)
}
