package reviews

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
)

type fakeRepository struct {
	productReviews map[string]*ProductReview
	serviceReviews map[string]*ServiceReview
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		productReviews: make(map[string]*ProductReview),
		serviceReviews: make(map[string]*ServiceReview),
	}
}

func (r *fakeRepository) DB() *gorm.DB { return nil }
func (r *fakeRepository) WithTx(tx *gorm.DB) Repository { return r }

func (r *fakeRepository) CreateProductReview(ctx context.Context, pr *ProductReview) error {
	for _, val := range r.productReviews {
		if val.ProductID == pr.ProductID && val.CustomerID == pr.CustomerID {
			return ErrDuplicateReview
		}
	}
	pr.ID = "rev-" + pr.ProductID + "-" + pr.CustomerID
	r.productReviews[pr.ID] = pr
	return nil
}

func (r *fakeRepository) FindProductReviewByID(ctx context.Context, id string) (*ProductReview, error) {
	pr, ok := r.productReviews[id]
	if !ok {
		return nil, ErrReviewNotFound
	}
	return pr, nil
}

func (r *fakeRepository) FindProductReviewByProductAndCustomer(ctx context.Context, productID, customerID string) (*ProductReview, error) {
	for _, val := range r.productReviews {
		if val.ProductID == productID && val.CustomerID == customerID {
			return val, nil
		}
	}
	return nil, ErrReviewNotFound
}

func (r *fakeRepository) ListProductReviews(ctx context.Context, productID string, status string, page, limit int) (int64, []ProductReview, error) {
	var list []ProductReview
	for _, val := range r.productReviews {
		if productID != "" && val.ProductID != productID {
			continue
		}
		if status != "" && val.Status != status {
			continue
		}
		list = append(list, *val)
	}
	return int64(len(list)), list, nil
}

func (r *fakeRepository) UpdateProductReviewStatus(ctx context.Context, id string, status string) error {
	pr, ok := r.productReviews[id]
	if !ok {
		return ErrReviewNotFound
	}
	pr.Status = status
	return nil
}

func (r *fakeRepository) CreateServiceReview(ctx context.Context, sr *ServiceReview) error {
	for _, val := range r.serviceReviews {
		if val.CustomerID == sr.CustomerID {
			return ErrDuplicateServiceRev
		}
	}
	sr.ID = "srv-" + sr.CustomerID
	r.serviceReviews[sr.ID] = sr
	return nil
}

func (r *fakeRepository) FindServiceReviewByID(ctx context.Context, id string) (*ServiceReview, error) {
	sr, ok := r.serviceReviews[id]
	if !ok {
		return nil, ErrReviewNotFound
	}
	return sr, nil
}

func (r *fakeRepository) ListServiceReviews(ctx context.Context, status string, page, limit int) (int64, []ServiceReview, error) {
	var list []ServiceReview
	for _, val := range r.serviceReviews {
		if status != "" && val.Status != status {
			continue
		}
		list = append(list, *val)
	}
	return int64(len(list)), list, nil
}

func (r *fakeRepository) UpdateServiceReviewStatus(ctx context.Context, id string, status string) error {
	sr, ok := r.serviceReviews[id]
	if !ok {
		return ErrReviewNotFound
	}
	sr.Status = status
	return nil
}

// --- Fakes for Adapters ---

type fakeOrderVerifier struct {
	purchases map[string]map[string]bool // customerID -> productID -> boolean
	anyOrder  map[string]bool            // customerID -> boolean
}

func (v *fakeOrderVerifier) VerifyProductPurchase(ctx context.Context, customerID, productID string) (bool, error) {
	if prods, ok := v.purchases[customerID]; ok {
		return prods[productID], nil
	}
	return false, nil
}

func (v *fakeOrderVerifier) VerifyAnyCompletedPurchase(ctx context.Context, customerID string) (bool, error) {
	return v.anyOrder[customerID], nil
}

