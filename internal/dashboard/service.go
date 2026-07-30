package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"

	"trendmerch-api/internal/admin"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Snapshot(ctx context.Context, userID string, reportRange Range, snapshotAt time.Time) (*Response, error) {
	permissions, err := s.permissions(ctx, userID)
	if err != nil {
		return nil, err
	}

	response := &Response{
		SnapshotAt: snapshotAt,
		Timezone:   "Asia/Dhaka",
		Range:      reportRange,
		Queues:     make([]QueueGroup, 0, 5),
	}

	canViewFinance := permissions[admin.PermissionDashboardFinanceView]
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		performance, loadErr := s.performance(tx, reportRange, canViewFinance)
		if loadErr != nil {
			return loadErr
		}
		response.Performance = performance
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}

	groupLoaders := []func(context.Context, map[string]bool) (QueueGroup, bool){
		s.ordersAndPayments,
		s.fulfilmentAndDelivery,
		s.dropsAndProduction,
		s.inventoryAndCatalog,
		func(ctx context.Context, permissions map[string]bool) (QueueGroup, bool) {
			return s.customersAndSupport(ctx, userID, permissions)
		},
	}
	for _, load := range groupLoaders {
		group, included := load(ctx, permissions)
		if included {
			response.Queues = append(response.Queues, group)
		}
	}
	return response, nil
}

