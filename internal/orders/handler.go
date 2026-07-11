package orders

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/customer"
	"trendmerch-api/internal/inventory"
)

type Handler struct {
	svc       Service
	lifecycle ReadyStockLifecycle
	financial ReadyStockFinancial
	returns   ReadyStockReturns
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func NewHandlerWithLifecycle(svc Service, lifecycle ReadyStockLifecycle) *Handler {
	return &Handler{svc: svc, lifecycle: lifecycle}
}

func NewHandlerWithReadyStock(svc Service, lifecycle ReadyStockLifecycle, financial ReadyStockFinancial) *Handler {
	return &Handler{svc: svc, lifecycle: lifecycle, financial: financial}
}
func NewCompleteReadyStockHandler(svc Service, lifecycle ReadyStockLifecycle, financial ReadyStockFinancial, returns ReadyStockReturns) *Handler {
	return &Handler{svc: svc, lifecycle: lifecycle, financial: financial, returns: returns}
}

type cancelOrderRequest struct {
	Reason string `json:"reason" binding:"required"`
}

func (h *Handler) ConfirmReadyStock(c *gin.Context)  { h.lifecycleCommand(c, "confirm") }
func (h *Handler) DispatchReadyStock(c *gin.Context) { h.lifecycleCommand(c, "dispatch") }
func (h *Handler) DeliverReadyStock(c *gin.Context)  { h.lifecycleCommand(c, "deliver") }
func (h *Handler) CancelReadyStock(c *gin.Context)   { h.lifecycleCommand(c, "cancel") }

func (h *Handler) lifecycleCommand(c *gin.Context, command string) {
	if h.lifecycle == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ready-stock lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	key := c.GetHeader("Idempotency-Key")
	actor := LifecycleActor{Type: "admin", ID: actorID}
	var response *OrderResponse
	var err error
	switch command {
	case "confirm":
		response, err = h.lifecycle.Confirm(c.Request.Context(), c.Param("id"), key, actor)
	case "dispatch":
		response, err = h.lifecycle.Dispatch(c.Request.Context(), c.Param("id"), key, actor)
	case "deliver":
		response, err = h.lifecycle.Deliver(c.Request.Context(), c.Param("id"), key, actor)
	case "cancel":
		var req cancelOrderRequest
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		response, err = h.lifecycle.Cancel(c.Request.Context(), c.Param("id"), req.Reason, key, actor)
	}
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) RecordPayment(c *gin.Context) { h.financialCommand(c, false) }
func (h *Handler) RecordRefund(c *gin.Context)  { h.financialCommand(c, true) }
func (h *Handler) financialCommand(c *gin.Context, refund bool) {
	if h.financial == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "financial lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	actor := LifecycleActor{Type: "admin", ID: actorID}
	key := c.GetHeader("Idempotency-Key")
	var response *OrderResponse
	var err error
	if refund {
		var req RefundCommand
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		response, err = h.financial.RecordRefund(c.Request.Context(), c.Param("id"), key, req, actor)
	} else {
		var req PaymentCommand
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		response, err = h.financial.RecordPayment(c.Request.Context(), c.Param("id"), key, req, actor)
	}
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) RequestReturn(c *gin.Context) {
	if h.returns == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "returns unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req RequestReturnCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.returns.Request(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}
func (h *Handler) InspectReturn(c *gin.Context) {
	if h.returns == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "returns unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req InspectReturnCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.returns.Inspect(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) LinkExchange(c *gin.Context) {
	if h.returns == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "returns unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req LinkExchangeCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.returns.LinkExchange(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// --- Orders ---

func (h *Handler) CreateReadyStockCheckout(c *gin.Context) {
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateReadyStockCheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.CreateReadyStockCheckout(c.Request.Context(), customerID, req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) ListMyOrders(c *gin.Context) {
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	resp, err := h.svc.ListOrdersByCustomer(c.Request.Context(), customerID, page, limit)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.CreateOrder(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing order id"})
		return
	}

	resp, err := h.svc.GetOrder(c.Request.Context(), id)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	filter := OrderFilter{
		OrderStatus:   c.Query("order_status"),
		PaymentStatus: c.Query("payment_status"),
		OrderType:     c.Query("order_type"),
		Search:        c.Query("search"),
		Page:          page,
		Limit:         limit,
	}

	resp, err := h.svc.ListOrders(c.Request.Context(), filter)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing order id"})
		return
	}

	var req UpdateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.UpdateOrder(c.Request.Context(), id, req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateOrderPaymentStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing order id"})
		return
	}

	var req UpdatePaymentStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.UpdateOrderPaymentStatus(c.Request.Context(), id, req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// --- Error Helper ---

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrOrderNotFound), errors.Is(err, ErrOrderItemNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, customer.ErrCustomerNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "customer not found"})
	case errors.Is(err, ErrDuplicateOrderNum):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInvalidOrderStatus),
		errors.Is(err, ErrInvalidPaymentStatus),
		errors.Is(err, ErrInvalidOrderTransition),
		errors.Is(err, ErrInvalidPaymentTransition),
		errors.Is(err, ErrMixedFulfillmentTypes),
		errors.Is(err, ErrMixedDrops),
		errors.Is(err, ErrOrderNotModifiable),
		errors.Is(err, ErrInvalidPhoneNumber),
		errors.Is(err, ErrInsufficientStock),
		errors.Is(err, ErrInvalidPricing),
		errors.Is(err, ErrDropNotLive),
		errors.Is(err, ErrInvalidPaymentPlan),
		errors.Is(err, ErrInvalidPaymentPlanForDrop),
		errors.Is(err, ErrInvalidDeliveryZone),
		errors.Is(err, ErrIdempotencyKeyRequired),
		errors.Is(err, ErrPaymentNotSettled),
		errors.Is(err, ErrAlreadyDispatched),
		errors.Is(err, ErrCatalogItemUnsellable),
		errors.Is(err, ErrReservationCoverage),
		errors.Is(err, inventory.ErrInsufficientAvailable),
		errors.Is(err, inventory.ErrInsufficientOnHand),
		errors.Is(err, inventory.ErrIdempotencyConflict),
		errors.Is(err, ErrInvalidPaymentAmount),
		errors.Is(err, ErrRefundExceedsPayment),
		errors.Is(err, ErrInvalidParentPayment),
		errors.Is(err, ErrPaymentExceedsAmountDue),
		errors.Is(err, ErrInvalidReturnQuantity),
		errors.Is(err, ErrInvalidReturnDisposition),
		errors.Is(err, ErrInvalidExchange),
		errors.Is(err, customer.ErrInvalidPhone):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
