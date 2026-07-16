package drops

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"trendmerch-api/internal/documents"
	"trendmerch-api/internal/inventory"
)

const (
	MinimumDecisionMet                  = "met"
	MinimumDecisionBelowMinimum         = "below_minimum"
	MinimumDecisionApprovedBelowMinimum = "approved_below_minimum"
)

var (
	ErrFinalizationBlocked      = errors.New("drop finalization is blocked by unresolved payment attempts")
	ErrBelowProductionMinimum   = errors.New("confirmed demand is below a production minimum")
	ErrProductionPlanExists     = errors.New("an active production plan already exists")
	ErrProductionAlreadyStarted = errors.New("production has already started")
	ErrVendorNotFound           = errors.New("vendor not found")
	ErrProductionPlanNotFound   = errors.New("production plan not found")
	ErrInvalidBatchQuantity     = errors.New("invalid production batch quantity")
)

type FinalizeCommand struct {
	ApproveBelowMinimumProductIDs []string `json:"approve_below_minimum_product_ids"`
	Reason                        string   `json:"reason"`
}

type ReconciliationProduct struct {
	ProductID         string `json:"product_id"`
	ProductName       string `json:"product_name"`
	ConfirmedQuantity int    `json:"confirmed_quantity"`
	ProductionMinimum int    `json:"production_minimum"`
	Decision          string `json:"decision"`
}

type ReconciliationResponse struct {
	DropID                    string                  `json:"drop_id"`
	SubmittedQuantity         int                     `json:"submitted_quantity"`
	ConfirmedQuantity         int                     `json:"confirmed_quantity"`
	UnresolvedPaymentAttempts int64                   `json:"unresolved_payment_attempts"`
	OpenCorrectionWindows     int64                   `json:"open_correction_windows"`
	PendingCancellations      int64                   `json:"pending_cancellations"`
	Products                  []ReconciliationProduct `json:"products"`
	CanFinalize               bool                    `json:"can_finalize"`
}

type ProductionPlanResponse struct {
	ID        string                       `json:"id"`
	DropID    string                       `json:"drop_id"`
	Version   int                          `json:"version"`
	Status    string                       `json:"status"`
	CreatedAt time.Time                    `json:"created_at"`
	Items     []ProductionPlanItemResponse `json:"items"`
}

type ProductionPlanItemResponse struct {
	ID                  string                         `json:"id"`
	TermVariantID       string                         `json:"drop_term_variant_id"`
	VariantID           string                         `json:"variant_id"`
	SKU                 string                         `json:"sku"`
	Quantity            int                            `json:"quantity"`
	MinimumDecision     string                         `json:"minimum_decision"`
	OutstandingQuantity int                            `json:"outstanding_quantity"`
	Shortages           []ProductionShortageResponse   `json:"shortages"`
	Allocations         []ProductionAllocationResponse `json:"allocations"`
}
type ProductionAllocationResponse struct {
	ID                string                 `json:"id"`
	OrderItemID       string                 `json:"order_item_id"`
	CommittedQuantity int                    `json:"committed_quantity"`
	AcceptedQuantity  int                    `json:"accepted_quantity"`
	CancelledQuantity int                    `json:"cancelled_quantity"`
	PriorityAt        time.Time              `json:"priority_at"`
	Substitutions     []SubstitutionResponse `json:"substitutions"`
}

type ProductionShortageResponse struct {
	ID                         string    `json:"id"`
	ProductionBatchItemID      string    `json:"production_batch_item_id"`
	Quantity, ResolvedQuantity int       `json:"quantity"`
	Status                     string    `json:"status"`
	CreatedAt                  time.Time `json:"created_at"`
}

type ProductionService interface {
	Reconciliation(context.Context, string) (*ReconciliationResponse, error)
	Finalize(context.Context, string, string, FinalizeCommand, LifecycleActor) (*ProductionPlanResponse, error)
	GetPlan(context.Context, string) (*ProductionPlanResponse, error)
	GetActivePlan(context.Context, string) (*ProductionPlanResponse, error)
	WritePlanCSV(context.Context, string, io.Writer) error
	CreateVendor(context.Context, VendorCommand) (*VendorResponse, error)
	ListVendors(context.Context) ([]VendorResponse, error)
	UpdateVendor(context.Context, string, VendorCommand) (*VendorResponse, error)
	CreateBatch(context.Context, string, string, CreateBatchCommand, LifecycleActor) (*ProductionBatchResponse, error)
	StartBatch(context.Context, string, string, LifecycleActor) (*ProductionBatchResponse, error)
	CompleteBatch(context.Context, string, string, CompleteBatchCommand, LifecycleActor) (*ProductionBatchResponse, error)
	CancelShortage(context.Context, string, string, CancelShortageCommand, LifecycleActor) (*ProductionPlanResponse, error)
	RevisePlan(context.Context, string, string, RevisePlanCommand, LifecycleActor) (*ProductionPlanResponse, error)
	FailBatch(context.Context, string, string, string, LifecycleActor) (*ProductionBatchResponse, error)
	ReplaceBatch(context.Context, string, string, CreateBatchCommand, LifecycleActor) (*ProductionBatchResponse, error)
	AdjustBatch(context.Context, string, string, AdjustBatchCommand, LifecycleActor) (*ProductionBatchResponse, error)
	CreateSubstitution(context.Context, string, string, SubstitutionCommand, LifecycleActor) (*SubstitutionResponse, error)
	DecideSubstitution(context.Context, string, string, SubstitutionDecisionCommand, LifecycleActor) (*SubstitutionResponse, error)
	ListOrderSubstitutions(context.Context, string, string) ([]SubstitutionResponse, error)
	ExpireSubstitutions(context.Context, time.Time) (int, error)
	GetBatch(context.Context, string) (*ProductionBatchResponse, error)
	ListBatches(context.Context, string) ([]ProductionBatchResponse, error)
	WriteBatchCSV(context.Context, string, io.Writer) error
}

type VendorCommand struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	ContactName string `json:"contact_name"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Notes       string `json:"notes"`
	Active      bool   `json:"active"`
}
type VendorResponse struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	ContactName string `json:"contact_name"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Notes       string `json:"notes"`
	Active      bool   `json:"active"`
}
type BatchItemCommand struct {
	ProductionPlanItemID string `json:"production_plan_item_id"`
	Quantity             int    `json:"quantity"`
}
type CreateBatchCommand struct {
	VendorID        string             `json:"vendor_id"`
	Items           []BatchItemCommand `json:"items"`
	ReplacesBatchID string             `json:"-"`
}
type BatchOutcomeCommand struct {
	ProductionBatchItemID string `json:"production_batch_item_id"`
	AcceptedQuantity      int    `json:"accepted_quantity"`
	RejectedQuantity      int    `json:"rejected_quantity"`
	SurplusQuantity       int    `json:"surplus_quantity"`
}
type CompleteBatchCommand struct {
	Outcomes []BatchOutcomeCommand `json:"outcomes"`
	Reason   string                `json:"reason"`
}
type CancelShortageCommand struct {
	Quantity int    `json:"quantity"`
	Reason   string `json:"reason"`
}
type RevisePlanCommand struct {
	Items  []BatchItemCommand `json:"items"`
	Reason string             `json:"reason"`
}
type AdjustBatchCommand struct {
	Items  []BatchItemCommand `json:"items"`
	Reason string             `json:"reason"`
}
type SubstitutionCommand struct {
	ReplacementVariantID string    `json:"replacement_variant_id"`
	Quantity             int       `json:"quantity"`
	ContactEvidence      string    `json:"contact_evidence"`
	Reason               string    `json:"reason"`
	Deadline             time.Time `json:"deadline"`
	PriceAdjustment      int       `json:"price_adjustment"`
}
type SubstitutionDecisionCommand struct {
	Decision        string `json:"decision"`
	ContactEvidence string `json:"contact_evidence"`
	Reason          string `json:"reason"`
}
type SubstitutionResponse struct {
	ID                     string     `json:"id"`
	ProductionAllocationID string     `json:"production_allocation_id"`
	ReplacementVariantID   string     `json:"replacement_variant_id,omitempty"`
	Decision               string     `json:"decision"`
	ContactEvidence        string     `json:"contact_evidence,omitempty"`
	Reason                 string     `json:"reason,omitempty"`
	Quantity               int        `json:"quantity"`
	PriceAdjustment        int        `json:"price_adjustment"`
	Deadline               time.Time  `json:"deadline"`
	DecidedAt              *time.Time `json:"decided_at,omitempty"`
}
type ProductionBatchItemResponse struct {
	ID                   string `json:"id"`
	ProductionPlanItemID string `json:"production_plan_item_id"`
	CommittedQuantity    int    `json:"committed_quantity"`
	AcceptedQuantity     int    `json:"accepted_quantity"`
	RejectedQuantity     int    `json:"rejected_quantity"`
	SurplusQuantity      int    `json:"surplus_quantity"`
}
type ProductionBatchResponse struct {
	ID               string                        `json:"id"`
	BatchNumber      string                        `json:"batch_number"`
	DropID           string                        `json:"drop_id"`
	ProductionPlanID string                        `json:"production_plan_id"`
	VendorID         string                        `json:"vendor_id"`
	ReplacesBatchID  *string                       `json:"replaces_batch_id,omitempty"`
	Status           string                        `json:"status"`
	StartedAt        *time.Time                    `json:"started_at"`
	CompletedAt      *time.Time                    `json:"completed_at"`
	Items            []ProductionBatchItemResponse `json:"items"`
}

// ProductionOperations is the transaction-scoped persistence/orchestration
// port for the production lifecycle. The service itself stays independent of
// GORM while the SQL adapter owns the multi-aggregate transaction boundary.
type ProductionOperations interface {
	ProductionService
}

type productionService struct{ operations ProductionOperations }

func NewProductionService(db *gorm.DB) ProductionService {
	return &productionService{operations: &SQLProductionOperations{db: db}}
}

