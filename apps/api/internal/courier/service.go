package courier

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"trendmerch-api/internal/orders"
)

const maxWeightGrams = 10000

func AggregateWeight(items []orders.OrderItem) (int, error) {
	total := 0
	for _, item := range items {
		if item.UnitShippingWeightGrams == nil {
			return 0, ErrWeightMissing
		}
		total += *item.UnitShippingWeightGrams * item.Quantity
	}
	if total > maxWeightGrams {
		return 0, ErrWeightLimit
	}
	if total < 500 {
		total = 500
	}
	return total, nil
}

type Delivery struct {
	ID                     string     `json:"id"`
	OrderID                string     `json:"order_id"`
	Status                 string     `json:"status"`
	Provider               string     `json:"provider,omitempty"`
	ConsignmentID          string     `json:"consignment_id,omitempty"`
	BookingState           string     `json:"booking_state"`
	BookingIdempotencyKey  string     `json:"-"`
	LatestProviderStatus   string     `json:"latest_provider_status,omitempty"`
	ProviderStoreID        *int64     `json:"provider_store_id,omitempty"`
	ProviderCityID         *int64     `json:"provider_city_id,omitempty"`
	ProviderZoneID         *int64     `json:"provider_zone_id,omitempty"`
	ProviderAreaID         *int64     `json:"provider_area_id,omitempty"`
	DeliveryType           *int       `json:"delivery_type,omitempty"`
	ShipmentWeightGrams    *int       `json:"shipment_weight_grams,omitempty"`
	CODAmount              *int       `json:"cod_amount,omitempty"`
	QuotedCourierFee       *int       `json:"quoted_courier_fee,omitempty"`
	ActualCourierFee       *int       `json:"actual_courier_fee,omitempty"`
	SpecialInstructions    string     `json:"special_instructions,omitempty"`
	BookedAt               *time.Time `json:"booked_at,omitempty"`
	ProviderUpdatedAt      *time.Time `json:"provider_updated_at,omitempty"`
	ReconciliationRequired bool       `json:"reconciliation_required"`
	ReconciliationReason   string     `json:"reconciliation_reason,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

func (Delivery) TableName() string { return "deliveries" }

type Event struct {
	ID, Provider                                              string
	DeliveryID, OrderID                                       *string
	ConsignmentID, MerchantOrderID, EventName, ProviderStatus string
	ProviderTimestamp                                         *time.Time
	Payload                                                   json.RawMessage
	CollectedAmount                                           *int
	DeliveryFee                                               *int
	InvoiceID, ReturnReference, ReturnType, Reason            string
	DeduplicationHash, ProcessingState, ProcessingError       string
	CreatedAt                                                 time.Time
	ProcessedAt                                               *time.Time
}

func (Event) TableName() string { return "courier_events" }

type AdminEvent struct {
	ID                string     `json:"id"`
	EventName         string     `json:"event_name"`
	ProviderStatus    string     `json:"provider_status,omitempty"`
	ProviderTimestamp *time.Time `json:"provider_timestamp,omitempty"`
	CollectedAmount   *int       `json:"collected_amount,omitempty"`
	DeliveryFee       *int       `json:"delivery_fee,omitempty"`
	InvoiceID         string     `json:"invoice_id,omitempty"`
	ReturnReference   string     `json:"return_reference,omitempty"`
	ReturnType        string     `json:"return_type,omitempty"`
	Reason            string     `json:"reason,omitempty"`
	ProcessingState   string     `json:"processing_state"`
	ProcessingError   string     `json:"processing_error,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type CODSettlement struct {
	CollectionRecorded  bool   `json:"collection_recorded"`
	CollectionPaymentID string `json:"collection_payment_id,omitempty"`
	CollectionReference string `json:"collection_reference,omitempty"`
	PayoutRecorded      bool   `json:"payout_recorded"`
	PayoutReference     string `json:"payout_reference,omitempty"`
}

type AdminDetail struct {
	Delivery      *Delivery     `json:"delivery,omitempty"`
	Events        []AdminEvent  `json:"events"`
	CODSettlement CODSettlement `json:"cod_settlement"`
}

type AdminSummary struct {
	Delivery *Delivery `json:"delivery,omitempty"`
}

