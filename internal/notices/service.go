package notices

import (
	"context"
	"log/slog"
	"time"
)

type ConsoleAdapter struct{}

func (ConsoleAdapter) Send(_ context.Context, n Notice) error {
	slog.Info("customer notice", "event", n.EventType, "channel", n.Channel, "destination", n.Destination)
	return nil
}

type Service struct {
	repo     Repository
	adapters map[string]Adapter
}

func NewService(repo Repository, sms, email Adapter) *Service {
	return &Service{repo: repo, adapters: map[string]Adapter{"sms": sms, "email": email}}
}

var noticeEvents = []string{"PaymentAttemptVerified", "PaymentAttemptRejected", "PaymentCorrectionDeadlineSet", "PreorderConfirmed", "DropClosed", "DropCloseDue", "DropCloseEarly", "DropExtend", "PreorderCancellationRequested", "PreorderCancellationApproved", "OrderCancelled", "RefundObligationCreated", "DropFinalized", "ProductionBatchCompleted", "ProductionBatchFailed", "ProductionDelay", "ProductionSubstitutionRequested", "ProductionSubstitutionDecided", "DropProductionCompleted", "PreorderReadyToShip", "ProductReadyStockRestored"}

func (s *Service) ExpandOutbox(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = 50
	}
	events, err := s.repo.ListPendingEvents(ctx, noticeEvents, limit)
	if err != nil {
		return 0, err
	}
	expanded := 0
	for _, e := range events {
		if err := s.repo.ExpandEvent(ctx, e, time.Now().UTC()); err != nil {
			return expanded, err
		}
		expanded++
	}
	return expanded, nil
}

func (s *Service) Deliver(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = 50
	}
	due, err := s.repo.ListDueNoticeIDs(ctx, limit, time.Now().UTC())
	if err != nil {
		return 0, err
	}
	delivered := 0
	for _, id := range due {
		n, err := s.repo.ClaimNotice(ctx, id)
		if err != nil {
			return delivered, err
		}
		if n == nil {
			continue
		}
		adapter := s.adapters[n.Channel]
		if adapter == nil {
			n.Status, n.LastError = "dead", "notice adapter unavailable"
		} else if err := adapter.Send(ctx, *n); err != nil {
			n.AttemptCount++
			n.LastError = err.Error()
			if n.AttemptCount >= 5 {
				n.Status = "dead"
			} else {
				n.Status = "failed"
				n.NextAttemptAt = time.Now().UTC().Add(time.Duration(1<<min(n.AttemptCount, 6)) * time.Minute)
			}
		} else {
			now := time.Now().UTC()
			n.Status, n.DeliveredAt, n.LastError = "delivered", &now, ""
			delivered++
		}
		if err := s.repo.SaveNotice(ctx, n); err != nil {
			return delivered, err
		}
	}
	return delivered, nil
}

func StartWorker(service *Service, interval time.Duration) context.CancelFunc {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		run := func() {
			if _, err := service.ExpandOutbox(ctx, 50); err != nil && ctx.Err() == nil {
				slog.Error("expand customer notices", "error", err)
			}
			if _, err := service.Deliver(ctx, 50); err != nil && ctx.Err() == nil {
				slog.Error("deliver customer notices", "error", err)
			}
		}
		run()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
	return cancel
}
