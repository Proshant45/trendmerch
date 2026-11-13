package drops

import (
	"context"
	"strings"
	"testing"
	"time"
)

// --- Fake Repository ---

type fakeRepository struct {
	drops        map[string]*Drop
	dropProducts map[string]*DropProduct
	dropVariants map[string]*DropVariant
	dropCount    int64
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		drops:        make(map[string]*Drop),
		dropProducts: make(map[string]*DropProduct),
		dropVariants: make(map[string]*DropVariant),
	}
}

func (r *fakeRepository) CreateDrop(ctx context.Context, d *Drop) error {
	if d.ID == "" {
		d.ID = "drop-" + d.Slug
	}
	for _, existing := range r.drops {
		if existing.Code == d.Code {
			return ErrDuplicateDropCode
		}
		if existing.Slug == d.Slug {
			return ErrDuplicateDropSlug
		}
	}
	r.drops[d.ID] = d
	r.dropCount++
	return nil
}

func (r *fakeRepository) FindDropByID(ctx context.Context, id string) (*Drop, error) {
	d, ok := r.drops[id]
	if !ok {
		return nil, ErrDropNotFound
	}
	return d, nil
}

func (r *fakeRepository) ListDrops(ctx context.Context, filter DropFilter) ([]Drop, error) {
	var result []Drop
	for _, d := range r.drops {
		if filter.Status != "" && d.Status != filter.Status {
			continue
		}
		if filter.Search != "" {
			search := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(d.Name), search) &&
				!strings.Contains(strings.ToLower(d.Code), search) &&
				!strings.Contains(strings.ToLower(d.Slug), search) {
				continue
			}
		}
		result = append(result, *d)
	}
	return result, nil
}

func (r *fakeRepository) UpdateDrop(ctx context.Context, d *Drop) error {
	for _, existing := range r.drops {
		if existing.ID != d.ID && existing.Code == d.Code {
			return ErrDuplicateDropCode
		}
		if existing.ID != d.ID && existing.Slug == d.Slug {
			return ErrDuplicateDropSlug
		}
	}
	r.drops[d.ID] = d
	return nil
}

func (r *fakeRepository) NextDropCode(ctx context.Context) (string, error) {
	return "DROP-001", nil
}

func (r *fakeRepository) CreateDropProduct(ctx context.Context, dp *DropProduct) error {
	if dp.ID == "" {
		dp.ID = "dp-" + dp.DropID + "-" + dp.ProductID
	}
	for _, existing := range r.dropProducts {
		if existing.DropID == dp.DropID && existing.ProductID == dp.ProductID {
			return ErrDuplicateDropProduct
		}
	}
	r.dropProducts[dp.ID] = dp
	return nil
}

func (r *fakeRepository) FindDropProductByID(ctx context.Context, id string) (*DropProduct, error) {
	dp, ok := r.dropProducts[id]
	if !ok {
		return nil, ErrDropProductNotFound
	}
	return dp, nil
}

func (r *fakeRepository) ListDropProductsByDrop(ctx context.Context, dropID string) ([]DropProduct, error) {
	var result []DropProduct
	for _, dp := range r.dropProducts {
		if dp.DropID == dropID {
			result = append(result, *dp)
		}
	}
	return result, nil
}

func (r *fakeRepository) CountDropProductsByDrop(ctx context.Context, dropID string) (int64, error) {
	var count int64
	for _, dp := range r.dropProducts {
		if dp.DropID == dropID {
			count++
		}
	}
	return count, nil
}

func (r *fakeRepository) UpdateDropProduct(ctx context.Context, dp *DropProduct) error {
	r.dropProducts[dp.ID] = dp
	return nil
}

func (r *fakeRepository) DeleteDropProduct(ctx context.Context, id string) error {
	if _, ok := r.dropProducts[id]; !ok {
		return ErrDropProductNotFound
	}
	delete(r.dropProducts, id)
	return nil
}