type AdminListItem struct {
	Delivery
	OrderNumber    string `json:"order_number"`
	CustomerName   string `json:"customer_name"`
	CustomerPhone  string `json:"customer_phone"`
	OrderStatus    string `json:"order_status"`
	PaymentStatus  string `json:"payment_status"`
	DeliveryStatus string `json:"delivery_status"`
	PaymentPlan    string `json:"payment_plan"`
}

type AdminList struct {
	Data  []AdminListItem `json:"data"`
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
}

type AdminListFilter struct {
	Search, BookingState, ProviderStatus string
	ReconciliationRequired               *bool
	Page, Limit                          int
}

type Service struct {
	db              *gorm.DB
	adapter         Adapter
	enabled         bool
	defaultStoreID  int64
	lifecycle       orders.ReadyStockLifecycle
	financial       orders.ReadyStockFinancial
	weightSnapshots orders.ShippingWeightSnapshotRepairer
	adminReader     adminReader
}

func NewService(db *gorm.DB, a Adapter, enabled bool, store int64, weightSnapshots orders.ShippingWeightSnapshotRepairer) *Service {
	return &Service{db: db, adapter: a, enabled: enabled, defaultStoreID: store, lifecycle: orders.NewReadyStockLifecycle(db), financial: orders.NewReadyStockFinancial(db), weightSnapshots: weightSnapshots, adminReader: newSQLAdminReader(db)}
}

type Selection struct {
	StoreID             int64  `json:"store_id"`
	CityID              int64  `json:"city_id"`
	ZoneID              int64  `json:"zone_id"`
	AreaID              int64  `json:"area_id"`
	DeliveryType        int    `json:"delivery_type"`
	SpecialInstructions string `json:"special_instructions"`
}
type QuoteResponse struct {
	Fee         int `json:"courier_fee"`
	WeightGrams int `json:"weight_grams"`
}

