package server

import (
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/getsentry/sentry-go/attribute"
	"github.com/gin-gonic/gin"
)

func sentryMetrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		startedAt := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		attrs := sentry.WithAttributes(
			attribute.String("http.request.method", c.Request.Method),
			attribute.String("http.route", route),
			attribute.Int("http.response.status_code", c.Writer.Status()),
		)
		meter := sentry.NewMeter(c.Request.Context())
		meter.Count("http.server.request.count", 1, attrs)
		meter.Distribution(
			"http.server.request.duration",
			float64(time.Since(startedAt).Microseconds())/1000,
			sentry.WithUnit(sentry.UnitMillisecond),
			attrs,
		)
	}
}
