package courier

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"trendmerch-api/internal/config"
	"trendmerch-api/internal/orders"
)

func TestMoneyConversionIsExact(t *testing.T) {
	for _, tc := range []struct {
		taka   string
		poisha int
	}{{"0", 0}, {"1", 100}, {"12.3", 1230}, {"99.99", 9999}} {
		got, err := TakaToPoisha(tc.taka)
		if err != nil || got != tc.poisha {
			t.Fatalf("%s: got %d, %v", tc.taka, got, err)
		}
	}
	if _, err := TakaToPoisha("1.001"); err == nil {
		t.Fatal("expected precision error")
	}
}

func TestPathaoBookingConversions(t *testing.T) {
	if got, err := pathaoPhone("+8801712345678"); err != nil || got != "01712345678" {
		t.Fatalf("phone=%s err=%v", got, err)
	}
	if got, err := poishaToPathaoTaka(90000); err != nil || got != 900 {
		t.Fatalf("taka=%d err=%v", got, err)
	}
	if _, err := poishaToPathaoTaka(90001); err == nil {
		t.Fatal("expected fractional taka rejection")
	}
	if got := pathaoWeight(1050); got != "1.05" {
		t.Fatalf("weight=%s", got)
	}
}

func TestAggregateWeightUsesOrderSnapshotsAndMinimum(t *testing.T) {
	w := 200
	got, err := AggregateWeight([]orders.OrderItem{{Quantity: 2, UnitShippingWeightGrams: &w}})
	if err != nil || got != 500 {
		t.Fatalf("got %d, %v", got, err)
	}
	if _, err := AggregateWeight([]orders.OrderItem{{Quantity: 1}}); err != ErrWeightMissing {
		t.Fatalf("got %v", err)
	}
	w = 6000
	if _, err := AggregateWeight([]orders.OrderItem{{Quantity: 2, UnitShippingWeightGrams: &w}}); err != ErrWeightLimit {
		t.Fatalf("got %v", err)
	}
}

func TestPathaoOAuthAndQuoteMapping(t *testing.T) {
	var tokenCalls, quoteCalls int
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body := ""
		switch r.URL.Path {
		case "/aladdin/api/v1/issue-token":
			tokenCalls++
			body = `{"access_token":"access","refresh_token":"refresh","expires_in":3600}`
		case "/aladdin/api/v1/merchant/price-plan":
			quoteCalls++
			if r.Header.Get("Authorization") != "Bearer access" {
				t.Errorf("missing bearer token")
			}
			var payload map[string]any
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}
			if quoteCalls == 1 && payload["item_weight"] != float64(0.5) {
				t.Errorf("item_weight=%#v", payload["item_weight"])
			}
			body = `{"data":{"price":75.50,"final_price":70}}`
		default:
			return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("not found")), Header: make(http.Header)}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	a := NewPathaoAdapter(config.PathaoConfig{BaseURL: "https://pathao.test", ClientID: "id", ClientSecret: "secret", Username: "u", Password: "p"}, client)
	q, err := a.Quote(t.Context(), QuoteRequest{StoreID: 1, CityID: 2, ZoneID: 3, DeliveryType: 48, WeightGrams: 500})
	if err != nil || q.FeePoisha != 7000 {
		t.Fatalf("quote=%+v err=%v", q, err)
	}
	_, _ = a.Quote(t.Context(), QuoteRequest{})
	if tokenCalls != 1 || quoteCalls != 2 {
		t.Fatalf("calls token=%d quote=%d", tokenCalls, quoteCalls)
	}
}