func (s *Service) shipment(ctx context.Context, orderID string) (*orders.Order, *Delivery, int, int, string, error) {
	var o orders.Order
	if err := s.db.WithContext(ctx).Preload("Items").First(&o, "id = ?", orderID).Error; err != nil {
		return nil, nil, 0, 0, "", err
	}
	var d Delivery
	if err := s.db.WithContext(ctx).First(&d, "order_id = ?", orderID).Error; err != nil {
		return nil, nil, 0, 0, "", err
	}
	if d.BookingState == "unbooked" {
		backfilled, err := s.weightSnapshots.BackfillMissing(ctx, orderID)
		if err != nil {
			return nil, nil, 0, 0, "", err
		}
		if backfilled {
			if err := s.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&o.Items).Error; err != nil {
				return nil, nil, 0, 0, "", err
			}
		}
	}
	weight, err := AggregateWeight(o.Items)
	if err != nil {
		return nil, nil, 0, 0, "", err
	}
	qty := 0
	names := make([]string, 0, len(o.Items))
	for _, item := range o.Items {
		qty += item.Quantity
		names = append(names, fmt.Sprintf("%s x%d", item.ProductNameSnapshot, item.Quantity))
	}
	return &o, &d, weight, qty, strings.Join(names, ", "), nil
}
func validSelection(x Selection) bool {
	return x.CityID > 0 && x.ZoneID > 0 && x.AreaID > 0 && (x.DeliveryType == 48 || x.DeliveryType == 12)
}
func (s *Service) Quote(ctx context.Context, id string, x Selection) (QuoteResponse, error) {
	if !s.enabled {
		return QuoteResponse{}, ErrDisabled
	}
	_, _, w, _, _, err := s.shipment(ctx, id)
	if err != nil {
		return QuoteResponse{}, err
	}
	if !validSelection(x) {
		return QuoteResponse{}, ErrNotBookable
	}
	store := x.StoreID
	if store == 0 {
		store = s.defaultStoreID
	}
	q, err := s.adapter.Quote(ctx, QuoteRequest{StoreID: store, CityID: x.CityID, ZoneID: x.ZoneID, AreaID: x.AreaID, DeliveryType: x.DeliveryType, WeightGrams: w})
	if err == nil {
		err = s.db.WithContext(ctx).Model(&Delivery{}).Where("order_id = ? AND booking_state = 'unbooked'", id).Updates(map[string]any{"quoted_courier_fee": q.FeePoisha, "provider_store_id": store, "provider_city_id": x.CityID, "provider_zone_id": x.ZoneID, "provider_area_id": x.AreaID, "delivery_type": x.DeliveryType, "shipment_weight_grams": w, "updated_at": time.Now().UTC()}).Error
	}
	return QuoteResponse{Fee: q.FeePoisha, WeightGrams: w}, err
}
func (s *Service) Book(ctx context.Context, id, key string, x Selection) (*Delivery, error) {
	if !s.enabled {
		return nil, ErrDisabled
	}
	if key == "" {
		return nil, ErrIdempotencyKey
	}
	o, d, w, qty, desc, err := s.shipment(ctx, id)
	if err != nil {
		return nil, err
	}
	if o.OrderType != orders.OrderTypeReadyStock || o.OrderStatus != orders.OrderStatusConfirmed || o.DeliveryStatus != orders.DeliveryStatusReadyForShipment || d.BookingState != "unbooked" {
		if d.BookingIdempotencyKey == key {
			return d, nil
		}
		return nil, ErrNotBookable
	}
	if !validSelection(x) {
		return nil, ErrNotBookable
	}
	store := x.StoreID
	if store == 0 {
		store = s.defaultStoreID
	}
	cod := 0
	if o.PaymentPlan == orders.PaymentPlanCODOnly || o.PaymentPlan == orders.PaymentPlanAdvanceThenCOD {
		cod = o.AmountDue
	}
	now := time.Now().UTC()
	updates := map[string]any{"provider": ProviderPathao, "booking_state": "requesting", "booking_idempotency_key": key, "provider_store_id": store, "provider_city_id": x.CityID, "provider_zone_id": x.ZoneID, "provider_area_id": x.AreaID, "delivery_type": x.DeliveryType, "shipment_weight_grams": w, "cod_amount": cod, "special_instructions": strings.TrimSpace(x.SpecialInstructions), "updated_at": now}
	r := s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ? AND booking_state = 'unbooked'", d.ID).Updates(updates)
	if r.Error != nil {
		return nil, r.Error
	}
	if r.RowsAffected != 1 {
		return nil, ErrNotBookable
	}
	result, err := s.adapter.Book(ctx, BookingRequest{MerchantOrderID: o.OrderNumber, RecipientName: o.CustomerName, RecipientPhone: o.CustomerPhoneNormalized, RecipientAddress: o.DeliveryAddress, ItemDescription: desc, SpecialInstructions: x.SpecialInstructions, StoreID: store, CityID: x.CityID, ZoneID: x.ZoneID, AreaID: x.AreaID, DeliveryType: x.DeliveryType, ItemQuantity: qty, WeightGrams: w, CODAmountPoisha: cod})
	if err != nil {
		state := "failed"
		var ne net.Error
		if errors.As(err, &ne) && (ne.Timeout() || ne.Temporary()) {
			state = "unknown"
		}
		s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", d.ID).Updates(map[string]any{"booking_state": state, "updated_at": time.Now().UTC()})
		if state == "unknown" {
			return nil, ErrAmbiguousBooking
		}
		return nil, err
	}
	now = time.Now().UTC()
	err = s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", d.ID).Updates(map[string]any{"booking_state": "booked", "consignment_id": result.ConsignmentID, "latest_provider_status": result.Status, "actual_courier_fee": result.FeePoisha, "booked_at": now, "provider_updated_at": now, "updated_at": now}).Error
	if err != nil {
		_ = s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", d.ID).Updates(map[string]any{"booking_state": "unknown", "updated_at": now}).Error
		return nil, err
	}
	return s.Get(ctx, d.ID)
}
func (s *Service) Get(ctx context.Context, id string) (*Delivery, error) {
	var d Delivery
	err := s.db.WithContext(ctx).First(&d, "id = ?", id).Error
	return &d, err
}

