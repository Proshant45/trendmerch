package drops

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"trendmerch-api/internal/auth"
)

type Handler struct {
	svc        Service
	lifecycle  LifecycleService
	production ProductionService
}

func (h *Handler) SetLifecycleService(lifecycle LifecycleService)    { h.lifecycle = lifecycle }
func (h *Handler) SetProductionService(production ProductionService) { h.production = production }

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// --- Drops ---

func (h *Handler) CreateDrop(c *gin.Context) {
	var req CreateDropRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.CreateDrop(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) GetDrop(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop id"})
		return
	}

	resp, err := h.svc.GetDrop(c.Request.Context(), id)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetCurrentPublicDrop(c *gin.Context) {
	resp, err := h.svc.GetCurrentPublicDrop(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetPublicDropBySlug(c *gin.Context) {
	resp, err := h.svc.GetPublicDropBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListDrops(c *gin.Context) {
	filter := DropFilter{
		Status: c.Query("status"),
		Search: c.Query("search"),
	}

	resp, err := h.svc.ListDrops(c.Request.Context(), filter)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateDrop(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop id"})
		return
	}

	var req UpdateDropRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.UpdateDrop(c.Request.Context(), id, req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateDropStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop id"})
		return
	}

	var req UpdateDropStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.UpdateDropStatus(c.Request.Context(), id, req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Schedule(c *gin.Context)         { h.lifecycleCommand(c, "schedule") }
func (h *Handler) OpenNow(c *gin.Context)          { h.lifecycleCommand(c, "open_now") }
func (h *Handler) CloseEarly(c *gin.Context)       { h.lifecycleCommand(c, "close_early") }
func (h *Handler) Cancel(c *gin.Context)           { h.lifecycleCommand(c, "cancel") }
func (h *Handler) CancelProduction(c *gin.Context) { h.lifecycleCommand(c, "cancel_production") }
func (h *Handler) Archive(c *gin.Context)          { h.lifecycleCommand(c, "archive") }
func (h *Handler) RestoreReadyStock(c *gin.Context) {
	if h.lifecycle == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "drop lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if err := h.lifecycle.RestoreReadyStock(c.Request.Context(), c.Param("id"), c.Param("productId"), c.GetHeader("Idempotency-Key"), LifecycleActor{Type: "admin", ID: actorID}); err != nil {
		h.writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *Handler) ReviseTerms(c *gin.Context) { h.promiseCommand(c, false) }
func (h *Handler) Extend(c *gin.Context)      { h.promiseCommand(c, true) }
func (h *Handler) ReconcileLegacy(c *gin.Context) {
	if h.lifecycle == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "drop lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reason is required"})
		return
	}
	result, err := h.lifecycle.ReconcileLegacy(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req.Reason, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, ToDropResponse(result))
}
func (h *Handler) promiseCommand(c *gin.Context, extend bool) {
	if h.lifecycle == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "drop lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	actor := LifecycleActor{Type: "admin", ID: actorID}
	var result *Drop
	var err error
	if extend {
		var req PromiseChangeCommand
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		result, err = h.lifecycle.Extend(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, actor)
	} else {
		var req struct {
			Reason string `json:"reason" binding:"required"`
		}
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "reason is required"})
			return
		}
		result, err = h.lifecycle.ReviseTerms(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req.Reason, actor)
	}
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, ToDropResponse(result))
}