func (s *productionService) Reconciliation(ctx context.Context, id string) (*ReconciliationResponse, error) {
	return s.operations.Reconciliation(ctx, id)
}
func (s *productionService) Finalize(ctx context.Context, id, key string, cmd FinalizeCommand, actor LifecycleActor) (*ProductionPlanResponse, error) {
	return s.operations.Finalize(ctx, id, key, cmd, actor)
}
func (s *productionService) GetPlan(ctx context.Context, id string) (*ProductionPlanResponse, error) {
	return s.operations.GetPlan(ctx, id)
}
func (s *productionService) GetActivePlan(ctx context.Context, dropID string) (*ProductionPlanResponse, error) {
	return s.operations.GetActivePlan(ctx, dropID)
}
func (s *productionService) WritePlanCSV(ctx context.Context, id string, out io.Writer) error {
	return s.operations.WritePlanCSV(ctx, id, out)
}
func (s *productionService) CreateVendor(ctx context.Context, cmd VendorCommand) (*VendorResponse, error) {
	return s.operations.CreateVendor(ctx, cmd)
}
func (s *productionService) ListVendors(ctx context.Context) ([]VendorResponse, error) {
	return s.operations.ListVendors(ctx)
}
func (s *productionService) UpdateVendor(ctx context.Context, id string, cmd VendorCommand) (*VendorResponse, error) {
	return s.operations.UpdateVendor(ctx, id, cmd)
}
func (s *productionService) CreateBatch(ctx context.Context, id, key string, cmd CreateBatchCommand, actor LifecycleActor) (*ProductionBatchResponse, error) {
	return s.operations.CreateBatch(ctx, id, key, cmd, actor)
}
func (s *productionService) StartBatch(ctx context.Context, id, key string, actor LifecycleActor) (*ProductionBatchResponse, error) {
	return s.operations.StartBatch(ctx, id, key, actor)
}
func (s *productionService) CompleteBatch(ctx context.Context, id, key string, cmd CompleteBatchCommand, actor LifecycleActor) (*ProductionBatchResponse, error) {
	return s.operations.CompleteBatch(ctx, id, key, cmd, actor)
}
func (s *productionService) CancelShortage(ctx context.Context, id, key string, cmd CancelShortageCommand, actor LifecycleActor) (*ProductionPlanResponse, error) {
	return s.operations.CancelShortage(ctx, id, key, cmd, actor)
}
func (s *productionService) RevisePlan(ctx context.Context, id, key string, cmd RevisePlanCommand, actor LifecycleActor) (*ProductionPlanResponse, error) {
	return s.operations.RevisePlan(ctx, id, key, cmd, actor)
}
func (s *productionService) FailBatch(ctx context.Context, id, key, reason string, actor LifecycleActor) (*ProductionBatchResponse, error) {
	return s.operations.FailBatch(ctx, id, key, reason, actor)
}
func (s *productionService) ReplaceBatch(ctx context.Context, id, key string, cmd CreateBatchCommand, actor LifecycleActor) (*ProductionBatchResponse, error) {
	return s.operations.ReplaceBatch(ctx, id, key, cmd, actor)
}
func (s *productionService) AdjustBatch(ctx context.Context, id, key string, cmd AdjustBatchCommand, actor LifecycleActor) (*ProductionBatchResponse, error) {
	return s.operations.AdjustBatch(ctx, id, key, cmd, actor)
}
func (s *productionService) CreateSubstitution(ctx context.Context, id, key string, cmd SubstitutionCommand, actor LifecycleActor) (*SubstitutionResponse, error) {
	return s.operations.CreateSubstitution(ctx, id, key, cmd, actor)
}
func (s *productionService) DecideSubstitution(ctx context.Context, id, key string, cmd SubstitutionDecisionCommand, actor LifecycleActor) (*SubstitutionResponse, error) {
	return s.operations.DecideSubstitution(ctx, id, key, cmd, actor)
}
func (s *productionService) ListOrderSubstitutions(ctx context.Context, customerID, orderID string) ([]SubstitutionResponse, error) {
	return s.operations.ListOrderSubstitutions(ctx, customerID, orderID)
}
func (s *productionService) ExpireSubstitutions(ctx context.Context, now time.Time) (int, error) {
	return s.operations.ExpireSubstitutions(ctx, now)
}
func (s *productionService) GetBatch(ctx context.Context, id string) (*ProductionBatchResponse, error) {
	return s.operations.GetBatch(ctx, id)
}
func (s *productionService) ListBatches(ctx context.Context, planID string) ([]ProductionBatchResponse, error) {
	return s.operations.ListBatches(ctx, planID)
}
func (s *productionService) WriteBatchCSV(ctx context.Context, id string, out io.Writer) error {
	return s.operations.WriteBatchCSV(ctx, id, out)
}

type SQLProductionOperations struct{ db *gorm.DB }

func (s *SQLProductionOperations) GetBatch(ctx context.Context, id string) (*ProductionBatchResponse, error) {
	return s.getBatch(ctx, id)
}
func (s *SQLProductionOperations) ListBatches(ctx context.Context, planID string) ([]ProductionBatchResponse, error) {
	var ids []string
	if err := s.db.WithContext(ctx).Model(&productionBatch{}).Where("production_plan_id = ?", planID).Order("created_at,id").Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	result := make([]ProductionBatchResponse, 0, len(ids))
	for _, id := range ids {
		batch, err := s.getBatch(ctx, id)
		if err != nil {
			return nil, err
		}
		result = append(result, *batch)
	}
	return result, nil
}
func (s *SQLProductionOperations) WriteBatchCSV(ctx context.Context, id string, out io.Writer) error {
	batch, err := s.getBatch(ctx, id)
	if err != nil {
		return err
	}
	w := csv.NewWriter(out)
	defer w.Flush()
	if err := w.Write([]string{"batch_number", "production_plan_item_id", "committed_quantity", "accepted_quantity", "rejected_quantity", "surplus_quantity"}); err != nil {
		return err
	}
	for _, item := range batch.Items {
		if err := w.Write([]string{batch.BatchNumber, item.ProductionPlanItemID, fmt.Sprint(item.CommittedQuantity), fmt.Sprint(item.AcceptedQuantity), fmt.Sprint(item.RejectedQuantity), fmt.Sprint(item.SurplusQuantity)}); err != nil {
			return err
		}
	}
	return w.Error()
}

func (s *SQLProductionOperations) CreateSubstitution(ctx context.Context, allocationID, key string, cmd SubstitutionCommand, actor LifecycleActor) (*SubstitutionResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if cmd.Quantity <= 0 || strings.TrimSpace(cmd.ContactEvidence) == "" || strings.TrimSpace(cmd.Reason) == "" || !cmd.Deadline.After(time.Now().UTC()) {
		return nil, ErrInvalidBatchQuantity
	}
	hash := lifecycleHash("create_substitution", fmt.Sprintf("%s:%#v", allocationID, cmd), nil)
	var id string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionSubstitution
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.ProductionAllocationID != allocationID || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			id = prior.ID
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var allocation productionAllocation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&allocation, "id=?", allocationID).Error; err != nil {
			return ErrProductionPlanNotFound
		}
		remaining := allocation.CommittedQuantity - allocation.AcceptedQuantity - allocation.CancelledQuantity
		var promised int
		if err := tx.Model(&productionSubstitution{}).Where("production_allocation_id=? AND decision IN ('pending','wait_replacement')", allocationID).Select("COALESCE(SUM(quantity),0)").Scan(&promised).Error; err != nil {
			return err
		}
		remaining -= promised
		if cmd.Quantity > remaining {
			return ErrInvalidBatchQuantity
		}
		if cmd.ReplacementVariantID != "" {
			var count int64
			if err := tx.Table("product_variants").Where("id=?", cmd.ReplacementVariantID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return ErrInvalidBatchQuantity
			}
		}
		id = uuid.NewString()
		if cmd.PriceAdjustment > 0 {
			return ErrInvalidBatchQuantity
		}
		row := productionSubstitution{ID: id, ProductionAllocationID: allocationID, ReplacementVariantID: optionalString(cmd.ReplacementVariantID), Quantity: cmd.Quantity, PriceAdjustment: cmd.PriceAdjustment, Decision: "pending", ContactEvidence: strings.TrimSpace(cmd.ContactEvidence), Reason: strings.TrimSpace(cmd.Reason), Deadline: cmd.Deadline, IdempotencyKey: key, RequestHash: hash, CreatedAt: time.Now().UTC()}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		var orderID string
		if err := tx.Table("production_allocations pa").Select("oi.order_id").Joins("JOIN order_items oi ON oi.id=pa.order_item_id").Where("pa.id=?", allocationID).Scan(&orderID).Error; err != nil {
			return err
		}
		return tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "ProductionSubstitutionRequested", AggregateType: "order", AggregateID: orderID, Payload: []byte(fmt.Sprintf(`{"order_id":%q,"substitution_id":%q,"deadline":%q}`, orderID, id, cmd.Deadline.Format(time.RFC3339))), OccurredAt: time.Now().UTC()}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.getSubstitution(ctx, id)
}

func (s *SQLProductionOperations) ListOrderSubstitutions(ctx context.Context, customerID, orderID string) ([]SubstitutionResponse, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&struct{ ID string }{}).Table("orders").Where("id = ? AND customer_id = ?", orderID, customerID).Count(&count).Error; err != nil || count == 0 {
		return nil, ErrProductionPlanNotFound
	}
	var result []SubstitutionResponse
	err := s.db.WithContext(ctx).Table("production_substitutions ps").Select("ps.id,ps.production_allocation_id,COALESCE(ps.replacement_variant_id::text,'') replacement_variant_id,ps.decision,ps.contact_evidence,ps.reason,ps.quantity,ps.price_adjustment,ps.deadline,ps.decided_at").Joins("JOIN production_allocations pa ON pa.id=ps.production_allocation_id").Joins("JOIN order_items oi ON oi.id=pa.order_item_id").Where("oi.order_id = ?", orderID).Order("ps.created_at,ps.id").Scan(&result).Error
	return result, err
}

