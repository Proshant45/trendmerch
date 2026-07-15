package courier

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc                       *Service
	secret, integrationHeader string
}

func NewHandler(s *Service, secret, header string) *Handler {
	return &Handler{svc: s, secret: secret, integrationHeader: header}
}
func (h *Handler) Quote(c *gin.Context) {
	var x Selection
	if err := c.ShouldBindJSON(&x); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	v, err := h.svc.Quote(c.Request.Context(), c.Param("id"), x)
	respond(c, v, err)
}
func (h *Handler) Book(c *gin.Context) {
	var x Selection
	if err := c.ShouldBindJSON(&x); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	v, err := h.svc.Book(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), x)
	respond(c, v, err)
}
func (h *Handler) AdminDetail(c *gin.Context) {
	v, err := h.svc.AdminSummary(c.Request.Context(), c.Param("id"))
	respond(c, v, err)
}
func (h *Handler) AdminDeliveryDetail(c *gin.Context) {
	v, err := h.svc.AdminDeliveryDetail(c.Request.Context(), c.Param("deliveryID"))
	respond(c, v, err)
}
func (h *Handler) AdminDeliveries(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	var reconciliation *bool
	if raw := c.Query("reconciliation_required"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reconciliation filter"})
			return
		}
		reconciliation = &value
	}
	v, err := h.svc.AdminDeliveries(c.Request.Context(), AdminListFilter{Search: strings.TrimSpace(c.Query("search")), BookingState: strings.TrimSpace(c.Query("booking_state")), ProviderStatus: strings.TrimSpace(c.Query("provider_status")), ReconciliationRequired: reconciliation, Page: page, Limit: limit})
	respond(c, v, err)
}
func (h *Handler) Stores(c *gin.Context) { v, e := h.svc.Stores(c); respond(c, v, e) }
func (h *Handler) Cities(c *gin.Context) { v, e := h.svc.Cities(c); respond(c, v, e) }
func (h *Handler) Zones(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("cityID"), 10, 64)
	v, e := h.svc.Zones(c, id)
	respond(c, v, e)
}
func (h *Handler) Areas(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("zoneID"), 10, 64)
	v, e := h.svc.Areas(c, id)
	respond(c, v, e)
}
func (h *Handler) Resync(c *gin.Context) {
	var req struct {
		ConsignmentID string `json:"consignment_id"`
	}
	_ = c.ShouldBindJSON(&req)
	v, e := h.svc.ResyncWithConsignment(c, c.Param("id"), req.ConsignmentID)
	respond(c, v, e)
}
func (h *Handler) Webhook(c *gin.Context) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid body"})
		return
	}
	if !ValidateSignature(raw, c.GetHeader("X-PATHAO-Signature"), h.secret) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": ErrInvalidSignature.Error()})
		return
	}
	var probe struct {
		Event string `json:"event"`
	}
	_ = json.Unmarshal(raw, &probe)
	if probe.Event == "webhook_integration" {
		if h.integrationHeader != "" {
			c.Header("X-PATHAO-Integration-Secret", h.integrationHeader)
		}
		c.Status(http.StatusAccepted)
		return
	}
	if _, _, err = h.svc.PersistWebhook(c.Request.Context(), raw); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusAccepted)
}
func ValidateSignature(body []byte, got, secret string) bool {
	if secret == "" || got == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := mac.Sum(nil)
	got = strings.TrimPrefix(strings.TrimSpace(got), "sha256=")
	decoded, err := hex.DecodeString(got)
	return err == nil && hmac.Equal(expected, decoded)
}
func respond(c *gin.Context, v any, err error) {
	if err == nil {
		c.JSON(200, v)
		return
	}
	status := 500
	if errors.Is(err, ErrIdempotencyKey) || errors.Is(err, ErrNotBookable) || errors.Is(err, ErrWeightMissing) || errors.Is(err, ErrWeightLimit) {
		status = 400
	}
	if errors.Is(err, ErrDisabled) {
		status = 503
	}
	if errors.Is(err, ErrAmbiguousBooking) {
		status = 409
	}
	c.JSON(status, gin.H{"error": err.Error()})
}
