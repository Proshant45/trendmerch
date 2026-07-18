package drops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	commandidempotency "trendmerch-api/internal/idempotency"
)

type LifecycleActor struct {
	Type string
	ID   string
}

type TermVariantSnapshot struct {
	VariantID       string
	SKU             string
	PreorderPrice   int
	RequiredAdvance int
}

type TermProductSnapshot struct {
	ProductID         string
	ProductName       string
	ProductionMinimum int
	SortOrder         int
	Featured          bool
	Variants          []TermVariantSnapshot
}

type TermsSnapshot struct {
	Version                 int
	StartsAt                time.Time
	ClosesAt                time.Time
	EstimatedDeliveryStart  time.Time
	EstimatedDeliveryEnd    time.Time
	PaymentRule             string
	CorrectionWindowMinutes int
	Products                []TermProductSnapshot
}

type LifecycleCommand struct {
	Drop            Drop
	FromStatus      string
	ToStatus        string
	Operation       string
	Reason          string
	IdempotencyKey  string
	RequestHash     string
	Actor           LifecycleActor
	OccurredAt      time.Time
	Terms           *TermsSnapshot
	ReconcileLegacy bool
}

type LifecycleStore interface {
	ApplyLifecycleCommand(context.Context, LifecycleCommand) (*Drop, error)
	RestoreReadyStock(context.Context, string, string, string, LifecycleActor) error
}

type LifecycleService interface {
	Schedule(context.Context, string, string, LifecycleActor) (*Drop, error)
	OpenNow(context.Context, string, string, LifecycleActor) (*Drop, error)
	CloseEarly(context.Context, string, string, string, LifecycleActor) (*Drop, error)
	Cancel(context.Context, string, string, string, LifecycleActor) (*Drop, error)
	Archive(context.Context, string, string, LifecycleActor) (*Drop, error)
	ActivateDue(context.Context, string, time.Time) (*Drop, error)
	CloseDue(context.Context, string, time.Time) (*Drop, error)
	RestoreReadyStock(context.Context, string, string, string, LifecycleActor) error
	ReviseTerms(context.Context, string, string, string, LifecycleActor) (*Drop, error)
	Extend(context.Context, string, string, PromiseChangeCommand, LifecycleActor) (*Drop, error)
	ReconcileLegacy(context.Context, string, string, string, LifecycleActor) (*Drop, error)
}

type PromiseChangeCommand struct {
	ClosesAt               time.Time `json:"closes_at"`
	EstimatedDeliveryStart time.Time `json:"estimated_delivery_start"`
	EstimatedDeliveryEnd   time.Time `json:"estimated_delivery_end"`
	Reason                 string    `json:"reason"`
}

type lifecycleService struct {
	repo     Repository
	products ProductReader
	store    LifecycleStore
}

func NewLifecycleService(repo Repository, products ProductReader, store LifecycleStore) LifecycleService {
	return &lifecycleService{repo: repo, products: products, store: store}
}

func (s *lifecycleService) Schedule(ctx context.Context, id, key string, actor LifecycleActor) (*Drop, error) {
	return s.commit(ctx, id, DropStatusDraft, DropStatusScheduled, "schedule", "", key, actor, time.Now().UTC(), true)
}

func (s *lifecycleService) OpenNow(ctx context.Context, id, key string, actor LifecycleActor) (*Drop, error) {
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}
	from := d.Status
	if from != DropStatusDraft && from != DropStatusScheduled {
		return nil, ErrInvalidStatusTransition
	}
	now := time.Now().UTC()
	if d.StartsAt == nil || d.StartsAt.After(now) {
		d.StartsAt = &now
	}
	return s.commitDrop(ctx, d, from, DropStatusLive, "open_now", "", key, actor, now, true)
}

func (s *lifecycleService) CloseEarly(ctx context.Context, id, reason, key string, actor LifecycleActor) (*Drop, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, ErrReasonRequired
	}
	return s.commit(ctx, id, DropStatusLive, DropStatusClosed, "close_early", reason, key, actor, time.Now().UTC(), false)
}

