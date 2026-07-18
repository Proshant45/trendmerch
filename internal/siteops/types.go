package siteops

import "time"

type Announcement struct {
	ID          string     `gorm:"type:uuid;primaryKey" json:"id"`
	Message     string     `json:"message"`
	ActionLabel *string    `json:"action_label,omitempty"`
	ActionURL   *string    `json:"action_url,omitempty"`
	Enabled     bool       `json:"enabled"`
	StartsAt    *time.Time `json:"starts_at,omitempty"`
	EndsAt      *time.Time `json:"ends_at,omitempty"`
	SortOrder   int        `json:"sort_order"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (Announcement) TableName() string { return "storefront_announcements" }

type AnnouncementInput struct {
	Message     string     `json:"message" binding:"required"`
	ActionLabel *string    `json:"action_label"`
	ActionURL   *string    `json:"action_url"`
	Enabled     bool       `json:"enabled"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	SortOrder   int        `json:"sort_order"`
}
type OrderInput struct {
	IDs []string `json:"ids" binding:"required"`
}

type SocialLink struct {
	ID                string    `gorm:"type:uuid;primaryKey" json:"id"`
	BusinessProfileID string    `json:"-"`
	Platform          string    `json:"platform"`
	URL               string    `json:"url"`
	Enabled           bool      `json:"enabled"`
	SortOrder         int       `json:"sort_order"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (SocialLink) TableName() string { return "business_social_links" }

type SocialLinkInput struct {
	Platform  string `json:"platform" binding:"required"`
	URL       string `json:"url" binding:"required"`
	Enabled   bool   `json:"enabled"`
	SortOrder int    `json:"sort_order"`
}

type PublicBusinessProfile struct {
	TradingName        string       `json:"trading_name"`
	Address            string       `json:"address"`
	Phone              string       `json:"phone"`
	Email              string       `json:"email,omitempty"`
	LogoURL            string       `json:"logo_url,omitempty"`
	TradeLicenseNumber string       `json:"trade_license_number,omitempty"`
	SocialLinks        []SocialLink `json:"social_links"`
}
type StorefrontConfiguration struct {
	BusinessProfile *PublicBusinessProfile `json:"business_profile,omitempty"`
	Announcements   []Announcement         `json:"announcements"`
}

type Subscription struct {
	ID                   string     `gorm:"type:uuid;primaryKey" json:"id"`
	Email                string     `json:"email"`
	Status               string     `json:"status"`
	UnsubscribeTokenHash string     `json:"-"`
	Source               string     `json:"source"`
	ConsentedAt          time.Time  `json:"consented_at"`
	UnsubscribedAt       *time.Time `json:"unsubscribed_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

func (Subscription) TableName() string { return "email_subscriptions" }

type SubscriptionEvent struct {
	ID             string `gorm:"type:uuid;primaryKey"`
	SubscriptionID string
	EventType      string
	Source         string
	ActorType      string
	ActorID        *string
	OccurredAt     time.Time
}

func (SubscriptionEvent) TableName() string { return "email_subscription_events" }

type SubscribeInput struct {
	Email  string `json:"email" binding:"required"`
	Source string `json:"source"`
}
type ReactivateSubscriptionInput struct {
	ConsentSource string    `json:"consent_source" binding:"required"`
	ConsentedAt   time.Time `json:"consented_at" binding:"required"`
}

type SupportRequest struct {
	ID                   string         `gorm:"type:uuid;primaryKey" json:"id"`
	ReferenceNumber      string         `json:"reference_number"`
	CustomerID           *string        `json:"customer_id,omitempty"`
	OrderID              *string        `json:"order_id,omitempty"`
	ClaimedOrderNumber   string         `json:"claimed_order_number,omitempty"`
	Name                 string         `json:"name"`
	Email                string         `json:"email"`
	PhoneRaw             string         `json:"phone_raw"`
	PhoneNormalized      string         `json:"phone_normalized"`
	Category             string         `json:"category"`
	Message              string         `json:"message"`
	Status               string         `json:"status"`
	Priority             string         `json:"priority"`
	RejectionDisposition *string        `json:"rejection_disposition,omitempty"`
	AssignedUserID       *string        `json:"assigned_user_id,omitempty"`
	NextFollowUpAt       *time.Time     `json:"next_follow_up_at,omitempty"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	ResolvedAt           *time.Time     `json:"resolved_at,omitempty"`
	ClosedAt             *time.Time     `json:"closed_at,omitempty"`
	Entries              []SupportEntry `gorm:"foreignKey:SupportRequestID" json:"entries,omitempty"`
}

func (SupportRequest) TableName() string { return "support_requests" }

type CreateSupportInput struct {
	Name               string `json:"name" binding:"required"`
	Email              string `json:"email" binding:"required"`
	Phone              string `json:"phone" binding:"required"`
	Category           string `json:"category" binding:"required"`
	Message            string `json:"message" binding:"required"`
	ClaimedOrderNumber string `json:"claimed_order_number"`
}
type UpdateSupportInput struct {
	Status               *string    `json:"status"`
	Priority             *string    `json:"priority"`
	RejectionDisposition *string    `json:"rejection_disposition"`
	AssignedUserID       *string    `json:"assigned_user_id"`
	OrderID              *string    `json:"order_id"`
	NextFollowUpAt       *time.Time `json:"next_follow_up_at"`
}
type SupportEntry struct {
	ID               string    `gorm:"type:uuid;primaryKey" json:"id"`
	SupportRequestID string    `json:"support_request_id"`
	EntryType        string    `json:"entry_type"`
	Body             string    `json:"body"`
	Channel          *string   `json:"channel,omitempty"`
	Outcome          *string   `json:"outcome,omitempty"`
	CreatedBy        string    `json:"created_by"`
	CreatedAt        time.Time `json:"created_at"`
}

func (SupportEntry) TableName() string { return "support_request_entries" }

type SupportEntryInput struct {
	EntryType string  `json:"entry_type" binding:"required"`
	Body      string  `json:"body" binding:"required"`
	Channel   *string `json:"channel"`
	Outcome   *string `json:"outcome"`
}