func (r *fakeRepository) CreateDropVariant(ctx context.Context, dv *DropVariant) error {
	if dv.ID == "" {
		dv.ID = "dv-" + dv.DropProductID + "-" + dv.VariantID
	}
	for _, existing := range r.dropVariants {
		if existing.DropProductID == dv.DropProductID && existing.VariantID == dv.VariantID {
			return ErrDuplicateDropVariant
		}
	}
	r.dropVariants[dv.ID] = dv
	return nil
}

func (r *fakeRepository) FindDropVariantByID(ctx context.Context, id string) (*DropVariant, error) {
	dv, ok := r.dropVariants[id]
	if !ok {
		return nil, ErrDropVariantNotFound
	}
	return dv, nil
}

func (r *fakeRepository) FindDropVariantByDropAndVariant(ctx context.Context, dropID, variantID string) (*DropVariant, error) {
	for _, dv := range r.dropVariants {
		if dv.VariantID != variantID {
			continue
		}
		dp, ok := r.dropProducts[dv.DropProductID]
		if ok && dp.DropID == dropID {
			return dv, nil
		}
	}
	return nil, ErrDropVariantNotFound
}

func (r *fakeRepository) FindActiveTermVariant(ctx context.Context, dropID, variantID string) (*ActiveTermVariant, error) {
	dv, err := r.FindDropVariantByDropAndVariant(ctx, dropID, variantID)
	if err != nil {
		return nil, err
	}
	dp := r.dropProducts[dv.DropProductID]
	return &ActiveTermVariant{ID: "term-" + dv.ID, DropID: dropID, ProductID: dp.ProductID, VariantID: variantID, PreorderPrice: dv.PreorderPrice, RequiredAdvance: dv.RequiredAdvance}, nil
}

func (r *fakeRepository) ListDropVariantsByDropProduct(ctx context.Context, dropProductID string) ([]DropVariant, error) {
	result := []DropVariant{}
	for _, dv := range r.dropVariants {
		if dv.DropProductID == dropProductID {
			result = append(result, *dv)
		}
	}
	return result, nil
}

func (r *fakeRepository) CountDropVariantsByDropProduct(ctx context.Context, dropProductID string) (int64, error) {
	var count int64
	for _, dv := range r.dropVariants {
		if dv.DropProductID == dropProductID {
			count++
		}
	}
	return count, nil
}

func (r *fakeRepository) UpdateDropVariant(ctx context.Context, dv *DropVariant) error {
	r.dropVariants[dv.ID] = dv
	return nil
}

func (r *fakeRepository) DeleteDropVariant(ctx context.Context, id string) error {
	if _, ok := r.dropVariants[id]; !ok {
		return ErrDropVariantNotFound
	}
	delete(r.dropVariants, id)
	return nil
}

func (r *fakeRepository) HasOverlappingProductWindow(ctx context.Context, productID, excludingDropID string, startsAt, closesAt time.Time) (bool, error) {
	for _, dp := range r.dropProducts {
		if dp.ProductID != productID || dp.DropID == excludingDropID {
			continue
		}
		d := r.drops[dp.DropID]
		if d == nil || (d.Status != DropStatusScheduled && d.Status != DropStatusLive) || d.StartsAt == nil || d.ClosesAt == nil {
			continue
		}
		if d.StartsAt.Before(closesAt) && d.ClosesAt.After(startsAt) {
			return true, nil
		}
	}
	return false, nil
}

// --- Fake Product Reader ---

type fakeProductReader struct {
	products map[string]*ProductSummary
	variants map[string]*VariantSummary
}

func newFakeProductReader() *fakeProductReader {
	return &fakeProductReader{
		products: make(map[string]*ProductSummary),
		variants: make(map[string]*VariantSummary),
	}
}