func (s *lifecycleService) Cancel(ctx context.Context, id, reason, key string, actor LifecycleActor) (*Drop, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, ErrReasonRequired
	}
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.Status != DropStatusDraft && d.Status != DropStatusScheduled && d.Status != DropStatusLive && d.Status != DropStatusClosed && d.Status != DropStatusProductionPending {
		return nil, ErrInvalidStatusTransition
	}
	return s.commitDrop(ctx, d, d.Status, DropStatusCancelled, "cancel", reason, key, actor, time.Now().UTC(), false)
}

func (s *lifecycleService) Archive(ctx context.Context, id, key string, actor LifecycleActor) (*Drop, error) {
	return s.commit(ctx, id, DropStatusProductionComplete, DropStatusArchived, "archive", "", key, actor, time.Now().UTC(), false)
}

func (s *lifecycleService) ActivateDue(ctx context.Context, id string, now time.Time) (*Drop, error) {
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.StartsAt == nil || d.StartsAt.After(now) {
		return nil, ErrDropWindowNotStarted
	}
	return s.commitDrop(ctx, d, DropStatusScheduled, DropStatusLive, "activate_due", "", "drop:activate:"+id, LifecycleActor{Type: "system"}, now, false)
}

func (s *lifecycleService) CloseDue(ctx context.Context, id string, now time.Time) (*Drop, error) {
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.ClosesAt == nil || d.ClosesAt.After(now) {
		return nil, ErrDropWindowStillOpen
	}
	return s.commitDrop(ctx, d, DropStatusLive, DropStatusClosed, "close_due", "", "drop:close:"+id, LifecycleActor{Type: "system"}, now, false)
}

func (s *lifecycleService) RestoreReadyStock(ctx context.Context, dropID, productID, key string, actor LifecycleActor) error {
	if strings.TrimSpace(key) == "" {
		return ErrIdempotencyKeyRequired
	}
	d, err := s.repo.FindDropByID(ctx, dropID)
	if err != nil {
		return err
	}
	if d.Status != DropStatusProductionPending && d.Status != DropStatusInProduction && d.Status != DropStatusProductionComplete && d.Status != DropStatusArchived {
		return ErrInvalidStatusTransition
	}
	return s.store.RestoreReadyStock(ctx, dropID, productID, key, actor)
}

func (s *lifecycleService) ReviseTerms(ctx context.Context, id, key, reason string, actor LifecycleActor) (*Drop, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, ErrReasonRequired
	}
	return s.commit(ctx, id, DropStatusScheduled, DropStatusScheduled, "revise_terms", reason, key, actor, time.Now().UTC(), true)
}
func (s *lifecycleService) Extend(ctx context.Context, id, key string, cmd PromiseChangeCommand, actor LifecycleActor) (*Drop, error) {
	if strings.TrimSpace(cmd.Reason) == "" {
		return nil, ErrReasonRequired
	}
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if d.Status != DropStatusLive || !cmd.ClosesAt.After(now) || cmd.EstimatedDeliveryEnd.Before(cmd.EstimatedDeliveryStart) {
		return nil, ErrInvalidStatusTransition
	}
	d.ClosesAt = &cmd.ClosesAt
	d.EstimatedDeliveryStart = &cmd.EstimatedDeliveryStart
	d.EstimatedDeliveryEnd = &cmd.EstimatedDeliveryEnd
	return s.commitDrop(ctx, d, DropStatusLive, DropStatusLive, "extend", cmd.Reason, key, actor, now, true)
}