func TestPathaoBookUsesDocumentedPayload(t *testing.T) {
	client := authenticatedClient(t, func(r *http.Request) string {
		if r.URL.Path != "/aladdin/api/v1/orders" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		var p map[string]any
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		if p["recipient_phone"] != "01712345678" {
			t.Errorf("phone=%#v", p["recipient_phone"])
		}
		if p["item_weight"] != "0.5" {
			t.Errorf("weight=%#v", p["item_weight"])
		}
		if p["amount_to_collect"] != float64(900) {
			t.Errorf("collect=%#v", p["amount_to_collect"])
		}
		return `{"data":{"consignment_id":"DL1","order_status":"Pending","delivery_fee":80}}`
	})
	a := NewPathaoAdapter(config.PathaoConfig{BaseURL: "https://pathao.test", ClientID: "id", ClientSecret: "secret", Username: "u", Password: "p"}, client)
	result, err := a.Book(t.Context(), BookingRequest{RecipientName: "Customer", RecipientPhone: "+8801712345678", RecipientAddress: "Dhaka address", WeightGrams: 500, CODAmountPoisha: 90000})
	if err != nil || result.ConsignmentID != "DL1" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestPathaoCitiesUsesDocumentedEndpoint(t *testing.T) {
	client := authenticatedClient(t, func(r *http.Request) string {
		if r.URL.Path != "/aladdin/api/v1/city-list" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		return `{"data":{"data":[{"city_id":1,"city_name":"Dhaka"}]}}`
	})
	a := NewPathaoAdapter(config.PathaoConfig{BaseURL: "https://pathao.test", ClientID: "id", ClientSecret: "secret", Username: "u", Password: "p"}, client)
	locations, err := a.Cities(t.Context())
	if err != nil || len(locations) != 1 || locations[0].Name != "Dhaka" {
		t.Fatalf("locations=%+v err=%v", locations, err)
	}
}

func TestProviderTimeFallsBackToDocumentedUpdatedAt(t *testing.T) {
	p := map[string]any{"timestamp": "bad", "updated_at": "2024-12-27 23:49:43"}
	got := parseProviderTime(p)
	if got == nil || got.Year() != 2024 || got.Hour() != 23 {
		t.Fatalf("time=%v", got)
	}
}

func TestPathaoAreasPreserveAvailability(t *testing.T) {
	client := authenticatedClient(t, func(r *http.Request) string {
		return `{"data":{"data":[{"area_id":37,"area_name":"Bonolota","home_delivery_available":true,"pickup_available":false}]}}`
	})
	a := NewPathaoAdapter(config.PathaoConfig{BaseURL: "https://pathao.test", ClientID: "id", ClientSecret: "secret", Username: "u", Password: "p"}, client)
	areas, err := a.Areas(t.Context(), 1)
	if err != nil || len(areas) != 1 || areas[0].HomeDeliveryAvailable == nil || !*areas[0].HomeDeliveryAvailable || areas[0].PickupAvailable == nil || *areas[0].PickupAvailable {
		t.Fatalf("areas=%+v err=%v", areas, err)
	}
}

func authenticatedClient(t *testing.T, handle func(*http.Request) string) *http.Client {
	t.Helper()
	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body := ""
		if r.URL.Path == "/aladdin/api/v1/issue-token" {
			body = `{"access_token":"access","refresh_token":"refresh","expires_in":3600}`
		} else {
			body = handle(r)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSignatureValidation(t *testing.T) {
	body := []byte(`{"event":"order.updated"}`)
	secret := "secret"
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))
	if !ValidateSignature(body, signature, secret) {
		t.Fatal("valid signature rejected")
	}
	if ValidateSignature(append(body, ' '), signature, secret) {
		t.Fatal("modified body accepted")
	}
}

func TestClassifyEventDoesNotConfuseFailureOrUnpaid(t *testing.T) {
	if got := classifyEvent("order.updated", "delivery_failed"); got != "delivery_failed" {
		t.Fatalf("failure classified as %s", got)
	}
	if got := classifyEvent("order.updated", "unpaid"); got != "tracking" {
		t.Fatalf("unpaid classified as %s", got)
	}
	if got := classifyEvent("order.delivered", "delivered"); got != "delivered" {
		t.Fatalf("delivered classified as %s", got)
	}
}

func TestAllDocumentedWebhookEventsAreClassified(t *testing.T) {
	cases := map[string]string{"order.created": "tracking", "order.updated": "tracking", "order.pickup-requested": "tracking", "order.assigned-for-pickup": "tracking", "order.picked": "possession", "order.pickup-failed": "review", "order.pickup-cancelled": "review", "order.at-the-sorting-hub": "possession", "order.in-transit": "possession", "order.received-at-last-mile-hub": "possession", "order.assigned-for-delivery": "possession", "order.delivered": "delivered", "order.partial-delivery": "review", "order.returned": "review", "order.delivery-failed": "delivery_failed", "order.on-hold": "review", "order.paid": "paid", "order.paid-return": "review", "order.exchanged": "review", "order.returned-to-merchant": "review", "order.return-id-created": "review"}
	for event, want := range cases {
		if got := classifyEvent(event, ""); got != want {
			t.Errorf("%s: got %s want %s", event, got, want)
		}
	}
}