func (s *SQLProductionOperations) DecideSubstitution(ctx context.Context, id, key string, cmd SubstitutionDecisionCommand, actor LifecycleActor) (*SubstitutionResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if cmd.Decision != "accepted" && cmd.Decision != "wait_replacement" && cmd.Decision != "cancelled" {
		return nil, ErrInvalidStatusTransition
	}
	if strings.TrimSpace(cmd.ContactEvidence) == "" || strings.TrimSpace(cmd.Reason) == "" {
		return nil, ErrReasonRequired
	}
	hash := lifecycleHash("decide_substitution", fmt.Sprintf("%s:%#v", id, cmd), nil)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionSubstitutionDecision
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.SubstitutionID != id || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var row productionSubstitution
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, "id=?", id).Error; err != nil {
			return ErrProductionPlanNotFound
		}
		if actor.Type == "customer" {
			var owned int64
			if err := tx.Table("production_substitutions ps").Joins("JOIN production_allocations pa ON pa.id=ps.production_allocation_id").Joins("JOIN order_items oi ON oi.id=pa.order_item_id").Joins("JOIN orders o ON o.id=oi.order_id").Where("ps.id = ? AND o.customer_id = ?", id, actor.ID).Count(&owned).Error; err != nil || owned == 0 {
				return ErrProductionPlanNotFound
			}
		}
		if row.Decision != "pending" && row.Decision != "wait_replacement" {
			return ErrInvalidStatusTransition
		}
		if row.Decision == "wait_replacement" && cmd.Decision == "wait_replacement" {
			return ErrInvalidStatusTransition
		}
		now := time.Now().UTC()
		row.Decision, row.DecidedBy, row.DecidedAt = cmd.Decision, optionalString(actor.ID), &now
		if err := tx.Save(&row).Error; err != nil {
			return err
		}
		if cmd.Decision == "cancelled" {
			_, planID, dropID, err := cancelSubstitutionQuantity(tx, &row, cmd.Reason, key, now)
			if err != nil {
				return err
			}
			if err := advanceReadyOrders(tx, planID, now); err != nil {
				return err
			}
			if err := derivePlanCompletion(tx, planID, dropID, key, actor, now); err != nil {
				return err
			}
		}
		if cmd.Decision == "accepted" {
			if row.ReplacementVariantID == nil {
				return ErrInvalidBatchQuantity
			}
			var allocation productionAllocation
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&allocation, "id=?", row.ProductionAllocationID).Error; err != nil {
				return err
			}
			allocation.AcceptedQuantity += row.Quantity
			if allocation.AcceptedQuantity+allocation.CancelledQuantity > allocation.CommittedQuantity {
				return ErrInvalidBatchQuantity
			}
			if err := tx.Save(&allocation).Error; err != nil {
				return err
			}
			if err := tx.Table("order_items").Where("id=?", allocation.OrderItemID).Update("allocated_quantity", gorm.Expr("allocated_quantity + ?", row.Quantity)).Error; err != nil {
				return err
			}
			var meta struct{ OrderID, PlanID, DropID string }
			if err := tx.Raw(`SELECT oi.order_id,ppi.production_plan_id,pp.drop_id FROM production_allocations pa JOIN order_items oi ON oi.id=pa.order_item_id JOIN production_plan_items ppi ON ppi.id=pa.production_plan_item_id JOIN production_plans pp ON pp.id=ppi.production_plan_id WHERE pa.id=?`, allocation.ID).Scan(&meta).Error; err != nil {
				return err
			}
			if row.PriceAdjustment != 0 {
				delta := row.PriceAdjustment * row.Quantity
				if err := tx.Exec(`UPDATE orders SET substitution_adjustment=substitution_adjustment+?,updated_at=? WHERE id=?`, delta, now, meta.OrderID).Error; err != nil {
					return err
				}
				if err := recalculateCancelledPreorder(tx, meta.OrderID, cmd.Reason, key+":price-adjustment", now); err != nil {
					return err
				}
			}
			if err := advanceReadyOrders(tx, meta.PlanID, now); err != nil {
				return err
			}
			if err := derivePlanCompletion(tx, meta.PlanID, meta.DropID, key, actor, now); err != nil {
				return err
			}
		}
		if err := tx.Create(&productionSubstitutionDecision{ID: uuid.NewString(), SubstitutionID: id, Decision: cmd.Decision, ContactEvidence: strings.TrimSpace(cmd.ContactEvidence), Reason: strings.TrimSpace(cmd.Reason), ActorType: actor.Type, ActorID: optionalString(actor.ID), IdempotencyKey: key, RequestHash: hash, CreatedAt: now}).Error; err != nil {
			return err
		}
		var orderID string
		if err := tx.Table("production_allocations pa").Select("oi.order_id").Joins("JOIN order_items oi ON oi.id=pa.order_item_id").Where("pa.id=?", row.ProductionAllocationID).Scan(&orderID).Error; err != nil {
			return err
		}
		return tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "ProductionSubstitutionDecided", AggregateType: "order", AggregateID: orderID, Payload: []byte(fmt.Sprintf(`{"order_id":%q,"substitution_id":%q,"decision":%q}`, orderID, id, cmd.Decision)), OccurredAt: now}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.getSubstitution(ctx, id)
}

func (s *SQLProductionOperations) ExpireSubstitutions(ctx context.Context, now time.Time) (int, error) {
	count := 0
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []productionSubstitution
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).Where("decision IN ('pending','wait_replacement') AND deadline<=?", now).Find(&rows).Error; err != nil {
			return err
		}
		for i := range rows {
			rows[i].Decision = "expired"
			rows[i].DecidedAt = &now
			if err := tx.Save(&rows[i]).Error; err != nil {
				return err
			}
			orderID, planID, dropID, err := cancelSubstitutionQuantity(tx, &rows[i], "substitution response deadline expired", "expire-substitution:"+rows[i].ID, now)
			if err != nil {
				return err
			}
			if err := advanceReadyOrders(tx, planID, now); err != nil {
				return err
			}
			if err := derivePlanCompletion(tx, planID, dropID, "expire-substitution:"+rows[i].ID, LifecycleActor{Type: "system"}, now); err != nil {
				return err
			}
			if err := tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "ProductionSubstitutionDecided", AggregateType: "order", AggregateID: orderID, Payload: []byte(fmt.Sprintf(`{"order_id":%q,"substitution_id":%q,"decision":"expired"}`, orderID, rows[i].ID)), OccurredAt: now}).Error; err != nil {
				return err
			}
			count++
		}
		return nil
	})
	return count, err
}

func cancelSubstitutionQuantity(tx *gorm.DB, row *productionSubstitution, reason, key string, now time.Time) (string, string, string, error) {
	var allocation productionAllocation
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&allocation, "id=?", row.ProductionAllocationID).Error; err != nil {
		return "", "", "", err
	}
	allocation.CancelledQuantity += row.Quantity
	if allocation.AcceptedQuantity+allocation.CancelledQuantity > allocation.CommittedQuantity {
		return "", "", "", ErrInvalidBatchQuantity
	}
	if err := tx.Save(&allocation).Error; err != nil {
		return "", "", "", err
	}
	var meta struct {
		OrderID, PlanID, DropID string
		CancelledQuantity       int
	}
	if err := tx.Raw(`SELECT oi.order_id,oi.cancelled_quantity,ppi.production_plan_id,pp.drop_id FROM production_allocations pa JOIN order_items oi ON oi.id=pa.order_item_id JOIN production_plan_items ppi ON ppi.id=pa.production_plan_item_id JOIN production_plans pp ON pp.id=ppi.production_plan_id WHERE pa.id=?`, allocation.ID).Scan(&meta).Error; err != nil {
		return "", "", "", err
	}
	if err := tx.Table("order_items").Where("id=?", allocation.OrderItemID).Update("cancelled_quantity", meta.CancelledQuantity+row.Quantity).Error; err != nil {
		return "", "", "", err
	}
	if err := tx.Create(&preorderLineCancellation{ID: uuid.NewString(), OrderItemID: allocation.OrderItemID, Quantity: row.Quantity, Reason: reason, ActorType: "system", IdempotencyKey: key + ":line", CreatedAt: now}).Error; err != nil {
		return "", "", "", err
	}
	if err := recalculateCancelledPreorder(tx, meta.OrderID, reason, key, now); err != nil {
		return "", "", "", err
	}
	return meta.OrderID, meta.PlanID, meta.DropID, nil
}
func (s *SQLProductionOperations) getSubstitution(ctx context.Context, id string) (*SubstitutionResponse, error) {
	var row productionSubstitution
	if err := s.db.WithContext(ctx).First(&row, "id=?", id).Error; err != nil {
		return nil, ErrProductionPlanNotFound
	}
	return &SubstitutionResponse{ID: row.ID, ProductionAllocationID: row.ProductionAllocationID, ReplacementVariantID: valueOrEmptyString(row.ReplacementVariantID), Quantity: row.Quantity, PriceAdjustment: row.PriceAdjustment, Decision: row.Decision, ContactEvidence: row.ContactEvidence, Reason: row.Reason, Deadline: row.Deadline, DecidedAt: row.DecidedAt}, nil
}

func (s *SQLProductionOperations) RevisePlan(ctx context.Context, id, key string, cmd RevisePlanCommand, actor LifecycleActor) (*ProductionPlanResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if strings.TrimSpace(cmd.Reason) == "" {
		return nil, ErrReasonRequired
	}
	hash := lifecycleHash("revise_plan", fmt.Sprintf("%s:%#v", id, cmd), nil)
	var revisedID string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionPlan
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			revisedID = prior.ID
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var old productionPlan
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&old, "id=? AND status='active'", id).Error; err != nil {
			return ErrProductionPlanNotFound
		}
		var batches int64
		if err := tx.Model(&productionBatch{}).Where("production_plan_id=?", id).Count(&batches).Error; err != nil {
			return err
		}
		if batches > 0 {
			return ErrProductionAlreadyStarted
		}
		var oldItems []productionPlanItem
		if err := tx.Where("production_plan_id=?", id).Order("id").Find(&oldItems).Error; err != nil {
			return err
		}
		requested := map[string]int{}
		for _, item := range cmd.Items {
			if item.Quantity <= 0 || requested[item.ProductionPlanItemID] != 0 {
				return ErrInvalidBatchQuantity
			}
			requested[item.ProductionPlanItemID] = item.Quantity
		}
		if len(requested) > 0 && len(requested) != len(oldItems) {
			return ErrInvalidBatchQuantity
		}
		now := time.Now().UTC()
		revisedID = uuid.NewString()
		plan := productionPlan{ID: revisedID, DropID: old.DropID, TermVersionID: old.TermVersionID, Version: old.Version + 1, Status: "active", Reason: strings.TrimSpace(cmd.Reason), ActorID: optionalString(actor.ID), IdempotencyKey: key, RequestHash: hash, CreatedAt: now}
		old.Status = "superseded"
		if err := tx.Save(&old).Error; err != nil {
			return err
		}
		if err := tx.Create(&plan).Error; err != nil {
			return err
		}
		for _, oldItem := range oldItems {
			quantity := oldItem.Quantity
			if len(requested) > 0 {
				quantity = requested[oldItem.ID]
			}
			var allocations []productionAllocation
			if err := tx.Where("production_plan_item_id=?", oldItem.ID).Find(&allocations).Error; err != nil {
				return err
			}
			committed := 0
			for _, allocation := range allocations {
				committed += allocation.CommittedQuantity
			}
			if quantity != committed {
				return ErrInvalidBatchQuantity
			}
			newItemID := uuid.NewString()
			oldItem.ID, oldItem.ProductionPlanID, oldItem.Quantity = newItemID, revisedID, quantity
			if err := tx.Create(&oldItem).Error; err != nil {
				return err
			}
			for _, allocation := range allocations {
				allocation.ID, allocation.ProductionPlanItemID = uuid.NewString(), newItemID
				if err := tx.Create(&allocation).Error; err != nil {
					return err
				}
			}
		}
		return tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "ProductionPlanRevised", AggregateType: "production_plan", AggregateID: revisedID, Payload: []byte(fmt.Sprintf(`{"drop_id":%q,"supersedes":%q}`, old.DropID, old.ID)), OccurredAt: now}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.GetPlan(ctx, revisedID)
}