type fakeCustomerProfileReader struct {
	profiles map[string]*CustomerProfile
}

func (r *fakeCustomerProfileReader) GetProfile(ctx context.Context, customerID string) (*CustomerProfile, error) {
	prof, ok := r.profiles[customerID]
	if !ok {
		return nil, errors.New("customer profile not found")
	}
	return prof, nil
}

// --- Unit Tests ---

func TestCreateProductReview(t *testing.T) {
	repo := newFakeRepository()
	verifier := &fakeOrderVerifier{
		purchases: map[string]map[string]bool{
			"cust_01": {"prod_01": true},
		},
	}
	profiles := &fakeCustomerProfileReader{
		profiles: map[string]*CustomerProfile{
			"cust_01": {Name: "Fahim Rahman", DefaultDistrict: "Dhaka"},
			"cust_02": {Name: "Sadia Islam", DefaultDistrict: "Chittagong"},
		},
	}

	svc := NewService(repo, verifier, profiles)

	t.Run("successful review submission", func(t *testing.T) {
		req := CreateProductReviewRequest{
			Rating:  5,
			Comment: "Great quality!",
		}
		pr, err := svc.CreateProductReview(context.Background(), "cust_01", "prod_01", req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if pr.CustomerName != "Fahim Rahman" || pr.Location != "Dhaka" || pr.Rating != 5 || pr.Comment != "Great quality!" {
			t.Errorf("unexpected review values: %+v", pr)
		}
		if pr.Status != ReviewStatusPending {
			t.Errorf("expected pending status, got %s", pr.Status)
		}
	})

	t.Run("fail on not verified purchase", func(t *testing.T) {
		req := CreateProductReviewRequest{
			Rating:  4,
			Comment: "Not bad",
		}
		_, err := svc.CreateProductReview(context.Background(), "cust_02", "prod_01", req)
		if !errors.Is(err, ErrNotVerifiedBuyer) {
			t.Errorf("expected ErrNotVerifiedBuyer, got %v", err)
		}
	})

	t.Run("fail on duplicate review", func(t *testing.T) {
		req := CreateProductReviewRequest{
			Rating:  3,
			Comment: "Updating my review?",
		}
		_, err := svc.CreateProductReview(context.Background(), "cust_01", "prod_01", req)
		if !errors.Is(err, ErrDuplicateReview) {
			t.Errorf("expected ErrDuplicateReview, got %v", err)
		}
	})
}

func TestCreateServiceReview(t *testing.T) {
	repo := newFakeRepository()
	verifier := &fakeOrderVerifier{
		anyOrder: map[string]bool{
			"cust_01": true,
		},
	}
	profiles := &fakeCustomerProfileReader{
		profiles: map[string]*CustomerProfile{
			"cust_01": {Name: "Fahim", DefaultDistrict: "Dhaka"},
			"cust_02": {Name: "Sadia", DefaultDistrict: "Chittagong"},
		},
	}

	svc := NewService(repo, verifier, profiles)

	t.Run("successful service review", func(t *testing.T) {
		req := CreateServiceReviewRequest{
			Rating:  5,
			Comment: "Fast delivery!",
		}
		sr, err := svc.CreateServiceReview(context.Background(), "cust_01", req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if sr.CustomerName != "Fahim" || sr.Location != "Dhaka" || sr.Rating != 5 || sr.Comment != "Fast delivery!" {
			t.Errorf("unexpected values: %+v", sr)
		}
	})

	t.Run("fail on no completed purchase", func(t *testing.T) {
		req := CreateServiceReviewRequest{
			Rating:  4,
			Comment: "Hoping to buy soon",
		}
		_, err := svc.CreateServiceReview(context.Background(), "cust_02", req)
		if !errors.Is(err, ErrNoCompletedPurchase) {
			t.Errorf("expected ErrNoCompletedPurchase, got %v", err)
		}
	})
}
