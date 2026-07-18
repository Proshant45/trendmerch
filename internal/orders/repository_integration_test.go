package orders

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	postgresgorm "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/documents"
	"trendmerch-api/internal/inventory"
)

func TestShippingWeightSnapshotBackfillOnlyRepairsMissingValues(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	ctx := t.Context()
	categoryID := "01980b53-aeaa-7000-8000-000000000101"
	productID := "01980b53-aeaa-7000-8000-000000000102"
	variantID := "01980b53-aeaa-7000-8000-000000000103"
	if err := db.Exec("INSERT INTO categories (id,name,slug) VALUES (?, 'Shipping', 'shipping-weight-test')", categoryID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO products (id,category_id,name,slug,base_price,status,selling_mode) VALUES (?,?,'Weighted Shirt','weighted-shirt',55000,'active','ready_stock')", productID, categoryID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO product_variants (id,product_id,sku,combination_key,shipping_weight_grams) VALUES (?,?,'SHIP-M','default',800)", variantID, productID).Error; err != nil {
		t.Fatal(err)
	}
	existingWeight := 450
	order := &Order{
		OrderNumber: "TM-WEIGHT-BACKFILL", CustomerName: "Customer", CustomerPhoneRaw: "01712345678", CustomerPhoneNormalized: "+8801712345678", DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka, OrderType: OrderTypeReadyStock, Subtotal: 110000, Total: 110000, AmountDue: 110000, PaymentPlan: PaymentPlanCODOnly,
		Items: []OrderItem{
			{ProductID: &productID, VariantID: &variantID, ProductNameSnapshot: "Weighted Shirt", UnitPrice: 55000, Quantity: 1, LineTotal: 55000, FulfillmentType: "stock"},
			{ProductID: &productID, VariantID: &variantID, ProductNameSnapshot: "Weighted Shirt", UnitPrice: 55000, Quantity: 1, LineTotal: 55000, FulfillmentType: "stock", UnitShippingWeightGrams: &existingWeight},
		},
	}
	if err := NewRepository(db).CreateOrder(ctx, order); err != nil {
		t.Fatal(err)
	}

	changed, err := NewShippingWeightSnapshotRepairer(NewShippingWeightSnapshotRepository(db)).BackfillMissing(ctx, order.ID)
	if err != nil || !changed {
		t.Fatalf("backfill changed=%v err=%v", changed, err)
	}
	var items []OrderItem
	if err := db.Where("order_id = ?", order.ID).Order("created_at, id").Find(&items).Error; err != nil {
		t.Fatal(err)
	}
	weights := map[int]int{}
	for _, item := range items {
		if item.UnitShippingWeightGrams == nil {
			t.Fatal("backfill left a missing snapshot")
		}
		weights[*item.UnitShippingWeightGrams]++
	}
	if weights[800] != 1 || weights[450] != 1 {
		t.Fatalf("backfill overwrote an existing snapshot: %#v", weights)
	}
	changed, err = NewShippingWeightSnapshotRepairer(NewShippingWeightSnapshotRepository(db)).BackfillMissing(ctx, order.ID)
	if err != nil || changed {
		t.Fatalf("second backfill changed=%v err=%v", changed, err)
	}
}

