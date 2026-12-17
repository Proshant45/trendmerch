package orders

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/customer"
	"trendmerch-api/internal/documents"
	"trendmerch-api/internal/inventory"
)

type Handler struct {
	svc         Service
	guestTokens *auth.JWTManager
	checkout    ReadyStockCheckout
	attempts    ReadyStockPaymentAttempts
	coupons     CouponAdminService
	lifecycle   ReadyStockLifecycle
	financial   ReadyStockFinancial
	returns     ReadyStockReturns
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

const guestOrderView = "guest_order_view"

func (h *Handler) SetGuestOrderTokens(tokens *auth.JWTManager) {
	h.guestTokens = tokens
}

func (h *Handler) SetReadyStockCheckout(checkout ReadyStockCheckout) {
	h.checkout = checkout
}

func (h *Handler) SetReadyStockPaymentAttempts(attempts ReadyStockPaymentAttempts) {
	h.attempts = attempts
}

func (h *Handler) SetCouponAdminService(coupons CouponAdminService) {
	h.coupons = coupons
}

type cancelOrderRequest struct {
	Reason string `json:"reason" binding:"required"`
}

func (h *Handler) ConfirmReadyStock(c *gin.Context)  { h.lifecycleCommand(c, "confirm") }
func (h *Handler) ConfirmPreorder(c *gin.Context)    { h.lifecycleCommand(c, "confirm_preorder") }
func (h *Handler) ApprovePreorder(c *gin.Context)    { h.lifecycleCommand(c, "approve_preorder") }
func (h *Handler) DispatchReadyStock(c *gin.Context) { h.lifecycleCommand(c, "dispatch") }
func (h *Handler) DeliverReadyStock(c *gin.Context)  { h.lifecycleCommand(c, "deliver") }
func (h *Handler) FailDelivery(c *gin.Context)       { h.lifecycleCommand(c, "delivery_failed") }
func (h *Handler) RetryDelivery(c *gin.Context)      { h.lifecycleCommand(c, "delivery_retry") }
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
	case "confirm_preorder":
		response, err = h.lifecycle.ConfirmPreorder(c.Request.Context(), c.Param("id"), key, actor)
	case "approve_preorder":
		var req struct {
			Reason string `json:"reason" binding:"required"`
		}
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "preorder approval reason is required"})
			return
		}
		response, err = h.lifecycle.ApprovePreorder(c.Request.Context(), c.Param("id"), key, req.Reason, actor)
	case "dispatch":
		response, err = h.lifecycle.Dispatch(c.Request.Context(), c.Param("id"), key, actor)
	case "deliver":
		response, err = h.lifecycle.Deliver(c.Request.Context(), c.Param("id"), key, actor)
	case "delivery_failed":
		var req struct {
			Reason string `json:"reason" binding:"required"`
		}
		if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "delivery failure reason is required"})
			return
		}
		response, err = h.lifecycle.FailDelivery(c.Request.Context(), c.Param("id"), key, req.Reason, actor)
	case "delivery_retry":
		response, err = h.lifecycle.RetryDelivery(c.Request.Context(), c.Param("id"), key, actor)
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

