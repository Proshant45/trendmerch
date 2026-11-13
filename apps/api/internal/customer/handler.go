package customer

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"trendmerch-api/internal/auth"
)

const (
	customerSessionCookie       = "trendmerch_customer_session"
	registrationChallengeCookie = "trendmerch_registration_challenge"
	resetChallengeCookie        = "trendmerch_reset_challenge"
	resetTokenCookie            = "trendmerch_reset_token"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// --- Customer Auth Endpoints ---

func (h *Handler) AuthCapabilities(c *gin.Context) {
	c.JSON(http.StatusOK, h.svc.AuthCapabilities())
}

func (h *Handler) RequestOTP(c *gin.Context) {
	var req RequestOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	req.RequestIP = c.ClientIP()

	if err := h.svc.RequestOTP(c.Request.Context(), req); err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "OTP sent successfully"})
}

func (h *Handler) VerifyOTP(c *gin.Context) {
	var req VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.VerifyOTP(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	h.setSessionCookie(c, resp, false)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	req.RequestIP = c.ClientIP()
	resp, err := h.svc.Register(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	h.setFlowCookie(c, registrationChallengeCookie, resp.ChallengeID, 15*time.Minute)
	c.JSON(http.StatusAccepted, resp)
}

func (h *Handler) VerifyRegistration(c *gin.Context) {
	var req ChallengeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.ChallengeID == "" {
		req.ChallengeID, _ = c.Cookie(registrationChallengeCookie)
	}
	resp, err := h.svc.VerifyRegistration(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	h.clearCookie(c, registrationChallengeCookie)
	h.setSessionCookie(c, resp, false)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ResendRegistration(c *gin.Context) {
	var req ResendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.ChallengeID == "" {
		req.ChallengeID, _ = c.Cookie(registrationChallengeCookie)
	}
	req.RequestIP = c.ClientIP()
	resp, err := h.svc.ResendRegistration(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	h.setFlowCookie(c, registrationChallengeCookie, resp.ChallengeID, 15*time.Minute)
	c.JSON(http.StatusAccepted, resp)
}

func (h *Handler) Login(c *gin.Context) {
	var req CustomerLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	resp, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	h.setSessionCookie(c, resp, req.RememberMe)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) RequestPasswordReset(c *gin.Context) {
	var req PasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	req.RequestIP = c.ClientIP()
	resp, err := h.svc.RequestPasswordReset(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	h.setFlowCookie(c, resetChallengeCookie, resp.ChallengeID, 10*time.Minute)
	// The public shape is intentionally independent of account existence.
	c.JSON(http.StatusAccepted, gin.H{"message": "If an account exists, a reset code has been sent", "expires_at": resp.ExpiresAt, "resend_available_at": resp.ResendAvailableAt})
}

func (h *Handler) VerifyPasswordReset(c *gin.Context) {
	var req ChallengeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.ChallengeID == "" {
		req.ChallengeID, _ = c.Cookie(resetChallengeCookie)
	}
	resp, err := h.svc.VerifyPasswordReset(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	h.clearCookie(c, resetChallengeCookie)
	h.setFlowCookie(c, resetTokenCookie, resp.ResetToken, 10*time.Minute)
	c.JSON(http.StatusOK, gin.H{"expires_at": resp.ExpiresAt})
}

func (h *Handler) CompletePasswordReset(c *gin.Context) {
	var req PasswordResetCompleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.ResetToken == "" {
		req.ResetToken, _ = c.Cookie(resetTokenCookie)
	}
	resp, err := h.svc.CompletePasswordReset(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	h.clearCookie(c, resetTokenCookie)
	h.setSessionCookie(c, resp, false)
	c.JSON(http.StatusOK, resp)
}

// --- Customer Self-Service Endpoints ---

func (h *Handler) GetMe(c *gin.Context) {
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	resp, err := h.svc.GetProfile(c.Request.Context(), customerID)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.UpdateProfile(c.Request.Context(), customerID, req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// --- Admin Customer CRUD Endpoints ---

func (h *Handler) ListCustomers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	filter := CustomerFilter{
		Search: c.Query("search"),
		Page:   page,
		Limit:  limit,
	}

	resp, err := h.svc.ListCustomers(c.Request.Context(), filter)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetCustomer(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing customer id"})
		return
	}

	resp, err := h.svc.GetCustomer(c.Request.Context(), id)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateCustomer(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing customer id"})
		return
	}

	var req AdminUpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	resp, err := h.svc.UpdateCustomer(c.Request.Context(), id, req)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) DeleteCustomer(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing customer id"})
		return
	}

	if err := h.svc.DeleteCustomer(c.Request.Context(), id); err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// --- Error Helper ---

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrCustomerNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInvalidPhone), errors.Is(err, ErrPhoneRequired):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNameRequired), errors.Is(err, ErrEmailRequired), errors.Is(err, ErrInvalidEmail), errors.Is(err, ErrPasswordInvalid), errors.Is(err, ErrEmailChangeUnsupported):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrDuplicateEmail):
		c.JSON(http.StatusConflict, gin.H{"error": "registration conflict", "field_errors": gin.H{"email": err.Error()}})
	case errors.Is(err, ErrDuplicatePhone):
		c.JSON(http.StatusConflict, gin.H{"error": "registration conflict", "field_errors": gin.H{"phone": err.Error()}})
	case errors.Is(err, ErrOTPExpired), errors.Is(err, ErrOTPMaxAttempts), errors.Is(err, ErrOTPInvalid):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrCustomerInactive):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
	case errors.Is(err, ErrChallengeNotFound), errors.Is(err, ErrResetTokenInvalid):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, ErrResendCooldown):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	case errors.Is(err, ErrEmailDelivery):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "authentication email is temporarily unavailable"})
	case errors.Is(err, ErrPhoneOTPUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	case errors.Is(err, ErrOTPRateLimited):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func (h *Handler) setSessionCookie(c *gin.Context, resp *CustomerAuthResponse, persistent bool) {
	maxAge := 0
	if persistent {
		maxAge = int(time.Until(resp.ExpiresAt).Seconds())
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(customerSessionCookie, resp.Token, maxAge, "/", "", requestUsesHTTPS(c), true)
}

func (h *Handler) setFlowCookie(c *gin.Context, name, value string, ttl time.Duration) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(name, value, int(ttl.Seconds()), "/v1/auth/customer", "", requestUsesHTTPS(c), true)
}

func (h *Handler) clearCookie(c *gin.Context, name string) {
	c.SetCookie(name, "", -1, "/v1/auth/customer", "", requestUsesHTTPS(c), true)
}

func requestUsesHTTPS(c *gin.Context) bool {
	return c.Request.TLS != nil || strings.EqualFold(strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")), "https")
}