func (s *SQLProductionOperations) FailBatch(ctx context.Context, id, key, reason string, actor LifecycleActor) (*ProductionBatchResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if strings.TrimSpace(reason) == "" {
		return nil, ErrReasonRequired
	}
	hash := lifecycleHash("fail_batch", id+":"+reason, nil)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionBatchCommand
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.ProductionBatchID != id || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var batch productionBatch
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&batch, "id=?", id).Error; err != nil {
			return ErrProductionPlanNotFound
		}
		if batch.Status != "draft" && batch.Status != "started" {
			return ErrInvalidStatusTransition
		}
		now := time.Now().UTC()
		batch.Status, batch.Reason = "failed", strings.TrimSpace(reason)
		if err := tx.Save(&batch).Error; err != nil {
			return err
		}
		if err := tx.Create(&productionBatchCommand{ID: uuid.NewString(), ProductionBatchID: id, Operation: "fail", IdempotencyKey: key, RequestHash: hash, CreatedAt: now}).Error; err != nil {
			return err
		}
		return tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "ProductionBatchFailed", AggregateType: "production_batch", AggregateID: id, Payload: []byte(fmt.Sprintf(`{"drop_id":%q,"reason":%q}`, batch.DropID, reason)), OccurredAt: now}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.getBatch(ctx, id)
}

func (s *SQLProductionOperations) ReplaceBatch(ctx context.Context, failedID, key string, cmd CreateBatchCommand, actor LifecycleActor) (*ProductionBatchResponse, error) {
	var batch productionBatch
	if err := s.db.WithContext(ctx).First(&batch, "id=? AND status='failed'", failedID).Error; err != nil {
		return nil, ErrInvalidStatusTransition
	}
	cmd.ReplacesBatchID = failedID
	result, err := s.CreateBatch(ctx, batch.ProductionPlanID, key, cmd, actor)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *SQLProductionOperations) AdjustBatch(ctx context.Context, id, key string, cmd AdjustBatchCommand, actor LifecycleActor) (*ProductionBatchResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if strings.TrimSpace(cmd.Reason) == "" || len(cmd.Items) == 0 {
		return nil, ErrReasonRequired
	}
	hash := lifecycleHash("adjust_batch", fmt.Sprintf("%s:%#v", id, cmd), nil)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionBatchCommand
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.ProductionBatchID != id || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var batch productionBatch
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&batch, "id=? AND status='draft'", id).Error; err != nil {
			return ErrInvalidStatusTransition
		}
		seen := map[string]bool{}
		for _, requested := range cmd.Items {
			if requested.Quantity <= 0 || seen[requested.ProductionPlanItemID] {
				return ErrInvalidBatchQuantity
			}
			seen[requested.ProductionPlanItemID] = true
			var item productionPlanItem
			if err := tx.First(&item, "id=? AND production_plan_id=?", requested.ProductionPlanItemID, batch.ProductionPlanID).Error; err != nil {
				return ErrInvalidBatchQuantity
			}
			var other int
			if err := tx.Raw(`SELECT COALESCE(SUM(CASE WHEN pb.status='completed' THEN pbi.accepted_quantity WHEN pb.status IN ('draft','started') THEN pbi.committed_quantity ELSE 0 END),0) FROM production_batch_items pbi JOIN production_batches pb ON pb.id=pbi.production_batch_id WHERE pbi.production_plan_item_id=? AND pb.id<>?`, item.ID, id).Scan(&other).Error; err != nil {
				return err
			}
			if other+requested.Quantity > item.Quantity {
				return ErrInvalidBatchQuantity
			}
		}
		if err := tx.Where("production_batch_id=?", id).Delete(&productionBatchItem{}).Error; err != nil {
			return err
		}
		for _, requested := range cmd.Items {
			if err := tx.Create(&productionBatchItem{ID: uuid.NewString(), ProductionBatchID: id, ProductionPlanItemID: requested.ProductionPlanItemID, CommittedQuantity: requested.Quantity}).Error; err != nil {
				return err
			}
		}
		now := time.Now().UTC()
		batch.Reason = strings.TrimSpace(cmd.Reason)
		if err := tx.Save(&batch).Error; err != nil {
			return err
		}
		return tx.Create(&productionBatchCommand{ID: uuid.NewString(), ProductionBatchID: id, Operation: "adjust", IdempotencyKey: key, RequestHash: hash, CreatedAt: now}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.getBatch(ctx, id)
}

func evaluateProductionMinimum(confirmed, minimum int, override bool) (string, bool) {
	if confirmed >= minimum {
		return MinimumDecisionMet, true
	}
	if override {
		return MinimumDecisionApprovedBelowMinimum, true
	}
	return MinimumDecisionBelowMinimum, false
}

