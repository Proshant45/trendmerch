package notices

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRepository struct {
	events  []OutboxEvent
	notices map[string]*Notice
	saved   int
}

func (f *fakeRepository) ListPendingEvents(context.Context, []string, int) ([]OutboxEvent, error) {
	return f.events, nil
}
func (f *fakeRepository) ExpandEvent(_ context.Context, event OutboxEvent, now time.Time) error {
	f.notices[event.ID] = &Notice{ID: event.ID, EventType: event.EventType, Channel: "sms", Destination: "+8801000000000", Status: "pending", NextAttemptAt: now}
	return nil
}
func (f *fakeRepository) ListDueNoticeIDs(context.Context, int, time.Time) ([]string, error) {
	ids := make([]string, 0, len(f.notices))
	for id, notice := range f.notices {
		if notice.Status == "pending" || notice.Status == "failed" {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
func (f *fakeRepository) ClaimNotice(_ context.Context, id string) (*Notice, error) {
	notice := f.notices[id]
	if notice == nil || (notice.Status != "pending" && notice.Status != "failed") {
		return nil, nil
	}
	notice.Status = "processing"
	return notice, nil
}
func (f *fakeRepository) SaveNotice(_ context.Context, notice *Notice) error {
	f.saved++
	f.notices[notice.ID] = notice
	return nil
}

type flakyAdapter struct{ failures int }

func (a *flakyAdapter) Send(context.Context, Notice) error {
	if a.failures > 0 {
		a.failures--
		return errors.New("temporary gateway failure")
	}
	return nil
}

func TestNoticeDeliveryRetriesThenDelivers(t *testing.T) {
	repo := &fakeRepository{notices: map[string]*Notice{"notice-1": {ID: "notice-1", Channel: "sms", Status: "pending", NextAttemptAt: time.Now().Add(-time.Minute)}}}
	adapter := &flakyAdapter{failures: 1}
	service := NewService(repo, adapter, adapter)
	if delivered, err := service.Deliver(t.Context(), 10); err != nil || delivered != 0 {
		t.Fatalf("first delivery = %d, %v", delivered, err)
	}
	if got := repo.notices["notice-1"]; got.Status != "failed" || got.AttemptCount != 1 || got.LastError == "" {
		t.Fatalf("unexpected failed notice: %+v", got)
	}
	repo.notices["notice-1"].NextAttemptAt = time.Now().Add(-time.Minute)
	if delivered, err := service.Deliver(t.Context(), 10); err != nil || delivered != 1 {
		t.Fatalf("retry delivery = %d, %v", delivered, err)
	}
	if got := repo.notices["notice-1"]; got.Status != "delivered" || got.DeliveredAt == nil {
		t.Fatalf("unexpected delivered notice: %+v", got)
	}
}

func TestExpandOutboxDelegatesDurableExpansion(t *testing.T) {
	repo := &fakeRepository{events: []OutboxEvent{{ID: "event-1", EventType: "DropClosed"}}, notices: map[string]*Notice{}}
	service := NewService(repo, &flakyAdapter{}, &flakyAdapter{})
	if expanded, err := service.ExpandOutbox(t.Context(), 10); err != nil || expanded != 1 {
		t.Fatalf("expanded = %d, %v", expanded, err)
	}
	if repo.notices["event-1"] == nil {
		t.Fatal("expected durable notice expansion")
	}
}