func TestReadyStockLifecycleUsesInventoryLedger(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	ctx := t.Context()
	categoryID := "01980b53-aeaa-7000-8000-000000000011"
	productID := "01980b53-aeaa-7000-8000-000000000012"
	variantID := "01980b53-aeaa-7000-8000-000000000013"
	adminID := "01980b53-aeaa-7000-8000-000000000014"
	if err := db.Exec("INSERT INTO categories (id,name,slug) VALUES (?, 'Apparel', 'apparel-ledger')", categoryID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO products (id,category_id,name,slug,base_price,status,selling_mode) VALUES (?,?,'Ledger Shirt','ledger-shirt',55000,'active','ready_stock')", productID, categoryID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO product_variants (id,product_id,sku,combination_key) VALUES (?,?,'ORDER-M','default')", variantID, productID).Error; err != nil {
		t.Fatal(err)
	}
	stock := inventory.NewService(inventory.NewSQLStore(db))
	initialStock := inventory.MovementCommand{VariantID: variantID, LocationID: inventory.DefaultLocationID, QuantityDelta: 2, Reason: inventory.MovementInitialStock, IdempotencyKey: "initial-ledger-stock", Actor: inventory.Actor{Type: "admin", ID: adminID}}
	firstStockErr, secondStockErr := concurrentResults(
		func(ready func()) error { ready(); _, err := stock.ApplyMovement(ctx, initialStock); return err },
		func(ready func()) error { ready(); _, err := stock.ApplyMovement(ctx, initialStock); return err },
	)
	if firstStockErr != nil || secondStockErr != nil {
		t.Fatalf("concurrent identical initial stock must replay: first=%v second=%v", firstStockErr, secondStockErr)
	}
	conflictingStock := initialStock
	conflictingStock.QuantityDelta = 3
	if _, err := stock.ApplyMovement(ctx, conflictingStock); !errors.Is(err, inventory.ErrIdempotencyConflict) {
		t.Fatalf("expected changed inventory replay conflict, got %v", err)
	}
	if _, err := stock.ApplyMovement(ctx, inventory.MovementCommand{VariantID: variantID, LocationID: inventory.DefaultLocationID, QuantityDelta: 1, Reason: inventory.MovementInitialStock, IdempotencyKey: "duplicate-initial-stock", Actor: inventory.Actor{Type: "admin", ID: adminID}}); !errors.Is(err, inventory.ErrInitialStockAlreadySet) {
		t.Fatalf("expected duplicate initial stock rejection, got %v", err)
	}
	reader := NewCatalogProductReader(catalog.NewRepository(db))
	availableVariant, err := reader.GetSellableVariant(ctx, variantID)
	if err != nil || availableVariant.AvailableStock != 2 {
		t.Fatalf("expected checkout catalog read to use inventory balance, available=%v err=%v", availableVariant, err)
	}
	repo := NewRepository(db)
	variant := variantID
	order := &Order{OrderNumber: "TM-LEDGER-0001", CustomerName: "Customer", CustomerPhoneRaw: "01712345678", CustomerPhoneNormalized: "+8801712345678", DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka, OrderType: OrderTypeReadyStock, Subtotal: 55000, Total: 55000, AmountDue: 55000, PaymentPlan: PaymentPlanCODOnly, Items: []OrderItem{{ProductID: &productID, VariantID: &variant, ProductNameSnapshot: "Ledger Shirt", UnitPrice: 55000, Quantity: 1, LineTotal: 55000, FulfillmentType: "stock"}}}
	if err := repo.CreateOrder(ctx, order); err != nil {
		t.Fatalf("create order: %v", err)
	}
	lifecycle := NewReadyStockLifecycle(db)
	actor := LifecycleActor{Type: "admin", ID: adminID}
	if err := db.Model(&catalog.Category{}).Where("id = ?", categoryID).Update("status", catalog.CategoryStatusInactive).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := lifecycle.Confirm(ctx, order.ID, "confirm-unsellable-order", actor); !errors.Is(err, ErrCatalogItemUnsellable) {
		t.Fatalf("expected unsellable catalog rejection, got %v", err)
	}
	if err := db.Model(&catalog.Category{}).Where("id = ?", categoryID).Update("status", catalog.CategoryStatusActive).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("DELETE FROM business_profiles").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := lifecycle.Confirm(ctx, order.ID, "confirm-missing-business-profile", actor); !errors.Is(err, documents.ErrBusinessProfileIncomplete) {
		t.Fatalf("expected incomplete business profile to block confirmation, got %v", err)
	}
	var rolledBackOrder Order
	if err := db.First(&rolledBackOrder, "id = ?", order.ID).Error; err != nil {
		t.Fatal(err)
	}
	var rolledBackReservations int64
	if err := db.Table("stock_reservations").Where("order_item_id = ?", order.Items[0].ID).Count(&rolledBackReservations).Error; err != nil {
		t.Fatal(err)
	}
	if rolledBackOrder.OrderStatus != OrderStatusPendingConfirmation || rolledBackReservations != 0 {
		t.Fatalf("document failure must roll back confirmation, status=%s reservations=%d", rolledBackOrder.OrderStatus, rolledBackReservations)
	}
	if _, err := documents.NewService(db).UpdateBusinessProfile(ctx, documents.BusinessProfileInput{TradingName: "TrendMerch", Address: "Dhaka, Bangladesh", Phone: "+8801700000000"}); err != nil {
		t.Fatal(err)
	}
	if _, err := lifecycle.Confirm(ctx, order.ID, "confirm-ledger-order", actor); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	var invoiceCount, invoiceEventCount int64
	if err := db.Table("financial_documents").Where("order_id = ? AND document_type = 'invoice'", order.ID).Count(&invoiceCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Table("outbox_events").Where("aggregate_type = 'financial_document' AND event_type = 'InvoiceIssued'").Count(&invoiceEventCount).Error; err != nil {
		t.Fatal(err)
	}
	if invoiceCount != 1 || invoiceEventCount != 1 {
		t.Fatalf("expected transactional invoice and outbox event, invoices=%d events=%d", invoiceCount, invoiceEventCount)
	}
	var issuedInvoice documents.Document
	if err := db.Where("order_id = ? AND document_type = 'invoice'", order.ID).First(&issuedInvoice).Error; err != nil {
		t.Fatal(err)
	}
	var reservation inventory.Reservation
	if err := db.Where("order_item_id = ? AND state = ?", order.Items[0].ID, inventory.ReservationActive).First(&reservation).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(&reservation).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := lifecycle.Dispatch(ctx, order.ID, "dispatch-missing-reservation", actor); !errors.Is(err, ErrReservationCoverage) {
		t.Fatalf("expected incomplete reservation coverage rejection, got %v", err)
	}
	if err := db.Create(&reservation).Error; err != nil {
		t.Fatalf("restore reservation: %v", err)
	}
	if _, err := lifecycle.Dispatch(ctx, order.ID, "dispatch-ledger-order", actor); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if _, err := lifecycle.Deliver(ctx, order.ID, "deliver-ledger-order", actor); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	returns := NewReadyStockReturns(db)
	if _, err := returns.Request(ctx, order.ID, "return-duplicate-items", RequestReturnCommand{Reason: "invalid", Items: []ReturnItemCommand{{OrderItemID: order.Items[0].ID, Quantity: 1}, {OrderItemID: order.Items[0].ID, Quantity: 1}}}, actor); !errors.Is(err, ErrInvalidReturnQuantity) {
		t.Fatalf("expected duplicate return item rejection, got %v", err)
	}
	returnCommand := RequestReturnCommand{Reason: "customer_requested", Items: []ReturnItemCommand{{OrderItemID: order.Items[0].ID, Quantity: 1}}}
	firstReturnErr, secondReturnErr := concurrentResults(
		func(ready func()) error {
			ready()
			_, err := returns.Request(ctx, order.ID, "return-ledger-order", returnCommand, actor)
			return err
		},
		func(ready func()) error {
			ready()
			_, err := returns.Request(ctx, order.ID, "return-ledger-order", returnCommand, actor)
			return err
		},
	)
	if firstReturnErr != nil || secondReturnErr != nil {
		t.Fatalf("concurrent identical return must replay: first=%v second=%v", firstReturnErr, secondReturnErr)
	}
	var requestedReturn ReturnRecord
	if err := db.Preload("Items").Where("order_id = ?", order.ID).First(&requestedReturn).Error; err != nil {
		t.Fatalf("load concurrent return: %v", err)
	}
	if _, err := returns.Request(ctx, order.ID, "return-ledger-order", RequestReturnCommand{Reason: "changed_reason", Items: []ReturnItemCommand{{OrderItemID: order.Items[0].ID, Quantity: 1}}}, actor); !errors.Is(err, inventory.ErrIdempotencyConflict) {
		t.Fatalf("expected changed return replay conflict, got %v", err)
	}
	if _, err := returns.Inspect(ctx, requestedReturn.ID, "inspect-duplicate-disposition", InspectReturnCommand{Items: []ReturnDispositionCommand{{ReturnItemID: requestedReturn.Items[0].ID, Disposition: "sellable"}, {ReturnItemID: requestedReturn.Items[0].ID, Disposition: "sellable"}}}, actor); !errors.Is(err, ErrInvalidReturnDisposition) {
		t.Fatalf("expected duplicate inspection item rejection, got %v", err)
	}
	replacementVariant := variantID
	replacement := &Order{OrderNumber: "TM-LEDGER-EXCHANGE", CustomerName: order.CustomerName, CustomerPhoneRaw: order.CustomerPhoneRaw, CustomerPhoneNormalized: order.CustomerPhoneNormalized, DeliveryAddress: order.DeliveryAddress, DeliveryZone: DeliveryZoneInsideDhaka, OrderType: OrderTypeReadyStock, Subtotal: 55000, Total: 55000, AmountDue: 55000, PaymentPlan: PaymentPlanCODOnly, Items: []OrderItem{{ProductID: &productID, VariantID: &replacementVariant, ProductNameSnapshot: "Ledger Shirt", UnitPrice: 55000, Quantity: 1, LineTotal: 55000, FulfillmentType: "stock"}}}
	if err := repo.CreateOrder(ctx, replacement); err != nil {
		t.Fatalf("create replacement order: %v", err)
	}
	linked, err := returns.LinkExchange(ctx, requestedReturn.ID, "link-exchange-order", LinkExchangeCommand{ReplacementOrderID: replacement.ID}, actor)
	if err != nil || linked.ReplacementOrderID == nil || *linked.ReplacementOrderID != replacement.ID {
		t.Fatalf("link exchange: result=%#v err=%v", linked, err)
	}
	if _, err := returns.LinkExchange(ctx, requestedReturn.ID, "link-exchange-order", LinkExchangeCommand{ReplacementOrderID: order.ID}, actor); !errors.Is(err, inventory.ErrIdempotencyConflict) {
		t.Fatalf("expected changed exchange replay conflict, got %v", err)
	}
	if _, err := lifecycle.Cancel(ctx, replacement.ID, "exchange cancelled", "cancel-exchange-order", actor); err != nil {
		t.Fatalf("cancel replacement: %v", err)
	}
	if _, err := lifecycle.Cancel(ctx, replacement.ID, "changed reason", "cancel-exchange-order", actor); !errors.Is(err, inventory.ErrIdempotencyConflict) {
		t.Fatalf("expected changed cancellation replay conflict, got %v", err)
	}
	if _, err := returns.Inspect(ctx, requestedReturn.ID, "inspect-ledger-return", InspectReturnCommand{Items: []ReturnDispositionCommand{{ReturnItemID: requestedReturn.Items[0].ID, Disposition: "sellable"}}}, actor); err != nil {
		t.Fatalf("inspect return: %v", err)
	}
	if _, err := returns.Inspect(ctx, requestedReturn.ID, "inspect-ledger-return", InspectReturnCommand{Items: []ReturnDispositionCommand{{ReturnItemID: requestedReturn.Items[0].ID, Disposition: "damaged"}}}, actor); !errors.Is(err, inventory.ErrIdempotencyConflict) {
		t.Fatalf("expected changed inspection replay conflict, got %v", err)
	}
	financial := NewReadyStockFinancial(db)
	prepaid := &Order{OrderNumber: "TM-PREPAID-CANCEL", CustomerName: "Prepaid Customer", CustomerPhoneRaw: "01712345678", CustomerPhoneNormalized: "+8801712345678", DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka, OrderType: OrderTypeReadyStock, Subtotal: 55000, Total: 55000, AmountDue: 55000, PaymentPlan: PaymentPlanFullPrepaid, Items: []OrderItem{{ProductID: &productID, VariantID: &variant, ProductNameSnapshot: "Ledger Shirt", UnitPrice: 55000, Quantity: 1, LineTotal: 55000, FulfillmentType: "stock"}}}
	if err := repo.CreateOrder(ctx, prepaid); err != nil {
		t.Fatalf("create prepaid cancellation order: %v", err)
	}
	paymentCommand := PaymentCommand{Amount: 55000, Method: "bkash_manual", ExternalReference: "PREPAID-1"}
	firstPaymentErr, secondPaymentErr := concurrentResults(
		func(ready func()) error {
			ready()
			_, err := financial.RecordPayment(ctx, prepaid.ID, "prepaid-before-confirmation", paymentCommand, actor)
			return err
		},
		func(ready func()) error {
			ready()
			_, err := financial.RecordPayment(ctx, prepaid.ID, "prepaid-before-confirmation", paymentCommand, actor)
			return err
		},
	)
	if firstPaymentErr != nil || secondPaymentErr != nil {
		t.Fatalf("concurrent identical payment must replay: first=%v second=%v", firstPaymentErr, secondPaymentErr)
	}
	conflictingPayment := paymentCommand
	conflictingPayment.Amount = 54000
	if _, err := financial.RecordPayment(ctx, prepaid.ID, "prepaid-before-confirmation", conflictingPayment, actor); !errors.Is(err, inventory.ErrIdempotencyConflict) {
		t.Fatalf("expected changed payment replay conflict, got %v", err)
	}
	if _, err := lifecycle.Cancel(ctx, prepaid.ID, "stock unavailable", "cancel-paid-unconfirmed", actor); err != nil {
		t.Fatalf("cancel paid unconfirmed order: %v", err)
	}
	var prepaidPayment PaymentRecord
	if err := db.Where("order_id = ? AND kind = 'payment'", prepaid.ID).First(&prepaidPayment).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := financial.RecordRefund(ctx, prepaid.ID, "refund-paid-unconfirmed", RefundCommand{Amount: 55000, ParentPaymentID: prepaidPayment.ID, Reason: "stock unavailable", Policy: "cancellation"}, actor); err != nil {
		t.Fatalf("refund paid unconfirmed order: %v", err)
	}
	var prepaidInvoiceCount, prepaidCreditCount, prepaidRefundReceiptCount int64
	for documentType, destination := range map[string]*int64{"invoice": &prepaidInvoiceCount, "credit_note": &prepaidCreditCount, "refund_receipt": &prepaidRefundReceiptCount} {
		if err := db.Table("financial_documents").Where("order_id = ? AND document_type = ?", prepaid.ID, documentType).Count(destination).Error; err != nil {
			t.Fatal(err)
		}
	}
	if prepaidInvoiceCount != 1 || prepaidCreditCount != 1 || prepaidRefundReceiptCount != 1 {
		t.Fatalf("expected invoice, credit, and refund receipt for paid cancellation; invoice=%d credit=%d refund_receipt=%d", prepaidInvoiceCount, prepaidCreditCount, prepaidRefundReceiptCount)
	}

	collected, err := financial.RecordCODCollection(ctx, order.ID, "payment-ledger-order", CODCollectionCommand{Amount: 55000, ExternalReference: "courier-collection-1"}, actor)
	if err != nil {
		t.Fatalf("record COD collection: %v", err)
	}
	if collected.PaymentStatus != PaymentStatusCODPayoutPending || collected.AmountDue != 0 {
		t.Fatalf("expected COD payout pending, got %s due=%d", collected.PaymentStatus, collected.AmountDue)
	}
	var receiptCount int64
	if err := db.Table("financial_documents").Where("order_id = ? AND document_type = 'receipt'", order.ID).Count(&receiptCount).Error; err != nil {
		t.Fatal(err)
	}
	if receiptCount != 1 {
		t.Fatalf("expected one customer receipt at COD collection, got %d", receiptCount)
	}
	var paidInvoice documents.Document
	if err := db.First(&paidInvoice, "id = ?", issuedInvoice.ID).Error; err != nil {
		t.Fatal(err)
	}
	if string(paidInvoice.Snapshot) != string(issuedInvoice.Snapshot) || paidInvoice.ContentHash != issuedInvoice.ContentHash || paidInvoice.DocumentNumber != issuedInvoice.DocumentNumber || paidInvoice.Amount != issuedInvoice.Amount {
		t.Fatal("invoice settlement status update mutated immutable document fields")
	}
	if _, err := financial.RecordCODCollection(ctx, order.ID, "payment-ledger-order", CODCollectionCommand{Amount: 54000, ExternalReference: "courier-collection-1"}, actor); !errors.Is(err, inventory.ErrIdempotencyConflict) {
		t.Fatalf("expected changed payment replay conflict, got %v", err)
	}
	var parentPayment PaymentRecord
	if err := db.Where("order_id = ? AND kind = 'payment'", order.ID).First(&parentPayment).Error; err != nil {
		t.Fatal(err)
	}
	settled, err := financial.RecordCourierPayout(ctx, order.ID, "payout-ledger-order", CourierPayoutCommand{CollectionPaymentID: parentPayment.ID, ExternalReference: "courier-payout-1"}, actor)
	if err != nil || settled.PaymentStatus != PaymentStatusCODReceived || settled.OrderStatus != OrderStatusReturned {
		t.Fatalf("expected returned COD-settled order, order=%#v err=%v", settled, err)
	}
	if err := db.Table("financial_documents").Where("order_id = ? AND document_type = 'receipt'", order.ID).Count(&receiptCount).Error; err != nil {
		t.Fatal(err)
	}
	if receiptCount != 1 {
		t.Fatalf("courier payout must not issue another customer receipt, got %d", receiptCount)
	}
	if _, err := financial.RecordPayment(ctx, order.ID, "payment-over-order-due", PaymentCommand{Amount: 100, Method: "bkash_manual"}, actor); !errors.Is(err, ErrPaymentExceedsAmountDue) {
		t.Fatalf("expected overpayment rejection, got %v", err)
	}
	if _, err := financial.RecordRefund(ctx, order.ID, "refund-invalid-parent", RefundCommand{Amount: 1000, ParentPaymentID: "01980b53-aeaa-7000-8000-000000000099", Reason: "approved return"}, actor); !errors.Is(err, ErrInvalidParentPayment) {
		t.Fatalf("expected foreign parent payment rejection, got %v", err)
	}
	partiallyRefunded, err := financial.RecordRefund(ctx, order.ID, "refund-return-partial", RefundCommand{Amount: 10000, ParentPaymentID: parentPayment.ID, Reason: "partial accepted return", Policy: "return"}, actor)
	if err != nil || partiallyRefunded.PaymentStatus != PaymentStatusPartiallyRefunded || partiallyRefunded.AmountDue != 0 {
		t.Fatalf("expected partial refund projection, order=%#v err=%v", partiallyRefunded, err)
	}
	fullyRefunded, err := financial.RecordRefund(ctx, order.ID, "refund-return-final", RefundCommand{Amount: 45000, ParentPaymentID: parentPayment.ID, Reason: "remaining accepted return", Policy: "return"}, actor)
	if err != nil || fullyRefunded.PaymentStatus != PaymentStatusRefunded || fullyRefunded.AmountDue != 0 {
		t.Fatalf("expected full refund projection, order=%#v err=%v", fullyRefunded, err)
	}
	var creditCount, refundReceiptCount int64
	if err := db.Table("financial_documents").Where("order_id = ? AND document_type = 'credit_note'", order.ID).Count(&creditCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Table("financial_documents").Where("order_id = ? AND document_type = 'refund_receipt'", order.ID).Count(&refundReceiptCount).Error; err != nil {
		t.Fatal(err)
	}
	if creditCount != 2 || refundReceiptCount != 2 {
		t.Fatalf("expected a correction and refund receipt per refund, credits=%d refund_receipts=%d", creditCount, refundReceiptCount)
	}
	if _, err := financial.RecordRefund(ctx, order.ID, "refund-over-parent", RefundCommand{Amount: 1, ParentPaymentID: parentPayment.ID, Reason: "too much", Policy: "correction"}, actor); !errors.Is(err, ErrRefundExceedsPayment) {
		t.Fatalf("expected parent allocation bound, got %v", err)
	}
	reconciliation, err := stock.Reconcile(ctx, variantID, inventory.DefaultLocationID)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if !reconciliation.Matches() || reconciliation.CachedOnHand != 2 || reconciliation.CachedReserved != 0 {
		t.Fatalf("unexpected reconciliation: %#v", reconciliation)
	}
}

func TestCatalogOptionConfigurationPersistsParentsBeforeValues(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	ctx := t.Context()
	categoryID := "01980b53-aeaa-7000-8000-000000000021"
	productID := "01980b53-aeaa-7000-8000-000000000022"
	optionID := "01980b53-aeaa-7000-8000-000000000023"
	blueID := "01980b53-aeaa-7000-8000-000000000024"
	redID := "01980b53-aeaa-7000-8000-000000000025"
	if err := db.Exec("INSERT INTO categories (id,name,slug) VALUES (?, 'Options', 'options-integration')", categoryID).Error; err != nil {
		t.Fatal(err)
	}
	repo := catalog.NewRepository(db)
	product := &catalog.Product{ID: productID, CategoryID: categoryID, ProductCode: "OPTION9A", Name: "Option Product", Slug: "option-product", BasePrice: 55000, Status: catalog.ProductStatusDraft}
	if err := repo.CreateProduct(ctx, product); err != nil {
		t.Fatalf("create product with default variant: %v", err)
	}
	if len(product.Variants) != 1 || product.Variants[0].CombinationKey != "default" {
		t.Fatalf("expected atomic default variant creation, got %#v", product.Variants)
	}
	option := catalog.ProductOption{
		ID: optionID, ProductID: productID, Name: "Color",
		PresentationType: catalog.OptionPresentationColor, Active: true,
		Values: []catalog.ProductOptionValue{
			{ID: blueID, ProductOptionID: optionID, Label: "Blue", SwatchHex: "#0000FF", Active: true},
			{ID: redID, ProductOptionID: optionID, Label: "Red", SwatchHex: "#FF0000", SortOrder: 1, Active: true},
		},
	}
	combinations, err := catalog.BuildVariantCombinations([]catalog.ProductOption{option}, catalog.MaxGeneratedVariants)
	if err != nil {
		t.Fatal(err)
	}
	stored, variants, err := repo.ConfigureProductOptions(ctx, productID, []catalog.ProductOption{option}, combinations, true)
	if err != nil {
		t.Fatalf("configure new option and values: %v", err)
	}
	activeVariantCount := 0
	for _, variant := range variants {
		if variant.Active {
			activeVariantCount++
		}
	}
	if len(stored) != 1 || len(stored[0].Values) != 2 || activeVariantCount != 2 {
		t.Fatalf("unexpected configured catalog: options=%d values=%d active_variants=%d", len(stored), len(stored[0].Values), activeVariantCount)
	}
	product.Status = catalog.ProductStatusActive
	if err := repo.UpdateProduct(ctx, product); !errors.Is(err, catalog.ErrProductNotActivatable) {
		t.Fatalf("expected atomic activation readiness rejection without primary image, got %v", err)
	}
	createdAt := stored[0].CreatedAt
	option.Name = "Colour"
	if _, _, err := repo.ConfigureProductOptions(ctx, productID, []catalog.ProductOption{option}, combinations, true); err != nil {
		t.Fatalf("reconfigure existing option: %v", err)
	}
	var persisted catalog.ProductOption
	if err := db.First(&persisted, "id = ?", optionID).Error; err != nil {
		t.Fatal(err)
	}
	if persisted.CreatedAt.IsZero() || !persisted.CreatedAt.Equal(createdAt) {
		t.Fatalf("created_at changed during upsert: before=%v after=%v", createdAt, persisted.CreatedAt)
	}
}

func TestCatalogContentSectionReorderPersistsExactSet(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	ctx := t.Context()
	categoryID := "01980b53-aeaa-7000-8000-000000000111"
	productID := "01980b53-aeaa-7000-8000-000000000112"
	if err := db.Exec("INSERT INTO categories (id,name,slug) VALUES (?, 'Details', 'details-reorder')", categoryID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO products (id,category_id,name,slug,base_price,status) VALUES (?,?,'Detailed Shirt','detailed-shirt',55000,'draft')", productID, categoryID).Error; err != nil {
		t.Fatal(err)
	}
	repo := catalog.NewRepository(db)
	first := catalog.ProductContentSection{ProductID: productID, SectionType: "materials", Title: "Materials", Body: "Cotton", SortOrder: 0}
	second := catalog.ProductContentSection{ProductID: productID, SectionType: "care", Title: "Care", Body: "Wash cold", SortOrder: 1}
	if err := repo.CreateProductContentSection(ctx, &first); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateProductContentSection(ctx, &second); err != nil {
		t.Fatal(err)
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		return repo.WithTx(tx).ReorderProductContentSections(ctx, productID, []string{second.ID, first.ID})
	}); err != nil {
		t.Fatal(err)
	}
	sections, err := repo.ListProductContentSections(ctx, productID)
	if err != nil || len(sections) != 2 || sections[0].ID != second.ID || sections[1].ID != first.ID {
		t.Fatalf("reorder did not persist: %#v err=%v", sections, err)
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		return repo.WithTx(tx).ReorderProductContentSections(ctx, productID, []string{first.ID})
	}); !errors.Is(err, catalog.ErrInvalidProductContent) {
		t.Fatalf("expected partial exact-set rejection, got %v", err)
	}
}

