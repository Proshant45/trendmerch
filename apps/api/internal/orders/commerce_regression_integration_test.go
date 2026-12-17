package orders

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/documents"
)

func TestCheckoutBalancesAndFulfillment(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("requires PostgreSQL")
	}
	db := startMigratedOrdersDatabase(t)
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	actor := LifecycleActor{Type: "admin", ID: newLifecycleID()}
	product, variant, category, cust := newLifecycleID(), newLifecycleID(), newLifecycleID(), newLifecycleID()
	must(db.Exec("INSERT INTO categories (id,name,slug) VALUES (?, 'Test','test')", category).Error)
	must(db.Exec("INSERT INTO products (id,category_id,name,slug,base_price,status,selling_mode) VALUES (?,?,'Review','review',55000,'active','ready_stock')", product, category).Error)
	must(db.Exec("INSERT INTO product_variants (id,product_id,sku,combination_key) VALUES (?,?,'REVIEW','default')", variant, product).Error)
	must(db.Exec("INSERT INTO inventory_balances (variant_id,location_id,on_hand_quantity,reserved_quantity) SELECT ?,id,10,0 FROM inventory_locations", variant).Error)
	must(db.Exec("INSERT INTO customers (id,name,phone_raw,phone_normalized,email) VALUES (?,'Test','01712345678','+8801712345678','test@example.com')", cust).Error)
	must(db.Exec("INSERT INTO coupons (id,code,discount_type,value) VALUES (?,'SAVE','fixed',10000)", newLifecycleID()).Error)
	svc := NewReadyStockCheckout(db, NewCatalogProductReader(catalog.NewRepository(db)), integrationCustomerReader{CustomerInfo{ID: cust, Name: "Test", PhoneRaw: "01712345678", PhoneNormalized: "+8801712345678"}})
	life := NewReadyStockLifecycle(db)
	orderService := NewService(NewRepository(db), nil, nil, nil, NewPostgresTransactionRunner(db))
	returns := NewReadyStockReturns(db)
	handler := NewCompleteReadyStockHandler(orderService, life, nil, returns)
	router := gin.New()
	router.GET("/admin/orders/:id/returns", handler.ListReturns)
	router.POST("/customer/me/orders/:id/cancel", func(c *gin.Context) { c.Set("user_id", cust) }, handler.CancelMyOrder)
	fin := NewReadyStockFinancial(db)
	create := func(k string) string {
		r, e := svc.Create(ctx, cust, k, CreateReadyStockCheckoutRequest{DeliveryZone: DeliveryZoneInsideDhaka, DeliveryAddress: "Test road", District: "Dhaka", CouponCode: "SAVE", Items: []ReadyStockCheckoutItemRequest{{VariantID: variant, Quantity: 1}}})
		must(e)
		return r.OrderID
	}
	id := create("a")
	a, e := life.Confirm(ctx, id, "confirm", actor)
	must(e)
	if a.Discount != 0 || a.CouponDiscount != 10000 || a.Total != 53000 || a.Subtotal+a.DeliveryCharge-a.Discount-a.CouponDiscount != a.Total {
		t.Fatal("coupon must be applied exactly once")
	}
	assertCannotCancel := func(stage string) {
		t.Helper()
		if _, err := life.Cancel(ctx, id, stage, "cancel-"+stage, actor); !errors.Is(err, ErrAlreadyDispatched) {
			t.Fatalf("cancel while %s: %v", stage, err)
		}
		var onHand, reserved int
		must(db.Raw("SELECT on_hand_quantity,reserved_quantity FROM inventory_balances WHERE variant_id=?", variant).Row().Scan(&onHand, &reserved))
		if onHand != 9 || reserved != 0 {
			t.Fatalf("rejected cancellation changed stock: %d/%d", onHand, reserved)
		}
		var credits int64
		must(db.Table("financial_documents").Where("order_id=? AND document_type='credit_note'", id).Count(&credits).Error)
		if credits != 0 {
			t.Fatal("rejected cancellation issued credit")
		}
	}
	_, e = life.Dispatch(ctx, id, "dispatch", actor)
	must(e)
	assertCannotCancel("dispatched")
	_, e = life.FailDelivery(ctx, id, "failed", "recipient absent", actor)
	must(e)
	assertCannotCancel("failed")
	_, e = life.RetryDelivery(ctx, id, "retry", actor)
	must(e)
	_, e = life.Deliver(ctx, id, "deliver", actor)
	must(e)
	assertCannotCancel("delivered")
	// A failed parcel can go back to inventory instead of being retried.
	failed := create("return-failed")
	confirmed, err := life.Confirm(ctx, failed, "confirm-failed", actor)
	must(err)
	_, err = life.Dispatch(ctx, failed, "dispatch-failed", actor)
	must(err)
	_, err = life.FailDelivery(ctx, failed, "failed-return", "refused", actor)
	must(err)
	requested, err := returns.Request(ctx, failed, "request-return", RequestReturnCommand{Reason: "refused", Items: []ReturnItemCommand{{OrderItemID: confirmed.Items[0].ID, Quantity: 1}}}, actor)
	must(err)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/orders/"+failed+"/returns", nil))
	var listing struct{ Data []ReturnRecord }
	must(json.Unmarshal(rec.Body.Bytes(), &listing))
	if rec.Code != http.StatusOK || len(listing.Data) != 1 || listing.Data[0].ID != requested.ID || len(listing.Data[0].Items) != 1 {
		t.Fatal("failed return recovery")
	}
	_, err = returns.Inspect(ctx, requested.ID, "inspect-failed-return", InspectReturnCommand{Items: []ReturnDispositionCommand{{ReturnItemID: listing.Data[0].Items[0].ID, Disposition: "sellable"}}}, actor)
	must(err)
	id = create("b")
	must(db.Exec("UPDATE orders SET payment_plan='full_prepaid' WHERE id=?", id).Error)
	_, e = fin.RecordPayment(ctx, id, "paid", PaymentCommand{Amount: a.Total, Method: "bkash_manual", ExternalReference: "REF10001"}, actor)
	must(e)
	_, e = life.Cancel(ctx, id, "stock unavailable", "cancel2", actor)
	must(e)
	r, e := fin.RecordRefund(ctx, id, "refund", RefundCommand{Amount: a.Total, Reason: "unavailable", Policy: "cancellation"}, actor)
	must(e)
	if r.AmountDue != 0 {
		t.Fatal("refunded cancellation has amount due")
	}
	assertRefundBalance(t, db, id)
	id = create("c")
	must(db.Exec("UPDATE orders SET payment_plan='full_prepaid', created_at=now()-interval '25 hours' WHERE id=?", id).Error)
	cutoff := time.Now().Add(-24 * time.Hour)
	repo := SQLRepository{db: db}
	var selected []string
	must(repo.expirableOrders(ctx, cutoff).Pluck("id", &selected).Error)
	if len(selected) != 1 || selected[0] != id {
		t.Fatal("missing expiry candidate")
	}
	_, e = fin.RecordPayment(ctx, id, "paid2", PaymentCommand{Amount: a.Total, Method: "bkash_manual", ExternalReference: "REF10002"}, actor)
	must(e)
	changed, err := expireCandidate(ctx, db, selected[0], cutoff)
	must(err)
	if changed {
		t.Fatal("payment received after expiry scan was ignored")
	}
	waiting, unpaid := create("waiting"), create("unpaid")
	must(db.Exec("UPDATE orders SET created_at=now()-interval '25 hours' WHERE id in (?,?)", waiting, unpaid).Error)
	must(db.Exec("UPDATE orders SET payment_status='pending_verification' WHERE id=?", waiting).Error)
	expired, e := ExpirePendingReadyStock(ctx, db, time.Now().Add(-24*time.Hour))
	must(e)
	if expired != 1 {
		t.Fatalf("expired %d, expected only unpaid", expired)
	}
	var state string
	must(db.Table("orders").Select("order_status").Where("id=?", unpaid).Scan(&state).Error)
	if state != OrderStatusCancelled {
		t.Fatal("unpaid order did not expire")
	}
	var o Order
	must(db.First(&o, "id=?", id).Error)
	var n int64
	must(db.Table("financial_documents").Where("order_id=? AND document_type='credit_note'", id).Count(&n).Error)
	if o.OrderStatus != OrderStatusPendingConfirmation || o.PaymentStatus != PaymentStatusPaid || n != 0 {
		t.Fatal("paid checkout expired")
	}
	id = create("invoice")
	_, err = documents.NewService(db).IssueInvoice(ctx, id, "locked-invoice", documents.Actor{Type: actor.Type, ID: actor.ID})
	must(err)
	if _, err := orderService.UpdateOrder(ctx, id, UpdateOrderRequest{Discount: intPtr(500)}); !errors.Is(err, ErrOrderNotModifiable) {
		t.Fatalf("repriced issued invoice: %v", err)
	}
	id = create("note")
	must(db.Exec("UPDATE orders SET payment_plan='full_prepaid' WHERE id=?", id).Error)
	_, e = fin.RecordPayment(ctx, id, "payment-note", PaymentCommand{Amount: a.Total, Method: "bkash_manual", ExternalReference: "REF10003"}, actor)
	must(e)
	note := "Only changing notes"
	r, e = orderService.UpdateOrder(ctx, id, UpdateOrderRequest{NotesAdmin: &note})
	must(e)
	if r.PaymentStatus != PaymentStatusPaid || r.AmountDue != 0 || r.Total != 53000 || r.CouponDiscount != 10000 || r.NotesAdmin != note {
		t.Fatal("notes edit changed paid balance or lost notes")
	}
	// A stale payment status cannot authorize repricing over a verified payment.
	must(db.Exec("UPDATE orders SET payment_status='unpaid' WHERE id=?", id).Error)
	if _, err := orderService.UpdateOrder(ctx, id, UpdateOrderRequest{Discount: intPtr(500)}); !errors.Is(err, ErrOrderNotModifiable) {
		t.Fatalf("repriced paid order: %v", err)
	}
	readyPreorder := func(key string, advance int) string {
		id := create(key)
		must(db.Exec("UPDATE orders SET order_type='preorder', order_status='ready_to_ship', delivery_status='ready_for_shipment', payment_plan='advance_then_cod',advance_required=? WHERE id=?", advance, id).Error)
		must(db.Exec("UPDATE order_items SET fulfillment_type='preorder' WHERE order_id=?", id).Error)
		must(db.Exec("INSERT INTO deliveries(id,order_id,status) VALUES (?,?,'ready')", newLifecycleID(), id).Error)
		return id
	}
	id = readyPreorder("prepaid-preorder", a.Total)
	_, e = fin.RecordPayment(ctx, id, "full-advance", PaymentCommand{Amount: a.Total, Method: "bkash_manual", ExternalReference: "REF10007"}, actor)
	must(e)
	_, e = life.Dispatch(ctx, id, "dispatch2", actor)
	must(e)
	_, e = life.FailDelivery(ctx, id, "failed2", "unavailable", actor)
	must(e)
	_, e = life.RetryDelivery(ctx, id, "retry2", actor)
	must(e)
	r, e = life.Deliver(ctx, id, "deliver2", actor)
	must(e)
	if r.OrderStatus != OrderStatusCompleted || r.DeliveryStatus != DeliveryStatusDelivered {
		t.Fatal("paid preorder did not complete")
	}

	// An advance plus COD preorder settles only when the courier pays out.
	id = readyPreorder("preorder-cod", 20000)
	_, e = fin.RecordPayment(ctx, id, "small-advance", PaymentCommand{Amount: 10000, Method: "bkash_manual", ExternalReference: "REF10008"}, actor)
	must(e)
	if _, err := life.Dispatch(ctx, id, "short-advance", actor); !errors.Is(err, ErrPaymentNotSettled) {
		t.Fatalf("insufficient advance: %v", err)
	}
	_, e = fin.RecordPayment(ctx, id, "advance", PaymentCommand{Amount: 10000, Method: "bkash_manual", ExternalReference: "REF10004"}, actor)
	must(e)
	_, e = life.Dispatch(ctx, id, "dispatch-cod", actor)
	must(e)
	_, e = life.Deliver(ctx, id, "deliver-cod", actor)
	must(e)
	r, e = fin.RecordCODCollection(ctx, id, "collect-cod", CODCollectionCommand{Amount: 33000, ExternalReference: "REF10005"}, actor)
	must(e)
	if r.OrderStatus != OrderStatusShipped || r.PaymentStatus != PaymentStatusCODPayoutPending {
		t.Fatal("preorder completed before payout")
	}
	r, e = fin.RecordCourierPayout(ctx, id, "payout-cod", CourierPayoutCommand{ExternalReference: "REF10006"}, actor)
	must(e)
	if r.OrderStatus != OrderStatusCompleted || r.PaymentStatus != PaymentStatusCODReceived {
		t.Fatal("preorder did not complete on payout")
	}

	dropID := newLifecycleID()
	must(db.Exec("INSERT INTO drops (id,code,name,slug,status,starts_at,closes_at,active_terms_version) VALUES (?,'D','Drop','drop','live',now(),now()+interval '1 day',1)", dropID).Error)
	must(db.Exec("UPDATE orders SET order_type='preorder' WHERE id=?", waiting).Error)
	must(db.Exec("UPDATE order_items SET fulfillment_type='preorder', drop_id=? WHERE order_id=?", dropID, waiting).Error)
	for _, key := range []string{"request", "request", "request-again"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/customer/me/orders/"+waiting+"/cancel", strings.NewReader(`{"reason":"customer_request"}`))
		req.Header.Set("Idempotency-Key", key)
		router.ServeHTTP(rec, req)
		var result CustomerOrderDetailResponse
		must(json.Unmarshal(rec.Body.Bytes(), &result))
		if rec.Code != http.StatusAccepted || !result.CancellationPending || result.OrderStatus != OrderStatusPendingConfirmation {
			t.Fatal("expected a deferred cancellation")
		}
	}
	must(db.Table("preorder_cancellation_requests").Where("order_id=?", waiting).Count(&n).Error)
	if n != 1 {
		t.Fatalf("expected one cancellation request, got %d", n)
	}
	must(db.Table("outbox_events").Where("aggregate_id=? AND event_type='PreorderCancellationRequested'", waiting).Count(&n).Error)
	if n != 1 {
		t.Fatalf("expected one cancellation notification, got %d", n)
	}
}

func assertRefundBalance(t *testing.T, db *gorm.DB, id string) {
	t.Helper()
	var doc documents.Document
	if err := db.Where("order_id=? AND document_type='refund_receipt'", id).First(&doc).Error; err != nil {
		t.Fatal(err)
	}
	var snap documents.PaymentSnapshot
	if err := json.Unmarshal(doc.Snapshot, &snap); err != nil || snap.RemainingBalance != 0 {
		t.Fatalf("refund balance %d: %v", snap.RemainingBalance, err)
	}
	for _, render := range []func(*documents.Document) ([]byte, error){documents.RenderHTML, documents.RenderPDF} {
		data, err := render(&doc)
		if err != nil || !bytes.Contains(data, []byte("BDT 0.00")) {
			t.Fatalf("incorrect refund receipt: %v", err)
		}
	}
}