func (s *Service) AdminSummary(ctx context.Context, orderID string) (*AdminSummary, error) {
	return s.adminReader.SummaryByOrder(ctx, orderID)
}
func (s *Service) AdminDeliveryDetail(ctx context.Context, deliveryID string) (*AdminDetail, error) {
	return s.adminReader.DetailByID(ctx, deliveryID)
}
func (s *Service) AdminDeliveries(ctx context.Context, filter AdminListFilter) (*AdminList, error) {
	result, err := s.adminReader.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	if result.Data == nil {
		result.Data = []AdminListItem{}
	}
	return result, nil
}
func (s *Service) Stores(c context.Context) ([]Location, error) { return s.adapter.Stores(c) }
func (s *Service) Cities(c context.Context) ([]Location, error) { return s.adapter.Cities(c) }
func (s *Service) Zones(c context.Context, id int64) ([]Location, error) {
	return s.adapter.Zones(c, id)
}
func (s *Service) Areas(c context.Context, id int64) ([]Location, error) {
	return s.adapter.Areas(c, id)
}
func (s *Service) Resync(ctx context.Context, id string) (*Delivery, error) {
	return s.ResyncWithConsignment(ctx, id, "")
}
func (s *Service) ResyncWithConsignment(ctx context.Context, id, consignmentID string) (*Delivery, error) {
	d, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.ConsignmentID == "" && strings.TrimSpace(consignmentID) != "" && (d.BookingState == "unknown" || d.BookingState == "requesting") {
		now := time.Now().UTC()
		if err := s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", id).Updates(map[string]any{"provider": ProviderPathao, "consignment_id": strings.TrimSpace(consignmentID), "booking_state": "booked", "booked_at": now, "updated_at": now}).Error; err != nil {
			return nil, err
		}
		d.ConsignmentID = strings.TrimSpace(consignmentID)
	}
	if d.ConsignmentID == "" {
		return nil, ErrNotBookable
	}
	t, err := s.adapter.Track(ctx, d.ConsignmentID)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"event": "order.resynced", "consignment_id": d.ConsignmentID, "status": t.Status}
	if t.UpdatedAt != nil {
		payload["timestamp"] = t.UpdatedAt.Format(time.RFC3339)
	}
	raw, _ := json.Marshal(payload)
	if _, _, err = s.PersistWebhook(ctx, raw); err != nil {
		return nil, err
	}
	if t.InvoiceID != "" {
		paid, _ := json.Marshal(map[string]any{"event": "order.paid", "consignment_id": d.ConsignmentID, "invoice_id": t.InvoiceID})
		if _, _, err = s.PersistWebhook(ctx, paid); err != nil {
			return nil, err
		}
	}
	return s.Get(ctx, id)
}

