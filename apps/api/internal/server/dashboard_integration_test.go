package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"trendmerch-api/internal/admin"
	"trendmerch-api/internal/dashboard"
)

func TestAdminDashboardUsesLedgerAndPermissionAwareQueues(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	gin.SetMode(gin.TestMode)
	db := startServerIntegrationDatabase(t)
	userID := "01980b53-aeaa-7000-8000-000000000081"
	confirmedOrderID := "01980b53-aeaa-7000-8000-000000000082"
	pendingOrderID := "01980b53-aeaa-7000-8000-000000000083"
	now := time.Now().UTC()

	if err := db.Exec("INSERT INTO users(id,name,email,password_hash,role,status) VALUES (?,'Dashboard Admin','dashboard@example.com','test','admin','active')", userID).Error; err != nil {
		t.Fatal(err)
	}
	for _, permission := range []string{
		admin.PermissionDashboardFinanceView,
		admin.PermissionOrdersManage,
		admin.PermissionPaymentsManage,
		admin.PermissionRefundsManage,
		admin.PermissionCatalogManage,
		admin.PermissionInventoryAdjust,
		admin.PermissionDropsManage,
		admin.PermissionDropsFinalize,
		admin.PermissionDropsProductionManage,
		admin.PermissionSupportManage,
	} {
		if err := db.Exec("INSERT INTO admin_permissions(user_id,permission) VALUES (?,?)", userID, permission).Error; err != nil {
			t.Fatal(err)
		}
	}
	orderSQL := `INSERT INTO orders(
		id,order_number,customer_name,customer_phone_raw,customer_phone_normalized,
		delivery_address,order_type,subtotal,total,amount_due,payment_plan,
		payment_status,order_status,delivery_status,confirmed_at,created_at,updated_at
	) VALUES (?,?,?,?,?,'Dhaka','ready_stock',10000,10000,0,'manual_full','paid',?,'not_ready',?, ?, ?)`
	if err := db.Exec(orderSQL, confirmedOrderID, "TM-DASH-1", "Confirmed Customer", "01700000000", "+8801700000000", "confirmed", now.Add(-time.Hour), now.Add(-2*time.Hour), now).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(orderSQL, pendingOrderID, "TM-DASH-2", "Pending Customer", "01800000000", "+8801800000000", "pending_confirmation", nil, now.Add(-3*time.Hour), now).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO payments(id,order_id,kind,amount,method,status,actor_type,idempotency_key,created_at,updated_at) VALUES
		('01980b53-aeaa-7000-8000-000000000084',?,'payment',6000,'bkash_manual','verified','admin','dash-payment',?,?),
		('01980b53-aeaa-7000-8000-000000000085',?,'refund',1000,'manual','completed','admin','dash-refund',?,?)`,
		confirmedOrderID, now.Add(-45*time.Minute), now,
		confirmedOrderID, now.Add(-30*time.Minute), now,
	).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO refund_obligations(id,order_id,source_type,source_id,amount,settled_amount,status,reason,created_at,updated_at)
		VALUES ('01980b53-aeaa-7000-8000-000000000086',?,'dashboard_test','01980b53-aeaa-7000-8000-000000000086',1500,0,'due','test',?,?)`,
		confirmedOrderID, now.Add(-20*time.Minute), now,
	).Error; err != nil {
		t.Fatal(err)
	}

	handler := dashboard.NewHandler(db)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Next()
	})
	router.GET("/dashboard", handler.Get)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/dashboard?range=24h", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("dashboard status=%d body=%s", response.Code, response.Body.String())
	}

	var body struct {
		Performance struct {
			ConfirmedOrders struct {
				Current int64 `json:"current"`
			} `json:"confirmed_orders"`
			Financial struct {
				ConfirmedOrderValue struct {
					Current int64 `json:"current"`
				} `json:"confirmed_order_value"`
				NetSettledReceipts struct {
					Current int64 `json:"current"`
				} `json:"net_settled_receipts"`
				OutstandingRefundAmount int64 `json:"outstanding_refund_amount"`
			} `json:"financial"`
		} `json:"performance"`
		Queues []dashboard.QueueGroup `json:"queues"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Performance.ConfirmedOrders.Current != 1 ||
		body.Performance.Financial.ConfirmedOrderValue.Current != 10000 ||
		body.Performance.Financial.NetSettledReceipts.Current != 5000 ||
		body.Performance.Financial.OutstandingRefundAmount != 1500 {
		t.Fatalf("unexpected performance snapshot: %#v", body.Performance)
	}
	foundPending := false
	for _, group := range body.Queues {
		for _, item := range group.Items {
			if item.Key == "pending_confirmation" && item.Count == 1 {
				foundPending = true
			}
		}
	}
	if !foundPending {
		t.Fatalf("expected pending confirmation queue: %#v", body.Queues)
	}

	if err := db.Exec("DELETE FROM admin_permissions WHERE user_id=? AND permission=?", userID, admin.PermissionDashboardFinanceView).Error; err != nil {
		t.Fatal(err)
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/dashboard?range=24h", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("non-finance dashboard status=%d body=%s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), `"financial"`) ||
		strings.Contains(response.Body.String(), `"confirmed_order_value"`) ||
		strings.Contains(response.Body.String(), `"net_settled_receipts"`) {
		t.Fatalf("non-finance dashboard leaked monetary fields: %s", response.Body.String())
	}

	if err := db.Exec("ALTER TABLE support_requests RENAME TO support_requests_unavailable").Error; err != nil {
		t.Fatal(err)
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/dashboard?range=24h", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("partial dashboard status=%d body=%s", response.Code, response.Body.String())
	}
	var partial struct {
		Queues []dashboard.QueueGroup `json:"queues"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &partial); err != nil {
		t.Fatal(err)
	}
	foundUnavailable := false
	for _, group := range partial.Queues {
		if group.Key == "customers_support" && group.Status == "unavailable" {
			foundUnavailable = true
		}
	}
	if !foundUnavailable {
		t.Fatalf("expected unavailable support group without losing snapshot: %#v", partial.Queues)
	}
}
