package reviews

import (
	"context"
	"errors"
	"strings"
)

type Service interface {
	CreateProductReview(ctx context.Context, customerID, productID string, req CreateProductReviewRequest) (*ProductReview, error)
	CreateServiceReview(ctx context.Context, customerID string, req CreateServiceReviewRequest) (*ServiceReview, error)
	UpdateProductReviewStatus(ctx context.Context, id string, req UpdateReviewStatusRequest) error
	UpdateServiceReviewStatus(ctx context.Context, id string, req UpdateReviewStatusRequest) error
	ListProductReviews(ctx context.Context, productID string, page, limit int) (int64, []PublicProductReviewResponse, error)
	ListPublicServiceReviews(ctx context.Context, page, limit int) (int64, []PublicServiceReviewResponse, error)
	ListAdminProductReviews(ctx context.Context, status string, page, limit int) (int64, []ProductReview, error)
	ListAdminServiceReviews(ctx context.Context, status string, page, limit int) (int64, []ServiceReview, error)
}

type service struct {
	repo          Repository
	verifier      OrderVerifier
	profileReader CustomerProfileReader
}

func NewService(repo Repository, verifier OrderVerifier, profileReader CustomerProfileReader) Service {
	return &service{
		repo:          repo,
		verifier:      verifier,
		profileReader: profileReader,
	}
}

func (s *service) CreateProductReview(ctx context.Context, customerID, productID string, req CreateProductReviewRequest) (*ProductReview, error) {
	if req.Rating < 1 || req.Rating > 5 {
		return nil, ErrInvalidRating
	}
	comment := strings.TrimSpace(req.Comment)
	if comment == "" {
		return nil, errors.New("comment cannot be empty")
	}

	// Strict purchase check (Delivered or Completed orders only)
	isVerified, err := s.verifier.VerifyProductPurchase(ctx, customerID, productID)
	if err != nil {
		return nil, err
	}
	if !isVerified {
		return nil, ErrNotVerifiedBuyer
	}

	// Fetch customer profile details
	prof, err := s.profileReader.GetProfile(ctx, customerID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.CustomerName)
	if name == "" {
		name = prof.Name
	}
	if name == "" {
		name = "Customer"
	}

	location := strings.TrimSpace(req.Location)
	if location == "" {
		location = prof.DefaultDistrict
	}

	pr := &ProductReview{
		ProductID:    productID,
		CustomerID:   customerID,
		CustomerName: name,
		Location:     location,
		Rating:       req.Rating,
		Comment:      comment,
		Status:       ReviewStatusPending,
	}

	if err := s.repo.CreateProductReview(ctx, pr); err != nil {
		return nil, err
	}
	return pr, nil
}

func (s *service) CreateServiceReview(ctx context.Context, customerID string, req CreateServiceReviewRequest) (*ServiceReview, error) {
	if req.Rating < 1 || req.Rating > 5 {
		return nil, ErrInvalidRating
	}
	comment := strings.TrimSpace(req.Comment)
	if comment == "" {
		return nil, errors.New("comment cannot be empty")
	}

	// Strict purchase check (Delivered or Completed orders only)
	isVerified, err := s.verifier.VerifyAnyCompletedPurchase(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if !isVerified {
		return nil, ErrNoCompletedPurchase
	}

	// Fetch customer profile details
	prof, err := s.profileReader.GetProfile(ctx, customerID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.CustomerName)
	if name == "" {
		name = prof.Name
	}
	if name == "" {
		name = "Customer"
	}

	location := strings.TrimSpace(req.Location)
	if location == "" {
		location = prof.DefaultDistrict
	}

	sr := &ServiceReview{
		CustomerID:   customerID,
		CustomerName: name,
		Location:     location,
		Rating:       req.Rating,
		Comment:      comment,
		Status:       ReviewStatusPending,
	}

	if err := s.repo.CreateServiceReview(ctx, sr); err != nil {
		return nil, err
	}
	return sr, nil
}

func (s *service) UpdateProductReviewStatus(ctx context.Context, id string, req UpdateReviewStatusRequest) error {
	status := strings.ToLower(strings.TrimSpace(req.Status))
	switch status {
	case ReviewStatusPending, ReviewStatusApproved, ReviewStatusRejected:
		// Valid
	default:
		return ErrInvalidReviewStatus
	}

	return s.repo.UpdateProductReviewStatus(ctx, id, status)
}

func (s *service) UpdateServiceReviewStatus(ctx context.Context, id string, req UpdateReviewStatusRequest) error {
	status := strings.ToLower(strings.TrimSpace(req.Status))
	switch status {
	case ReviewStatusPending, ReviewStatusApproved, ReviewStatusRejected:
		// Valid
	default:
		return ErrInvalidReviewStatus
	}

	return s.repo.UpdateServiceReviewStatus(ctx, id, status)
}

func (s *service) ListProductReviews(ctx context.Context, productID string, page, limit int) (int64, []PublicProductReviewResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}

	total, list, err := s.repo.ListProductReviews(ctx, productID, ReviewStatusApproved, page, limit)
	if err != nil {
		return 0, nil, err
	}

	resps := make([]PublicProductReviewResponse, len(list))
	for i, r := range list {
		resps[i] = PublicProductReviewResponse{
			ID:           r.ID,
			CustomerName: r.CustomerName,
			Location:     r.Location,
			Rating:       r.Rating,
			Comment:      r.Comment,
			CreatedAt:    r.CreatedAt,
		}
	}
	return total, resps, nil
}

func (s *service) ListPublicServiceReviews(ctx context.Context, page, limit int) (int64, []PublicServiceReviewResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}

	total, list, err := s.repo.ListServiceReviews(ctx, ReviewStatusApproved, page, limit)
	if err != nil {
		return 0, nil, err
	}

	resps := make([]PublicServiceReviewResponse, len(list))
	for i, r := range list {
		resps[i] = PublicServiceReviewResponse{
			ID:           r.ID,
			CustomerName: r.CustomerName,
			Location:     r.Location,
			Rating:       r.Rating,
			Comment:      r.Comment,
			CreatedAt:    r.CreatedAt,
		}
	}
	return total, resps, nil
}

func (s *service) ListAdminProductReviews(ctx context.Context, status string, page, limit int) (int64, []ProductReview, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return s.repo.ListProductReviews(ctx, "", status, page, limit)
}

func (s *service) ListAdminServiceReviews(ctx context.Context, status string, page, limit int) (int64, []ServiceReview, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return s.repo.ListServiceReviews(ctx, status, page, limit)
}
