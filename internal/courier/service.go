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
	ID, OrderID, Status, Provider, ConsignmentID, BookingState, BookingIdempotencyKey, LatestProviderStatus string
	ProviderStoreID, ProviderCityID, ProviderZoneID, ProviderAreaID                                         *int64
	DeliveryType, ShipmentWeightGrams, CODAmount, QuotedCourierFee, ActualCourierFee                        *int
	SpecialInstructions                                                                                     string
	BookedAt, ProviderUpdatedAt                                                                             *time.Time
	ReconciliationRequired                                                                                  bool
	ReconciliationReason                                                                                    string
	CreatedAt, UpdatedAt                                                                                    time.Time
}

func (Delivery) TableName() string { return "deliveries" }

type Event struct {
	ID, Provider                                                                    string
	DeliveryID, OrderID                                                             *string
	ConsignmentID, MerchantOrderID, EventName, ProviderStatus                       string
	ProviderTimestamp                                                               *time.Time
	Payload                                                                         json.RawMessage
	CollectedAmount                                                                 *int
	InvoiceID, ReturnReference, DeduplicationHash, ProcessingState, ProcessingError string
	CreatedAt                                                                       time.Time
	ProcessedAt                                                                     *time.Time
}

func (Event) TableName() string { return "courier_events" }

type Service struct {
	db             *gorm.DB
	adapter        Adapter
	enabled        bool
	defaultStoreID int64
	lifecycle      orders.ReadyStockLifecycle
	financial      orders.ReadyStockFinancial
}

func NewService(db *gorm.DB, a Adapter, enabled bool, store int64) *Service {
	return &Service{db: db, adapter: a, enabled: enabled, defaultStoreID: store, lifecycle: orders.NewReadyStockLifecycle(db), financial: orders.NewReadyStockFinancial(db)}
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
func (s *Service) Stores(c context.Context) ([]Location, error) { return s.adapter.Stores(c) }
func (s *Service) Cities(c context.Context) ([]Location, error) { return s.adapter.Cities(c) }
func (s *Service) Zones(c context.Context, id int64) ([]Location, error) {
	return s.adapter.Zones(c, id)
}
func (s *Service) Areas(c context.Context, id int64) ([]Location, error) {
	return s.adapter.Areas(c, id)
}
func (s *Service) Resync(ctx context.Context, id string) (*Delivery, error) {
	d, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.ConsignmentID == "" {
		return nil, ErrNotBookable
	}
	t, err := s.adapter.Track(ctx, d.ConsignmentID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	err = s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", id).Updates(map[string]any{"latest_provider_status": t.Status, "provider_updated_at": now, "updated_at": now}).Error
	if err != nil {
		return nil, err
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
	invoice := stringField(p, "invoice_id", "invoiceId")
	ret := stringField(p, "return_id", "return_reference")
	h := sha256.Sum256(raw)
	hash := hex.EncodeToString(h[:])
	e := &Event{ID: uuid.NewString(), Provider: ProviderPathao, ConsignmentID: consignment, MerchantOrderID: merchant, EventName: eventName, ProviderStatus: status, Payload: json.RawMessage(raw), InvoiceID: invoice, ReturnReference: ret, DeduplicationHash: hash, ProcessingState: "pending"}
	if stamp := stringField(p, "timestamp", "event_time", "updated_at"); stamp != "" {
		if parsed, err := time.Parse(time.RFC3339, stamp); err == nil {
			e.ProviderTimestamp = &parsed
		}
	}
	if amount := stringField(p, "collected_amount", "amount"); amount != "" {
		v, err := TakaToPoisha(amount)
		if err == nil {
			e.CollectedAmount = &v
		} else {
			e.ProcessingState = "needs_review"
			e.ProcessingError = "invalid collected amount"
		}
	}
	var d Delivery
	q := s.db.WithContext(ctx).Where("provider = ? AND consignment_id = ?", ProviderPathao, consignment)
	if consignment == "" {
		q = s.db.WithContext(ctx).Table("deliveries d").Select("d.*").Joins("JOIN orders o ON o.id=d.order_id").Where("o.order_number = ?", merchant)
	}
	if err := q.First(&d).Error; err == nil {
		e.DeliveryID = &d.ID
		e.OrderID = &d.OrderID
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, err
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
func (s *Service) apply(ctx context.Context, e *Event) {
	kind := classifyEvent(e.EventName, e.ProviderStatus)
	actor := orders.LifecycleActor{Type: "courier"}
	var err error
	if kind == "review" {
		s.review(ctx, e, "courier exception requires staff reconciliation")
		return
	}
	if kind == "possession" {
		_, err = s.lifecycle.Dispatch(ctx, *e.OrderID, "pathao:"+e.DeduplicationHash, actor)
		if errors.Is(err, orders.ErrAlreadyDispatched) {
			err = nil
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
	state := "applied"
	msg := ""
	if err != nil {
		state = "needs_review"
		msg = err.Error()
	}
	s.db.WithContext(ctx).Model(&Event{}).Where("id = ?", e.ID).Updates(map[string]any{"processing_state": state, "processing_error": msg, "processed_at": now})
	q := s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", *e.DeliveryID)
	if kind != "delivered" {
		q = q.Where("LOWER(COALESCE(latest_provider_status,'')) <> 'delivered'")
	}
	q.Updates(map[string]any{"latest_provider_status": e.ProviderStatus, "provider_updated_at": now, "updated_at": now})
}

func classifyEvent(event, status string) string {
	e := strings.ToLower(strings.TrimSpace(event))
	s := strings.ToLower(strings.TrimSpace(status))
	switch e {
	case "order.paid":
		return "paid"
	case "order.delivered":
		return "delivered"
	case "order.partial-delivery", "order.returned", "order.exchange", "order.paid-return":
		return "review"
	case "order.picked", "order.in-transit":
		return "possession"
	}
	switch s {
	case "picked", "picked_up", "in_transit", "in-transit":
		return "possession"
	case "delivered":
		return "delivered"
	case "partial_delivery", "returned", "return", "exchange":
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
	s.db.WithContext(ctx).Model(&Event{}).Where("id = ?", e.ID).Updates(map[string]any{"processing_state": "needs_review", "processing_error": reason, "processed_at": now})
	if e.DeliveryID != nil {
		s.db.WithContext(ctx).Model(&Delivery{}).Where("id = ?", *e.DeliveryID).Updates(map[string]any{"reconciliation_required": true, "reconciliation_reason": reason, "updated_at": now})
	}
}