func (h *Handler) lifecycleCommand(c *gin.Context, operation string) {
	if h.lifecycle == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "drop lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	key := c.GetHeader("Idempotency-Key")
	actor := LifecycleActor{Type: "admin", ID: actorID}
	var result *Drop
	var err error
	switch operation {
	case "schedule":
		result, err = h.lifecycle.Schedule(c.Request.Context(), c.Param("id"), key, actor)
	case "open_now":
		result, err = h.lifecycle.OpenNow(c.Request.Context(), c.Param("id"), key, actor)
	case "archive":
		result, err = h.lifecycle.Archive(c.Request.Context(), c.Param("id"), key, actor)
	case "close_early", "cancel", "cancel_production":
		var req struct {
			Reason string `json:"reason" binding:"required"`
		}
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "reason is required"})
			return
		}
		if operation == "close_early" {
			result, err = h.lifecycle.CloseEarly(c.Request.Context(), c.Param("id"), req.Reason, key, actor)
		} else {
			if operation == "cancel" {
				drop, getErr := h.svc.GetDrop(c.Request.Context(), c.Param("id"))
				if getErr != nil {
					h.writeError(c, getErr)
					return
				}
				if drop.Status == DropStatusProductionPending {
					c.JSON(http.StatusForbidden, gin.H{"error": "drops.production.manage permission is required"})
					return
				}
			}
			result, err = h.lifecycle.Cancel(c.Request.Context(), c.Param("id"), req.Reason, key, actor)
		}
	}
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, ToDropResponse(result))
}