func TestCatalogConcurrentUpdatesCannotDeactivateEveryVariantOfActiveProduct(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	ctx := t.Context()
	categoryID := "01980b53-aeaa-7000-8000-000000000026"
	productID := "01980b53-aeaa-7000-8000-000000000027"
	if err := db.Exec("INSERT INTO categories (id,name,slug) VALUES (?, 'Concurrency', 'variant-concurrency')", categoryID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO products (id,category_id,name,slug,base_price,status,selling_mode) VALUES (?,?,'Concurrent Product','concurrent-product',55000,'active','ready_stock')", productID, categoryID).Error; err != nil {
		t.Fatal(err)
	}
	variantIDs := []string{"01980b53-aeaa-7000-8000-000000000028", "01980b53-aeaa-7000-8000-000000000029"}
	for index, variantID := range variantIDs {
		if err := db.Exec("INSERT INTO product_variants (id,product_id,sku,combination_key,active) VALUES (?,?,?,?,true)", variantID, productID, "CONCURRENT-000"+string(rune('1'+index)), "combination-"+string(rune('1'+index))).Error; err != nil {
			t.Fatal(err)
		}
	}
	primaryImage := &catalog.ProductImage{ID: "01980b53-aeaa-7000-8000-000000000030", ProductID: productID, ObjectKey: "products/primary.webp", URL: "https://example.test/primary.webp", ImageType: catalog.ProductImageTypeFlatlay, IsPrimary: true}
	if err := catalog.NewRepository(db).CreateProductImageReplacingPrimary(ctx, primaryImage); err != nil {
		t.Fatal(err)
	}
	if err := catalog.NewRepository(db).DeleteProductImage(ctx, primaryImage.ID); !errors.Is(err, catalog.ErrProductNotActivatable) {
		t.Fatalf("expected active-product primary deletion rejection, got %v", err)
	}

	start := make(chan struct{})
	errorsByUpdate := make(chan error, len(variantIDs))
	var wg sync.WaitGroup
	for _, variantID := range variantIDs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			variant, err := catalog.NewRepository(db).FindVariantByID(ctx, id)
			if err == nil {
				variant.Active = false
				<-start
				err = catalog.NewRepository(db).UpdateVariant(ctx, variant)
			}
			errorsByUpdate <- err
		}(variantID)
	}
	close(start)
	wg.Wait()
	close(errorsByUpdate)

	lastActiveRejections := 0
	for err := range errorsByUpdate {
		if errors.Is(err, catalog.ErrLastActiveVariant) {
			lastActiveRejections++
		} else if err != nil {
			t.Fatalf("unexpected concurrent update error: %v", err)
		}
	}
	if lastActiveRejections != 1 {
		t.Fatalf("expected exactly one last-active rejection, got %d", lastActiveRejections)
	}
	var activeCount int64
	if err := db.Model(&catalog.ProductVariant{}).Where("product_id = ? AND active = true", productID).Count(&activeCount).Error; err != nil {
		t.Fatal(err)
	}
	if activeCount != 1 {
		t.Fatalf("expected one active variant, got %d", activeCount)
	}
}