func (s *Service) permissions(ctx context.Context, userID string) (map[string]bool, error) {
	var status string
	if err := s.db.WithContext(ctx).Table("users").Select("status").Where("id = ?", userID).Take(&status).Error; err != nil {
		return nil, err
	}
	if status != admin.UserStatusActive {
		return nil, gorm.ErrRecordNotFound
	}
	var values []string
	if err := s.db.WithContext(ctx).Table("admin_permissions").Where("user_id = ?", userID).Pluck("permission", &values).Error; err != nil {
		return nil, err
	}
	result := make(map[string]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result, nil
}

type summaryRow struct {
	ConfirmedOrdersCurrent  int64
	ConfirmedOrdersPrevious int64
	OrderValueCurrent       int64
	OrderValuePrevious      int64
	ReceiptsCurrent         int64
	ReceiptsPrevious        int64
	RefundsCurrent          int64
	RefundsPrevious         int64
	OutstandingRefundAmount int64
}

func (s *Service) performance(tx *gorm.DB, reportRange Range, finance bool) (Performance, error) {
	var summary summaryRow
	summarySQL := `
		WITH order_summary AS (
			SELECT
				COUNT(*) FILTER (WHERE confirmed_at >= ? AND confirmed_at < ?) confirmed_orders_current,
				COUNT(*) FILTER (WHERE confirmed_at >= ? AND confirmed_at < ?) confirmed_orders_previous,
				COALESCE(SUM(total) FILTER (WHERE confirmed_at >= ? AND confirmed_at < ?), 0) order_value_current,
				COALESCE(SUM(total) FILTER (WHERE confirmed_at >= ? AND confirmed_at < ?), 0) order_value_previous
			FROM orders
			WHERE confirmed_at IS NOT NULL AND order_status <> 'cancelled'
		), payment_summary AS (
			SELECT
				COALESCE(SUM(CASE
					WHEN created_at >= ? AND created_at < ? AND kind='payment' AND method <> 'cod' AND status IN ('verified','completed') THEN amount
					WHEN created_at >= ? AND created_at < ? AND kind='courier_payout' AND status='completed' THEN amount
					WHEN created_at >= ? AND created_at < ? AND kind='refund' AND status='completed' THEN -amount
					ELSE 0 END), 0) receipts_current,
				COALESCE(SUM(CASE
					WHEN created_at >= ? AND created_at < ? AND kind='payment' AND method <> 'cod' AND status IN ('verified','completed') THEN amount
					WHEN created_at >= ? AND created_at < ? AND kind='courier_payout' AND status='completed' THEN amount
					WHEN created_at >= ? AND created_at < ? AND kind='refund' AND status='completed' THEN -amount
					ELSE 0 END), 0) receipts_previous,
				COALESCE(SUM(amount) FILTER (WHERE created_at >= ? AND created_at < ? AND kind='refund' AND status='completed'), 0) refunds_current,
				COALESCE(SUM(amount) FILTER (WHERE created_at >= ? AND created_at < ? AND kind='refund' AND status='completed'), 0) refunds_previous
			FROM payments
		), refund_summary AS (
			SELECT COALESCE(SUM(amount-settled_amount) FILTER (WHERE status IN ('due','partially_settled')),0) outstanding_refund_amount
			FROM refund_obligations
		)
		SELECT * FROM order_summary CROSS JOIN payment_summary CROSS JOIN refund_summary`
	currentStart, currentEnd := reportRange.CurrentStart, reportRange.CurrentEnd
	previousStart, previousEnd := reportRange.ComparisonStart, reportRange.ComparisonEnd
	args := []any{
		currentStart, currentEnd, previousStart, previousEnd,
		currentStart, currentEnd, previousStart, previousEnd,
		currentStart, currentEnd, currentStart, currentEnd, currentStart, currentEnd,
		previousStart, previousEnd, previousStart, previousEnd, previousStart, previousEnd,
		currentStart, currentEnd, previousStart, previousEnd,
	}
	if err := tx.Raw(summarySQL, args...).Scan(&summary).Error; err != nil {
		return Performance{}, err
	}

	performance := Performance{
		ConfirmedOrders: metric(summary.ConfirmedOrdersCurrent, summary.ConfirmedOrdersPrevious),
		Trend:           make([]TrendPoint, 0),
		OrderTypes:      make([]Breakdown, 0),
		DeliveryZones:   make([]Breakdown, 0),
		OrderSources:    make([]Breakdown, 0),
		TopProducts:     make([]RankedItem, 0),
		TopVariants:     make([]RankedItem, 0),
	}
	if finance {
		currentAverage := average(summary.OrderValueCurrent, summary.ConfirmedOrdersCurrent)
		previousAverage := average(summary.OrderValuePrevious, summary.ConfirmedOrdersPrevious)
		performance.Financial = &FinancialMetrics{
			ConfirmedOrderValue:        metric(summary.OrderValueCurrent, summary.OrderValuePrevious),
			NetSettledReceipts:         metric(summary.ReceiptsCurrent, summary.ReceiptsPrevious),
			AverageConfirmedOrderValue: metric(currentAverage, previousAverage),
			CompletedRefunds:           metric(summary.RefundsCurrent, summary.RefundsPrevious),
			OutstandingRefundAmount:    summary.OutstandingRefundAmount,
		}
	}

	if err := s.loadTrend(tx, reportRange, finance, &performance); err != nil {
		return Performance{}, err
	}
	if err := s.loadCommerceBreakdowns(tx, reportRange, finance, &performance); err != nil {
		return Performance{}, err
	}
	if finance {
		if err := s.loadPaymentMethods(tx, reportRange, &performance); err != nil {
			return Performance{}, err
		}
	}
	if err := s.loadRankings(tx, reportRange, finance, &performance); err != nil {
		return Performance{}, err
	}
	if err := s.loadCustomerHealth(tx, reportRange, &performance); err != nil {
		return Performance{}, err
	}
	if err := s.loadFulfilmentHealth(tx, reportRange, &performance); err != nil {
		return Performance{}, err
	}
	return performance, nil
}

func metric(current, previous int64) Metric {
	result := Metric{Current: current, Previous: previous}
	if previous != 0 {
		change := float64(current-previous) / math.Abs(float64(previous)) * 100
		result.ChangePercent = &change
	}
	return result
}

func average(value, count int64) int64 {
	if count == 0 {
		return 0
	}
	return int64(math.Round(float64(value) / float64(count)))
}

type trendRow struct {
	Bucket              time.Time
	ConfirmedOrders     int64
	ConfirmedOrderValue int64
	NetSettledReceipts  int64
}

func (s *Service) loadTrend(tx *gorm.DB, reportRange Range, finance bool, performance *Performance) error {
	bucketExpression := "date_trunc('day', occurred_at AT TIME ZONE 'Asia/Dhaka') AT TIME ZONE 'Asia/Dhaka'"
	if reportRange.Bucket == "hour" {
		bucketExpression = "date_trunc('hour', occurred_at AT TIME ZONE 'Asia/Dhaka') AT TIME ZONE 'Asia/Dhaka'"
	}
	query := fmt.Sprintf(`
		WITH events AS (
			SELECT confirmed_at occurred_at, 1 confirmed_orders, total::bigint confirmed_order_value, 0::bigint net_settled_receipts
			FROM orders
			WHERE confirmed_at >= ? AND confirmed_at < ? AND order_status <> 'cancelled'
			UNION ALL
			SELECT created_at occurred_at, 0, 0,
				CASE
					WHEN kind='payment' AND method <> 'cod' AND status IN ('verified','completed') THEN amount
					WHEN kind='courier_payout' AND status='completed' THEN amount
					WHEN kind='refund' AND status='completed' THEN -amount
					ELSE 0
				END::bigint
			FROM payments WHERE created_at >= ? AND created_at < ?
		)
		SELECT %s bucket, SUM(confirmed_orders) confirmed_orders,
			SUM(confirmed_order_value) confirmed_order_value,
			SUM(net_settled_receipts) net_settled_receipts
		FROM events GROUP BY bucket ORDER BY bucket`, bucketExpression)
	var rows []trendRow
	if err := tx.Raw(query, reportRange.CurrentStart, reportRange.CurrentEnd, reportRange.CurrentStart, reportRange.CurrentEnd).Scan(&rows).Error; err != nil {
		return err
	}
	rowsByBucket := make(map[string]trendRow, len(rows))
	for _, row := range rows {
		rowsByBucket[row.Bucket.UTC().Format(time.RFC3339)] = row
	}
	cursor := reportRange.CurrentStart.In(dhakaLocation)
	if reportRange.Bucket == "hour" {
		cursor = cursor.Truncate(time.Hour)
	} else {
		cursor = time.Date(cursor.Year(), cursor.Month(), cursor.Day(), 0, 0, 0, 0, dhakaLocation)
	}
	for cursor.Before(reportRange.CurrentEnd) {
		bucket := cursor.UTC()
		row := rowsByBucket[bucket.Format(time.RFC3339)]
		point := TrendPoint{Bucket: row.Bucket, ConfirmedOrders: row.ConfirmedOrders}
		point.Bucket = bucket
		if finance {
			orderValue, receipts := row.ConfirmedOrderValue, row.NetSettledReceipts
			point.ConfirmedOrderValue = &orderValue
			point.NetSettledReceipts = &receipts
		}
		performance.Trend = append(performance.Trend, point)
		if reportRange.Bucket == "hour" {
			cursor = cursor.Add(time.Hour)
		} else {
			cursor = cursor.AddDate(0, 0, 1)
		}
	}
	return nil
}

type breakdownRow struct {
	Key   string
	Label string
	Count int64
	Value int64
}

func (s *Service) loadCommerceBreakdowns(tx *gorm.DB, reportRange Range, finance bool, performance *Performance) error {
	queries := []struct {
		target *[]Breakdown
		sql    string
	}{
		{&performance.OrderTypes, `SELECT order_type key, initcap(replace(order_type,'_',' ')) label, COUNT(*) count, COALESCE(SUM(total),0) value FROM orders WHERE confirmed_at>=? AND confirmed_at<? AND order_status<>'cancelled' GROUP BY order_type ORDER BY count DESC,order_type`},
		{&performance.DeliveryZones, `SELECT delivery_zone key, initcap(replace(delivery_zone,'_',' ')) label, COUNT(*) count, COALESCE(SUM(total),0) value FROM orders WHERE confirmed_at>=? AND confirmed_at<? AND order_status<>'cancelled' GROUP BY delivery_zone ORDER BY count DESC,delivery_zone`},
		{&performance.OrderSources, `SELECT COALESCE(NULLIF(utm_source,''),NULLIF(source_platform,''),'unknown') key, initcap(COALESCE(NULLIF(utm_source,''),NULLIF(source_platform,''),'Unknown')) label, COUNT(*) count, COALESCE(SUM(total),0) value FROM orders WHERE confirmed_at>=? AND confirmed_at<? AND order_status<>'cancelled' GROUP BY key,label ORDER BY count DESC,key LIMIT 8`},
	}
	for _, item := range queries {
		var rows []breakdownRow
		if err := tx.Raw(item.sql, reportRange.CurrentStart, reportRange.CurrentEnd).Scan(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			value := row.Value
			breakdown := Breakdown{Key: row.Key, Label: row.Label, Count: row.Count}
			if finance {
				breakdown.Value = &value
			}
			*item.target = append(*item.target, breakdown)
		}
	}
	return nil
}

func (s *Service) loadPaymentMethods(tx *gorm.DB, reportRange Range, performance *Performance) error {
	query := `
		SELECT key, initcap(replace(key,'_',' ')) label, COUNT(*) count, SUM(value) value
		FROM (
			SELECT CASE WHEN kind='courier_payout' THEN 'cod' ELSE method END key,
				CASE WHEN kind='refund' THEN -amount ELSE amount END::bigint value
			FROM payments
			WHERE created_at>=? AND created_at<?
			AND ((kind='payment' AND method<>'cod' AND status IN ('verified','completed'))
				OR (kind='courier_payout' AND status='completed')
				OR (kind='refund' AND status='completed'))
		) settled
		GROUP BY key ORDER BY value DESC,key`
	var rows []breakdownRow
	if err := tx.Raw(query, reportRange.CurrentStart, reportRange.CurrentEnd).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		value := row.Value
		performance.PaymentMethods = append(performance.PaymentMethods, Breakdown{Key: row.Key, Label: row.Label, Count: row.Count, Value: &value})
	}
	return nil
}