func (s *Service) PersistWebhook(ctx context.Context, raw []byte) (*Event, bool, error) {
	var p map[string]any
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if err := decoder.Decode(&p); err != nil {
		return nil, false, err
	}
	eventName := stringField(p, "event", "event_name", "type")
	if eventName == "" {
		return nil, false, errors.New("webhook event name missing")
	}
	consignment := stringField(p, "consignment_id", "consignmentId")
	merchant := stringField(p, "merchant_order_id", "merchantOrderId")
	status := stringField(p, "order_status", "status")
	if status == "" {
		status = eventName
	}
	invoice := stringField(p, "invoice_id", "invoiceId")
	ret := stringField(p, "return_consignment_id", "return_id", "return_reference")
	reason := stringField(p, "reason")
	returnType := stringField(p, "return_type")
	h := sha256.Sum256(raw)
	hash := hex.EncodeToString(h[:])
	e := &Event{ID: uuid.NewString(), Provider: ProviderPathao, ConsignmentID: consignment, MerchantOrderID: merchant, EventName: eventName, ProviderStatus: status, Payload: json.RawMessage(raw), InvoiceID: invoice, ReturnReference: ret, ReturnType: returnType, Reason: reason, DeduplicationHash: hash, ProcessingState: "pending"}
	e.ProviderTimestamp = parseProviderTime(p)
	if amount := stringField(p, "collected_amount", "amount"); amount != "" {
		v, err := TakaToPoisha(amount)
		if err == nil {
			e.CollectedAmount = &v
		} else {
			e.ProcessingState = "needs_review"
			e.ProcessingError = "invalid collected amount"
		}
	}
	if fee := stringField(p, "delivery_fee"); fee != "" {
		v, err := TakaToPoisha(fee)
		if err == nil {
			e.DeliveryFee = &v
		} else {
			e.ProcessingState = "needs_review"
			e.ProcessingError = "invalid delivery fee"
		}
	}
	var d Delivery
	matchErr := gorm.ErrRecordNotFound
	if consignment != "" {
		matchErr = s.db.WithContext(ctx).Where("provider = ? AND consignment_id = ?", ProviderPathao, consignment).First(&d).Error
	}
	if errors.Is(matchErr, gorm.ErrRecordNotFound) && merchant != "" {
		matchErr = s.db.WithContext(ctx).Table("deliveries d").Select("d.*").Joins("JOIN orders o ON o.id=d.order_id").Where("o.order_number = ? AND d.provider = ? AND d.booking_state IN ('requesting','unknown','booked')", merchant, ProviderPathao).First(&d).Error
	}
	if matchErr == nil {
		e.DeliveryID = &d.ID
		e.OrderID = &d.OrderID
		if d.ConsignmentID == "" && consignment != "" {
			now := time.Now().UTC()
			if err := s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", d.ID).Updates(map[string]any{"provider": ProviderPathao, "consignment_id": consignment, "booking_state": "booked", "booked_at": now, "updated_at": now}).Error; err != nil {
				return nil, false, err
			}
		}
	} else if !errors.Is(matchErr, gorm.ErrRecordNotFound) {
		return nil, false, matchErr
	} else {
		e.ProcessingState = "unmatched"
	}
	result := s.db.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "deduplication_hash"}}, DoNothing: true}).Create(e)
	if result.Error != nil {
		return nil, false, result.Error
	}
	created := result.RowsAffected == 1
	if !created {
		var existing Event
		if err := s.db.WithContext(ctx).Where("deduplication_hash = ?", hash).First(&existing).Error; err != nil {
			return nil, false, err
		}
		return &existing, false, nil
	}
	if e.OrderID != nil && e.ProcessingState == "pending" {
		s.apply(ctx, e)
	} else if e.DeliveryID != nil && e.ProcessingState == "needs_review" {
		s.review(ctx, e, e.ProcessingError)
	}
	return e, created, nil
}
func stringField(p map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := p[k]; ok {
			switch x := v.(type) {
			case string:
				return strings.TrimSpace(x)
			case json.Number:
				return x.String()
			}
		}
	}
	return ""
}
func parseProviderTime(p map[string]any) *time.Time {
	for _, candidate := range []struct{ key, layout string }{{"timestamp", time.RFC3339}, {"event_time", time.RFC3339}, {"updated_at", "2006-01-02 15:04:05"}} {
		value := stringField(p, candidate.key)
		if value == "" {
			continue
		}
		if parsed, err := time.Parse(candidate.layout, value); err == nil {
			return &parsed
		}
	}
	return nil
}
func (s *Service) apply(ctx context.Context, e *Event) {
	kind := classifyEvent(e.EventName, e.ProviderStatus)
	actor := orders.LifecycleActor{Type: "courier"}
	var err error
	if kind == "review" {
		reason := "courier exception requires staff reconciliation"
		if e.Reason != "" {
			reason += ": " + e.Reason
		}
		s.review(ctx, e, reason)
		return
	}
	if kind == "possession" {
		_, err = s.lifecycle.Dispatch(ctx, *e.OrderID, "pathao:"+e.DeduplicationHash, actor)
		if errors.Is(err, orders.ErrAlreadyDispatched) {
			err = nil
		}
	}
	if kind == "delivery_failed" {
		reason := e.Reason
		if reason == "" {
			reason = "Pathao delivery failed"
		}
		_, err = s.lifecycle.FailDelivery(ctx, *e.OrderID, "pathao:"+e.DeduplicationHash+":failed", reason, actor)
	}
	if err == nil && kind == "delivered" {
		var current orders.Order
		if dbErr := s.db.WithContext(ctx).First(&current, "id = ?", *e.OrderID).Error; dbErr != nil {
			err = dbErr
		} else if current.DeliveryStatus == orders.DeliveryStatusReadyForShipment {
			_, err = s.lifecycle.Dispatch(ctx, *e.OrderID, "pathao:"+e.DeduplicationHash+":possession", actor)
		}
	}
	if err == nil && kind == "delivered" {
		_, err = s.lifecycle.Deliver(ctx, *e.OrderID, "pathao:"+e.DeduplicationHash+":deliver", actor)
		if err == nil {
			var o orders.Order
			if dbErr := s.db.WithContext(ctx).First(&o, "id = ?", *e.OrderID).Error; dbErr != nil {
				err = dbErr
			}
			if err == nil && (o.PaymentPlan == orders.PaymentPlanCODOnly || o.PaymentPlan == orders.PaymentPlanAdvanceThenCOD) && e.CollectedAmount == nil {
				s.review(ctx, e, "delivered COD event has no collected amount")
				return
			}
			if err == nil && e.CollectedAmount != nil {
				if *e.CollectedAmount == o.AmountDue {
					_, err = s.financial.RecordCODCollection(ctx, o.ID, "pathao:"+e.DeduplicationHash+":collect", orders.CODCollectionCommand{Amount: *e.CollectedAmount, ExternalReference: e.ConsignmentID}, actor)
					if err == nil {
						s.reapplyPendingPayouts(ctx, o.ID)
					}
				} else {
					s.review(ctx, e, "COD collected amount does not match outstanding amount")
					return
				}
			}
		}
	}
	if err == nil && kind == "paid" {
		_, err = s.financial.RecordCourierPayout(ctx, *e.OrderID, "pathao:"+e.DeduplicationHash+":payout", orders.CourierPayoutCommand{ExternalReference: e.InvoiceID}, actor)
		if errors.Is(err, orders.ErrInvalidCODTransition) {
			return
		}
	}
	now := time.Now().UTC()
	occurred := now
	if e.ProviderTimestamp != nil {
		occurred = *e.ProviderTimestamp
	}
	state := "applied"
	msg := ""
	if err != nil {
		state = "needs_review"
		msg = err.Error()
	}
	s.db.WithContext(ctx).Model(&Event{}).Where("id = ?", e.ID).Updates(map[string]any{"processing_state": state, "processing_error": msg, "processed_at": now})
	s.projectProviderStatus(ctx, e, kind, occurred)
}

