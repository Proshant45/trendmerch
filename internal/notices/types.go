package notices

import (
	"context"
	"time"
)

type Notice struct {
	ID            string     `json:"id"`
	OutboxEventID string     `json:"outbox_event_id"`
	CustomerID    *string    `json:"customer_id,omitempty"`
	OrderID       *string    `json:"order_id,omitempty"`
	DropID        *string    `json:"drop_id,omitempty"`
	EventType     string     `json:"event_type"`
	Channel       string     `json:"channel"`
	Destination   string     `json:"destination"`
	Payload       []byte     `gorm:"type:jsonb"`
	Status        string     `json:"status"`
	AttemptCount  int        `json:"attempt_count"`
	NextAttemptAt time.Time  `json:"next_attempt_at"`
	LastError     string     `json:"last_error,omitempty"`
	DeliveredAt   *time.Time `json:"delivered_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (Notice) TableName() string { return "customer_notices" }

type Adapter interface {
	Send(context.Context, Notice) error
}