func (h *Handler) Reconciliation(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	result, err := h.production.Reconciliation(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) Finalize(c *gin.Context) {
	h.finalize(c, false)
}

func (h *Handler) FinalizeWithMinimumOverride(c *gin.Context) {
	h.finalize(c, true)
}

func (h *Handler) finalize(c *gin.Context, allowMinimumOverride bool) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req FinalizeCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if len(req.ApproveBelowMinimumProductIDs) > 0 && !allowMinimumOverride {
		c.JSON(http.StatusForbidden, gin.H{"error": "drops.minimum.override permission is required"})
		return
	}
	result, err := h.production.Finalize(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetProductionPlan(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	result, err := h.production.GetPlan(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetActiveProductionPlan(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	result, err := h.production.GetActivePlan(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) ReviseProductionPlan(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req RevisePlanCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.production.RevisePlan(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) ExportProductionPlan(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="production-plan.csv"`)
	if err := h.production.WritePlanCSV(c.Request.Context(), c.Param("id"), c.Writer); err != nil {
		h.writeError(c, err)
		return
	}
}

func (h *Handler) GetProductionBatch(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	result, err := h.production.GetBatch(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) ListProductionBatches(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	result, err := h.production.ListBatches(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handler) ExportProductionBatch(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="production-batch.csv"`)
	if err := h.production.WriteBatchCSV(c.Request.Context(), c.Param("id"), c.Writer); err != nil {
		h.writeError(c, err)
	}
}

func (h *Handler) CreateVendor(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	var req VendorCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.production.CreateVendor(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func (h *Handler) ListVendors(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	result, err := h.production.ListVendors(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) UpdateVendor(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	var req VendorCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.production.UpdateVendor(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handler) CreateProductionBatch(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req CreateBatchCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.production.CreateBatch(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func (h *Handler) StartProductionBatch(c *gin.Context)    { h.batchCommand(c, false) }
func (h *Handler) CompleteProductionBatch(c *gin.Context) { h.batchCommand(c, true) }
func (h *Handler) FailProductionBatch(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reason is required"})
		return
	}
	result, err := h.production.FailBatch(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req.Reason, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handler) ReplaceProductionBatch(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req CreateBatchCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.production.ReplaceBatch(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func (h *Handler) AdjustProductionBatch(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req AdjustBatchCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.production.AdjustBatch(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handler) CancelProductionShortage(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req CancelShortageCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.production.CancelShortage(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handler) CreateProductionSubstitution(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req SubstitutionCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.production.CreateSubstitution(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func (h *Handler) DecideProductionSubstitution(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req SubstitutionDecisionCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.production.DecideSubstitution(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) ListMyProductionSubstitutions(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	result, err := h.production.ListOrderSubstitutions(c.Request.Context(), customerID, c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) DecideMyProductionSubstitution(c *gin.Context) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req SubstitutionDecisionCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	req.ContactEvidence = "customer_self_service"
	result, err := h.production.DecideSubstitution(c.Request.Context(), c.Param("substitutionId"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "customer", ID: customerID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handler) batchCommand(c *gin.Context, complete bool) {
	if h.production == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "production lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	actor := LifecycleActor{Type: "admin", ID: actorID}
	var result *ProductionBatchResponse
	var err error
	if complete {
		var req CompleteBatchCommand
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		result, err = h.production.CompleteBatch(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, actor)
	} else {
		result, err = h.production.StartBatch(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), actor)
	}
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// --- Drop Products ---

func (h *Handler) AddDropProduct(c *gin.Context) {
	dropID := c.Param("id")
	if dropID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop id"})
		return
	}

	var req AddDropProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.AddDropProduct(c.Request.Context(), dropID, req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) ListDropProducts(c *gin.Context) {
	dropID := c.Param("id")
	if dropID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop id"})
		return
	}

	resp, err := h.svc.ListDropProducts(c.Request.Context(), dropID)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateDropProduct(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop product id"})
		return
	}

	var req UpdateDropProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.UpdateDropProduct(c.Request.Context(), id, req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) RemoveDropProduct(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop product id"})
		return
	}

	if err := h.svc.RemoveDropProduct(c.Request.Context(), id); err != nil {
		h.writeError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// --- Drop Variants ---

func (h *Handler) AddDropVariant(c *gin.Context) {
	dropProductID := c.Param("id")
	if dropProductID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop product id"})
		return
	}
	var req AddDropVariantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	resp, err := h.svc.AddDropVariant(c.Request.Context(), dropProductID, req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) ListDropVariants(c *gin.Context) {
	dropProductID := c.Param("id")
	if dropProductID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop product id"})
		return
	}
	resp, err := h.svc.ListDropVariants(c.Request.Context(), dropProductID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateDropVariant(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop variant id"})
		return
	}
	var req UpdateDropVariantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	resp, err := h.svc.UpdateDropVariant(c.Request.Context(), id, req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) RemoveDropVariant(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing drop variant id"})
		return
	}
	if err := h.svc.RemoveDropVariant(c.Request.Context(), id); err != nil {
		h.writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Error Helper ---

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrDropNotFound), errors.Is(err, ErrDropProductNotFound), errors.Is(err, ErrDropVariantNotFound), errors.Is(err, ErrProductNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrDuplicateDropCode), errors.Is(err, ErrDuplicateDropSlug), errors.Is(err, ErrDuplicateDropProduct), errors.Is(err, ErrDuplicateDropVariant):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInvalidDropStatus),
		errors.Is(err, ErrInvalidStatusTransition),
		errors.Is(err, ErrInvalidPaymentRule),
		errors.Is(err, ErrInvalidPrice),
		errors.Is(err, ErrDropNotModifiable),
		errors.Is(err, ErrDropProductNotModifiable),
		errors.Is(err, ErrTransitionRequiresDates),
		errors.Is(err, ErrTransitionRequiresProducts),
		errors.Is(err, ErrClosesAtBeforeStartsAt),
		errors.Is(err, ErrEstimatedDeliveryEndBeforeStart),
		errors.Is(err, ErrTransitionRequiresDeliveryWindow),
		errors.Is(err, ErrTransitionRequiresVariants),
		errors.Is(err, ErrTransitionRequiresProductionMinimum),
		errors.Is(err, ErrProductNotStorefrontReady),
		errors.Is(err, ErrVariantNotInProduct),
		errors.Is(err, ErrVariantNotActive),
		errors.Is(err, ErrInvalidRequiredAdvance),
		errors.Is(err, ErrOverlappingDropWindow), errors.Is(err, ErrIdempotencyKeyRequired),
		errors.Is(err, ErrDropWindowStillOpen), errors.Is(err, ErrDropWindowNotStarted),
		errors.Is(err, ErrReasonRequired), errors.Is(err, ErrLegacyLifecycle):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrIdempotencyConflict):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrFinalizationBlocked), errors.Is(err, ErrBelowProductionMinimum),
		errors.Is(err, ErrProductionAlreadyStarted), errors.Is(err, ErrInvalidBatchQuantity):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, ErrProductionPlanNotFound), errors.Is(err, ErrVendorNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