type rankedRow struct {
	ID    string
	Label string
	Units int64
	Value int64
}

func (s *Service) loadRankings(tx *gorm.DB, reportRange Range, finance bool, performance *Performance) error {
	queries := []struct {
		target *[]RankedItem
		sql    string
	}{
		{&performance.TopProducts, `SELECT COALESCE(oi.product_id::text,oi.product_name_snapshot) id, oi.product_name_snapshot label, SUM(GREATEST(oi.quantity-oi.cancelled_quantity,0)) units, SUM(oi.unit_price*GREATEST(oi.quantity-oi.cancelled_quantity,0)) value FROM order_items oi JOIN orders o ON o.id=oi.order_id WHERE o.confirmed_at>=? AND o.confirmed_at<? AND o.order_status<>'cancelled' GROUP BY 1,2 ORDER BY units DESC,value DESC LIMIT 5`},
		{&performance.TopVariants, `SELECT COALESCE(oi.variant_id::text,oi.product_name_snapshot || ':' || oi.variant_label_snapshot) id, trim(oi.product_name_snapshot || CASE WHEN oi.variant_label_snapshot<>'' THEN ' · '||oi.variant_label_snapshot ELSE '' END) label, SUM(GREATEST(oi.quantity-oi.cancelled_quantity,0)) units, SUM(oi.unit_price*GREATEST(oi.quantity-oi.cancelled_quantity,0)) value FROM order_items oi JOIN orders o ON o.id=oi.order_id WHERE o.confirmed_at>=? AND o.confirmed_at<? AND o.order_status<>'cancelled' GROUP BY 1,2 ORDER BY units DESC,value DESC LIMIT 5`},
	}
	for _, item := range queries {
		var rows []rankedRow
		if err := tx.Raw(item.sql, reportRange.CurrentStart, reportRange.CurrentEnd).Scan(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			value := row.Value
			ranked := RankedItem{ID: row.ID, Label: row.Label, Units: row.Units}
			if finance {
				ranked.Value = &value
			}
			*item.target = append(*item.target, ranked)
		}
	}
	return nil
}

