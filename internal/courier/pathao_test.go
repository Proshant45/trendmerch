package courier

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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
			body = `{"data":{"price":"75.50"}}`
		default:
			return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("not found")), Header: make(http.Header)}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	a := NewPathaoAdapter(config.PathaoConfig{BaseURL: "https://pathao.test", ClientID: "id", ClientSecret: "secret", Username: "u", Password: "p"}, client)
	q, err := a.Quote(t.Context(), QuoteRequest{StoreID: 1, CityID: 2, ZoneID: 3, DeliveryType: 48, WeightGrams: 500})
	if err != nil || q.FeePoisha != 7550 {
		t.Fatalf("quote=%+v err=%v", q, err)
	}
	_, _ = a.Quote(t.Context(), QuoteRequest{})
	if tokenCalls != 1 || quoteCalls != 2 {
		t.Fatalf("calls token=%d quote=%d", tokenCalls, quoteCalls)
	}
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
	if got := classifyEvent("order.updated", "delivery_failed"); got != "tracking" {
		t.Fatalf("failure classified as %s", got)
	}
	if got := classifyEvent("order.updated", "unpaid"); got != "tracking" {
		t.Fatalf("unpaid classified as %s", got)
	}
	if got := classifyEvent("order.delivered", "delivered"); got != "delivered" {
		t.Fatalf("delivered classified as %s", got)
	}
}
