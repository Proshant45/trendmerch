package main

import (
	"bytes"
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
)

type recordingTransport struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (*recordingTransport) Configure(sentry.ClientOptions) {}
func (*recordingTransport) Flush(time.Duration) bool       { return true }
func (*recordingTransport) FlushWithContext(context.Context) bool {
	return true
}
func (t *recordingTransport) SendEvent(event *sentry.Event) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.events = append(t.events, event)
}
func (*recordingTransport) Close() {}

func (t *recordingTransport) Events() []*sentry.Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]*sentry.Event(nil), t.events...)
}

func TestRedactSentryLogAttr(t *testing.T) {
	for _, key := range []string{"otp", "phone", "destination"} {
		t.Run(key, func(t *testing.T) {
			if got := redactSentryLogAttr(nil, slog.String(key, "sensitive")); !got.Equal(slog.Attr{}) {
				t.Fatalf("expected %q attribute to be removed, got %#v", key, got)
			}
		})
	}

	want := slog.String("event", "OrderConfirmed")
	if got := redactSentryLogAttr(nil, want); !got.Equal(want) {
		t.Fatalf("expected non-sensitive attribute to be preserved, got %#v", got)
	}
}

func TestSentryLoggerPreservesJSONAndForwardsRedactedStructuredLog(t *testing.T) {
	transport := &recordingTransport{}
	client, err := sentry.NewClient(sentry.ClientOptions{
		Dsn:       "https://public@example.invalid/1",
		Transport: transport,
	})
	if err != nil {
		t.Fatalf("create Sentry client: %v", err)
	}
	hub := sentry.NewHub(client, sentry.NewScope())
	ctx := sentry.SetHubOnContext(context.Background(), hub)

	var output bytes.Buffer
	logger := newSentryLogger(slog.NewJSONHandler(&output, nil), ctx)
	logger.Info("order processed", "event", "OrderConfirmed", "otp", "123456")
	if !client.Flush(time.Second) {
		t.Fatal("timed out flushing Sentry logs")
	}

	if !bytes.Contains(output.Bytes(), []byte(`"msg":"order processed"`)) ||
		!bytes.Contains(output.Bytes(), []byte(`"otp":"123456"`)) {
		t.Fatalf("expected unchanged local JSON output, got %s", output.String())
	}

	events := transport.Events()
	if len(events) != 1 || len(events[0].Logs) != 1 {
		t.Fatalf("expected one Sentry log, got %#v", events)
	}
	logEntry := events[0].Logs[0]
	if logEntry.Body != "order processed" {
		t.Fatalf("unexpected Sentry log body %q", logEntry.Body)
	}
	if _, found := logEntry.Attributes["otp"]; found {
		t.Fatal("expected OTP to be excluded from Sentry log attributes")
	}
	if got := logEntry.Attributes["event"].AsString(); got != "OrderConfirmed" {
		t.Fatalf("expected structured event attribute, got %q", got)
	}
}
