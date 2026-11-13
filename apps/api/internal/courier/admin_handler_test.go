package courier

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeAdminReader struct {
	filter  AdminListFilter
	summary *AdminSummary
	detail  *AdminDetail
	list    *AdminList
}

func TestAdminDeliveriesReturnsEmptyArrayInsteadOfNull(t *testing.T) {
	gin.SetMode(gin.TestMode)
	reader := &fakeAdminReader{list: &AdminList{Page: 1, Limit: 20}}
	handler := NewHandler(&Service{adminReader: reader}, "", "")
	router := gin.New()
	router.GET("/deliveries", handler.AdminDeliveries)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/deliveries", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if string(response.Data) != "[]" {
		t.Fatalf("expected data to be [], got %s", response.Data)
	}
}

func (f *fakeAdminReader) SummaryByOrder(context.Context, string) (*AdminSummary, error) {
	return f.summary, nil
}
func (f *fakeAdminReader) DetailByID(context.Context, string) (*AdminDetail, error) {
	return f.detail, nil
}
func (f *fakeAdminReader) List(_ context.Context, filter AdminListFilter) (*AdminList, error) {
	f.filter = filter
	return f.list, nil
}

func TestAdminDeliveriesParsesFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	reader := &fakeAdminReader{list: &AdminList{Data: []AdminListItem{}, Page: 2, Limit: 25}}
	handler := NewHandler(&Service{adminReader: reader}, "", "")
	router := gin.New()
	router.GET("/deliveries", handler.AdminDeliveries)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/deliveries?search=TM-1&booking_state=unknown&provider_status=order.on-hold&reconciliation_required=true&page=2&limit=25", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if reader.filter.Search != "TM-1" || reader.filter.BookingState != "unknown" || reader.filter.ProviderStatus != "order.on-hold" || reader.filter.Page != 2 || reader.filter.Limit != 25 {
		t.Fatalf("unexpected filter: %#v", reader.filter)
	}
	if reader.filter.ReconciliationRequired == nil || !*reader.filter.ReconciliationRequired {
		t.Fatalf("expected reconciliation filter true: %#v", reader.filter)
	}
}

func TestAdminDeliveriesRejectsInvalidReconciliationFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(&Service{adminReader: &fakeAdminReader{}}, "", "")
	router := gin.New()
	router.GET("/deliveries", handler.AdminDeliveries)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/deliveries?reconciliation_required=maybe", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
	}
}