func (s *Service) loadCustomerHealth(tx *gorm.DB, reportRange Range, performance *Performance) error {
	query := `
		WITH selected AS (
			SELECT customer_id, MIN(confirmed_at) first_in_range
			FROM orders
			WHERE confirmed_at>=? AND confirmed_at<? AND order_status<>'cancelled' AND customer_id IS NOT NULL
			GROUP BY customer_id
		)
		SELECT
			COUNT(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM orders prior WHERE prior.customer_id=selected.customer_id AND prior.confirmed_at<selected.first_in_range AND prior.order_status<>'cancelled')) new_customers,
			COUNT(*) FILTER (WHERE EXISTS (SELECT 1 FROM orders prior WHERE prior.customer_id=selected.customer_id AND prior.confirmed_at<selected.first_in_range AND prior.order_status<>'cancelled')) repeat_customers,
			(SELECT COUNT(*) FROM orders WHERE confirmed_at>=? AND confirmed_at<? AND order_status<>'cancelled' AND customer_id IS NULL) unlinked_order_count
		FROM selected`
	return tx.Raw(query, reportRange.CurrentStart, reportRange.CurrentEnd, reportRange.CurrentStart, reportRange.CurrentEnd).Scan(&performance.Customers).Error
}

func (s *Service) loadFulfilmentHealth(tx *gorm.DB, reportRange Range, performance *Performance) error {
	query := `
		WITH dispatch AS (
			SELECT COALESCE(AVG(EXTRACT(EPOCH FROM (d.dispatched_at-o.confirmed_at))),0)::bigint average_confirmation_to_dispatch_seconds
			FROM deliveries d JOIN orders o ON o.id=d.order_id
			WHERE d.dispatched_at>=? AND d.dispatched_at<? AND o.confirmed_at IS NOT NULL
		), attempts AS (
			SELECT COUNT(*) resolved_delivery_attempts,
				COUNT(*) FILTER (WHERE status='failed') failed_delivery_attempts
			FROM delivery_attempts
			WHERE status IN ('failed','succeeded')
			AND COALESCE(failed_at,succeeded_at,updated_at)>=? AND COALESCE(failed_at,succeeded_at,updated_at)<?
		), returned AS (
			SELECT COALESCE(SUM(ri.quantity) FILTER (WHERE ri.disposition IN ('sellable','damaged')),0) returned_units
			FROM return_items ri JOIN returns r ON r.id=ri.return_id
			WHERE r.status='inspected' AND r.updated_at>=? AND r.updated_at<?
		), dispatched AS (
			SELECT COALESCE(SUM(oi.quantity-oi.cancelled_quantity),0) eligible_dispatched_units
			FROM deliveries d JOIN order_items oi ON oi.order_id=d.order_id
			WHERE d.dispatched_at>=? AND d.dispatched_at<?
		)
		SELECT * FROM dispatch CROSS JOIN attempts CROSS JOIN returned CROSS JOIN dispatched`
	args := []any{
		reportRange.CurrentStart, reportRange.CurrentEnd,
		reportRange.CurrentStart, reportRange.CurrentEnd,
		reportRange.CurrentStart, reportRange.CurrentEnd,
		reportRange.CurrentStart, reportRange.CurrentEnd,
	}
	return tx.Raw(query, args...).Scan(&performance.Fulfilment).Error
}

