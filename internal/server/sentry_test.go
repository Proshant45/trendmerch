package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
)

type recordingSentryTransport struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (*recordingSentryTransport) Configure(sentry.ClientOptions) {}
func (*recordingSentryTransport) Flush(time.Duration) bool       { return true }
func (*recordingSentryTransport) FlushWithContext(context.Context) bool {
	return true
}
func (t *recordingSentryTransport) SendEvent(event *sentry.Event) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.events = append(t.events, event)
}
func (*recordingSentryTransport) Close() {}

func (t *recordingSentryTransport) Events() []*sentry.Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]*sentry.Event(nil), t.events...)
}

func TestSentryMiddlewareCapturesPanicAndLetsGinRecover(t *testing.T) {
	transport := &recordingSentryTransport{}
	client, err := sentry.NewClient(sentry.ClientOptions{
		Dsn:       "https://public@example.invalid/1",
		Transport: transport,
	})
	if err != nil {
		t.Fatalf("create Sentry client: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.Default()
	router.Use(sentrygin.New(sentrygin.Options{Repanic: true}))
	router.GET("/panic", func(c *gin.Context) {
		if sentrygin.GetHubFromContext(c) == nil {
			t.Fatal("expected request-scoped Sentry hub")
		}
		panic("test panic")
	})

	request := httptest.NewRequest(http.MethodGet, "/panic", nil)
	request = request.WithContext(sentry.SetHubOnContext(request.Context(), sentry.NewHub(client, sentry.NewScope())))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected Gin to return 500 after Sentry repanic, got %d", response.Code)
	}
	events := transport.Events()
	if len(events) != 1 {
		t.Fatalf("expected one captured Sentry event, got %d", len(events))
	}
	event := events[0]
	if event.Message != "test panic" && len(event.Exception) == 0 {
		t.Fatalf("expected captured event to describe the panic, got message %q", event.Message)
	}
}

func TestSentryMiddlewareEmitsTraceAndHTTPMetrics(t *testing.T) {
	transport := &recordingSentryTransport{}
	client, err := sentry.NewClient(sentry.ClientOptions{
		Dsn:              "https://public@example.invalid/1",
		EnableTracing:    true,
		TracesSampleRate: 1,
		Transport:        transport,
	})
	if err != nil {
		t.Fatalf("create Sentry client: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(sentrygin.New(sentrygin.Options{Repanic: true}))
	router.Use(sentryMetrics())
	router.GET("/orders/:id", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/orders/order-123", nil)
	request = request.WithContext(sentry.SetHubOnContext(request.Context(), sentry.NewHub(client, sentry.NewScope())))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if !client.Flush(time.Second) {
		t.Fatal("timed out flushing Sentry telemetry")
	}

	var foundTransaction, foundRequestCount, foundRequestDuration bool
	for _, event := range transport.Events() {
		if event.Type == "transaction" && event.Transaction == "GET /orders/:id" {
			foundTransaction = true
		}
		for _, metric := range event.Metrics {
			switch metric.Name {
			case "http.server.request.count":
				foundRequestCount = true
			case "http.server.request.duration":
				foundRequestDuration = true
			}
		}
	}

	if !foundTransaction {
		t.Fatal("expected a route-named Sentry transaction")
	}
	if !foundRequestCount || !foundRequestDuration {
		t.Fatalf("expected HTTP count and duration metrics, got count=%t duration=%t", foundRequestCount, foundRequestDuration)
	}
}
