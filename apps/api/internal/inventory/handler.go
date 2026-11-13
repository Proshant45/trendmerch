package inventory

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"trendmerch-api/internal/auth"
)

type Handler struct {
	commands *Service
	reads    *ReadService
}

func NewHandler(commands *Service, reads *ReadService) *Handler {
	return &Handler{commands: commands, reads: reads}
}

func (h *Handler) Adjust(c *gin.Context) {
	var req AdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	actorID, _ := auth.GetUserID(c)
	balance, err := h.commands.ApplyMovement(c.Request.Context(), MovementCommand{VariantID: req.VariantID, LocationID: DefaultLocationID, QuantityDelta: req.QuantityDelta, Reason: req.Reason, Note: req.Note, IdempotencyKey: c.GetHeader("Idempotency-Key"), Actor: Actor{Type: "admin", ID: actorID}})
	if err != nil {
		writeError(c, err, "inventory adjustment failed")
		return
	}
	c.JSON(http.StatusOK, balance)
}
func (h *Handler) Variants(c *gin.Context) {
	result, err := h.reads.Variants(c.Request.Context(), readFilter(c))
	if err != nil {
		writeError(c, err, "inventory overview failed")
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handler) Movements(c *gin.Context) {
	result, err := h.reads.Movements(c.Request.Context(), readFilter(c))
	if err != nil {
		writeError(c, err, "inventory movements failed")
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handler) Reservations(c *gin.Context) {
	result, err := h.reads.Reservations(c.Request.Context(), readFilter(c))
	if err != nil {
		writeError(c, err, "inventory reservations failed")
		return
	}
	c.JSON(http.StatusOK, result)
}
func (h *Handler) Reconciliation(c *gin.Context) {
	result, err := h.reads.Reconciliation(c.Request.Context())
	if err != nil {
		writeError(c, err, "reconciliation failed")
		return
	}
	c.JSON(http.StatusOK, gin.H{"discrepancies": result})
}
func readFilter(c *gin.Context) ReadFilter {
	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	return ReadFilter{Page: page, Limit: limit, Search: c.Query("search"), Stock: c.Query("stock"), Active: c.Query("active"), ProductID: c.Query("product_id"), Reason: c.Query("reason"), Direction: c.Query("direction"), State: c.Query("state")}
}
func writeError(c *gin.Context, err error, fallback string) {
	for _, known := range []error{ErrInvalidQuantity, ErrInvalidReason, ErrInvalidDirection, ErrInvalidReservationState, ErrNoteRequired, ErrInsufficientOnHand, ErrInsufficientAvailable, ErrReservationNotActive, ErrIdempotencyConflict, ErrIdempotencyKeyRequired, ErrInitialStockAlreadySet} {
		if errors.Is(err, known) {
			c.JSON(http.StatusBadRequest, gin.H{"error": known.Error()})
			return
		}
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": fallback})
}