func (r *fakeProductReader) FindVariantByID(ctx context.Context, id string) (*VariantSummary, error) {
	v, ok := r.variants[id]
	if !ok {
		return nil, ErrDropVariantNotFound
	}
	return v, nil
}

func (r *fakeProductReader) FindProductByID(ctx context.Context, id string) (*ProductSummary, error) {
	ps, ok := r.products[id]
	if !ok {
		return nil, ErrProductNotFound
	}
	return ps, nil
}

func (r *fakeProductReader) addVariant(id, productID, sku string, active bool) {
	r.variants[id] = &VariantSummary{ID: id, ProductID: productID, SKU: sku, Active: active}
}

func (r *fakeProductReader) addProduct(id, name, slug string, basePrice int) {
	r.products[id] = &ProductSummary{
		ID:        id,
		Name:      name,
		Slug:      slug,
		BasePrice: basePrice,
		Status:    "active",
	}
}

// --- Helper ---

func timePtr(t time.Time) *time.Time {
	return &t
}

func intPtr(v int) *int {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}

func strPtr(s string) *string {
	return &s
}

// --- Tests ---

func TestCreateDropAutoGeneratesCodeAndSlug(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	resp, err := svc.CreateDrop(t.Context(), CreateDropRequest{
		Name: "Summer Collection 2026",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Code != "DROP-001" {
		t.Errorf("expected code DROP-001, got %s", resp.Code)
	}
	if resp.Slug != "summer-collection-2026" {
		t.Errorf("expected slug summer-collection-2026, got %s", resp.Slug)
	}
	if resp.Status != DropStatusDraft {
		t.Errorf("expected status draft, got %s", resp.Status)
	}
	if resp.PaymentRule != PaymentRuleAdvanceRequired {
		t.Errorf("expected payment rule advance_required, got %s", resp.PaymentRule)
	}
}

func TestGetCurrentPublicDropPrefersOpenCampaignAndReturnsAssortment(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-scheduled", "Scheduled Tee", "scheduled-tee", 90000)
	pr.addProduct("prod-live", "Live Tee", "live-tee", 120000)
	pr.addVariant("variant-live", "prod-live", "LIVE-M", true)
	svc := NewService(repo, pr)

	scheduled, err := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Upcoming Drop"})
	if err != nil {
		t.Fatalf("creating scheduled drop: %v", err)
	}
	repo.drops[scheduled.ID].Status = DropStatusScheduled

	live, err := svc.CreateDrop(t.Context(), CreateDropRequest{Code: "DROP-002", Name: "Open Drop"})
	if err != nil {
		t.Fatalf("creating live drop: %v", err)
	}
	minimum := 24
	dp, err := svc.AddDropProduct(t.Context(), live.ID, AddDropProductRequest{
		ProductID:         "prod-live",
		ProductionMinimum: &minimum,
	})
	if err != nil {
		t.Fatalf("adding live product: %v", err)
	}
	_, err = svc.AddDropVariant(t.Context(), dp.ID, AddDropVariantRequest{
		VariantID: "variant-live", PreorderPrice: 120000, RequiredAdvance: 50000,
	})
	if err != nil {
		t.Fatalf("adding live variant: %v", err)
	}
	repo.drops[live.ID].Status = DropStatusLive

	got, err := svc.GetCurrentPublicDrop(t.Context())
	if err != nil {
		t.Fatalf("getting current public drop: %v", err)
	}
	if got.ID != live.ID {
		t.Fatalf("expected live drop %s, got %s", live.ID, got.ID)
	}
	if len(got.Products) != 1 || len(got.Products[0].Variants) != 1 {
		t.Fatalf("expected configured assortment, got %#v", got.Products)
	}
}

func TestGetCurrentPublicDropReturnsNotFoundWithoutPublicCampaign(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	_, err := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Draft Drop"})
	if err != nil {
		t.Fatalf("creating draft drop: %v", err)
	}

	_, err = svc.GetCurrentPublicDrop(t.Context())
	if err != ErrDropNotFound {
		t.Fatalf("expected ErrDropNotFound, got %v", err)
	}
}

func TestGetPublicDropBySlugOnlyReturnsPublicLifecycleStates(t *testing.T) {
	for _, tc := range []struct {
		status string
		want   error
	}{
		{DropStatusDraft, ErrDropNotFound},
		{DropStatusScheduled, ErrDropNotFound},
		{DropStatusCancelled, ErrDropNotFound},
		{DropStatusLive, nil},
		{DropStatusArchived, nil},
	} {
		t.Run(tc.status, func(t *testing.T) {
			repo := newFakeRepository()
			svc := NewService(repo, newFakeProductReader())
			created, err := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Public History"})
			if err != nil {
				t.Fatal(err)
			}
			repo.drops[created.ID].Status = tc.status
			_, err = svc.GetPublicDropBySlug(t.Context(), created.Slug)
			if err != tc.want {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
		})
	}
}

func TestCreateDropWithAdminSuppliedCode(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	resp, err := svc.CreateDrop(t.Context(), CreateDropRequest{
		Code: "EIDSPECIAL-001",
		Name: "Eid Special",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Code != "EIDSPECIAL-001" {
		t.Errorf("expected code EIDSPECIAL-001, got %s", resp.Code)
	}
}

func TestCreateDropRejectsInvalidPaymentRule(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	_, err := svc.CreateDrop(t.Context(), CreateDropRequest{
		Name:        "Bad Rule",
		PaymentRule: "free_shipping",
	})
	if err != ErrInvalidPaymentRule {
		t.Errorf("expected ErrInvalidPaymentRule, got %v", err)
	}
}

func TestCreateDropRejectsNegativeAdvance(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	_, err := svc.CreateDrop(t.Context(), CreateDropRequest{
		Name:          "Negative Advance",
		AdvanceAmount: intPtr(-100),
	})
	if err != ErrInvalidPrice {
		t.Errorf("expected ErrInvalidPrice, got %v", err)
	}
}

func TestUpdateDropPartialFieldUpdate(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Original"})

	updated, err := svc.UpdateDrop(t.Context(), created.ID, UpdateDropRequest{
		Name:  strPtr("Updated Name"),
		Theme: strPtr("Eid"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Name != "Updated Name" {
		t.Errorf("expected name Updated Name, got %s", updated.Name)
	}
	if updated.Theme != "Eid" {
		t.Errorf("expected theme Eid, got %s", updated.Theme)
	}
}

func TestUpdateDropBlocksArchivedDrop(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Archived"})
	// Force status to archived via repo directly
	d := repo.drops[created.ID]
	d.Status = DropStatusArchived

	_, err := svc.UpdateDrop(t.Context(), created.ID, UpdateDropRequest{
		Name: strPtr("Should Fail"),
	})
	if err != ErrDropNotModifiable {
		t.Errorf("expected ErrDropNotModifiable, got %v", err)
	}
}

func TestUpdateDropBlocksCancelledDrop(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Cancelled"})
	d := repo.drops[created.ID]
	d.Status = DropStatusCancelled

	_, err := svc.UpdateDrop(t.Context(), created.ID, UpdateDropRequest{
		Name: strPtr("Should Fail"),
	})
	if err != ErrDropNotModifiable {
		t.Errorf("expected ErrDropNotModifiable, got %v", err)
	}
}

func TestUpdateDropStatusValidForwardTransitions(t *testing.T) {
	cases := []struct {
		name          string
		from          string
		to            string
		needDates     bool
		needProducts  bool
		needReadiness bool
	}{
		{"draft to live", DropStatusDraft, DropStatusLive, true, false, true},
		{"draft to scheduled", DropStatusDraft, DropStatusScheduled, true, false, true},
		{"draft to cancelled", DropStatusDraft, DropStatusCancelled, false, false, false},
		{"scheduled to live", DropStatusScheduled, DropStatusLive, true, false, true},
		{"live to closed", DropStatusLive, DropStatusClosed, false, true, false},
		{"closed to production_pending", DropStatusClosed, DropStatusProductionPending, false, false, false},
		{"production_pending to in_production", DropStatusProductionPending, DropStatusInProduction, false, false, false},
		{"in_production to production_complete", DropStatusInProduction, DropStatusProductionComplete, false, false, false},
		{"production_complete to archived", DropStatusProductionComplete, DropStatusArchived, false, false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newFakeRepository()
			pr := newFakeProductReader()
			svc := NewService(repo, pr)

			created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Test Drop"})
			d := repo.drops[created.ID]
			d.Status = tc.from
			if tc.needDates {
				now := time.Now()
				later := now.Add(48 * time.Hour)
				d.StartsAt = &now
				d.ClosesAt = &later
				d.EstimatedDeliveryStart = &later
				deliveryEnd := later.Add(24 * time.Hour)
				d.EstimatedDeliveryEnd = &deliveryEnd
			}
			if tc.needReadiness {
				pr.addProduct("prod-1", "Product 1", "product-1", 500)
				pr.addVariant("variant-1", "prod-1", "SKU-1", true)
				minimum := 1
				repo.dropProducts["dp-1"] = &DropProduct{ID: "dp-1", DropID: created.ID, ProductID: "prod-1", ProductionMinimum: &minimum}
				repo.dropVariants["dv-1"] = &DropVariant{ID: "dv-1", DropProductID: "dp-1", VariantID: "variant-1", PreorderPrice: 500, RequiredAdvance: 500}
			}
			if tc.needProducts {
				pr.addProduct("prod-1", "Product 1", "product-1", 500)
				repo.dropProducts["dp-1"] = &DropProduct{
					ID:        "dp-1",
					DropID:    created.ID,
					ProductID: "prod-1",
				}
			}

			resp, err := svc.UpdateDropStatus(t.Context(), created.ID, UpdateDropStatusRequest{
				Status: tc.to,
			})
			if err != nil {
				t.Fatalf("unexpected error transitioning %s -> %s: %v", tc.from, tc.to, err)
			}
			if resp.Status != tc.to {
				t.Errorf("expected status %s, got %s", tc.to, resp.Status)
			}
		})
	}
}

func TestUpdateDropStatusBlocksInvalidTransitions(t *testing.T) {
	cases := []struct {
		name string
		from string
		to   string
	}{
		{"closed to live", DropStatusClosed, DropStatusLive},
		{"production_complete to draft", DropStatusProductionComplete, DropStatusDraft},
		{"archived to live", DropStatusArchived, DropStatusLive},
		{"cancelled to draft", DropStatusCancelled, DropStatusDraft},
		{"draft to closed", DropStatusDraft, DropStatusClosed},
		{"draft to production_complete", DropStatusDraft, DropStatusProductionComplete},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newFakeRepository()
			pr := newFakeProductReader()
			svc := NewService(repo, pr)

			created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Test Drop"})
			d := repo.drops[created.ID]
			d.Status = tc.from

			_, err := svc.UpdateDropStatus(t.Context(), created.ID, UpdateDropStatusRequest{
				Status: tc.to,
			})
			if err != ErrInvalidStatusTransition {
				t.Errorf("expected ErrInvalidStatusTransition for %s -> %s, got %v", tc.from, tc.to, err)
			}
		})
	}
}

func TestUpdateDropStatusEnforcesDateRequirements(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	// Transition to scheduled without dates
	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "No Dates"})

	_, err := svc.UpdateDropStatus(t.Context(), created.ID, UpdateDropStatusRequest{
		Status: DropStatusScheduled,
	})
	if err != ErrTransitionRequiresDates {
		t.Errorf("expected ErrTransitionRequiresDates, got %v", err)
	}

	// Transition to live without closes_at
	d := repo.drops[created.ID]
	now := time.Now()
	d.StartsAt = &now

	_, err = svc.UpdateDropStatus(t.Context(), created.ID, UpdateDropStatusRequest{
		Status: DropStatusLive,
	})
	if err != ErrTransitionRequiresDates {
		t.Errorf("expected ErrTransitionRequiresDates for live without closes_at, got %v", err)
	}
}

func TestUpdateDropStatusEnforcesProductRequirement(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "No Products"})
	d := repo.drops[created.ID]
	d.Status = DropStatusLive
	now := time.Now()
	later := now.Add(48 * time.Hour)
	d.StartsAt = &now
	d.ClosesAt = &later

	_, err := svc.UpdateDropStatus(t.Context(), created.ID, UpdateDropStatusRequest{
		Status: DropStatusClosed,
	})
	if err != ErrTransitionRequiresProducts {
		t.Errorf("expected ErrTransitionRequiresProducts, got %v", err)
	}
}

func TestSchedulingRequiresSelectedVariantsAndCompleteTerms(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	svc := NewService(repo, pr)
	now := time.Now()
	closes := now.Add(48 * time.Hour)
	deliveryEnd := closes.Add(24 * time.Hour)
	minimum := 10
	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{
		Name: "Ready check", StartsAt: &now, ClosesAt: &closes,
		EstimatedDeliveryStart: &closes, EstimatedDeliveryEnd: &deliveryEnd,
	})
	_, err := svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{ProductID: "prod-1", ProductionMinimum: &minimum})
	if err != nil {
		t.Fatalf("adding product: %v", err)
	}

	_, err = svc.UpdateDropStatus(t.Context(), created.ID, UpdateDropStatusRequest{Status: DropStatusScheduled})
	if err != ErrTransitionRequiresVariants {
		t.Fatalf("expected selected variants requirement, got %v", err)
	}

	pr.addVariant("variant-1", "prod-1", "SKU-1", true)
	products, _ := svc.ListDropProducts(t.Context(), created.ID)
	_, err = svc.AddDropVariant(t.Context(), products[0].ID, AddDropVariantRequest{VariantID: "variant-1", PreorderPrice: 500, RequiredAdvance: 500})
	if err != nil {
		t.Fatalf("adding selected variant: %v", err)
	}

	resp, err := svc.UpdateDropStatus(t.Context(), created.ID, UpdateDropStatusRequest{Status: DropStatusScheduled})
	if err != nil {
		t.Fatalf("scheduling ready drop: %v", err)
	}
	if resp.Status != DropStatusScheduled {
		t.Fatalf("expected scheduled, got %s", resp.Status)
	}
}