func (s *Service) projectProviderStatus(ctx context.Context, e *Event, kind string, occurred time.Time) {
	if e.DeliveryID == nil {
		return
	}
	q := s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ? AND (provider_updated_at IS NULL OR provider_updated_at <= ?)", *e.DeliveryID, occurred)
	if kind != "delivered" {
		q = q.Where("LOWER(COALESCE(latest_provider_status,'')) <> 'delivered'")
	}
	updates := map[string]any{"latest_provider_status": e.ProviderStatus, "provider_updated_at": occurred, "updated_at": time.Now().UTC()}
	if e.DeliveryFee != nil {
		updates["actual_courier_fee"] = *e.DeliveryFee
	}
	_ = q.Updates(updates).Error
}

func classifyEvent(event, status string) string {
	e := strings.ToLower(strings.TrimSpace(event))
	s := strings.ToLower(strings.TrimSpace(status))
	switch e {
	case "order.paid":
		return "paid"
	case "order.delivered":
		return "delivered"
	case "order.partial-delivery", "order.returned", "order.exchanged", "order.paid-return", "order.returned-to-merchant", "order.return-id-created", "order.pickup-failed", "order.pickup-cancelled", "order.on-hold":
		return "review"
	case "order.delivery-failed":
		return "delivery_failed"
	case "order.picked", "order.at-the-sorting-hub", "order.in-transit", "order.received-at-last-mile-hub", "order.assigned-for-delivery":
		return "possession"
	}
	switch s {
	case "picked", "picked_up", "in_transit", "in-transit", "at_the_sorting_hub", "at-the-sorting-hub", "received_at_last_mile_hub", "received-at-last-mile-hub", "assigned_for_delivery", "assigned-for-delivery":
		return "possession"
	case "delivered":
		return "delivered"
	case "delivery_failed", "delivery-failed":
		return "delivery_failed"
	case "partial_delivery", "returned", "return", "exchange", "exchanged", "paid_return", "paid-return":
		return "review"
	}
	return "tracking"
}

func (s *Service) reapplyPendingPayouts(ctx context.Context, orderID string) {
	var events []Event
	if err := s.db.WithContext(ctx).Where("order_id = ? AND processing_state = 'pending' AND event_name = 'order.paid'", orderID).Order("created_at").Find(&events).Error; err != nil {
		return
	}
	for i := range events {
		s.apply(ctx, &events[i])
	}
}
func (s *Service) review(ctx context.Context, e *Event, reason string) {
	now := time.Now().UTC()
	occurred := now
	if e.ProviderTimestamp != nil {
		occurred = *e.ProviderTimestamp
	}
	s.projectProviderStatus(ctx, e, classifyEvent(e.EventName, e.ProviderStatus), occurred)
	s.db.WithContext(ctx).Model(&Event{}).Where("id = ?", e.ID).Updates(map[string]any{"processing_state": "needs_review", "processing_error": reason, "processed_at": now})
	if e.DeliveryID != nil {
		s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", *e.DeliveryID).Updates(map[string]any{"reconciliation_required": true, "reconciliation_reason": reason, "updated_at": now})
	}
}
