package reviews

import "errors"

var (
	ErrReviewNotFound      = errors.New("review not found")
	ErrNotVerifiedBuyer    = errors.New("customer has not completed a purchase for this item")
	ErrNoCompletedPurchase = errors.New("customer has no completed or delivered orders to review our service")
	ErrDuplicateReview     = errors.New("customer has already reviewed this product")
	ErrDuplicateServiceRev = errors.New("customer has already submitted a service review")
	ErrInvalidRating       = errors.New("rating must be between 1 and 5")
	ErrInvalidReviewStatus = errors.New("invalid review status")
)