func (s *lifecycleService) ReconcileLegacy(ctx context.Context, id, key, reason string, actor LifecycleActor) (*Drop, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if strings.TrimSpace(reason) == "" {
		return nil, ErrReasonRequired
	}
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !d.LegacyLifecycle || (d.Status != DropStatusScheduled && d.Status != DropStatusLive && d.Status != DropStatusClosed) {
		return nil, ErrInvalidStatusTransition
	}
	if err = (&service{repo: s.repo, productReader: s.products}).validateReadiness(ctx, d); err != nil {
		return nil, err
	}
	terms, err := s.snapshot(ctx, d)
	if err != nil {
		return nil, err
	}
	hash := lifecycleHash("reconcile_legacy", reason, terms)
	return s.store.ApplyLifecycleCommand(ctx, LifecycleCommand{Drop: *d, FromStatus: d.Status, ToStatus: d.Status, Operation: "reconcile_legacy", Reason: strings.TrimSpace(reason), IdempotencyKey: key, RequestHash: hash, Actor: actor, OccurredAt: time.Now().UTC(), Terms: terms, ReconcileLegacy: true})
}

func (s *lifecycleService) commit(ctx context.Context, id, from, to, operation, reason, key string, actor LifecycleActor, now time.Time, terms bool) (*Drop, error) {
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.commitDrop(ctx, d, from, to, operation, reason, key, actor, now, terms)
}

func (s *lifecycleService) commitDrop(ctx context.Context, d *Drop, from, to, operation, reason, key string, actor LifecycleActor, now time.Time, withTerms bool) (*Drop, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if d.LegacyLifecycle {
		return nil, ErrLegacyLifecycle
	}
	if d.Status != from {
		return nil, ErrInvalidStatusTransition
	}
	var terms *TermsSnapshot
	var err error
	if withTerms {
		if err = (&service{repo: s.repo, productReader: s.products}).validateReadiness(ctx, d); err != nil {
			return nil, err
		}
		terms, err = s.snapshot(ctx, d)
		if err != nil {
			return nil, err
		}
	}
	hash := lifecycleHash(operation, reason, terms)
	return s.store.ApplyLifecycleCommand(ctx, LifecycleCommand{Drop: *d, FromStatus: from, ToStatus: to, Operation: operation, Reason: strings.TrimSpace(reason), IdempotencyKey: key, RequestHash: hash, Actor: actor, OccurredAt: now, Terms: terms})
}

