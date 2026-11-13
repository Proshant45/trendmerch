package courier

import (
	"context"
	"errors"
	"time"
)

var (
	ErrDisabled         = errors.New("courier booking is disabled")
	ErrNotBookable      = errors.New("delivery is not bookable")
	ErrWeightMissing    = errors.New("an order item has no shipping weight snapshot")
	ErrWeightLimit      = errors.New("shipment exceeds courier weight limit")
	ErrIdempotencyKey   = errors.New("idempotency key is required")
	ErrAmbiguousBooking = errors.New("courier booking outcome is unknown")
	ErrInvalidSignature = errors.New("invalid webhook signature")
)

const ProviderPathao = "pathao"

type Location struct {
	ID                    int64  `json:"id"`
	Name                  string `json:"name"`
	HomeDeliveryAvailable *bool  `json:"home_delivery_available,omitempty"`
	PickupAvailable       *bool  `json:"pickup_available,omitempty"`
}
type BookingRequest struct {
	MerchantOrderID, RecipientName, RecipientPhone, RecipientAddress, ItemDescription, SpecialInstructions string
	StoreID, CityID, ZoneID, AreaID                                                                        int64
	DeliveryType, ItemQuantity, WeightGrams, CODAmountPoisha                                               int
}
type BookingResult struct {
	ConsignmentID, Status string
	FeePoisha             int
}
type QuoteRequest struct {
	StoreID, CityID, ZoneID, AreaID int64
	DeliveryType, WeightGrams       int
}
type QuoteResult struct{ FeePoisha int }
type TrackingResult struct {
	Status        string
	ConsignmentID string
	UpdatedAt     *time.Time
	InvoiceID     string
}

type Adapter interface {
	Quote(context.Context, QuoteRequest) (QuoteResult, error)
	Book(context.Context, BookingRequest) (BookingResult, error)
	Stores(context.Context) ([]Location, error)
	Cities(context.Context) ([]Location, error)
	Zones(context.Context, int64) ([]Location, error)
	Areas(context.Context, int64) ([]Location, error)
	Track(context.Context, string) (TrackingResult, error)
}

type FakeAdapter struct {
	QuoteResult    QuoteResult
	BookingResult  BookingResult
	TrackingResult TrackingResult
	Err            error
}

func (f *FakeAdapter) Quote(context.Context, QuoteRequest) (QuoteResult, error) {
	return f.QuoteResult, f.Err
}
func (f *FakeAdapter) Book(context.Context, BookingRequest) (BookingResult, error) {
	return f.BookingResult, f.Err
}
func (f *FakeAdapter) Stores(context.Context) ([]Location, error)       { return nil, f.Err }
func (f *FakeAdapter) Cities(context.Context) ([]Location, error)       { return nil, f.Err }
func (f *FakeAdapter) Zones(context.Context, int64) ([]Location, error) { return nil, f.Err }
func (f *FakeAdapter) Areas(context.Context, int64) ([]Location, error) { return nil, f.Err }
func (f *FakeAdapter) Track(context.Context, string) (TrackingResult, error) {
	return f.TrackingResult, f.Err
}
