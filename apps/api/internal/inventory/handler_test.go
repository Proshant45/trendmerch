package inventory

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestReadHandlerHidesDatabaseErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(nil, NewReadService(&fakeReadRepository{err: errors.New("private SQL failure")}))
	r := gin.New()
	r.GET("/variants", h.Variants)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/variants", nil))
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "private") {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
