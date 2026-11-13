package seo

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type fakeRepository struct {
	response *IndexResponse
	err      error
	at       time.Time
}

func (r *fakeRepository) PublicIndex(_ context.Context, at time.Time) (*IndexResponse, error) {
	r.at = at
	return r.response, r.err
}

func TestServiceUsesOneUTCGenerationTime(t *testing.T) {
	want := time.Date(2026, time.July, 19, 4, 30, 0, 0, time.UTC)
	repository := &fakeRepository{response: &IndexResponse{Products: []IndexItem{}, Categories: []IndexItem{}, Collections: []IndexItem{}, Drops: []IndexItem{}}}
	service := NewService(repository)
	service.now = func() time.Time { return want }

	response, err := service.Index(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !repository.at.Equal(want) || !response.GeneratedAt.IsZero() {
		t.Fatalf("expected repository timestamp %s and unchanged response, got at=%s response=%s", want, repository.at, response.GeneratedAt)
	}
}

func TestHandlerReturnsPublicIndex(t *testing.T) {
	gin.SetMode(gin.TestMode)
	modified := time.Date(2026, time.July, 18, 0, 0, 0, 0, time.UTC)
	repository := &fakeRepository{response: &IndexResponse{GeneratedAt: modified, Products: []IndexItem{{Slug: "dhaka-tee", LastModified: modified}}, Categories: []IndexItem{}, Collections: []IndexItem{}, Drops: []IndexItem{}}}
	handler := &Handler{service: NewService(repository)}
	router := gin.New()
	router.GET("/seo/index", handler.Index)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/seo/index", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var response IndexResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Products) != 1 || response.Products[0].Slug != "dhaka-tee" {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestHandlerHidesRepositoryErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := &Handler{service: NewService(&fakeRepository{err: errors.New("database detail")})}
	router := gin.New()
	router.GET("/seo/index", handler.Index)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/seo/index", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}
	if recorder.Body.String() != "{\"error\":\"could not build public SEO index\"}" {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}