func TestAddDropVariantRejectsWrongProductOrInvalidAdvance(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	pr.addProduct("prod-2", "Product 2", "product-2", 600)
	pr.addVariant("variant-2", "prod-2", "SKU-2", true)
	svc := NewService(repo, pr)
	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Variants"})
	dp, err := svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{ProductID: "prod-1"})
	if err != nil {
		t.Fatalf("adding product: %v", err)
	}
	_, err = svc.AddDropVariant(t.Context(), dp.ID, AddDropVariantRequest{VariantID: "variant-2", PreorderPrice: 500, RequiredAdvance: 100})
	if err != ErrVariantNotInProduct {
		t.Fatalf("expected product mismatch, got %v", err)
	}

	pr.addVariant("variant-1", "prod-1", "SKU-1", true)
	_, err = svc.AddDropVariant(t.Context(), dp.ID, AddDropVariantRequest{VariantID: "variant-1", PreorderPrice: 500, RequiredAdvance: 501})
	if err != ErrInvalidRequiredAdvance {
		t.Fatalf("expected invalid advance, got %v", err)
	}
}

func TestSchedulingRejectsOverlappingProductWindows(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	pr.addVariant("variant-1", "prod-1", "SKU-1", true)
	svc := NewService(repo, pr)
	now := time.Now()
	firstClose := now.Add(48 * time.Hour)
	deliveryEnd := firstClose.Add(24 * time.Hour)
	minimum := 1
	first, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "First", StartsAt: &now, ClosesAt: &firstClose, EstimatedDeliveryStart: &firstClose, EstimatedDeliveryEnd: &deliveryEnd})
	dp, _ := svc.AddDropProduct(t.Context(), first.ID, AddDropProductRequest{ProductID: "prod-1", ProductionMinimum: &minimum})
	_, _ = svc.AddDropVariant(t.Context(), dp.ID, AddDropVariantRequest{VariantID: "variant-1", PreorderPrice: 500, RequiredAdvance: 500})
	if _, err := svc.UpdateDropStatus(t.Context(), first.ID, UpdateDropStatusRequest{Status: DropStatusScheduled}); err != nil {
		t.Fatalf("scheduling first drop: %v", err)
	}

	secondStart := now.Add(24 * time.Hour)
	secondClose := now.Add(72 * time.Hour)
	secondEnd := secondClose.Add(24 * time.Hour)
	second, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Code: "DROP-002", Name: "Second", StartsAt: &secondStart, ClosesAt: &secondClose, EstimatedDeliveryStart: &secondClose, EstimatedDeliveryEnd: &secondEnd})
	dp, _ = svc.AddDropProduct(t.Context(), second.ID, AddDropProductRequest{ProductID: "prod-1", ProductionMinimum: &minimum})
	_, _ = svc.AddDropVariant(t.Context(), dp.ID, AddDropVariantRequest{VariantID: "variant-1", PreorderPrice: 500, RequiredAdvance: 500})
	_, err := svc.UpdateDropStatus(t.Context(), second.ID, UpdateDropStatusRequest{Status: DropStatusScheduled})
	if err != ErrOverlappingDropWindow {
		t.Fatalf("expected overlapping window error, got %v", err)
	}
}