type countOldestRow struct {
	Count  int64
	Oldest *time.Time
}

func (s *Service) queueItem(ctx context.Context, key, label, severity, href, permission, query string, args ...any) (QueueItem, error) {
	var row countOldestRow
	if err := s.db.WithContext(ctx).Raw(query, args...).Scan(&row).Error; err != nil {
		return QueueItem{}, err
	}
	return QueueItem{Key: key, Label: label, Count: row.Count, OldestAt: row.Oldest, Severity: severity, Href: href, Permission: permission}, nil
}

type queueDefinition struct {
	key, label, severity, href, permission, query string
	args                                          []any
}

func (s *Service) loadQueueGroup(ctx context.Context, key, label string, permissions map[string]bool, definitions []queueDefinition) (QueueGroup, bool) {
	group := QueueGroup{Key: key, Label: label, Status: "available", Items: make([]QueueItem, 0)}
	included := false
	for _, definition := range definitions {
		if !permissions[definition.permission] {
			continue
		}
		included = true
		item, err := s.queueItem(ctx, definition.key, definition.label, definition.severity, definition.href, definition.permission, definition.query, definition.args...)
		if err != nil {
			return QueueGroup{Key: key, Label: label, Status: "unavailable", ReasonCode: "query_failed"}, true
		}
		group.Items = append(group.Items, item)
	}
	return group, included
}