func (s *SQLProductionOperations) Reconciliation(ctx context.Context, dropID string) (*ReconciliationResponse, error) {
	var drop Drop
	if err := s.db.WithContext(ctx).First(&drop, "id = ?", dropID).Error; err != nil {
		return nil, ErrDropNotFound
	}
	if drop.Status != DropStatusClosed {
		return nil, ErrInvalidStatusTransition
	}
	result := &ReconciliationResponse{DropID: dropID}
	if err := s.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(oi.quantity-oi.cancelled_quantity),0) FROM order_items oi JOIN orders o ON o.id=oi.order_id WHERE oi.drop_id=? AND o.order_type='preorder'`, dropID).Scan(&result.SubmittedQuantity).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(oi.quantity-oi.cancelled_quantity),0) FROM order_items oi JOIN orders o ON o.id=oi.order_id WHERE oi.drop_id=? AND o.order_type='preorder' AND o.order_status='confirmed'`, dropID).Scan(&result.ConfirmedQuantity).Error; err != nil {
		return nil, err
	}
	if drop.ClosesAt != nil {
		if err := s.db.WithContext(ctx).Table("payment_attempts pa").Joins("JOIN orders o ON o.id=pa.order_id").Where("o.id IN (SELECT order_id FROM order_items WHERE drop_id=?) AND pa.created_at <= ? AND pa.status IN ('submitted','amount_mismatch')", dropID, *drop.ClosesAt).Count(&result.UnresolvedPaymentAttempts).Error; err != nil {
			return nil, err
		}
	}
	now := time.Now().UTC()
	if err := s.db.WithContext(ctx).Table("payment_attempts pa").Where("pa.order_id IN (SELECT order_id FROM order_items WHERE drop_id=?) AND pa.status='rejected' AND pa.correction_deadline>?", dropID, now).Count(&result.OpenCorrectionWindows).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Table("preorder_cancellation_requests").Where("order_id IN (SELECT order_id FROM order_items WHERE drop_id=?) AND status='pending'", dropID).Count(&result.PendingCancellations).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT dtp.product_id, dtp.product_name_snapshot product_name, dtp.production_minimum,
		COALESCE(SUM(CASE WHEN o.order_status='confirmed' THEN oi.quantity-oi.cancelled_quantity ELSE 0 END),0) confirmed_quantity
		FROM drop_term_versions dtv JOIN drop_term_products dtp ON dtp.term_version_id=dtv.id
		LEFT JOIN drop_term_variants dtvar ON dtvar.term_product_id=dtp.id
		LEFT JOIN order_items oi ON oi.drop_term_variant_id=dtvar.id
		LEFT JOIN orders o ON o.id=oi.order_id
		WHERE dtv.drop_id=? AND dtv.version=? GROUP BY dtp.product_id,dtp.product_name_snapshot,dtp.production_minimum ORDER BY dtp.product_id`, dropID, drop.ActiveTermsVersion).Scan(&result.Products).Error; err != nil {
		return nil, err
	}
	result.CanFinalize = result.UnresolvedPaymentAttempts == 0 && result.OpenCorrectionWindows == 0 && result.PendingCancellations == 0
	for i := range result.Products {
		result.Products[i].Decision, _ = evaluateProductionMinimum(result.Products[i].ConfirmedQuantity, result.Products[i].ProductionMinimum, false)
	}
	return result, nil
}

func (s *SQLProductionOperations) Finalize(ctx context.Context, dropID, key string, cmd FinalizeCommand, actor LifecycleActor) (*ProductionPlanResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	overrides := map[string]bool{}
	for _, id := range cmd.ApproveBelowMinimumProductIDs {
		overrides[id] = true
	}
	hash := lifecycleHash("finalize", fmt.Sprintf("%#v", cmd), nil)
	var planID string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionPlan
		if err := tx.Where("idempotency_key = ?", key).First(&prior).Error; err == nil {
			if prior.DropID != dropID || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			planID = prior.ID
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var drop Drop
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&drop, "id = ?", dropID).Error; err != nil {
			return ErrDropNotFound
		}
		if drop.Status != DropStatusClosed {
			return ErrInvalidStatusTransition
		}
		if drop.LegacyLifecycle {
			return ErrLegacyLifecycle
		}
		var unresolved int64
		if drop.ClosesAt != nil {
			if err := tx.Table("payment_attempts pa").Joins("JOIN orders o ON o.id=pa.order_id").Where("o.id IN (SELECT order_id FROM order_items WHERE drop_id=?) AND pa.created_at <= ? AND pa.status IN ('submitted','amount_mismatch')", dropID, *drop.ClosesAt).Count(&unresolved).Error; err != nil {
				return err
			}
		}
		if unresolved > 0 {
			return ErrFinalizationBlocked
		}
		var blockers int64
		if err := tx.Table("payment_attempts").Where("order_id IN (SELECT order_id FROM order_items WHERE drop_id=?) AND status='rejected' AND correction_deadline>?", dropID, time.Now().UTC()).Count(&blockers).Error; err != nil {
			return err
		}
		if blockers > 0 {
			return ErrFinalizationBlocked
		}
		if err := tx.Table("preorder_cancellation_requests").Where("order_id IN (SELECT order_id FROM order_items WHERE drop_id=?) AND status='pending'", dropID).Count(&blockers).Error; err != nil {
			return err
		}
		if blockers > 0 {
			return ErrFinalizationBlocked
		}
		var term dropTermVersion
		if err := tx.Where("drop_id=? AND version=?", dropID, drop.ActiveTermsVersion).First(&term).Error; err != nil {
			return err
		}
		var productRows []ReconciliationProduct
		if err := tx.Raw(`SELECT dtp.product_id,dtp.product_name_snapshot product_name,dtp.production_minimum,COALESCE(SUM(CASE WHEN o.order_status='confirmed' THEN oi.quantity-oi.cancelled_quantity ELSE 0 END),0) confirmed_quantity FROM drop_term_products dtp LEFT JOIN drop_term_variants dtv ON dtv.term_product_id=dtp.id LEFT JOIN order_items oi ON oi.drop_term_variant_id=dtv.id LEFT JOIN orders o ON o.id=oi.order_id WHERE dtp.term_version_id=? GROUP BY dtp.product_id,dtp.product_name_snapshot,dtp.production_minimum`, term.ID).Scan(&productRows).Error; err != nil {
			return err
		}
		eligibleProducts := map[string]string{}
		for _, p := range productRows {
			decision, eligible := evaluateProductionMinimum(p.ConfirmedQuantity, p.ProductionMinimum, overrides[p.ProductID])
			if !eligible {
				continue
			}
			if decision == MinimumDecisionApprovedBelowMinimum && strings.TrimSpace(cmd.Reason) == "" {
				return ErrReasonRequired
			}
			eligibleProducts[p.ProductID] = decision
		}
		now := time.Now().UTC()
		if err := expirePendingPreorders(tx, dropID, key, now); err != nil {
			return err
		}
		planID = uuid.NewString()
		plan := productionPlan{ID: planID, DropID: dropID, TermVersionID: term.ID, Version: 1, Status: "active", Reason: strings.TrimSpace(cmd.Reason), ActorID: optionalString(actor.ID), IdempotencyKey: key, RequestHash: hash, CreatedAt: now}
		if err := tx.Create(&plan).Error; err != nil {
			return err
		}
		var termVariants []struct {
			ID, VariantID, SKU, ProductID  string
			PreorderPrice, RequiredAdvance int
		}
		if err := tx.Raw(`SELECT dtv.id,dtv.variant_id,dtv.sku_snapshot sku,dtp.product_id,dtv.preorder_price,dtv.required_advance FROM drop_term_variants dtv JOIN drop_term_products dtp ON dtp.id=dtv.term_product_id WHERE dtp.term_version_id=? ORDER BY dtv.id`, term.ID).Scan(&termVariants).Error; err != nil {
			return err
		}
		for _, variant := range termVariants {
			decision, eligible := eligibleProducts[variant.ProductID]
			if !eligible {
				if err := cancelTermVariantLines(tx, variant.ID, "production_minimum_not_met", key, now); err != nil {
					return err
				}
				continue
			}
			var lines []allocationSource
			if err := tx.Raw(`SELECT oi.id order_item_id,oi.quantity-oi.cancelled_quantity quantity,o.confirmed_at priority_at FROM order_items oi JOIN orders o ON o.id=oi.order_id WHERE oi.drop_term_variant_id=? AND o.order_status='confirmed' AND oi.quantity>oi.cancelled_quantity ORDER BY o.confirmed_at,oi.id`, variant.ID).Scan(&lines).Error; err != nil {
				return err
			}
			qty := 0
			for _, line := range lines {
				qty += line.Quantity
			}
			itemID := uuid.NewString()
			if err := tx.Create(&productionPlanItem{ID: itemID, ProductionPlanID: planID, DropTermVariantID: variant.ID, Quantity: qty, MinimumDecision: decision, SourcePrice: variant.PreorderPrice, SourceRequiredAdvance: variant.RequiredAdvance}).Error; err != nil {
				return err
			}
			for _, line := range lines {
				if err := tx.Create(&productionAllocation{ID: uuid.NewString(), ProductionPlanItemID: itemID, OrderItemID: line.OrderItemID, CommittedQuantity: line.Quantity, PriorityAt: line.PriorityAt}).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Exec(`UPDATE orders SET order_status='production_pending',updated_at=? WHERE order_status='confirmed' AND EXISTS (SELECT 1 FROM order_items oi JOIN production_allocations pa ON pa.order_item_id=oi.id JOIN production_plan_items ppi ON ppi.id=pa.production_plan_item_id WHERE oi.order_id=orders.id AND ppi.production_plan_id=?)`, now, planID).Error; err != nil {
			return err
		}
		drop.Status, drop.FinalizedAt = DropStatusProductionPending, &now
		if err := tx.Save(&drop).Error; err != nil {
			return err
		}
		return recordDropProductionEvent(tx, dropID, DropStatusClosed, DropStatusProductionPending, cmd.Reason, key, actor, "DropFinalized", now)
	})
	if err != nil {
		return nil, err
	}
	return s.GetPlan(ctx, planID)
}

func cancelTermVariantLines(tx *gorm.DB, termVariantID, reason, key string, now time.Time) error {
	var lines []struct {
		ID, OrderID                 string
		Quantity, CancelledQuantity int
	}
	if err := tx.Raw(`SELECT oi.id,oi.order_id,oi.quantity,oi.cancelled_quantity FROM order_items oi JOIN orders o ON o.id=oi.order_id WHERE oi.drop_term_variant_id=? AND o.order_status IN ('pending_confirmation','confirmed','production_pending','in_production')`, termVariantID).Scan(&lines).Error; err != nil {
		return err
	}
	for _, line := range lines {
		remaining := line.Quantity - line.CancelledQuantity
		if remaining <= 0 {
			continue
		}
		if err := tx.Create(&preorderLineCancellation{ID: uuid.NewString(), OrderItemID: line.ID, Quantity: remaining, Reason: reason, ActorType: "system", IdempotencyKey: key + ":cancel:" + line.ID, CreatedAt: now}).Error; err != nil {
			return err
		}
		if err := tx.Model(&struct{ ID string }{}).Table("order_items").Where("id=?", line.ID).Update("cancelled_quantity", line.Quantity).Error; err != nil {
			return err
		}
	}
	orderIDs := map[string]bool{}
	for _, line := range lines {
		orderIDs[line.OrderID] = true
	}
	for orderID := range orderIDs {
		if err := recalculateCancelledPreorder(tx, orderID, reason, key, now); err != nil {
			return err
		}
	}
	return nil
}

func expirePendingPreorders(tx *gorm.DB, dropID, key string, now time.Time) error {
	var ids []string
	if err := tx.Raw(`SELECT DISTINCT o.id FROM orders o JOIN order_items oi ON oi.order_id=o.id WHERE oi.drop_id=? AND o.order_status='pending_confirmation'`, dropID).Scan(&ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := tx.Table("order_items").Where("order_id=?", id).Update("cancelled_quantity", gorm.Expr("quantity")).Error; err != nil {
			return err
		}
		if err := recalculateCancelledPreorder(tx, id, "drop_finalization_unpaid", key, now); err != nil {
			return err
		}
	}
	return nil
}

func recalculateCancelledPreorder(tx *gorm.DB, orderID, reason, key string, now time.Time) error {
	var order struct {
		ID                                                                                              string
		OrderStatus                                                                                     string
		DeliveryCharge, Discount, CouponDiscount, CouponShippingDiscount, SubstitutionAdjustment, Total int
	}
	if err := tx.Table("orders").First(&order, "id=?", orderID).Error; err != nil {
		return err
	}
	var subtotal int
	if err := tx.Raw(`SELECT COALESCE(SUM(unit_price*(quantity-cancelled_quantity)),0) FROM order_items WHERE order_id=?`, orderID).Scan(&subtotal).Error; err != nil {
		return err
	}
	delivery := order.DeliveryCharge
	status := order.OrderStatus
	if subtotal == 0 {
		delivery = 0
		status = "cancelled"
	}
	discount := order.Discount + order.CouponDiscount
	if discount > subtotal {
		discount = subtotal
	}
	raw := subtotal + delivery - order.CouponShippingDiscount - discount + order.SubstitutionAdjustment
	if raw < 0 {
		raw = 0
	}
	total := ((raw + 50) / 100) * 100
	var paid, refunded int
	if err := tx.Raw(`SELECT COALESCE(SUM(amount),0) FROM payments WHERE order_id=? AND kind='payment' AND status IN ('verified','completed')`, orderID).Scan(&paid).Error; err != nil {
		return err
	}
	if err := tx.Raw(`SELECT COALESCE(SUM(amount),0) FROM payments WHERE order_id=? AND kind='refund' AND status='completed'`, orderID).Scan(&refunded).Error; err != nil {
		return err
	}
	net := paid - refunded
	due := total - net
	if due < 0 {
		due = 0
	}
	updates := map[string]any{"subtotal": subtotal, "delivery_charge": delivery, "rounding_adjustment": total - raw, "total": total, "amount_due": due, "order_status": status, "updated_at": now}
	if status == "cancelled" {
		updates["cancelled_at"] = now
	}
	if err := tx.Table("orders").Where("id=?", orderID).Updates(updates).Error; err != nil {
		return err
	}
	obligation := net - total
	if obligation > 0 {
		if err := tx.Exec(`INSERT INTO refund_obligations(id,order_id,source_type,source_id,amount,status,reason) VALUES(?,?,'drop_finalization',?::uuid,?,'due',?) ON CONFLICT(source_type,source_id) DO UPDATE SET amount=GREATEST(EXCLUDED.amount,refund_obligations.settled_amount),status=CASE WHEN refund_obligations.settled_amount>=EXCLUDED.amount THEN 'settled' WHEN refund_obligations.settled_amount=0 THEN 'due' ELSE 'partially_settled' END,reason=EXCLUDED.reason,updated_at=now()`, uuid.NewString(), orderID, orderID, obligation, reason).Error; err != nil {
			return err
		}
		if err := tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "RefundObligationCreated", AggregateType: "order", AggregateID: orderID, Payload: []byte(fmt.Sprintf(`{"order_id":%q}`, orderID)), OccurredAt: now}).Error; err != nil {
			return err
		}
	}
	actor := documents.Actor{Type: "system"}
	if status == "cancelled" {
		if err := tx.Where("order_id=?", orderID).Delete(&ordersCouponRedemption{}).Error; err != nil {
			return err
		}
		return documents.NewService(tx).HandleCancellation(context.Background(), orderID, reason, key+":documents:"+orderID, actor)
	}
	if order.Total > total {
		_, err := documents.NewService(tx).CreditInvoice(context.Background(), orderID, order.Total-total, reason, key+":credit:"+orderID, actor)
		return err
	}
	return nil
}

func (s *SQLProductionOperations) GetPlan(ctx context.Context, id string) (*ProductionPlanResponse, error) {
	var plan productionPlan
	if err := s.db.WithContext(ctx).First(&plan, "id=?", id).Error; err != nil {
		return nil, ErrProductionPlanNotFound
	}
	result := &ProductionPlanResponse{ID: plan.ID, DropID: plan.DropID, Version: plan.Version, Status: plan.Status, CreatedAt: plan.CreatedAt}
	if err := s.db.WithContext(ctx).Raw(`SELECT ppi.id,ppi.drop_term_variant_id,dtv.variant_id,dtv.sku_snapshot sku,ppi.quantity,ppi.minimum_decision,GREATEST(0,ppi.quantity-COALESCE((SELECT SUM(pbi.accepted_quantity) FROM production_batch_items pbi JOIN production_batches pb ON pb.id=pbi.production_batch_id WHERE pbi.production_plan_item_id=ppi.id AND pb.status='completed'),0)) outstanding_quantity FROM production_plan_items ppi JOIN drop_term_variants dtv ON dtv.id=ppi.drop_term_variant_id WHERE ppi.production_plan_id=? ORDER BY dtv.sku_snapshot`, id).Scan(&result.Items).Error; err != nil {
		return nil, err
	}
	for i := range result.Items {
		if err := s.db.WithContext(ctx).Table("production_shortages").Where("production_plan_item_id=?", result.Items[i].ID).Order("created_at,id").Find(&result.Items[i].Shortages).Error; err != nil {
			return nil, err
		}
		if err := s.db.WithContext(ctx).Table("production_allocations").Where("production_plan_item_id=?", result.Items[i].ID).Order("priority_at,id").Find(&result.Items[i].Allocations).Error; err != nil {
			return nil, err
		}
		for allocationIndex := range result.Items[i].Allocations {
			if err := s.db.WithContext(ctx).Table("production_substitutions").Where("production_allocation_id=?", result.Items[i].Allocations[allocationIndex].ID).Order("created_at,id").Find(&result.Items[i].Allocations[allocationIndex].Substitutions).Error; err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

func (s *SQLProductionOperations) GetActivePlan(ctx context.Context, dropID string) (*ProductionPlanResponse, error) {
	var id string
	if err := s.db.WithContext(ctx).Model(&productionPlan{}).Where("drop_id = ? AND status = 'active'", dropID).Pluck("id", &id).Error; err != nil || id == "" {
		return nil, ErrProductionPlanNotFound
	}
	return s.GetPlan(ctx, id)
}

func (s *SQLProductionOperations) WritePlanCSV(ctx context.Context, id string, out io.Writer) error {
	plan, err := s.GetPlan(ctx, id)
	if err != nil {
		return err
	}
	writer := csv.NewWriter(out)
	defer writer.Flush()
	if err = writer.Write([]string{"sku", "variant_id", "quantity", "minimum_decision"}); err != nil {
		return err
	}
	for _, item := range plan.Items {
		if err = writer.Write([]string{item.SKU, item.VariantID, fmt.Sprint(item.Quantity), item.MinimumDecision}); err != nil {
			return err
		}
	}
	return writer.Error()
}

func (s *SQLProductionOperations) CreateVendor(ctx context.Context, cmd VendorCommand) (*VendorResponse, error) {
	cmd.Code = strings.ToUpper(strings.TrimSpace(cmd.Code))
	cmd.Name = strings.TrimSpace(cmd.Name)
	if cmd.Code == "" || cmd.Name == "" {
		return nil, ErrInvalidBatchQuantity
	}
	row := vendor{ID: uuid.NewString(), Code: cmd.Code, Name: cmd.Name, ContactName: strings.TrimSpace(cmd.ContactName), Phone: strings.TrimSpace(cmd.Phone), Email: strings.TrimSpace(cmd.Email), Notes: strings.TrimSpace(cmd.Notes), Active: cmd.Active}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return nil, err
	}
	result := toVendorResponse(row)
	return &result, nil
}
func (s *SQLProductionOperations) ListVendors(ctx context.Context) ([]VendorResponse, error) {
	var rows []vendor
	if err := s.db.WithContext(ctx).Order("name").Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]VendorResponse, len(rows))
	for i := range rows {
		result[i] = toVendorResponse(rows[i])
	}
	return result, nil
}

func (s *SQLProductionOperations) UpdateVendor(ctx context.Context, id string, cmd VendorCommand) (*VendorResponse, error) {
	cmd.Code = strings.ToUpper(strings.TrimSpace(cmd.Code))
	cmd.Name = strings.TrimSpace(cmd.Name)
	if cmd.Code == "" || cmd.Name == "" {
		return nil, ErrInvalidBatchQuantity
	}
	var row vendor
	if err := s.db.WithContext(ctx).First(&row, "id = ?", id).Error; err != nil {
		return nil, ErrVendorNotFound
	}
	row.Code, row.Name, row.ContactName, row.Phone = cmd.Code, cmd.Name, strings.TrimSpace(cmd.ContactName), strings.TrimSpace(cmd.Phone)
	row.Email, row.Notes, row.Active = strings.TrimSpace(cmd.Email), strings.TrimSpace(cmd.Notes), cmd.Active
	if err := s.db.WithContext(ctx).Save(&row).Error; err != nil {
		return nil, err
	}
	result := toVendorResponse(row)
	return &result, nil
}

func (s *SQLProductionOperations) CreateBatch(ctx context.Context, planID, key string, cmd CreateBatchCommand, actor LifecycleActor) (*ProductionBatchResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if len(cmd.Items) == 0 {
		return nil, ErrInvalidBatchQuantity
	}
	hash := lifecycleHash("create_batch", fmt.Sprintf("%s:%#v", planID, cmd), nil)
	var batchID string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionBatchCommand
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.Operation != "create" || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			batchID = prior.ProductionBatchID
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var plan productionPlan
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&plan, "id=? AND status='active'", planID).Error; err != nil {
			return ErrProductionPlanNotFound
		}
		var v vendor
		if err := tx.First(&v, "id=? AND active=true", cmd.VendorID).Error; err != nil {
			return ErrVendorNotFound
		}
		batchID = uuid.NewString()
		number := "PB-" + strings.ToUpper(strings.ReplaceAll(batchID[:8], "-", ""))
		batch := productionBatch{ID: batchID, BatchNumber: number, DropID: plan.DropID, ProductionPlanID: plan.ID, VendorID: v.ID, ReplacesBatchID: optionalString(cmd.ReplacesBatchID), Status: "draft"}
		if err := tx.Create(&batch).Error; err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, requested := range cmd.Items {
			if requested.Quantity <= 0 || seen[requested.ProductionPlanItemID] {
				return ErrInvalidBatchQuantity
			}
			seen[requested.ProductionPlanItemID] = true
			var item productionPlanItem
			if err := tx.First(&item, "id=? AND production_plan_id=?", requested.ProductionPlanItemID, plan.ID).Error; err != nil {
				return ErrInvalidBatchQuantity
			}
			var committed int
			if err := tx.Raw(`SELECT COALESCE(SUM(CASE WHEN pb.status='completed' THEN pbi.accepted_quantity WHEN pb.status IN ('draft','started') THEN pbi.committed_quantity ELSE 0 END),0) FROM production_batch_items pbi JOIN production_batches pb ON pb.id=pbi.production_batch_id WHERE pbi.production_plan_item_id=?`, item.ID).Scan(&committed).Error; err != nil {
				return err
			}
			if committed+requested.Quantity > item.Quantity {
				return ErrInvalidBatchQuantity
			}
			if err := tx.Create(&productionBatchItem{ID: uuid.NewString(), ProductionBatchID: batchID, ProductionPlanItemID: item.ID, CommittedQuantity: requested.Quantity}).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(&productionBatchCommand{ID: uuid.NewString(), ProductionBatchID: batchID, Operation: "create", IdempotencyKey: key, RequestHash: hash, CreatedAt: time.Now().UTC()}).Error; err != nil {
			return err
		}
		return tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "ProductionBatchCreated", AggregateType: "production_batch", AggregateID: batchID, Payload: []byte(fmt.Sprintf(`{"drop_id":%q}`, plan.DropID)), OccurredAt: time.Now().UTC()}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.getBatch(ctx, batchID)
}

func (s *SQLProductionOperations) StartBatch(ctx context.Context, id, key string, actor LifecycleActor) (*ProductionBatchResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	hash := lifecycleHash("start_batch", id, nil)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionBatchCommand
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.ProductionBatchID != id || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var batch productionBatch
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&batch, "id=?", id).Error; err != nil {
			return ErrProductionPlanNotFound
		}
		if batch.Status != "draft" {
			return ErrProductionAlreadyStarted
		}
		now := time.Now().UTC()
		batch.Status = "started"
		batch.StartedAt = &now
		if err := tx.Save(&batch).Error; err != nil {
			return err
		}
		if err := tx.Model(&Drop{}).Where("id=? AND status='production_pending'", batch.DropID).Updates(map[string]any{"status": DropStatusInProduction, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE orders SET order_status='in_production',updated_at=? WHERE order_status='production_pending' AND EXISTS(SELECT 1 FROM order_items oi JOIN production_allocations pa ON pa.order_item_id=oi.id JOIN production_plan_items ppi ON ppi.id=pa.production_plan_item_id WHERE oi.order_id=orders.id AND ppi.production_plan_id=?)`, now, batch.ProductionPlanID).Error; err != nil {
			return err
		}
		if err := tx.Create(&productionBatchCommand{ID: uuid.NewString(), ProductionBatchID: id, Operation: "start", IdempotencyKey: key, RequestHash: hash, CreatedAt: now}).Error; err != nil {
			return err
		}
		return recordDropProductionEvent(tx, batch.DropID, DropStatusProductionPending, DropStatusInProduction, "", key, actor, "ProductionBatchStarted", now)
	})
	if err != nil {
		return nil, err
	}
	return s.getBatch(ctx, id)
}