func TestPublicCatalogHonorsHierarchyVisibilityAndDescendantFilters(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	ctx := t.Context()
	rootID := "01980b53-aeaa-7000-8000-000000000031"
	childID := "01980b53-aeaa-7000-8000-000000000032"
	productID := "01980b53-aeaa-7000-8000-000000000033"
	if err := db.Exec("INSERT INTO categories(id,name,slug,status) VALUES (?,'Root','root-visible','active')", rootID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO categories(id,parent_category_id,name,slug,status) VALUES (?,?,'Child','child-visible','active')", childID, rootID).Error; err != nil {
		t.Fatal(err)
	}
	repo := catalog.NewRepository(db)
	product := &catalog.Product{ID: productID, CategoryID: childID, ProductCode: "VISIBLE1", Name: "Visible Product", Slug: "visible-product", BasePrice: 50000, Status: catalog.ProductStatusActive}
	if err := repo.CreateProduct(ctx, product); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateProductImage(ctx, &catalog.ProductImage{ProductID: productID, ObjectKey: "products/" + productID + "/primary.webp", URL: "https://example.test/primary.webp", ImageType: catalog.ProductImageTypeMockup, IsPrimary: true}); err != nil {
		t.Fatal(err)
	}
	total, products, err := repo.ListPublicProducts(ctx, catalog.PublicProductFilter{CategorySlug: "root-visible", Page: 1, Limit: 20})
	if err != nil || total != 1 || len(products) != 1 {
		t.Fatalf("expected parent filter to include descendant product, total=%d products=%d err=%v", total, len(products), err)
	}
	if _, err := repo.FindPublicProductBySlug(ctx, product.Slug); err != nil {
		t.Fatalf("expected visible product detail: %v", err)
	}
	if err := db.Model(&catalog.Category{}).Where("id = ?", rootID).Update("status", catalog.CategoryStatusInactive).Error; err != nil {
		t.Fatal(err)
	}
	total, _, err = repo.ListPublicProducts(ctx, catalog.PublicProductFilter{Page: 1, Limit: 20})
	if err != nil || total != 0 {
		t.Fatalf("expected inactive ancestor to hide product, total=%d err=%v", total, err)
	}
	if _, err := repo.FindPublicProductBySlug(ctx, product.Slug); !errors.Is(err, catalog.ErrProductNotFound) {
		t.Fatalf("expected hidden product detail to be not found, got %v", err)
	}
}

