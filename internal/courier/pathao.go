package courier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"trendmerch-api/internal/config"
)

type PathaoAdapter struct {
	cfg                       config.PathaoConfig
	http                      *http.Client
	mu                        sync.Mutex
	accessToken, refreshToken string
	expiresAt                 time.Time
	store                     TokenStore
	loaded                    bool
}

func NewPathaoAdapter(cfg config.PathaoConfig, client *http.Client, stores ...TokenStore) *PathaoAdapter {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	var store TokenStore
	if len(stores) > 0 {
		store = stores[0]
	}
	return &PathaoAdapter{cfg: cfg, http: client, store: store}
}

func TakaToPoisha(value string) (int, error) {
	value = strings.TrimSpace(value)
	parts := strings.Split(value, ".")
	if len(parts) > 2 || value == "" {
		return 0, fmt.Errorf("invalid BDT amount %q", value)
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole < 0 {
		return 0, fmt.Errorf("invalid BDT amount %q", value)
	}
	frac := "00"
	if len(parts) == 2 {
		frac = parts[1]
		if len(frac) > 2 {
			return 0, fmt.Errorf("invalid BDT precision")
		}
		frac += strings.Repeat("0", 2-len(frac))
	}
	f, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, err
	}
	return int(whole*100 + f), nil
}
func PoishaToTaka(value int) string { return fmt.Sprintf("%d.%02d", value/100, value%100) }

func poishaToPathaoTaka(value int) (int, error) {
	if value < 0 || value%100 != 0 {
		return 0, fmt.Errorf("Pathao amount must be a non-negative whole taka value")
	}
	return value / 100, nil
}

func pathaoWeight(grams int) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%d.%03d", grams/1000, grams%1000), "0"), ".")
}

func pathaoPhone(phone string) (string, error) {
	phone = strings.TrimSpace(phone)
	if strings.HasPrefix(phone, "+880") {
		phone = "0" + strings.TrimPrefix(phone, "+880")
	}
	if len(phone) != 11 || !strings.HasPrefix(phone, "01") {
		return "", fmt.Errorf("Pathao recipient phone must be an 11-digit Bangladesh number")
	}
	if _, err := strconv.ParseUint(phone, 10, 64); err != nil {
		return "", fmt.Errorf("Pathao recipient phone must contain digits only")
	}
	return phone, nil
}

