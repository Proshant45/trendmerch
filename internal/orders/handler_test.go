package orders

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreateOrderHandlerReturnsCreated(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	handler := NewHandler(NewService(repo, cr, dr))
	router := gin.New()
	router.POST("/orders", handler.CreateOrder)

	body := `{
		"customer_name": "Proshanta",
		"customer_phone_raw": "01712345678",
		"delivery_address": "Dhaka, Bangladesh",
		"order_type": "ready_stock",
		"payment_plan": "cod_only",
		"items": [
			{
				"product_id": "prod-1",
				"variant_id": "var-1",
				"quantity": 1
			}
		]
	}`

	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp OrderResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.CustomerPhoneNormalized != "+8801712345678" {
		t.Errorf("expected normalized phone +8801712345678, got %s", resp.CustomerPhoneNormalized)
	}
}

func TestUpdateOrderStatusHandlerReturnsBadRequestForInvalidTransition(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := NewService(repo, cr, dr)
	handler := NewHandler(svc)
	router := gin.New()
	router.PUT("/orders/:id/status", handler.UpdateOrderStatus)

	created, _ := svc.CreateOrder(t.Context(), CreateOrderRequest{
		CustomerName:     "Ahmed",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		OrderType:        "ready_stock",
		PaymentPlan:      "cod_only",
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 1},
		},
	})

	// Transition from pending to completed is invalid (must go pending -> confirmed first)
	body := `{"status":"completed"}`
	req := httptest.NewRequest(http.MethodPut, "/orders/"+created.ID+"/status", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d: %s", rec.Code, rec.Body.String())
	}
}