func (s *SQLProductionOperations) CompleteBatch(ctx context.Context, id, key string, cmd CompleteBatchCommand, actor LifecycleActor) (*ProductionBatchResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	hash := lifecycleHash("complete_batch", fmt.Sprintf("%#v", cmd), nil)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionBatchCommand
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.ProductionBatchID != id || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var batch productionBatch
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&batch, "id=?", id).Error; err != nil {
			return ErrProductionPlanNotFound
		}
		if batch.Status != "started" {
			return ErrInvalidStatusTransition
		}
		var items []productionBatchItem
		if err := tx.Where("production_batch_id=?", id).Find(&items).Error; err != nil {
			return err
		}
		byID := map[string]BatchOutcomeCommand{}
		for _, outcome := range cmd.Outcomes {
			byID[outcome.ProductionBatchItemID] = outcome
		}
		if len(byID) != len(items) {
			return ErrInvalidBatchQuantity
		}
		for i := range items {
			outcome, ok := byID[items[i].ID]
			if !ok || outcome.AcceptedQuantity < 0 || outcome.RejectedQuantity < 0 || outcome.SurplusQuantity < 0 || outcome.AcceptedQuantity+outcome.RejectedQuantity != items[i].CommittedQuantity {
				return ErrInvalidBatchQuantity
			}
			items[i].AcceptedQuantity = outcome.AcceptedQuantity
			items[i].RejectedQuantity = outcome.RejectedQuantity
			items[i].SurplusQuantity = outcome.SurplusQuantity
			if err := tx.Save(&items[i]).Error; err != nil {
				return err
			}
			if err := allocateAccepted(tx, items[i].ProductionPlanItemID, outcome.AcceptedQuantity); err != nil {
				return err
			}
			if err := resolveProductionShortages(tx, items[i].ProductionPlanItemID, outcome.AcceptedQuantity, time.Now().UTC()); err != nil {
				return err
			}
			if outcome.RejectedQuantity > 0 {
				shortage := productionShortage{ID: uuid.NewString(), ProductionBatchItemID: items[i].ID, ProductionPlanItemID: items[i].ProductionPlanItemID, Quantity: outcome.RejectedQuantity, Status: "open", CreatedAt: time.Now().UTC()}
				if err := tx.Create(&shortage).Error; err != nil {
					return err
				}
			}
			if outcome.SurplusQuantity > 0 {
				var variantID string
				if err := tx.Raw(`SELECT dtv.variant_id FROM production_plan_items ppi JOIN drop_term_variants dtv ON dtv.id=ppi.drop_term_variant_id WHERE ppi.id=?`, items[i].ProductionPlanItemID).Scan(&variantID).Error; err != nil {
					return err
				}
				if _, err := inventory.NewSQLStore(tx).ApplyMovement(ctx, inventory.MovementCommand{VariantID: variantID, LocationID: inventory.DefaultLocationID, QuantityDelta: outcome.SurplusQuantity, Reason: inventory.MovementRestock, Note: "accepted production surplus", SourceType: "production_batch_item", SourceID: items[i].ID, IdempotencyKey: key + ":surplus:" + items[i].ID, Actor: inventory.Actor{Type: actor.Type, ID: actor.ID}}); err != nil {
					return err
				}
			}
		}
		now := time.Now().UTC()
		batch.Status = "completed"
		batch.CompletedAt = &now
		batch.Reason = strings.TrimSpace(cmd.Reason)
		if err := tx.Save(&batch).Error; err != nil {
			return err
		}
		if err := advanceReadyOrders(tx, batch.ProductionPlanID, now); err != nil {
			return err
		}
		if err := deriveProductionCompletion(tx, &batch, key, actor, now); err != nil {
			return err
		}
		if err := tx.Create(&productionBatchCommand{ID: uuid.NewString(), ProductionBatchID: id, Operation: "complete", IdempotencyKey: key, RequestHash: hash, CreatedAt: now}).Error; err != nil {
			return err
		}
		return tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "ProductionBatchCompleted", AggregateType: "production_batch", AggregateID: batch.ID, Payload: []byte(fmt.Sprintf(`{"drop_id":%q}`, batch.DropID)), OccurredAt: now}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.getBatch(ctx, id)
}

