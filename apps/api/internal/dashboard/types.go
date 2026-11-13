package dashboard

import "time"

const (
	Range24Hours = "24h"
	Range7Days   = "7d"
	Range30Days  = "30d"
	RangeCustom  = "custom"
)

type Range struct {
	Key             string    `json:"key"`
	CurrentStart    time.Time `json:"current_start"`
	CurrentEnd      time.Time `json:"current_end"`
	ComparisonStart time.Time `json:"comparison_start"`
	ComparisonEnd   time.Time `json:"comparison_end"`
	Bucket          string    `json:"bucket"`
}

type Metric struct {
	Current       int64    `json:"current"`
	Previous      int64    `json:"previous"`
	ChangePercent *float64 `json:"change_percent,omitempty"`
}

type FinancialMetrics struct {
	ConfirmedOrderValue        Metric `json:"confirmed_order_value"`
	NetSettledReceipts         Metric `json:"net_settled_receipts"`
	AverageConfirmedOrderValue Metric `json:"average_confirmed_order_value"`
	CompletedRefunds           Metric `json:"completed_refunds"`
	OutstandingRefundAmount    int64  `json:"outstanding_refund_amount"`
}

type TrendPoint struct {
	Bucket              time.Time `json:"bucket"`
	ConfirmedOrders     int64     `json:"confirmed_orders"`
	ConfirmedOrderValue *int64    `json:"confirmed_order_value,omitempty"`
	NetSettledReceipts  *int64    `json:"net_settled_receipts,omitempty"`
}

type Breakdown struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int64  `json:"count"`
	Value *int64 `json:"value,omitempty"`
}

type RankedItem struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Units int64  `json:"units"`
	Value *int64 `json:"value,omitempty"`
}

type CustomerHealth struct {
	NewCustomers       int64 `json:"new_customers"`
	RepeatCustomers    int64 `json:"repeat_customers"`
	UnlinkedOrderCount int64 `json:"unlinked_order_count"`
}

type FulfilmentHealth struct {
	AverageConfirmationToDispatchSeconds int64 `json:"average_confirmation_to_dispatch_seconds"`
	ResolvedDeliveryAttempts             int64 `json:"resolved_delivery_attempts"`
	FailedDeliveryAttempts               int64 `json:"failed_delivery_attempts"`
	ReturnedUnits                        int64 `json:"returned_units"`
	EligibleDispatchedUnits              int64 `json:"eligible_dispatched_units"`
}

type Performance struct {
	ConfirmedOrders Metric            `json:"confirmed_orders"`
	Financial       *FinancialMetrics `json:"financial,omitempty"`
	Trend           []TrendPoint      `json:"trend"`
	OrderTypes      []Breakdown       `json:"order_types"`
	DeliveryZones   []Breakdown       `json:"delivery_zones"`
	OrderSources    []Breakdown       `json:"order_sources"`
	PaymentMethods  []Breakdown       `json:"payment_methods,omitempty"`
	TopProducts     []RankedItem      `json:"top_products"`
	TopVariants     []RankedItem      `json:"top_variants"`
	Customers       CustomerHealth    `json:"customers"`
	Fulfilment      FulfilmentHealth  `json:"fulfilment"`
}

type QueueItem struct {
	Key        string     `json:"key"`
	Label      string     `json:"label"`
	Count      int64      `json:"count"`
	OldestAt   *time.Time `json:"oldest_at,omitempty"`
	Severity   string     `json:"severity"`
	Href       string     `json:"href"`
	Permission string     `json:"permission"`
}

type QueueGroup struct {
	Key        string      `json:"key"`
	Label      string      `json:"label"`
	Status     string      `json:"status"`
	ReasonCode string      `json:"reason_code,omitempty"`
	Items      []QueueItem `json:"items,omitempty"`
}

type Response struct {
	SnapshotAt  time.Time    `json:"snapshot_at"`
	Timezone    string       `json:"timezone"`
	Range       Range        `json:"range"`
	Performance Performance  `json:"performance"`
	Queues      []QueueGroup `json:"queues"`
}
