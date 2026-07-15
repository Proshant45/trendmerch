package notices

import (
	"context"
	"time"
)

type Notice struct {
	ID, OutboxEventID               string
	CustomerID, OrderID, DropID     *string
	EventType, Channel, Destination string
	Payload                         []byte `gorm:"type:jsonb"`
	Status                          string
	AttemptCount                    int
	NextAttemptAt                   time.Time
	LastError                       string
	DeliveredAt                     *time.Time
	CreatedAt, UpdatedAt            time.Time
}

func (Notice) TableName() string { return "customer_notices" }

type Adapter interface {
	Send(context.Context, Notice) error
}