func TestAddDropProductValidatesProductExists(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Test Drop"})

	_, err := svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{
		ProductID: "nonexistent",
	})
	if err != ErrProductNotFound {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestAddDropProductBlocksWhenDropIsLive(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Live Drop"})
	d := repo.drops[created.ID]
	d.Status = DropStatusLive

	_, err := svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{
		ProductID: "prod-1",
	})
	if err != ErrDropNotModifiable {
		t.Errorf("expected ErrDropNotModifiable, got %v", err)
	}
}

func TestAddDropProductAllowsWhenDraft(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Draft Drop"})

	resp, err := svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{
		ProductID: "prod-1",
		Featured:  true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ProductName != "Product 1" {
		t.Errorf("expected product name Product 1, got %s", resp.ProductName)
	}
	if !resp.Featured {
		t.Error("expected featured to be true")
	}
}

func TestRemoveDropProductBlocksWhenLive(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Draft"})

	dpResp, _ := svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{
		ProductID: "prod-1",
	})

	// Move to live
	d := repo.drops[created.ID]
	d.Status = DropStatusLive

	err := svc.RemoveDropProduct(t.Context(), dpResp.ID)
	if err != ErrDropNotModifiable {
		t.Errorf("expected ErrDropNotModifiable, got %v", err)
	}
}

