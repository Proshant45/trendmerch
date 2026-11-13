package siteops

import (
	"encoding/csv"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"trendmerch-api/internal/auth"
)

type rateBucket struct {
	started time.Time
	count   int
}
type Handler struct {
	service *Service
	mu      sync.Mutex
	rates   map[string]rateBucket
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{service: NewService(db), rates: map[string]rateBucket{}}
}
func (h *Handler) limited(c *gin.Context, key string, limit int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	v := h.rates[c.ClientIP()+":"+key]
	if now.Sub(v.started) > time.Hour {
		v = rateBucket{started: now}
	}
	v.count++
	h.rates[c.ClientIP()+":"+key] = v
	return v.count > limit
}
func bind(c *gin.Context, v any) bool {
	if c.Request.ContentLength > 16*1024 {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request too large"})
		return false
	}
	if err := c.ShouldBindJSON(v); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return false
	}
	return true
}
func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrBusinessProfileRequired):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func (h *Handler) StorefrontConfiguration(c *gin.Context) {
	ann, err := h.service.ListAnnouncements(c, true)
	if err != nil {
		fail(c, err)
		return
	}
	links, err := h.service.ListSocialLinks(c, true)
	if err != nil {
		fail(c, err)
		return
	}
	var row struct{ TradingName, Address, Phone, Email, LogoURL, TradeLicenseNumber string }
	err = h.service.db.WithContext(c).Table("business_profiles").Select("trading_name,address,phone,COALESCE(email,'') email,COALESCE(logo_url,'') logo_url,COALESCE(trade_license_number,'') trade_license_number").Limit(1).Scan(&row).Error
	var profile *PublicBusinessProfile
	if err == nil && row.TradingName != "" {
		profile = &PublicBusinessProfile{TradingName: row.TradingName, Address: row.Address, Phone: row.Phone, Email: row.Email, LogoURL: row.LogoURL, TradeLicenseNumber: row.TradeLicenseNumber, SocialLinks: links}
	}
	c.JSON(http.StatusOK, StorefrontConfiguration{BusinessProfile: profile, Announcements: ann})
}
func (h *Handler) ListAnnouncements(c *gin.Context) {
	v, e := h.service.ListAnnouncements(c, false)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": v})
}
func (h *Handler) CreateAnnouncement(c *gin.Context) {
	var in AnnouncementInput
	if !bind(c, &in) {
		return
	}
	v, e := h.service.CreateAnnouncement(c, in)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusCreated, v)
}
func (h *Handler) UpdateAnnouncement(c *gin.Context) {
	var in AnnouncementInput
	if !bind(c, &in) {
		return
	}
	v, e := h.service.UpdateAnnouncement(c, c.Param("id"), in)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *Handler) DeleteAnnouncement(c *gin.Context) {
	if e := h.service.DeleteAnnouncement(c, c.Param("id")); e != nil {
		fail(c, e)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *Handler) ReorderAnnouncements(c *gin.Context) {
	var in OrderInput
	if !bind(c, &in) {
		return
	}
	if e := h.service.ReorderAnnouncements(c, in.IDs); e != nil {
		fail(c, e)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *Handler) ListSocialLinks(c *gin.Context) {
	v, e := h.service.ListSocialLinks(c, false)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": v})
}
func (h *Handler) CreateSocialLink(c *gin.Context) {
	var in SocialLinkInput
	if !bind(c, &in) {
		return
	}
	v, e := h.service.CreateSocialLink(c, in)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusCreated, v)
}
func (h *Handler) UpdateSocialLink(c *gin.Context) {
	var in SocialLinkInput
	if !bind(c, &in) {
		return
	}
	v, e := h.service.UpdateSocialLink(c, c.Param("id"), in)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *Handler) DeleteSocialLink(c *gin.Context) {
	if e := h.service.DeleteSocialLink(c, c.Param("id")); e != nil {
		fail(c, e)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *Handler) ReorderSocialLinks(c *gin.Context) {
	var in OrderInput
	if !bind(c, &in) {
		return
	}
	if e := h.service.ReorderSocialLinks(c, in.IDs); e != nil {
		fail(c, e)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Subscribe(c *gin.Context) {
	var in SubscribeInput
	if !bind(c, &in) {
		return
	}
	normalized, _ := email(in.Email)
	if h.limited(c, "subscribe:"+normalized, 20) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
		return
	}
	_, e := h.service.Subscribe(c, in)
	if e != nil && errors.Is(e, ErrInvalid) {
		fail(c, e)
		return
	}
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "If the address is valid, it is now subscribed."})
}
func (h *Handler) Unsubscribe(c *gin.Context) {
	if h.limited(c, "unsubscribe", 30) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
		return
	}
	e := h.service.Unsubscribe(c, c.Param("token"), "public", nil)
	if e != nil && !errors.Is(e, ErrNotFound) {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "The subscription is inactive."})
}
func (h *Handler) ListSubscriptions(c *gin.Context) {
	v, e := h.service.ListSubscriptions(c, c.Query("status"), c.Query("q"))
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": v})
}
func (h *Handler) ExportSubscriptions(c *gin.Context) {
	v, e := h.service.ListSubscriptions(c, c.Query("status"), c.Query("q"))
	if e != nil {
		fail(c, e)
		return
	}
	actor, _ := auth.GetUserID(c)
	if e := h.service.AuditExport(c, actor, map[string]string{"status": c.Query("status"), "q": c.Query("q")}, len(v)); e != nil {
		fail(c, e)
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=subscribers.csv")
	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{"email", "status", "source", "consented_at", "unsubscribed_at"})
	for _, x := range v {
		u := ""
		if x.UnsubscribedAt != nil {
			u = x.UnsubscribedAt.Format(time.RFC3339)
		}
		_ = w.Write([]string{x.Email, x.Status, x.Source, x.ConsentedAt.Format(time.RFC3339), u})
	}
	w.Flush()
}
func (h *Handler) AdminUnsubscribe(c *gin.Context) {
	actor, _ := auth.GetUserID(c)
	if e := h.service.SetSubscriptionStatus(c, c.Param("id"), "unsubscribed", "admin", actor, nil); e != nil {
		fail(c, e)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *Handler) AdminReactivate(c *gin.Context) {
	var in ReactivateSubscriptionInput
	if !bind(c, &in) {
		return
	}
	actor, _ := auth.GetUserID(c)
	if e := h.service.SetSubscriptionStatus(c, c.Param("id"), "active", in.ConsentSource, actor, &in.ConsentedAt); e != nil {
		fail(c, e)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) CreateSupport(c *gin.Context) {
	var in CreateSupportInput
	if !bind(c, &in) {
		return
	}
	phone, _ := normalizePhone(in.Phone)
	normalizedEmail, _ := email(in.Email)
	if h.limited(c, "support:"+phone+":"+normalizedEmail, 10) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
		return
	}
	v, e := h.service.CreateSupport(c, in, nil)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"reference_number": v.ReferenceNumber})
}
func (h *Handler) CreateMySupport(c *gin.Context) {
	var in CreateSupportInput
	if !bind(c, &in) {
		return
	}
	id, _ := auth.GetUserID(c)
	v, e := h.service.CreateSupport(c, in, &id)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": v.ID, "reference_number": v.ReferenceNumber, "status": v.Status})
}
func customerView(v SupportRequest) gin.H {
	return gin.H{"id": v.ID, "reference_number": v.ReferenceNumber, "claimed_order_number": v.ClaimedOrderNumber, "name": v.Name, "email": v.Email, "phone": v.PhoneRaw, "category": v.Category, "message": v.Message, "status": v.Status, "created_at": v.CreatedAt, "updated_at": v.UpdatedAt}
}
func (h *Handler) ListMySupport(c *gin.Context) {
	id, _ := auth.GetUserID(c)
	v, e := h.service.ListSupport(c, "", "", &id)
	if e != nil {
		fail(c, e)
		return
	}
	out := make([]gin.H, len(v))
	for i := range v {
		out[i] = customerView(v[i])
	}
	c.JSON(http.StatusOK, gin.H{"data": out})
}
func (h *Handler) GetMySupport(c *gin.Context) {
	id, _ := auth.GetUserID(c)
	v, e := h.service.GetSupport(c, c.Param("id"), &id)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, customerView(*v))
}
func (h *Handler) ListSupport(c *gin.Context) {
	v, e := h.service.ListSupport(c, c.Query("status"), c.Query("q"), nil)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": v})
}
func (h *Handler) GetSupport(c *gin.Context) {
	v, e := h.service.GetSupport(c, c.Param("id"), nil)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *Handler) UpdateSupport(c *gin.Context) {
	var in UpdateSupportInput
	if !bind(c, &in) {
		return
	}
	actor, _ := auth.GetUserID(c)
	v, e := h.service.UpdateSupport(c, c.Param("id"), in, actor)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusOK, v)
}
func (h *Handler) AddSupportEntry(c *gin.Context) {
	var in SupportEntryInput
	if !bind(c, &in) {
		return
	}
	actor, _ := auth.GetUserID(c)
	v, e := h.service.AddSupportEntry(c, c.Param("id"), in, actor)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(http.StatusCreated, v)
}