func (p *PathaoAdapter) token(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.loaded {
		p.loaded = true
		if p.store != nil {
			if saved, err := p.store.Load(ctx, ProviderPathao); err == nil {
				p.accessToken, p.refreshToken, p.expiresAt = saved.AccessToken, saved.RefreshToken, saved.ExpiresAt
			}
		}
	}
	if p.accessToken != "" && time.Now().Add(time.Minute).Before(p.expiresAt) {
		return p.accessToken, nil
	}
	body := map[string]any{"client_id": p.cfg.ClientID, "client_secret": p.cfg.ClientSecret}
	endpoint := "/aladdin/api/v1/issue-token"
	if p.refreshToken != "" {
		body["grant_type"] = "refresh_token"
		body["refresh_token"] = p.refreshToken
	} else {
		body["grant_type"] = "password"
		body["username"] = p.cfg.Username
		body["password"] = p.cfg.Password
	}
	var out struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := p.raw(ctx, http.MethodPost, endpoint, "", body, &out); err != nil {
		return "", err
	}
	p.accessToken, p.refreshToken = out.AccessToken, out.RefreshToken
	p.expiresAt = time.Now().Add(time.Duration(out.ExpiresIn) * time.Second)
	if p.store != nil {
		if err := p.store.Save(ctx, ProviderPathao, StoredToken{AccessToken: p.accessToken, RefreshToken: p.refreshToken, ExpiresAt: p.expiresAt}); err != nil {
			return "", err
		}
	}
	return p.accessToken, nil
}
func (p *PathaoAdapter) raw(ctx context.Context, method, path, token string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, p.cfg.BaseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("pathao http %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}
func (p *PathaoAdapter) call(ctx context.Context, method, path string, body, out any) error {
	token, err := p.token(ctx)
	if err != nil {
		return err
	}
	err = p.raw(ctx, method, path, token, body, out)
	if err != nil && strings.Contains(err.Error(), "http 401") {
		p.mu.Lock()
		p.accessToken = ""
		p.mu.Unlock()
		token, e := p.token(ctx)
		if e != nil {
			return e
		}
		return p.raw(ctx, method, path, token, body, out)
	}
	return err
}
func (p *PathaoAdapter) Quote(ctx context.Context, q QuoteRequest) (QuoteResult, error) {
	var out struct {
		Data struct {
			Price      json.Number `json:"price"`
			FinalPrice json.Number `json:"final_price"`
		} `json:"data"`
	}
	err := p.call(ctx, http.MethodPost, "/aladdin/api/v1/merchant/price-plan", map[string]any{"store_id": q.StoreID, "item_type": 2, "delivery_type": q.DeliveryType, "item_weight": float64(q.WeightGrams) / 1000, "recipient_city": q.CityID, "recipient_zone": q.ZoneID}, &out)
	if err != nil {
		return QuoteResult{}, err
	}
	feeValue := out.Data.FinalPrice.String()
	if feeValue == "" {
		feeValue = out.Data.Price.String()
	}
	fee, err := TakaToPoisha(feeValue)
	return QuoteResult{FeePoisha: fee}, err
}
func (p *PathaoAdapter) Book(ctx context.Context, b BookingRequest) (BookingResult, error) {
	var out struct {
		Data struct {
			ConsignmentID string      `json:"consignment_id"`
			OrderStatus   string      `json:"order_status"`
			DeliveryFee   json.Number `json:"delivery_fee"`
		} `json:"data"`
	}
	phone, err := pathaoPhone(b.RecipientPhone)
	if err != nil {
		return BookingResult{}, err
	}
	collect, err := poishaToPathaoTaka(b.CODAmountPoisha)
	if err != nil {
		return BookingResult{}, err
	}
	payload := map[string]any{"store_id": b.StoreID, "merchant_order_id": b.MerchantOrderID, "recipient_name": b.RecipientName, "recipient_phone": phone, "recipient_address": b.RecipientAddress, "recipient_city": b.CityID, "recipient_zone": b.ZoneID, "recipient_area": b.AreaID, "delivery_type": b.DeliveryType, "item_type": 2, "special_instruction": b.SpecialInstructions, "item_quantity": b.ItemQuantity, "item_weight": pathaoWeight(b.WeightGrams), "item_description": b.ItemDescription, "amount_to_collect": collect}
	err = p.call(ctx, http.MethodPost, "/aladdin/api/v1/orders", payload, &out)
	if err != nil {
		return BookingResult{}, err
	}
	fee, err := TakaToPoisha(out.Data.DeliveryFee.String())
	if err != nil {
		return BookingResult{}, fmt.Errorf("invalid Pathao delivery fee: %w", err)
	}
	return BookingResult{ConsignmentID: out.Data.ConsignmentID, Status: out.Data.OrderStatus, FeePoisha: fee}, nil
}
func (p *PathaoAdapter) locations(ctx context.Context, path string) ([]Location, error) {
	var out struct {
		Data struct {
			Data []struct {
				ID                    int64  `json:"city_id"`
				ZoneID                int64  `json:"zone_id"`
				AreaID                int64  `json:"area_id"`
				StoreID               int64  `json:"store_id"`
				Name                  string `json:"city_name"`
				ZoneName              string `json:"zone_name"`
				AreaName              string `json:"area_name"`
				StoreName             string `json:"store_name"`
				HomeDeliveryAvailable *bool  `json:"home_delivery_available"`
				PickupAvailable       *bool  `json:"pickup_available"`
			} `json:"data"`
		} `json:"data"`
	}
	if err := p.call(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	result := make([]Location, 0, len(out.Data.Data))
	for _, x := range out.Data.Data {
		id, name := x.ID, x.Name
		if x.ZoneID != 0 {
			id, name = x.ZoneID, x.ZoneName
		}
		if x.AreaID != 0 {
			id, name = x.AreaID, x.AreaName
		}
		if x.StoreID != 0 {
			id, name = x.StoreID, x.StoreName
		}
		result = append(result, Location{ID: id, Name: name, HomeDeliveryAvailable: x.HomeDeliveryAvailable, PickupAvailable: x.PickupAvailable})
	}
	return result, nil
}
func (p *PathaoAdapter) Stores(c context.Context) ([]Location, error) {
	return p.locations(c, "/aladdin/api/v1/stores")
}
func (p *PathaoAdapter) Cities(c context.Context) ([]Location, error) {
	return p.locations(c, "/aladdin/api/v1/city-list")
}
func (p *PathaoAdapter) Zones(c context.Context, id int64) ([]Location, error) {
	return p.locations(c, fmt.Sprintf("/aladdin/api/v1/cities/%d/zone-list", id))
}
func (p *PathaoAdapter) Areas(c context.Context, id int64) ([]Location, error) {
	return p.locations(c, fmt.Sprintf("/aladdin/api/v1/zones/%d/area-list", id))
}
func (p *PathaoAdapter) Track(c context.Context, id string) (TrackingResult, error) {
	var out struct {
		Data struct {
			OrderStatus     string `json:"order_status"`
			OrderStatusSlug string `json:"order_status_slug"`
			ConsignmentID   string `json:"consignment_id"`
			UpdatedAt       string `json:"updated_at"`
			InvoiceID       string `json:"invoice_id"`
		} `json:"data"`
	}
	err := p.call(c, http.MethodGet, "/aladdin/api/v1/orders/"+url.PathEscape(id)+"/info", nil, &out)
	status := out.Data.OrderStatusSlug
	if status == "" {
		status = out.Data.OrderStatus
	}
	var updated *time.Time
	if parsed, e := time.Parse("2006-01-02 15:04:05", out.Data.UpdatedAt); e == nil {
		updated = &parsed
	}
	return TrackingResult{Status: status, ConsignmentID: out.Data.ConsignmentID, UpdatedAt: updated, InvoiceID: out.Data.InvoiceID}, err
}
