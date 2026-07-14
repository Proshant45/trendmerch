package drops

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc Service
}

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
		errors.Is(err, ErrOverlappingDropWindow):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