func (s *lifecycleService) snapshot(ctx context.Context, d *Drop) (*TermsSnapshot, error) {
	products, err := s.repo.ListDropProductsByDrop(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	result := &TermsSnapshot{Version: d.ActiveTermsVersion + 1, StartsAt: *d.StartsAt, ClosesAt: *d.ClosesAt, EstimatedDeliveryStart: *d.EstimatedDeliveryStart, EstimatedDeliveryEnd: *d.EstimatedDeliveryEnd, PaymentRule: d.PaymentRule, CorrectionWindowMinutes: d.CorrectionWindowMinutes}
	if result.CorrectionWindowMinutes == 0 {
		result.CorrectionWindowMinutes = 1440
	}
	for i := range products {
		product, err := s.products.FindProductByID(ctx, products[i].ProductID)
		if err != nil {
			return nil, err
		}
		p := TermProductSnapshot{ProductID: products[i].ProductID, ProductName: product.Name, ProductionMinimum: *products[i].ProductionMinimum, SortOrder: products[i].SortOrder, Featured: products[i].Featured}
		variants, err := s.repo.ListDropVariantsByDropProduct(ctx, products[i].ID)
		if err != nil {
			return nil, err
		}
		for j := range variants {
			variant, err := s.products.FindVariantByID(ctx, variants[j].VariantID)
			if err != nil {
				return nil, err
			}
			p.Variants = append(p.Variants, TermVariantSnapshot{VariantID: variant.ID, SKU: variant.SKU, PreorderPrice: variants[j].PreorderPrice, RequiredAdvance: variants[j].RequiredAdvance})
		}
		result.Products = append(result.Products, p)
	}
	return result, nil
}

func lifecycleHash(operation, reason string, terms *TermsSnapshot) string {
	payload, _ := json.Marshal(struct {
		Operation, Reason string
		Terms             *TermsSnapshot
	}{operation, reason, terms})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

type SQLLifecycleStore struct{ db *gorm.DB }

func NewLifecycleStore(db *gorm.DB) LifecycleStore { return &SQLLifecycleStore{db: db} }

func (s *SQLLifecycleStore) ApplyLifecycleCommand(ctx context.Context, cmd LifecycleCommand) (*Drop, error) {
	var result Drop
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeDropLifecycle, cmd.IdempotencyKey); err != nil {
			return err
		}
		var prior lifecycleTransitionRecord
		if err := tx.Where("idempotency_key = ?", cmd.IdempotencyKey).First(&prior).Error; err == nil {
			if prior.AggregateID != cmd.Drop.ID || prior.RequestHash != cmd.RequestHash {
				return ErrIdempotencyConflict
			}
			return tx.First(&result, "id = ?", cmd.Drop.ID).Error
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&result, "id = ?", cmd.Drop.ID).Error; err != nil {
			return err
		}
		if result.Status != cmd.FromStatus {
			return ErrInvalidStatusTransition
		}
		if cmd.Terms != nil {
			if err := persistTerms(tx, cmd); err != nil {
				return err
			}
			result.ActiveTermsVersion = cmd.Terms.Version
			// Window fields on drops remain the operational source for workers and
			// checkout; keep them atomic with the immutable terms snapshot.
			result.StartsAt = cmd.Drop.StartsAt
			result.ClosesAt = cmd.Drop.ClosesAt
			result.EstimatedDeliveryStart = cmd.Drop.EstimatedDeliveryStart
			result.EstimatedDeliveryEnd = cmd.Drop.EstimatedDeliveryEnd
		} else if cmd.ToStatus == DropStatusLive {
			if err := tx.Model(&dropTermVersion{}).Where("drop_id = ? AND version = ? AND state = 'scheduled'", result.ID, result.ActiveTermsVersion).Update("state", "active").Error; err != nil {
				return err
			}
		}
		if cmd.ReconcileLegacy {
			result.LegacyLifecycle = false
		}
		result.Status = cmd.ToStatus
		if cmd.ToStatus == DropStatusLive {
			if err := tx.Exec(`UPDATE products SET selling_mode='preorder',updated_at=? WHERE id IN (SELECT product_id FROM drop_term_products dtp JOIN drop_term_versions dtv ON dtv.id=dtp.term_version_id WHERE dtv.drop_id=? AND dtv.version=?)`, cmd.OccurredAt, result.ID, result.ActiveTermsVersion).Error; err != nil {
				return err
			}
		}
		if cmd.ToStatus == DropStatusClosed || cmd.ToStatus == DropStatusCancelled {
			if err := tx.Exec(`UPDATE products SET selling_mode='unavailable',updated_at=? WHERE id IN (SELECT product_id FROM drop_term_products dtp JOIN drop_term_versions dtv ON dtv.id=dtp.term_version_id WHERE dtv.drop_id=? AND dtv.version=?)`, cmd.OccurredAt, result.ID, result.ActiveTermsVersion).Error; err != nil {
				return err
			}
		}
		if cmd.ToStatus == DropStatusCancelled {
			var termVariantIDs []string
			if err := tx.Raw(`SELECT dtv.id FROM drop_term_variants dtv JOIN drop_term_products dtp ON dtp.id=dtv.term_product_id JOIN drop_term_versions term ON term.id=dtp.term_version_id WHERE term.drop_id=? AND term.version=?`, result.ID, result.ActiveTermsVersion).Scan(&termVariantIDs).Error; err != nil {
				return err
			}
			for _, termVariantID := range termVariantIDs {
				if err := cancelTermVariantLines(ctx, tx, termVariantID, cmd.Reason, cmd.IdempotencyKey, cmd.OccurredAt); err != nil {
					return err
				}
			}
			if err := tx.Exec(`UPDATE production_allocations pa SET cancelled_quantity=committed_quantity-accepted_quantity FROM production_plan_items ppi WHERE ppi.id=pa.production_plan_item_id AND ppi.production_plan_id IN (SELECT id FROM production_plans WHERE drop_id=?) AND pa.accepted_quantity+pa.cancelled_quantity<pa.committed_quantity`, result.ID).Error; err != nil {
				return err
			}
		}
		switch cmd.ToStatus {
		case DropStatusScheduled:
			result.ScheduledAt = &cmd.OccurredAt
		case DropStatusLive:
			if cmd.Operation == "open_now" || cmd.Operation == "activate_due" {
				result.ActivatedAt = &cmd.OccurredAt
			}
		case DropStatusClosed:
			result.ClosedAt = &cmd.OccurredAt
		case DropStatusProductionComplete:
			result.ProductionCompletedAt = &cmd.OccurredAt
		case DropStatusCancelled:
			result.CancelledAt = &cmd.OccurredAt
		case DropStatusArchived:
			result.ArchivedAt = &cmd.OccurredAt
		}
		if err := tx.Save(&result).Error; err != nil {
			return err
		}
		actorID := optionalString(cmd.Actor.ID)
		from := cmd.FromStatus
		transition := lifecycleTransitionRecord{ID: uuid.NewString(), AggregateType: "drop", AggregateID: result.ID, FromState: &from, ToState: cmd.ToStatus, Reason: cmd.Reason, ActorType: cmd.Actor.Type, ActorID: actorID, IdempotencyKey: &cmd.IdempotencyKey, RequestHash: cmd.RequestHash, CreatedAt: cmd.OccurredAt}
		if err := tx.Create(&transition).Error; err != nil {
			return err
		}
		payload, _ := json.Marshal(map[string]any{"drop_id": result.ID, "from": cmd.FromStatus, "to": cmd.ToStatus, "terms_version": result.ActiveTermsVersion})
		event := dropOutboxEvent{ID: uuid.NewString(), EventType: eventName(cmd.Operation), AggregateType: "drop", AggregateID: result.ID, Payload: payload, OccurredAt: cmd.OccurredAt}
		return tx.Create(&event).Error
	})
	return &result, err
}

