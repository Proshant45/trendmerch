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
	dropCount    int64
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		drops:        make(map[string]*Drop),
		dropProducts: make(map[string]*DropProduct),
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
				!strings.Contains(strings.ToLower(d.Code), search) {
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

// --- Fake Product Reader ---

type fakeProductReader struct {
	products map[string]*ProductSummary
}

func newFakeProductReader() *fakeProductReader {
	return &fakeProductReader{
		products: make(map[string]*ProductSummary),
	}
}

func (r *fakeProductReader) FindProductByID(ctx context.Context, id string) (*ProductSummary, error) {
	ps, ok := r.products[id]
	if !ok {
		return nil, ErrProductNotFound
	}
	return ps, nil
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
		Name:             "Negative Advance",
		AdvanceAmountBDT: intPtr(-100),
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
		name     string
		from     string
		to       string
		needDates bool
		needProducts bool
	}{
		{"draft to live", DropStatusDraft, DropStatusLive, true, false},
		{"draft to scheduled", DropStatusDraft, DropStatusScheduled, true, false},
		{"draft to cancelled", DropStatusDraft, DropStatusCancelled, false, false},
		{"scheduled to live", DropStatusScheduled, DropStatusLive, true, false},
		{"live to closing_soon", DropStatusLive, DropStatusClosingSoon, false, false},
		{"live to closed", DropStatusLive, DropStatusClosed, false, true},
		{"closing_soon to closed", DropStatusClosingSoon, DropStatusClosed, false, true},
		{"closed to production_pending", DropStatusClosed, DropStatusProductionPending, false, false},
		{"production_pending to in_production", DropStatusProductionPending, DropStatusInProduction, false, false},
		{"in_production to fulfilled", DropStatusInProduction, DropStatusFulfilled, false, false},
		{"fulfilled to archived", DropStatusFulfilled, DropStatusArchived, false, false},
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
		{"fulfilled to draft", DropStatusFulfilled, DropStatusDraft},
		{"archived to live", DropStatusArchived, DropStatusLive},
		{"cancelled to draft", DropStatusCancelled, DropStatusDraft},
		{"draft to closed", DropStatusDraft, DropStatusClosed},
		{"draft to fulfilled", DropStatusDraft, DropStatusFulfilled},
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

func TestUpdateDropProductAllowsEditWhileLive(t *testing.T) {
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

	updated, err := svc.UpdateDropProduct(t.Context(), dpResp.ID, UpdateDropProductRequest{
		Featured: boolPtr(true),
		SortOrder: intPtr(5),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !updated.Featured {
		t.Error("expected featured to be true")
	}
	if updated.SortOrder != 5 {
		t.Errorf("expected sort order 5, got %d", updated.SortOrder)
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

