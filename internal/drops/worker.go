package drops

import (
	"context"
	"log/slog"
	"time"
)

type DueWindow struct{ ID, Status string }

type DueWindowReader interface {
	ListDueWindows(context.Context, time.Time) ([]DueWindow, error)
}

// ProcessDueWindows advances every due sales-window boundary. The lifecycle
// commands are idempotent, and their row locks make this safe when multiple API
// instances poll at the same time.
func ProcessDueWindows(ctx context.Context, windows DueWindowReader, lifecycle LifecycleService, now time.Time) (int, error) {
	due, err := windows.ListDueWindows(ctx, now)
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, candidate := range due {
		var err error
		if candidate.Status == DropStatusScheduled {
			_, err = lifecycle.ActivateDue(ctx, candidate.ID, now)
		} else {
			_, err = lifecycle.CloseDue(ctx, candidate.ID, now)
		}
		if err == ErrInvalidStatusTransition {
			continue
		}
		if err != nil {
			return processed, err
		}
		processed++
	}
	return processed, nil
}

func StartWindowWorker(windows DueWindowReader, lifecycle LifecycleService, interval time.Duration) context.CancelFunc {
	ctx, cancel := context.WithCancel(context.Background())
	run := func(now time.Time) {
		if _, err := ProcessDueWindows(ctx, windows, lifecycle, now.UTC()); err != nil && ctx.Err() == nil {
			slog.Error("drop window processing failed", "error", err)
		}
	}
	go func() {
		run(time.Now())
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				run(now)
			}
		}
	}()
	return cancel
}

func StartProductionWorker(production ProductionService, interval time.Duration) context.CancelFunc {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		run := func(now time.Time) {
			if _, err := production.ExpireSubstitutions(ctx, now.UTC()); err != nil && ctx.Err() == nil {
				slog.Error("expire production substitutions", "error", err)
			}
		}
		run(time.Now())
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				run(now)
			}
		}
	}()
	return cancel
}