func (s *SQLLifecycleStore) RestoreReadyStock(ctx context.Context, dropID, productID, key string, actor LifecycleActor) error {
	hash := lifecycleHash("restore_ready_stock", dropID+":"+productID, nil)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeDropLifecycle, key); err != nil {
			return err
		}
		var prior lifecycleTransitionRecord
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.AggregateType != "product" || prior.AggregateID != productID || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var count int64
		if err := tx.Raw(`SELECT COUNT(*) FROM drop_term_products dtp JOIN drop_term_versions dtv ON dtv.id=dtp.term_version_id JOIN drops d ON d.id=dtv.drop_id WHERE d.id=? AND d.status IN ('production_pending','in_production','production_complete','archived','cancelled') AND dtv.version=d.active_terms_version AND dtp.product_id=?`, dropID, productID).Scan(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return ErrProductNotFound
		}
		var available int
		if err := tx.Raw(`SELECT COALESCE(SUM(GREATEST(0,ib.on_hand_quantity-ib.reserved_quantity)),0) FROM inventory_balances ib JOIN product_variants pv ON pv.id=ib.variant_id WHERE pv.product_id=?`, productID).Scan(&available).Error; err != nil {
			return err
		}
		if available <= 0 {
			return ErrProductNotStorefrontReady
		}
		now := time.Now().UTC()
		if err := tx.Table("products").Where("id=?", productID).Updates(map[string]any{"selling_mode": "ready_stock", "updated_at": now}).Error; err != nil {
			return err
		}
		from := "unavailable"
		transition := lifecycleTransitionRecord{ID: uuid.NewString(), AggregateType: "product", AggregateID: productID, FromState: &from, ToState: "ready_stock", ActorType: actor.Type, ActorID: optionalString(actor.ID), IdempotencyKey: &key, RequestHash: hash, CreatedAt: now}
		if err := tx.Create(&transition).Error; err != nil {
			return err
		}
		payload, _ := json.Marshal(map[string]string{"drop_id": dropID, "product_id": productID})
		return tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "ProductReadyStockRestored", AggregateType: "product", AggregateID: productID, Payload: payload, OccurredAt: now}).Error
	})
}