func resolveProductionShortages(tx *gorm.DB, planItemID string, quantity int, now time.Time) error {
	if quantity <= 0 {
		return nil
	}
	var shortages []productionShortage
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("production_plan_item_id=? AND status='open'", planItemID).Order("created_at,id").Find(&shortages).Error; err != nil {
		return err
	}
	remaining := quantity
	for i := range shortages {
		resolved := shortages[i].Quantity - shortages[i].ResolvedQuantity
		if resolved > remaining {
			resolved = remaining
		}
		shortages[i].ResolvedQuantity += resolved
		if shortages[i].ResolvedQuantity == shortages[i].Quantity {
			shortages[i].Status = "resolved"
			shortages[i].ResolvedAt = &now
		}
		if err := tx.Save(&shortages[i]).Error; err != nil {
			return err
		}
		remaining -= resolved
		if remaining == 0 {
			break
		}
	}
	return nil
}

func (s *SQLProductionOperations) CancelShortage(ctx context.Context, planItemID, key string, cmd CancelShortageCommand, actor LifecycleActor) (*ProductionPlanResponse, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if cmd.Quantity <= 0 || strings.TrimSpace(cmd.Reason) == "" {
		return nil, ErrInvalidBatchQuantity
	}
	hash := lifecycleHash("cancel_shortage", fmt.Sprintf("%s:%#v", planItemID, cmd), nil)
	var planID, dropID string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prior productionBatchCommand
		if err := tx.Where("idempotency_key=?", key).First(&prior).Error; err == nil {
			if prior.Operation != "cancel_shortage" || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			return tx.Raw(`SELECT ppi.production_plan_id,pp.drop_id FROM production_plan_items ppi JOIN production_plans pp ON pp.id=ppi.production_plan_id WHERE ppi.id=?`, planItemID).Row().Scan(&planID, &dropID)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Raw(`SELECT ppi.production_plan_id,pp.drop_id FROM production_plan_items ppi JOIN production_plans pp ON pp.id=ppi.production_plan_id JOIN drops d ON d.id=pp.drop_id WHERE ppi.id=? AND pp.status='active' AND d.status='in_production'`, planItemID).Row().Scan(&planID, &dropID); err != nil {
			return ErrProductionPlanNotFound
		}
		var openBatches int64
		if err := tx.Table("production_batch_items pbi").Joins("JOIN production_batches pb ON pb.id=pbi.production_batch_id").Where("pbi.production_plan_item_id=? AND pb.status IN ('draft','started')", planItemID).Count(&openBatches).Error; err != nil {
			return err
		}
		if openBatches > 0 {
			return ErrProductionAlreadyStarted
		}
		var allocations []productionAllocation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("production_plan_item_id=? AND accepted_quantity+cancelled_quantity<committed_quantity", planItemID).Order("priority_at DESC,id DESC").Find(&allocations).Error; err != nil {
			return err
		}
		outstanding := 0
		for i := range allocations {
			outstanding += allocations[i].CommittedQuantity - allocations[i].AcceptedQuantity - allocations[i].CancelledQuantity
		}
		if outstanding != cmd.Quantity {
			return ErrInvalidBatchQuantity
		}
		remaining := cmd.Quantity
		now := time.Now().UTC()
		orderIDs := map[string]bool{}
		for i := range allocations {
			capacity := allocations[i].CommittedQuantity - allocations[i].AcceptedQuantity - allocations[i].CancelledQuantity
			if capacity > remaining {
				capacity = remaining
			}
			if capacity <= 0 {
				continue
			}
			allocations[i].CancelledQuantity += capacity
			if err := tx.Save(&allocations[i]).Error; err != nil {
				return err
			}
			var line struct {
				OrderID           string
				CancelledQuantity int
			}
			if err := tx.Table("order_items").Select("order_id,cancelled_quantity").Where("id=?", allocations[i].OrderItemID).Scan(&line).Error; err != nil {
				return err
			}
			if err := tx.Table("order_items").Where("id=?", allocations[i].OrderItemID).Update("cancelled_quantity", line.CancelledQuantity+capacity).Error; err != nil {
				return err
			}
			if err := tx.Create(&preorderLineCancellation{ID: uuid.NewString(), OrderItemID: allocations[i].OrderItemID, Quantity: capacity, Reason: strings.TrimSpace(cmd.Reason), ActorType: actor.Type, ActorID: optionalString(actor.ID), IdempotencyKey: key + ":line:" + allocations[i].OrderItemID, CreatedAt: now}).Error; err != nil {
				return err
			}
			orderIDs[line.OrderID] = true
			remaining -= capacity
			if remaining == 0 {
				break
			}
		}
		if remaining != 0 {
			return ErrInvalidBatchQuantity
		}
		for orderID := range orderIDs {
			if err := recalculateCancelledPreorder(tx, orderID, cmd.Reason, key, now); err != nil {
				return err
			}
		}
		var commandBatchID string
		if err := tx.Raw(`SELECT pb.id FROM production_batches pb JOIN production_batch_items pbi ON pbi.production_batch_id=pb.id WHERE pbi.production_plan_item_id=? ORDER BY pb.created_at DESC LIMIT 1`, planItemID).Scan(&commandBatchID).Error; err != nil || commandBatchID == "" {
			return ErrProductionPlanNotFound
		}
		if err := tx.Exec(`UPDATE production_shortages SET status=CASE WHEN resolved_quantity=quantity THEN 'resolved' ELSE 'cancelled' END,resolved_at=? WHERE production_plan_item_id=? AND status='open'`, now, planItemID).Error; err != nil {
			return err
		}
		if err := advanceReadyOrders(tx, planID, now); err != nil {
			return err
		}
		if err := derivePlanCompletion(tx, planID, dropID, key, actor, now); err != nil {
			return err
		}
		return tx.Create(&productionBatchCommand{ID: uuid.NewString(), ProductionBatchID: commandBatchID, Operation: "cancel_shortage", IdempotencyKey: key, RequestHash: hash, CreatedAt: now}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.GetPlan(ctx, planID)
}

func allocateAccepted(tx *gorm.DB, planItemID string, quantity int) error {
	if quantity == 0 {
		return nil
	}
	var allocations []productionAllocation
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("production_plan_item_id=? AND accepted_quantity+cancelled_quantity<committed_quantity", planItemID).Order("priority_at,id").Find(&allocations).Error; err != nil {
		return err
	}
	remaining := quantity
	for i := range allocations {
		capacity := allocations[i].CommittedQuantity - allocations[i].AcceptedQuantity - allocations[i].CancelledQuantity
		if capacity > remaining {
			capacity = remaining
		}
		allocations[i].AcceptedQuantity += capacity
		if err := tx.Save(&allocations[i]).Error; err != nil {
			return err
		}
		if err := tx.Model(&struct{ ID string }{}).Table("order_items").Where("id=?", allocations[i].OrderItemID).Update("allocated_quantity", gorm.Expr("allocated_quantity + ?", capacity)).Error; err != nil {
			return err
		}
		remaining -= capacity
		if remaining == 0 {
			break
		}
	}
	if remaining > 0 {
		return ErrInvalidBatchQuantity
	}
	return nil
}
func advanceReadyOrders(tx *gorm.DB, planID string, now time.Time) error {
	var ids []string
	if err := tx.Raw(`SELECT o.id FROM orders o WHERE o.order_status='in_production' AND EXISTS(SELECT 1 FROM order_items oi JOIN production_allocations pa ON pa.order_item_id=oi.id JOIN production_plan_items ppi ON ppi.id=pa.production_plan_item_id WHERE oi.order_id=o.id AND ppi.production_plan_id=?) AND NOT EXISTS(SELECT 1 FROM order_items oi WHERE oi.order_id=o.id AND oi.fulfillment_type='preorder' AND oi.allocated_quantity<oi.quantity-oi.cancelled_quantity)`, planID).Scan(&ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := tx.Table("orders").Where("id=?", id).Updates(map[string]any{"order_status": "ready_to_ship", "delivery_status": "ready_for_shipment", "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO deliveries(id,order_id,status,created_at,updated_at) VALUES(?,?,'ready',?,?) ON CONFLICT(order_id) DO NOTHING`, uuid.NewString(), id, now, now).Error; err != nil {
			return err
		}
		if err := tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: "PreorderReadyToShip", AggregateType: "order", AggregateID: id, Payload: []byte(fmt.Sprintf(`{"order_id":%q}`, id)), OccurredAt: now}).Error; err != nil {
			return err
		}
	}
	return nil
}

func deriveProductionCompletion(tx *gorm.DB, batch *productionBatch, key string, actor LifecycleActor, now time.Time) error {
	return derivePlanCompletion(tx, batch.ProductionPlanID, batch.DropID, key, actor, now)
}

func derivePlanCompletion(tx *gorm.DB, planID, dropID, key string, actor LifecycleActor, now time.Time) error {
	var unresolved int64
	if err := tx.Table("production_allocations pa").Joins("JOIN production_plan_items ppi ON ppi.id=pa.production_plan_item_id").Where("ppi.production_plan_id=? AND pa.accepted_quantity+pa.cancelled_quantity<pa.committed_quantity", planID).Count(&unresolved).Error; err != nil {
		return err
	}
	if unresolved > 0 {
		return nil
	}
	var openBatches int64
	if err := tx.Table("production_batches").Where("production_plan_id=? AND status IN ('draft','started')", planID).Count(&openBatches).Error; err != nil {
		return err
	}
	if openBatches > 0 {
		return nil
	}
	result := tx.Model(&Drop{}).Where("id=? AND status='in_production'", dropID).Updates(map[string]any{"status": DropStatusProductionComplete, "production_completed_at": now, "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return nil
	}
	return recordDropProductionEvent(tx, dropID, DropStatusInProduction, DropStatusProductionComplete, "", key+":drop-complete", actor, "DropProductionCompleted", now)
}
func (s *SQLProductionOperations) getBatch(ctx context.Context, id string) (*ProductionBatchResponse, error) {
	var row productionBatch
	if err := s.db.WithContext(ctx).First(&row, "id=?", id).Error; err != nil {
		return nil, ErrProductionPlanNotFound
	}
	result := ProductionBatchResponse{ID: row.ID, BatchNumber: row.BatchNumber, DropID: row.DropID, ProductionPlanID: row.ProductionPlanID, VendorID: row.VendorID, ReplacesBatchID: row.ReplacesBatchID, Status: row.Status, StartedAt: row.StartedAt, CompletedAt: row.CompletedAt}
	if err := s.db.WithContext(ctx).Table("production_batch_items").Where("production_batch_id=?", id).Find(&result.Items).Error; err != nil {
		return nil, err
	}
	return &result, nil
}
func toVendorResponse(row vendor) VendorResponse {
	return VendorResponse{ID: row.ID, Code: row.Code, Name: row.Name, ContactName: row.ContactName, Phone: row.Phone, Email: row.Email, Notes: row.Notes, Active: row.Active}
}

type productionPlan struct {
	ID, DropID, TermVersionID   string
	Version                     int
	Status, Reason              string
	ActorID                     *string
	IdempotencyKey, RequestHash string
	CreatedAt                   time.Time
}

func (productionPlan) TableName() string { return "production_plans" }

type productionPlanItem struct {
	ID, ProductionPlanID, DropTermVariantID string
	Quantity                                int
	MinimumDecision                         string
	SourcePrice, SourceRequiredAdvance      int
}

func (productionPlanItem) TableName() string { return "production_plan_items" }

type productionAllocation struct {
	ID, ProductionPlanItemID, OrderItemID                  string
	CommittedQuantity, AcceptedQuantity, CancelledQuantity int
	PriorityAt                                             time.Time
}

func (productionAllocation) TableName() string { return "production_allocations" }

type allocationSource struct {
	OrderItemID string
	Quantity    int
	PriorityAt  time.Time
}
type preorderLineCancellation struct {
	ID, OrderItemID   string
	Quantity          int
	Reason, ActorType string
	ActorID           *string
	IdempotencyKey    string
	CreatedAt         time.Time
}

type ordersCouponRedemption struct{}

func (ordersCouponRedemption) TableName() string { return "coupon_redemptions" }

func (preorderLineCancellation) TableName() string { return "preorder_line_cancellations" }

type vendor struct {
	ID, Code, Name, ContactName, Phone, Email, Notes string
	Active                                           bool
	CreatedAt, UpdatedAt                             time.Time
}

func (vendor) TableName() string { return "vendors" }

type productionBatch struct {
	ID, BatchNumber, DropID, ProductionPlanID, VendorID, Status, Reason string
	ReplacesBatchID                                                     *string
	StartedAt, CompletedAt                                              *time.Time
	CreatedAt, UpdatedAt                                                time.Time
}

func (productionBatch) TableName() string { return "production_batches" }

type productionBatchItem struct {
	ID, ProductionBatchID, ProductionPlanItemID                            string
	CommittedQuantity, AcceptedQuantity, RejectedQuantity, SurplusQuantity int
}

func (productionBatchItem) TableName() string { return "production_batch_items" }

type productionShortage struct {
	ID, ProductionBatchItemID, ProductionPlanItemID string
	Quantity, ResolvedQuantity                      int
	Status                                          string
	CreatedAt                                       time.Time
	ResolvedAt                                      *time.Time
}

type productionSubstitution struct {
	ID, ProductionAllocationID        string
	ReplacementVariantID              *string
	Quantity                          int
	PriceAdjustment                   int
	Decision, ContactEvidence, Reason string
	Deadline                          time.Time
	DecidedBy                         *string
	DecidedAt                         *time.Time
	IdempotencyKey, RequestHash       string
	CreatedAt                         time.Time
}

func (productionSubstitution) TableName() string { return "production_substitutions" }

type productionSubstitutionDecision struct {
	ID, SubstitutionID, Decision, ContactEvidence, Reason, ActorType, IdempotencyKey, RequestHash string
	ActorID                                                                                       *string
	CreatedAt                                                                                     time.Time
}

func (productionSubstitutionDecision) TableName() string { return "production_substitution_decisions" }
func valueOrEmptyString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (productionShortage) TableName() string { return "production_shortages" }

type productionBatchCommand struct {
	ID, ProductionBatchID, Operation, IdempotencyKey, RequestHash string
	CreatedAt                                                     time.Time
}

func (productionBatchCommand) TableName() string { return "production_batch_commands" }

func recordDropProductionEvent(tx *gorm.DB, dropID, from, to, reason, key string, actor LifecycleActor, event string, now time.Time) error {
	fromCopy := from
	transition := lifecycleTransitionRecord{ID: uuid.NewString(), AggregateType: "drop", AggregateID: dropID, FromState: &fromCopy, ToState: to, Reason: strings.TrimSpace(reason), ActorType: actor.Type, ActorID: optionalString(actor.ID), IdempotencyKey: &key, RequestHash: lifecycleHash(event, reason, nil), CreatedAt: now}
	if err := tx.Create(&transition).Error; err != nil {
		return err
	}
	return tx.Create(&dropOutboxEvent{ID: uuid.NewString(), EventType: event, AggregateType: "drop", AggregateID: dropID, Payload: []byte(fmt.Sprintf(`{"drop_id":%q}`, dropID)), OccurredAt: now}).Error
}

func sortedKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