func (s *Service) ordersAndPayments(ctx context.Context, permissions map[string]bool) (QueueGroup, bool) {
	return s.loadQueueGroup(ctx, "orders_payments", "Orders and payments", permissions, []queueDefinition{
		{"pending_confirmation", "Pending confirmations", "attention", "/admin/orders?order_status=pending_confirmation", admin.PermissionOrdersManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM orders WHERE order_status='pending_confirmation'`, nil},
		{"payment_attempts", "Payments to verify", "attention", "/admin/payments", admin.PermissionPaymentsManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM payment_attempts WHERE status IN ('submitted','amount_mismatch')`, nil},
		{"cod_payouts", "COD payouts pending", "attention", "/admin/orders?payment_status=cod_payout_pending", admin.PermissionPaymentsManage, `SELECT COUNT(*) count,MIN(updated_at) oldest FROM orders WHERE payment_status='cod_payout_pending'`, nil},
		{"refund_obligations", "Refund obligations", "urgent", "/admin/refunds", admin.PermissionRefundsManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM refund_obligations WHERE status IN ('due','partially_settled')`, nil},
	})
}

func (s *Service) fulfilmentAndDelivery(ctx context.Context, permissions map[string]bool) (QueueGroup, bool) {
	return s.loadQueueGroup(ctx, "fulfilment_delivery", "Fulfilment and delivery", permissions, []queueDefinition{
		{"ready_to_dispatch", "Ready to dispatch", "normal", "/admin/deliveries?status=ready", admin.PermissionOrdersManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM deliveries WHERE status='ready'`, nil},
		{"booking_exceptions", "Courier booking exceptions", "urgent", "/admin/deliveries?booking_state=failed", admin.PermissionOrdersManage, `SELECT COUNT(*) count,MIN(updated_at) oldest FROM deliveries WHERE booking_state IN ('failed','unknown')`, nil},
		{"delivery_reconciliation", "Delivery reconciliation", "urgent", "/admin/deliveries?reconciliation_required=true", admin.PermissionOrdersManage, `SELECT COUNT(*) count,MIN(updated_at) oldest FROM deliveries WHERE reconciliation_required=true`, nil},
		{"failed_deliveries", "Failed delivery attempts", "urgent", "/admin/deliveries?status=failed", admin.PermissionOrdersManage, `SELECT COUNT(*) count,MIN(failed_at) oldest FROM delivery_attempts da WHERE da.status='failed' AND NOT EXISTS (SELECT 1 FROM delivery_attempts later WHERE later.delivery_id=da.delivery_id AND later.attempt_number>da.attempt_number AND later.status='succeeded')`, nil},
		{"returns_to_inspect", "Returns awaiting inspection", "attention", "/admin/orders?return_status=requested", admin.PermissionOrdersManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM returns WHERE status IN ('requested','received')`, nil},
	})
}

func (s *Service) dropsAndProduction(ctx context.Context, permissions map[string]bool) (QueueGroup, bool) {
	return s.loadQueueGroup(ctx, "drops_production", "Drops and production", permissions, []queueDefinition{
		{"drops_closing", "Drops closing within 24 hours", "attention", "/admin/drops?status=live", admin.PermissionDropsManage, `SELECT COUNT(*) count,MIN(closes_at) oldest FROM drops WHERE status='live' AND closes_at>now() AND closes_at<=now()+interval '24 hours'`, nil},
		{"drops_to_finalize", "Closed drops to finalize", "attention", "/admin/drops?status=closed", admin.PermissionDropsFinalize, `SELECT COUNT(*) count,MIN(closed_at) oldest FROM drops WHERE status='closed' AND finalized_at IS NULL`, nil},
		{"payment_corrections", "Open payment corrections", "attention", "/admin/drops?status=closed", admin.PermissionDropsFinalize, `SELECT COUNT(*) count,MIN(correction_deadline) oldest FROM payment_attempts WHERE status='rejected' AND correction_deadline>now()`, nil},
		{"production_shortages", "Open production shortages", "urgent", "/admin/production-batches", admin.PermissionDropsProductionManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM production_shortages WHERE status='open'`, nil},
		{"failed_batches", "Failed production batches", "urgent", "/admin/production-batches?status=failed", admin.PermissionDropsProductionManage, `SELECT COUNT(*) count,MIN(updated_at) oldest FROM production_batches WHERE status='failed'`, nil},
		{"pending_substitutions", "Substitutions awaiting decisions", "attention", "/admin/production-batches", admin.PermissionDropsProductionManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM production_substitutions WHERE decision='pending'`, nil},
	})
}

func (s *Service) inventoryAndCatalog(ctx context.Context, permissions map[string]bool) (QueueGroup, bool) {
	reconciliationQuery := `WITH keys AS (
			SELECT variant_id,location_id FROM inventory_balances
			UNION SELECT variant_id,location_id FROM inventory_movements
			UNION SELECT variant_id,location_id FROM stock_reservations WHERE state='active'
		), differences AS (
			SELECT keys.variant_id,
				COALESCE(b.on_hand_quantity,0) cached_on_hand,
				COALESCE((SELECT SUM(m.quantity_delta) FROM inventory_movements m WHERE m.variant_id=keys.variant_id AND m.location_id=keys.location_id),0) movement_on_hand,
				COALESCE(b.reserved_quantity,0) cached_reserved,
				COALESCE((SELECT SUM(r.quantity) FROM stock_reservations r WHERE r.variant_id=keys.variant_id AND r.location_id=keys.location_id AND r.state='active'),0) active_reserved
			FROM keys LEFT JOIN inventory_balances b ON b.variant_id=keys.variant_id AND b.location_id=keys.location_id
		) SELECT COUNT(*) count,NULL::timestamptz oldest FROM differences WHERE cached_on_hand<>movement_on_hand OR cached_reserved<>active_reserved`
	return s.loadQueueGroup(ctx, "inventory_catalog", "Inventory and catalog", permissions, []queueDefinition{
		{"inventory_mismatches", "Inventory reconciliation mismatches", "urgent", "/admin/inventory?view=reconciliation", admin.PermissionInventoryAdjust, reconciliationQuery, nil},
		{"zero_availability", "Ready Stock variants with zero availability", "attention", "/admin/inventory?stock=out", admin.PermissionCatalogManage, `SELECT COUNT(*) count,MIN(v.updated_at) oldest FROM product_variants v JOIN products p ON p.id=v.product_id WHERE v.active=true AND p.status='active' AND p.selling_mode='ready_stock' AND GREATEST(COALESCE((SELECT SUM(b.on_hand_quantity-b.reserved_quantity) FROM inventory_balances b WHERE b.variant_id=v.id),0),0)=0`, nil},
		{"activation_blockers", "Products blocked from activation", "normal", "/admin/products?status=draft", admin.PermissionCatalogManage, `SELECT COUNT(*) count,MIN(p.updated_at) oldest FROM products p JOIN categories c ON c.id=p.category_id WHERE p.status='draft' AND (c.status<>'active' OR NOT EXISTS (SELECT 1 FROM product_variants v WHERE v.product_id=p.id AND v.active=true AND COALESCE(v.price_override,p.base_price)>=0) OR NOT EXISTS (SELECT 1 FROM product_images i WHERE i.product_id=p.id AND i.is_primary=true AND i.deleted_at IS NULL))`, nil},
	})
}

func (s *Service) customersAndSupport(ctx context.Context, userID string, permissions map[string]bool) (QueueGroup, bool) {
	definitions := []queueDefinition{
		{"priority_support", "High-priority support", "urgent", "/admin/support?priority=high", admin.PermissionSupportManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM support_requests WHERE status IN ('open','in_progress') AND priority IN ('high','urgent')`, nil},
		{"support_followups", "Support follow-ups due", "attention", "/admin/support?follow_up=due", admin.PermissionSupportManage, `SELECT COUNT(*) count,MIN(next_follow_up_at) oldest FROM support_requests WHERE status IN ('open','in_progress','waiting_for_customer') AND next_follow_up_at<=now()`, nil},
		{"support_assigned", "Support assigned to me", "normal", "/admin/support?assigned=me", admin.PermissionSupportManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM support_requests WHERE status IN ('open','in_progress','waiting_for_customer') AND assigned_user_id=?`, []any{userID}},
		{"support_unassigned", "Unassigned support", "attention", "/admin/support?assigned=unassigned", admin.PermissionSupportManage, `SELECT COUNT(*) count,MIN(created_at) oldest FROM support_requests WHERE status IN ('open','in_progress') AND assigned_user_id IS NULL`, nil},
		{"reviews_pending", "Reviews awaiting moderation", "normal", "/admin/reviews?status=pending", admin.PermissionCatalogManage, `SELECT SUM(count) count,MIN(oldest) oldest FROM (SELECT COUNT(*) count,MIN(created_at) oldest FROM product_reviews WHERE status='pending' UNION ALL SELECT COUNT(*) count,MIN(created_at) oldest FROM service_reviews WHERE status='pending') reviews`, nil},
		{"notice_failures", "Customer notice failures", "urgent", "/admin/customer-notices?status=failed", admin.PermissionOrdersManage, `SELECT COUNT(*) count,MIN(updated_at) oldest FROM customer_notices WHERE status IN ('failed','dead')`, nil},
	}
	return s.loadQueueGroup(ctx, "customers_support", "Customers and support", permissions, definitions)
}