func TestUpdateDropProductBlocksEditWhileLive(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Draft"})

	dpResp, _ := svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{
		ProductID: "prod-1",
	})

	// Move to live
	d := repo.drops[created.ID]
	d.Status = DropStatusLive

	_, err := svc.UpdateDropProduct(t.Context(), dpResp.ID, UpdateDropProductRequest{
		Featured:  boolPtr(true),
		SortOrder: intPtr(5),
	})
	if err != ErrDropProductNotModifiable {
		t.Errorf("expected ErrDropProductNotModifiable, got %v", err)
	}
}

func TestUpdateDropProductBlocksEditAfterClosed(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Draft"})

	dpResp, _ := svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{
		ProductID: "prod-1",
	})

	d := repo.drops[created.ID]
	d.Status = DropStatusClosed

	_, err := svc.UpdateDropProduct(t.Context(), dpResp.ID, UpdateDropProductRequest{
		Featured: boolPtr(true),
	})
	if err != ErrDropProductNotModifiable {
		t.Errorf("expected ErrDropProductNotModifiable, got %v", err)
	}
}

func TestGetDropReturnsDetailWithProducts(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	pr.addProduct("prod-2", "Product 2", "product-2", 700)
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Full Drop"})
	svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{ProductID: "prod-1"})
	svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{ProductID: "prod-2", Featured: true})

	detail, err := svc.GetDrop(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(detail.Products) != 2 {
		t.Errorf("expected 2 products, got %d", len(detail.Products))
	}
}