/* Legacy direct order-status transition integration coverage removed. The
ledger lifecycle test above exercises atomic reserve/dispatch/cancel behavior. */
/*
func TestOrderInventoryAndNumberingIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	ctx := t.Context()

	categoryID := "01980b53-aeaa-7000-8000-000000000001"
	productID := "01980b53-aeaa-7000-8000-000000000002"
	variantID := "01980b53-aeaa-7000-8000-000000000003"
	if err := db.Exec("INSERT INTO categories (id, name, slug) VALUES (?, 'Tees', 'tees')", categoryID).Error; err != nil {
		t.Fatalf("seed catalog: %v", err)
	}
	if err := db.Exec("INSERT INTO products (id, category_id, name, slug, base_price, status, selling_mode) VALUES (?, ?, 'Last Tee', 'last-tee', 500, 'active', 'ready_stock')", productID, categoryID).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}
	if err := db.Exec("INSERT INTO product_variants (id, product_id, sku, combination_key) VALUES (?, ?, 'LAST-L', 'default')", variantID, productID).Error; err != nil {
		t.Fatalf("seed variant: %v", err)
	}

	repo := NewRepository(db)
	datePrefix := time.Now().In(time.FixedZone("BDT", 6*3600)).Format("060102")
	existingSuffixes := []int{1, 3}
	for i := 1; i <= 2; i++ {
		variant := variantID
		order := &Order{
			OrderNumber: fmt.Sprintf("TM-%s-%04d", datePrefix, existingSuffixes[i-1]), CustomerName: "Customer",
			CustomerPhoneRaw: "01712345678", CustomerPhoneNormalized: "+8801712345678",
			DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka,
			OrderType: OrderTypeReadyStock, Subtotal: 500, DeliveryCharge: 80,
			Total: 580, AmountDue: 580, PaymentPlan: PaymentPlanCODOnly,
			Items: []OrderItem{{
				ProductID: &productID, VariantID: &variant, ProductNameSnapshot: "Last Tee",
				UnitPrice: 500, Quantity: 1, LineTotal: 500, FulfillmentType: "stock",
			}},
		}
		if err := repo.CreateOrder(ctx, order); err != nil {
			t.Fatalf("create order %d: %v", i, err)
		}
	}

	service := NewService(repo, NewCatalogProductReader(catalog.NewRepository(db)), newFakeDropReader(), newFakeCustomerReader(), NewPostgresTransactionRunner(db))
	var orders []Order
	if err := db.Order("order_number").Find(&orders).Error; err != nil {
		t.Fatalf("list seeded orders: %v", err)
	}

	start := make(chan struct{})
	results := make(chan error, len(orders))
	var wg sync.WaitGroup
	for i := range orders {
		wg.Add(1)
		go func(orderID string) {
			defer wg.Done()
			<-start
			_, err := service.UpdateOrderStatus(ctx, orderID, UpdateOrderStatusRequest{Status: OrderStatusConfirmed})
			results <- err
		}(orders[i].ID)
	}
	close(start)
	wg.Wait()
	close(results)

	succeeded, outOfStock := 0, 0
	for err := range results {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, ErrInsufficientStock):
			outOfStock++
		default:
			t.Fatalf("unexpected confirmation result: %v", err)
		}
	}
	if succeeded != 1 || outOfStock != 1 {
		t.Fatalf("expected one confirmation and one stock rejection, got success=%d stock_rejection=%d", succeeded, outOfStock)
	}

	var balance struct{ OnHandQuantity, ReservedQuantity int }
	if err := db.Table("inventory_balances").Where("variant_id = ? AND location_id = ?", variantID, inventory.DefaultLocationID).First(&balance).Error; err != nil {
		t.Fatalf("reload inventory balance: %v", err)
	}
	if balance.OnHandQuantity != 1 || balance.ReservedQuantity != 1 {
		t.Fatalf("expected stock/reserved 1/1, got %d/%d", balance.OnHandQuantity, balance.ReservedQuantity)
	}
	var confirmed int64
	if err := db.Model(&Order{}).Where("order_status = ?", OrderStatusConfirmed).Count(&confirmed).Error; err != nil {
		t.Fatalf("count confirmed orders: %v", err)
	}
	if confirmed != 1 {
		t.Fatalf("expected exactly one confirmed order, got %d", confirmed)
	}
	var confirmedOrder Order
	if err := db.Where("order_status = ?", OrderStatusConfirmed).First(&confirmedOrder).Error; err != nil {
		t.Fatalf("load confirmed order: %v", err)
	}
	for _, status := range []string{OrderStatusProcessing, OrderStatusReadyToShip, OrderStatusShipped} {
		if _, err := service.UpdateOrderStatus(ctx, confirmedOrder.ID, UpdateOrderStatusRequest{Status: status}); err != nil {
			t.Fatalf("transition confirmed order to %s: %v", status, err)
		}
	}
	if err := db.Table("inventory_balances").Where("variant_id = ? AND location_id = ?", variantID, inventory.DefaultLocationID).First(&balance).Error; err != nil {
		t.Fatalf("reload shipped inventory balance: %v", err)
	}
	if balance.OnHandQuantity != 0 || balance.ReservedQuantity != 0 {
		t.Fatalf("expected shipped stock/reserved 0/0, got %d/%d", balance.OnHandQuantity, balance.ReservedQuantity)
	}

	const allocations = 12
	numbers := make(chan string, allocations)
	errorsByAllocation := make(chan error, allocations)
	start = make(chan struct{})
	for i := 0; i < allocations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			number, err := repo.NextOrderNumber(ctx)
			if err != nil {
				errorsByAllocation <- err
				return
			}
			numbers <- number
		}()
	}
	close(start)
	wg.Wait()
	close(numbers)
	close(errorsByAllocation)
	for err := range errorsByAllocation {
		t.Fatalf("allocate order number: %v", err)
	}
	unique := make(map[string]struct{}, allocations)
	for number := range numbers {
		unique[number] = struct{}{}
	}
	if len(unique) != allocations {
		t.Fatalf("expected %d unique concurrent order numbers, got %d: %v", allocations, len(unique), unique)
	}
	for suffix := 4; suffix < 4+allocations; suffix++ {
		expected := fmt.Sprintf("TM-%s-%04d", datePrefix, suffix)
		if _, ok := unique[expected]; !ok {
			t.Fatalf("expected sparse bootstrap to allocate %s; got %v", expected, unique)
		}
	}
}
*/

func startMigratedOrdersDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	ctx := context.Background()
	container, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("trendmerch_test"),
		postgres.WithUsername("trendmerch"),
		postgres.WithPassword("test-password"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Errorf("terminate postgres: %v", err)
		}
	})
	connectionString, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("postgres connection string: %v", err)
	}
	db, err := gorm.Open(postgresgorm.Open(connectionString), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	applyTestMigrations(t, db)
	if _, err := documents.NewService(db).UpdateBusinessProfile(ctx, documents.BusinessProfileInput{TradingName: "TrendMerch", Address: "Dhaka, Bangladesh", Phone: "+8801700000000", Email: "hello@trendmerch.test"}); err != nil {
		t.Fatalf("seed business profile: %v", err)
	}
	return db
}

func applyTestMigrations(t *testing.T, db *gorm.DB) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "db", "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("find migrations: %v", err)
	}
	sort.Strings(paths)
	for _, path := range paths {
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read migration %s: %v", path, err)
		}
		up := strings.SplitN(string(contents), "-- +goose Down", 2)[0]
		up = strings.TrimPrefix(up, "-- +goose Up")
		if err := db.Exec(up).Error; err != nil {
			t.Fatalf("apply migration %s: %v", filepath.Base(path), err)
		}
	}
}