func (h *Handler) ListRefundObligations(c *gin.Context) {
	if h.financial == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "financial lifecycle unavailable"})
		return
	}
	result, err := h.financial.ListRefundObligations(c.Request.Context(), c.Query("status"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}
func (h *Handler) RecordCODCollection(c *gin.Context) {
	if h.financial == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "financial lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req CODCollectionCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	response, err := h.financial.RecordCODCollection(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) RecordCourierPayout(c *gin.Context) {
	if h.financial == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "financial lifecycle unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req CourierPayoutCommand
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	response, err := h.financial.RecordCourierPayout(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}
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

func (h *Handler) ListReturns(c *gin.Context) {
	if h.returns == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "returns unavailable"})
		return
	}
	records, err := h.returns.List(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": records})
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
	customerID, _ := auth.GetUserID(c)

	if customerID == "" && h.guestTokens == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "guest checkout unavailable"})
		return
	}
	var req CreateReadyStockCheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	var resp *ReadyStockCheckoutConfirmationResponse
	var err error
	if h.checkout != nil {
		resp, err = h.checkout.Create(c.Request.Context(), customerID, c.GetHeader("Idempotency-Key"), req)
	} else {
		resp, err = h.svc.CreateReadyStockCheckout(c.Request.Context(), customerID, req)
	}
	if err != nil {
		h.writeError(c, err)
		return
	}

	if customerID == "" {
		resp.ViewToken, err = h.guestTokens.GenerateFor(auth.Principal{Type: guestOrderView, UserID: resp.OrderID}, time.Hour)
		if err != nil {
			h.writeError(c, err)
			return
		}
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) CreatePreorderCheckout(c *gin.Context) {
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreatePreorderCheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.CreatePreorderCheckout(c.Request.Context(), customerID, c.GetHeader("Idempotency-Key"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) QuotePreorder(c *gin.Context) {
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req CreatePreorderCheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	resp, err := h.svc.QuotePreorder(c.Request.Context(), customerID, req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) QuoteReadyStock(c *gin.Context) {
	if h.checkout == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ready-stock checkout unavailable"})
		return
	}
	customerID, _ := auth.GetUserID(c)
	var req ReadyStockQuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	resp, err := h.checkout.Quote(c.Request.Context(), customerID, req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) SubmitPaymentAttempt(c *gin.Context) {
	if h.attempts == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "payment attempts unavailable"})
		return
	}
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req ManualPaymentAttemptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.attempts.Submit(c.Request.Context(), customerID, c.Param("id"), c.GetHeader("Idempotency-Key"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *Handler) GetMyOrder(c *gin.Context) {
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	order, err := h.svc.GetOrder(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	if order.CustomerID == nil || *order.CustomerID != customerID {
		h.writeError(c, ErrOrderNotFound)
		return
	}
	c.JSON(http.StatusOK, ToCustomerOrderDetailResponse(order))
}

func (h *Handler) ListMyPaymentAttempts(c *gin.Context) {
	if h.attempts == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "payment attempts unavailable"})
		return
	}
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	result, err := h.attempts.ListForOrder(c.Request.Context(), customerID, c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) CancelMyOrder(c *gin.Context) {
	if h.lifecycle == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ready-stock lifecycle unavailable"})
		return
	}
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	order, err := h.svc.GetOrder(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	if order.CustomerID == nil || *order.CustomerID != customerID {
		h.writeError(c, ErrOrderNotFound)
		return
	}
	var req cancelOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	response, err := h.lifecycle.Cancel(c.Request.Context(), order.ID, req.Reason, c.GetHeader("Idempotency-Key"), LifecycleActor{Type: "customer", ID: customerID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	if response.CustomerID == nil || *response.CustomerID != customerID {
		h.writeError(c, ErrOrderNotFound)
		return
	}
	status := http.StatusOK
	if response.CancellationPending {
		status = http.StatusAccepted
	}
	c.JSON(status, ToCustomerOrderDetailResponse(response))
}

func (h *Handler) VerifyPaymentAttempt(c *gin.Context) {
	if h.attempts == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "payment attempts unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	result, err := h.attempts.Verify(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) ListPendingPaymentAttempts(c *gin.Context) {
	if h.attempts == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "payment attempts unavailable"})
		return
	}
	result, err := h.attempts.ListPending(c.Request.Context(), 50)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) RejectPaymentAttempt(c *gin.Context) {
	if h.attempts == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "payment attempts unavailable"})
		return
	}
	actorID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req PaymentAttemptActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.attempts.Reject(c.Request.Context(), c.Param("id"), c.GetHeader("Idempotency-Key"), req.Reason, req.Note, LifecycleActor{Type: "admin", ID: actorID})
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) ListCoupons(c *gin.Context) {
	if h.coupons == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coupon management unavailable"})
		return
	}
	result, err := h.coupons.List(c.Request.Context(), c.Query("include_inactive") == "true")
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) CreateCoupon(c *gin.Context) {
	if h.coupons == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coupon management unavailable"})
		return
	}
	var req CouponCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.coupons.Create(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *Handler) UpdateCoupon(c *gin.Context) {
	if h.coupons == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "coupon management unavailable"})
		return
	}
	var req CouponCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	result, err := h.coupons.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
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
	if actorID, ok := auth.GetUserID(c); ok {
		req.ActorID = actorID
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

// --- Error Helper ---

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrOrderNotFound), errors.Is(err, ErrOrderItemNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, customer.ErrCustomerNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "customer not found"})
	case errors.Is(err, ErrDuplicateOrderNum),
		errors.Is(err, ErrInsufficientStock),
		errors.Is(err, inventory.ErrInsufficientAvailable):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, documents.ErrBusinessProfileIncomplete):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInvalidOrderStatus),
		errors.Is(err, ErrInvalidPaymentStatus),
		errors.Is(err, ErrInvalidOrderTransition),
		errors.Is(err, ErrInvalidPaymentTransition),
		errors.Is(err, ErrMixedFulfillmentTypes),
		errors.Is(err, ErrMixedDrops),
		errors.Is(err, ErrOrderNotModifiable),
		errors.Is(err, ErrInvalidPhoneNumber),
		errors.Is(err, ErrInvalidPricing),
		errors.Is(err, ErrDropNotLive),
		errors.Is(err, ErrPreorderVariantUnavailable),
		errors.Is(err, ErrInvalidPaymentPlan),
		errors.Is(err, ErrInvalidPaymentPlanForDrop),
		errors.Is(err, ErrInvalidDeliveryZone),
		errors.Is(err, ErrIdempotencyKeyRequired),
		errors.Is(err, ErrPaymentNotSettled),
		errors.Is(err, ErrAlreadyDispatched),
		errors.Is(err, ErrCatalogItemUnsellable),
		errors.Is(err, ErrReservationCoverage),
		errors.Is(err, inventory.ErrInsufficientOnHand),
		errors.Is(err, inventory.ErrIdempotencyConflict),
		errors.Is(err, ErrInvalidPaymentAmount),
		errors.Is(err, ErrCouponNotFound),
		errors.Is(err, ErrCouponInactive),
		errors.Is(err, ErrCouponNotEligible),
		errors.Is(err, ErrCouponUsageExceeded),
		errors.Is(err, ErrInvalidPaymentMethod),
		errors.Is(err, ErrPaymentMethodUnavailable),
		errors.Is(err, ErrPaymentAmountMismatch),
		errors.Is(err, ErrPaymentAttemptNotFound),
		errors.Is(err, ErrPaymentAttemptTransition),
		errors.Is(err, ErrPaymentRejectionReasonRequired),
		errors.Is(err, ErrPaymentRejectionReasonInvalid),
		errors.Is(err, ErrPaymentRejectionNoteTooLong),
		errors.Is(err, ErrDeliveryAttempt),
		errors.Is(err, ErrDeliveryFailureReason),
		errors.Is(err, ErrRefundExceedsPayment),
		errors.Is(err, ErrInvalidParentPayment),
		errors.Is(err, ErrPaymentExceedsAmountDue),
		errors.Is(err, ErrInvalidCODTransition),
		errors.Is(err, ErrInvalidReturnQuantity),
		errors.Is(err, ErrInvalidReturnDisposition),
		errors.Is(err, ErrInvalidExchange),
		errors.Is(err, customer.ErrInvalidPhone):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func (h *Handler) GetGuestOrder(c *gin.Context) {
	orderID := c.Param("id")
	c.Header("Cache-Control", "private, no-store")
	scheme, token, ok := strings.Cut(c.GetHeader("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || h.guestTokens == nil {
		h.writeError(c, ErrOrderNotFound)
		return
	}
	claims, err := h.guestTokens.Parse(token)
	if err != nil || claims.Type != guestOrderView || claims.UserID != orderID {
		h.writeError(c, ErrOrderNotFound)
		return
	}
	order, err := h.svc.GetOrder(c.Request.Context(), orderID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	detail := ToCustomerOrderDetailResponse(order)
	detail.DeliveryAddress, detail.Area, detail.District = "", "", ""
	c.JSON(http.StatusOK, detail)
}

func (h *Handler) TrackOrder(c *gin.Context) {
	orderNumber := strings.TrimSpace(c.Query("order_number"))
	phone := strings.TrimSpace(c.Query("phone"))
	if orderNumber == "" || phone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order_number and phone are required"})
		return
	}
	order, err := h.svc.GetOrderByNumber(c.Request.Context(), orderNumber)
	if err != nil {
		h.writeError(c, ErrOrderNotFound)
		return
	}
	normalized, err := customer.NormalizePhone(phone)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phone number"})
		return
	}
	if order.CustomerPhoneNormalized != normalized {
		h.writeError(c, ErrOrderNotFound)
		return
	}

	items := make([]CustomerOrderItemResponse, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, CustomerOrderItemResponse{
			ProductName:  item.ProductNameSnapshot,
			VariantLabel: item.VariantLabelSnapshot,
			TShirtType:   item.TshirtTypeSnapshot,
			Size:         item.SizeSnapshot,
			Color:        item.ColorSnapshot,
			UnitPrice:    item.UnitPrice,
			Quantity:     item.Quantity,
			LineTotal:    item.LineTotal,
		})
	}

	maskedPhone := order.CustomerPhoneRaw
	if len(maskedPhone) >= 11 {
		maskedPhone = maskedPhone[:3] + "****" + maskedPhone[len(maskedPhone)-4:]
	}

	timeline := []gin.H{
		{
			"status":      "pending_confirmation",
			"label":       "Order Placed",
			"description": "Order is pending stock confirmation",
			"completed":   true,
			"current":     order.OrderStatus == OrderStatusPendingConfirmation,
		},
	}
	if order.OrderStatus == OrderStatusConfirmed {
		timeline = append(timeline, gin.H{
			"status":      "confirmed",
			"label":       "Order Confirmed",
			"description": "Items reserved and prepared for fulfillment",
			"completed":   true,
			"current":     order.DeliveryStatus == DeliveryStatusNotReady,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"order_number":           order.OrderNumber,
		"order_type":             order.OrderType,
		"order_status":           order.OrderStatus,
		"payment_status":         order.PaymentStatus,
		"delivery_status":        order.DeliveryStatus,
		"created_at":             order.CreatedAt,
		"updated_at":             order.UpdatedAt,
		"subtotal":               order.Subtotal,
		"delivery_charge":        order.DeliveryCharge,
		"discount":               order.Discount,
		"total":                  order.Total,
		"amount_due":             order.AmountDue,
		"advance_required":       order.AdvanceRequired,
		"payment_plan":           order.PaymentPlan,
		"primary_payment_method": order.PrimaryPaymentMethod,
		"delivery_zone":          order.DeliveryZone,
		"district":               order.District,
		"area":                   order.Area,
		"delivery_address":       order.DeliveryAddress,
		"customer_name":          order.CustomerName,
		"customer_phone_masked":  maskedPhone,
		"items":                  items,
		"timeline":               timeline,
	})
}