func TestListDropsFiltersByStatus(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Draft Drop"})
	created2, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Live Drop", Code: "LIVE-001"})
	d2 := repo.drops[created2.ID]
	d2.Status = DropStatusLive

	results, err := svc.ListDrops(t.Context(), DropFilter{Status: DropStatusLive})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
	if len(results) > 0 && results[0].Status != DropStatusLive {
		t.Errorf("expected status live, got %s", results[0].Status)
	}
}

func TestListDropsSearchesByNameAndCode(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Eid Special"})
	svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Summer Sale", Code: "SUMMER-001"})

	results, err := svc.ListDrops(t.Context(), DropFilter{Search: "eid"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result for 'eid' search, got %d", len(results))
	}

	results, err = svc.ListDrops(t.Context(), DropFilter{Search: "SUMMER"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result for 'SUMMER' search, got %d", len(results))
	}
}

func TestCreateDropRejectsClosesAtBeforeStartsAt(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	now := time.Now()
	earlier := now.Add(-1 * time.Hour)

	_, err := svc.CreateDrop(t.Context(), CreateDropRequest{
		Name:     "Invalid Dates",
		StartsAt: &now,
		ClosesAt: &earlier,
	})
	if err != ErrClosesAtBeforeStartsAt {
		t.Errorf("expected ErrClosesAtBeforeStartsAt, got %v", err)
	}
}

func TestCreateDropRejectsClosesAtEqualToStartsAt(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	now := time.Now()

	_, err := svc.CreateDrop(t.Context(), CreateDropRequest{
		Name:     "Equal Dates",
		StartsAt: &now,
		ClosesAt: &now,
	})
	if err != ErrClosesAtBeforeStartsAt {
		t.Errorf("expected ErrClosesAtBeforeStartsAt, got %v", err)
	}
}

func TestCreateDropRejectsEstDeliveryEndBeforeEstDeliveryStart(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	now := time.Now()
	earlier := now.Add(-24 * time.Hour)

	_, err := svc.CreateDrop(t.Context(), CreateDropRequest{
		Name:                   "Invalid Delivery Dates",
		EstimatedDeliveryStart: &now,
		EstimatedDeliveryEnd:   &earlier,
	})
	if err != ErrEstimatedDeliveryEndBeforeStart {
		t.Errorf("expected ErrEstimatedDeliveryEndBeforeStart, got %v", err)
	}
}

func TestUpdateDropRejectsInvalidDates(t *testing.T) {
	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	now := time.Now()
	later := now.Add(24 * time.Hour)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{
		Name:     "Valid Dates",
		StartsAt: &now,
		ClosesAt: &later,
	})

	earlier := now.Add(-1 * time.Hour)
	_, err := svc.UpdateDrop(t.Context(), created.ID, UpdateDropRequest{
		ClosesAt: &earlier,
	})
	if err != ErrClosesAtBeforeStartsAt {
		t.Errorf("expected ErrClosesAtBeforeStartsAt, got %v", err)
	}
}