func persistTerms(tx *gorm.DB, cmd LifecycleCommand) error {
	if err := tx.Model(&dropTermVersion{}).Where("drop_id = ? AND state IN ('scheduled','active')", cmd.Drop.ID).Update("state", "superseded").Error; err != nil {
		return err
	}
	t := cmd.Terms
	versionID := uuid.NewString()
	row := dropTermVersion{ID: versionID, DropID: cmd.Drop.ID, Version: t.Version, State: map[bool]string{true: "active", false: "scheduled"}[cmd.ToStatus == DropStatusLive], StartsAt: t.StartsAt, ClosesAt: t.ClosesAt, EstimatedDeliveryStart: t.EstimatedDeliveryStart, EstimatedDeliveryEnd: t.EstimatedDeliveryEnd, PaymentRule: t.PaymentRule, CorrectionWindowMinutes: t.CorrectionWindowMinutes, Reason: cmd.Reason, ActorID: optionalString(cmd.Actor.ID), CreatedAt: cmd.OccurredAt}
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	for _, p := range t.Products {
		productID := uuid.NewString()
		if err := tx.Create(&dropTermProduct{ID: productID, TermVersionID: versionID, ProductID: p.ProductID, ProductionMinimum: p.ProductionMinimum, SortOrder: p.SortOrder, Featured: p.Featured, ProductNameSnapshot: p.ProductName}).Error; err != nil {
			return err
		}
		for _, v := range p.Variants {
			if err := tx.Create(&dropTermVariant{ID: uuid.NewString(), TermProductID: productID, VariantID: v.VariantID, SKUSnapshot: v.SKU, PreorderPrice: v.PreorderPrice, RequiredAdvance: v.RequiredAdvance}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

type dropTermVersion struct {
	ID, DropID                                                       string
	Version                                                          int
	State                                                            string
	StartsAt, ClosesAt, EstimatedDeliveryStart, EstimatedDeliveryEnd time.Time
	PaymentRule                                                      string
	CorrectionWindowMinutes                                          int
	Reason                                                           string
	ActorID                                                          *string
	CreatedAt                                                        time.Time
}

func (dropTermVersion) TableName() string { return "drop_term_versions" }

type dropTermProduct struct {
	ID, TermVersionID, ProductID string
	ProductionMinimum, SortOrder int
	Featured                     bool
	ProductNameSnapshot          string
}

func (dropTermProduct) TableName() string { return "drop_term_products" }

type dropTermVariant struct {
	ID, TermProductID, VariantID, SKUSnapshot string
	PreorderPrice, RequiredAdvance            int
}

func (dropTermVariant) TableName() string { return "drop_term_variants" }

type lifecycleTransitionRecord struct {
	ID, AggregateType, AggregateID, ToState, Reason, ActorType, RequestHash string
	FromState, ActorID, IdempotencyKey                                      *string
	CreatedAt                                                               time.Time
}

func (lifecycleTransitionRecord) TableName() string { return "lifecycle_transitions" }

type dropOutboxEvent struct {
	ID, EventType, AggregateType, AggregateID string
	Payload                                   []byte `gorm:"type:jsonb"`
	OccurredAt                                time.Time
}

func (dropOutboxEvent) TableName() string { return "outbox_events" }

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
func eventName(operation string) string {
	return fmt.Sprintf("Drop%s", strings.ReplaceAll(strings.Title(strings.ReplaceAll(operation, "_", " ")), " ", ""))
}
