package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/xvq/go-template/internal/core/infrastructure/serverstatus"
)

// ServerStatus counts requests until the handler chain returns, not stream completion.
func ServerStatus(stats *serverstatus.Collector) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Match Fiber's default case-insensitive, non-strict routing as well.
		path := c.Path()
		if isHealthPath(path) {
			return c.Next()
		}
		stats.RequestStarted()
		defer stats.RequestFinished()
		return c.Next()
	}
}

func isHealthPath(path string) bool {
	path = strings.TrimRight(path, "/")
	return strings.EqualFold(path, "/health/live") || strings.EqualFold(path, "/health/ready") || strings.EqualFold(path, "/health/status")
}
