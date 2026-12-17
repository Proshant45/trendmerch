package orders

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/inventory"
)

func TestWriteErrorMapsInsufficientStockToConflict(t *testing.T) {
	for _, err := range []error{ErrInsufficientStock, inventory.ErrInsufficientAvailable} {
		t.Run(err.Error(), func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)

			(&Handler{}).writeError(ctx, err)

			if recorder.Code != http.StatusConflict {
				t.Fatalf("expected status 409, got %d: %s", recorder.Code, recorder.Body.String())
			}
			var body map[string]string
			if decodeErr := json.Unmarshal(recorder.Body.Bytes(), &body); decodeErr != nil {
				t.Fatalf("decode response: %v", decodeErr)
			}
			if body["error"] != err.Error() {
				t.Fatalf("expected error %q, got %q", err.Error(), body["error"])
			}
		})
	}
}

func TestCreateOrderHandlerReturnsCreated(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	handler := NewHandler(testNewService(repo, cr, dr))
	router := gin.New()
	router.POST("/orders", handler.CreateOrder)

	body := `{
		"customer_name": "Proshanta",
		"customer_phone_raw": "01712345678",
		"delivery_address": "Dhaka, Bangladesh",
		"delivery_zone": "inside_dhaka",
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

func TestCreateReadyStockCheckoutHandlerReturnsCustomerConfirmation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	handler := NewHandler(testNewService(repo, cr, dr))
	router := gin.New()
	router.POST("/checkout/ready-stock", func(c *gin.Context) {
		c.Set("user_id", "cust-1")
		c.Next()
	}, handler.CreateReadyStockCheckout)

	body := `{
		"delivery_address": "Dhaka, Bangladesh",
		"district": "Dhaka",
		"delivery_zone": "inside_dhaka",
		"items": [
			{"variant_id": "var-1", "quantity": 1}
		]
	}`

	req := httptest.NewRequest(http.MethodPost, "/checkout/ready-stock", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp ReadyStockCheckoutConfirmationResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Total != 8500 || resp.PaymentStatus != PaymentStatusUnpaid || resp.DeliveryAddress == "" {
		t.Fatalf("unexpected checkout confirmation: %+v", resp)
	}
}

func TestListMyOrdersHandlerReturnsOrders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)
	_, err := svc.CreateReadyStockCheckout(context.Background(), "cust-1", CreateReadyStockCheckoutRequest{
		DeliveryAddress: "Dhaka, Bangladesh",
		District:        "Dhaka",
		DeliveryZone:    DeliveryZoneInsideDhaka,
		Items: []ReadyStockCheckoutItemRequest{
			{VariantID: "var-1", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected checkout error: %v", err)
	}
	for _, order := range repo.orders {
		order.NotesAdmin = "internal fraud review"
		order.SourceRef = "internal-campaign-reference"
	}

	handler := NewHandler(svc)
	router := gin.New()
	router.GET("/customer/me/orders", func(c *gin.Context) {
		c.Set("user_id", "cust-1")
		c.Next()
	}, handler.ListMyOrders)

	req := httptest.NewRequest(http.MethodGet, "/customer/me/orders", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp CustomerOrderListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("expected 1 order, got %d", len(resp.Data))
	}
	for _, internalField := range []string{"notes_admin", "source_ref", "customer_phone_raw"} {
		if strings.Contains(rec.Body.String(), `"`+internalField+`"`) {
			t.Fatalf("customer order history exposed internal field %q: %s", internalField, rec.Body.String())
		}
	}
}

func TestGuestViewRequiresScopedUnexpiredCheckoutToken(t *testing.T) {
	cr := newFakeCatalogReader()
	cr.addProduct("prod-1", "Test", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)
	h := NewHandler(testNewService(newFakeRepository(), cr, newFakeDropReader()))
	manager, err := auth.NewJWTManager("guest-test-only", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	h.SetGuestOrderTokens(manager)
	router := gin.New()
	router.POST("/checkout", h.CreateReadyStockCheckout)
	router.GET("/view/:id", h.GetGuestOrder)
	body := `{"customer_phone_raw":"01712345678","delivery_address":"Sample road","district":"Dhaka","delivery_zone":"inside_dhaka","items":[{"variant_id":"var-1","quantity":1}]}`
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("POST", "/checkout", strings.NewReader(body)))
	var result ReadyStockCheckoutConfirmationResponse
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result.ViewToken == "" {
		t.Fatal("missing guest credential")
	}
	expired, _ := manager.GenerateFor(auth.Principal{Type: guestOrderView, UserID: result.OrderID}, -time.Minute)
	other, _ := manager.Generate(auth.Principal{Type: guestOrderView, UserID: "other-order"})
	customer, _ := manager.Generate(auth.Principal{Type: auth.PrincipalTypeCustomer, UserID: result.OrderID})
	for name, token := range map[string]string{"missing": "", "invalid": "bad", "wrong order": other, "expired": expired, "wrong type": customer, "valid": result.ViewToken} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/view/"+result.OrderID, nil)
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if name == "valid" {
				if rec.Code != 200 || strings.Contains(rec.Body.String(), "Sample road") || !strings.Contains(rec.Body.String(), result.OrderID) {
					t.Fatal("guest order inaccessible")
				}
			} else if rec.Code != 404 || strings.Contains(rec.Body.String(), "Sample road") {
				t.Fatalf("unexpected response status %d", rec.Code)
			}
		})
	}
}
