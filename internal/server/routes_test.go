package server

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"testing"
)

type healthDatabase struct{ health map[string]string }

func (db healthDatabase) Health() map[string]string { return db.health }
func (db healthDatabase) Close() error              { return nil }
func (db healthDatabase) DB() *gorm.DB              { return nil }

func TestHealthHandlerReportsDatabaseReadiness(t *testing.T) {
	for _, tc := range []struct {
		name   string
		health map[string]string
		status int
	}{
		{"connected", map[string]string{"status": "up"}, http.StatusOK},
		{"disconnected", map[string]string{"status": "down", "error": "db down"}, http.StatusServiceUnavailable},
		{"unknown", map[string]string{}, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &Server{db: healthDatabase{health: tc.health}}
			r := gin.New()
			r.GET("/health", s.healthHandler)
			response := httptest.NewRecorder()
			r.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, tc.status, response.Body.String())
			}
		})
	}
}

func TestHelloWorldHandler(t *testing.T) {
	s := &Server{}
	r := gin.New()
	r.GET("/", s.HelloWorldHandler)
	// Create a test HTTP request
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	// Serve the HTTP request
	r.ServeHTTP(rr, req)
	// Check the status code
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
	// Check the response body
	expected := "{\"message\":\"Hello World\"}"
	if rr.Body.String() != expected {
		t.Errorf("Handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}
