package siteops

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrInvalid = errors.New("invalid input")
var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")
var ErrBusinessProfileRequired = errors.New("save the business profile before adding social links")

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }
func newID() string                   { id, _ := uuid.NewV7(); return id.String() }
func cleanPtr(v *string) *string {
	if v == nil {
		return nil
	}
	x := strings.TrimSpace(*v)
	if x == "" {
		return nil
	}
	return &x
}

func validateAnnouncement(in AnnouncementInput) error {
	in.Message = strings.TrimSpace(in.Message)
	if len([]rune(in.Message)) < 1 || len([]rune(in.Message)) > 240 || in.SortOrder < 0 {
		return ErrInvalid
	}
	a, u := cleanPtr(in.ActionLabel), cleanPtr(in.ActionURL)
	if (a == nil) != (u == nil) {
		return ErrInvalid
	}
	if a != nil {
		parsed, err := url.ParseRequestURI(*u)
		if err != nil || (parsed.Scheme != "" && parsed.Scheme != "https") || len([]rune(*a)) > 80 {
			return ErrInvalid
		}
	}
	if in.StartsAt != nil && in.EndsAt != nil && !in.EndsAt.After(*in.StartsAt) {
		return ErrInvalid
	}
	return nil
}
func (s *Service) ListAnnouncements(ctx context.Context, public bool) ([]Announcement, error) {
	var out []Announcement
	q := s.db.WithContext(ctx).Order("sort_order,id")
	if public {
		now := time.Now().UTC()
		q = q.Where("enabled AND (starts_at IS NULL OR starts_at <= ?) AND (ends_at IS NULL OR ends_at > ?)", now, now)
	}
	return out, q.Find(&out).Error
}
func (s *Service) CreateAnnouncement(ctx context.Context, in AnnouncementInput) (*Announcement, error) {
	if err := validateAnnouncement(in); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	v := &Announcement{ID: newID(), Message: strings.TrimSpace(in.Message), ActionLabel: cleanPtr(in.ActionLabel), ActionURL: cleanPtr(in.ActionURL), Enabled: in.Enabled, StartsAt: in.StartsAt, EndsAt: in.EndsAt, SortOrder: in.SortOrder, CreatedAt: now, UpdatedAt: now}
	return v, s.db.WithContext(ctx).Create(v).Error
}
func (s *Service) UpdateAnnouncement(ctx context.Context, id string, in AnnouncementInput) (*Announcement, error) {
	var v Announcement
	if err := s.db.WithContext(ctx).First(&v, "id = ?", id).Error; err != nil {
		return nil, mapNotFound(err)
	}
	if err := validateAnnouncement(in); err != nil {
		return nil, err
	}
	v.Message = strings.TrimSpace(in.Message)
	v.ActionLabel = cleanPtr(in.ActionLabel)
	v.ActionURL = cleanPtr(in.ActionURL)
	v.Enabled = in.Enabled
	v.StartsAt = in.StartsAt
	v.EndsAt = in.EndsAt
	v.SortOrder = in.SortOrder
	v.UpdatedAt = time.Now().UTC()
	return &v, s.db.WithContext(ctx).Save(&v).Error
}
func (s *Service) DeleteAnnouncement(ctx context.Context, id string) error {
	r := s.db.WithContext(ctx).Delete(&Announcement{}, "id = ?", id)
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
func (s *Service) ReorderAnnouncements(ctx context.Context, ids []string) error {
	return s.reorder(ctx, "storefront_announcements", ids, "1=1")
}

func (s *Service) ListSocialLinks(ctx context.Context, public bool) ([]SocialLink, error) {
	var out []SocialLink
	q := s.db.WithContext(ctx).Order("sort_order,id")
	if public {
		q = q.Where("enabled")
	}
	return out, q.Find(&out).Error
}
func validPlatform(v string) bool {
	return v == "facebook" || v == "instagram" || v == "tiktok" || v == "youtube" || v == "whatsapp"
}
func validateSocial(in SocialLinkInput) error {
	u, err := url.ParseRequestURI(strings.TrimSpace(in.URL))
	if !validPlatform(strings.ToLower(strings.TrimSpace(in.Platform))) || err != nil || u.Scheme != "https" || in.SortOrder < 0 {
		return ErrInvalid
	}
	return nil
}
func (s *Service) profileID(ctx context.Context) (string, error) {
	var id string
	err := s.db.WithContext(ctx).Table("business_profiles").Select("id").Limit(1).Scan(&id).Error
	if err != nil || id == "" {
		return "", ErrBusinessProfileRequired
	}
	return id, nil
}
func (s *Service) CreateSocialLink(ctx context.Context, in SocialLinkInput) (*SocialLink, error) {
	if err := validateSocial(in); err != nil {
		return nil, err
	}
	pid, err := s.profileID(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	v := &SocialLink{ID: newID(), BusinessProfileID: pid, Platform: strings.ToLower(strings.TrimSpace(in.Platform)), URL: strings.TrimSpace(in.URL), Enabled: in.Enabled, SortOrder: in.SortOrder, CreatedAt: now, UpdatedAt: now}
	if err = s.db.WithContext(ctx).Create(v).Error; err != nil {
		return nil, ErrConflict
	}
	return v, nil
}
func (s *Service) UpdateSocialLink(ctx context.Context, id string, in SocialLinkInput) (*SocialLink, error) {
	if err := validateSocial(in); err != nil {
		return nil, err
	}
	var v SocialLink
	if err := s.db.WithContext(ctx).First(&v, "id = ?", id).Error; err != nil {
		return nil, mapNotFound(err)
	}
	v.Platform = strings.ToLower(strings.TrimSpace(in.Platform))
	v.URL = strings.TrimSpace(in.URL)
	v.Enabled = in.Enabled
	v.SortOrder = in.SortOrder
	v.UpdatedAt = time.Now().UTC()
	if err := s.db.WithContext(ctx).Save(&v).Error; err != nil {
		return nil, ErrConflict
	}
	return &v, nil
}
func (s *Service) DeleteSocialLink(ctx context.Context, id string) error {
	r := s.db.WithContext(ctx).Delete(&SocialLink{}, "id = ?", id)
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
func (s *Service) ReorderSocialLinks(ctx context.Context, ids []string) error {
	return s.reorder(ctx, "business_social_links", ids, "1=1")
}
func (s *Service) reorder(ctx context.Context, table string, ids []string, where string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current []string
		if err := tx.Table(table).Where(where).Order("id").Pluck("id", &current).Error; err != nil {
			return err
		}
		if len(current) != len(ids) {
			return ErrConflict
		}
		seen := map[string]bool{}
		for _, id := range ids {
			seen[id] = true
		}
		for _, id := range current {
			if !seen[id] {
				return ErrConflict
			}
		}
		if len(seen) != len(ids) {
			return ErrConflict
		}
		for i, id := range ids {
			if err := tx.Table(table).Where("id = ?", id).Updates(map[string]any{"sort_order": i, "updated_at": time.Now().UTC()}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func token() (string, string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw := hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(sum[:]), nil
}
func email(v string) (string, error) {
	v = strings.ToLower(strings.TrimSpace(v))
	a, err := mail.ParseAddress(v)
	if err != nil || a.Address != v || len(v) > 320 {
		return "", ErrInvalid
	}
	return v, nil
}
func (s *Service) Subscribe(ctx context.Context, in SubscribeInput) (string, error) {
	e, err := email(in.Email)
	if err != nil {
		return "", err
	}
	source := strings.TrimSpace(in.Source)
	if source == "" {
		source = "footer"
	}
	var raw string
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sub Subscription
		find := tx.Where("email = ?", e).First(&sub).Error
		now := time.Now().UTC()
		event := "subscribed"
		if errors.Is(find, gorm.ErrRecordNotFound) {
			r, h, x := token()
			if x != nil {
				return x
			}
			raw = r
			sub = Subscription{ID: newID(), Email: e, Status: "active", UnsubscribeTokenHash: h, Source: source, ConsentedAt: now, CreatedAt: now, UpdatedAt: now}
			if x = tx.Create(&sub).Error; x != nil {
				return x
			}
		} else if find != nil {
			return find
		} else {
			if sub.Status == "active" {
				return nil
			}
			r, h, x := token()
			if x != nil {
				return x
			}
			raw = r
			event = "reactivated"
			sub.Status = "active"
			sub.UnsubscribeTokenHash = h
			sub.Source = source
			sub.ConsentedAt = now
			sub.UnsubscribedAt = nil
			sub.UpdatedAt = now
			if x = tx.Save(&sub).Error; x != nil {
				return x
			}
		}
		return tx.Create(&SubscriptionEvent{ID: newID(), SubscriptionID: sub.ID, EventType: event, Source: source, ActorType: "public", OccurredAt: now}).Error
	})
	return raw, err
}
func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
func (s *Service) Unsubscribe(ctx context.Context, raw, actorType string, actorID *string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sub Subscription
		if err := tx.Where("unsubscribe_token_hash = ?", hashToken(raw)).First(&sub).Error; err != nil {
			return mapNotFound(err)
		}
		if sub.Status == "unsubscribed" {
			return nil
		}
		now := time.Now().UTC()
		sub.Status = "unsubscribed"
		sub.UnsubscribedAt = &now
		sub.UpdatedAt = now
		if err := tx.Save(&sub).Error; err != nil {
			return err
		}
		return tx.Create(&SubscriptionEvent{ID: newID(), SubscriptionID: sub.ID, EventType: "unsubscribed", Source: "self_service", ActorType: actorType, ActorID: actorID, OccurredAt: now}).Error
	})
}
func (s *Service) SetSubscriptionStatus(ctx context.Context, id, status, source, actor string, consentedAt *time.Time) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sub Subscription
		if err := tx.First(&sub, "id = ?", id).Error; err != nil {
			return mapNotFound(err)
		}
		if sub.Status == status {
			return nil
		}
		now := time.Now().UTC()
		event := "unsubscribed"
		if status == "active" {
			if strings.TrimSpace(source) == "" || consentedAt == nil || consentedAt.After(now) {
				return ErrInvalid
			}
			raw, hash, err := token()
			if err != nil {
				return err
			}
			_ = raw
			sub.Status, sub.Source, sub.ConsentedAt, sub.UnsubscribedAt, sub.UnsubscribeTokenHash = "active", strings.TrimSpace(source), consentedAt.UTC(), nil, hash
			event = "reactivated"
		} else if status == "unsubscribed" {
			sub.Status, sub.UnsubscribedAt = "unsubscribed", &now
			source = "admin"
		} else {
			return ErrInvalid
		}
		sub.UpdatedAt = now
		if err := tx.Save(&sub).Error; err != nil {
			return err
		}
		return tx.Create(&SubscriptionEvent{ID: newID(), SubscriptionID: sub.ID, EventType: event, Source: source, ActorType: "admin", ActorID: &actor, OccurredAt: now}).Error
	})
}
func (s *Service) ListSubscriptions(ctx context.Context, status, query string) ([]Subscription, error) {
	var out []Subscription
	q := s.db.WithContext(ctx).Order("created_at DESC")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if query != "" {
		q = q.Where("email ILIKE ?", "%"+strings.TrimSpace(query)+"%")
	}
	return out, q.Find(&out).Error
}
func (s *Service) AuditExport(ctx context.Context, actor string, filters map[string]string, count int) error {
	meta, _ := json.Marshal(map[string]any{"filters": filters, "row_count": count})
	return s.db.WithContext(ctx).Exec("INSERT INTO admin_audit_events(id,actor_user_id,action,resource_type,metadata) VALUES (?,?,?,?,?::jsonb)", newID(), actor, "export", "email_subscription", string(meta)).Error
}

func normalizePhone(v string) (string, error) {
	x := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(v))
	if strings.HasPrefix(x, "+88") {
		x = strings.TrimPrefix(x, "+88")
	} else if strings.HasPrefix(x, "88") {
		x = strings.TrimPrefix(x, "88")
	}
	if len(x) != 11 || !strings.HasPrefix(x, "01") || x[2] < '3' || x[2] > '9' {
		return "", ErrInvalid
	}
	for _, r := range x {
		if r < '0' || r > '9' {
			return "", ErrInvalid
		}
	}
	return "+88" + x, nil
}
func validCategory(v string) bool {
	return v == "general" || v == "account" || v == "order" || v == "payment" || v == "delivery" || v == "return"
}
func (s *Service) nextSupportNumber(ctx context.Context, tx *gorm.DB) (string, error) {
	loc, _ := time.LoadLocation("Asia/Dhaka")
	year := time.Now().In(loc).Year()
	var n int64
	err := tx.WithContext(ctx).Raw("INSERT INTO support_request_counters(request_year,last_value) VALUES (?,1) ON CONFLICT (request_year) DO UPDATE SET last_value=support_request_counters.last_value+1 RETURNING last_value", year).Scan(&n).Error
	return fmt.Sprintf("TM-SUP-%d-%06d", year, n), err
}
func (s *Service) CreateSupport(ctx context.Context, in CreateSupportInput, customerID *string) (*SupportRequest, error) {
	name := strings.TrimSpace(in.Name)
	em, err := email(in.Email)
	if err != nil {
		return nil, err
	}
	phone, err := normalizePhone(in.Phone)
	if err != nil || len([]rune(name)) < 1 || len([]rune(name)) > 120 || !validCategory(in.Category) || len([]rune(strings.TrimSpace(in.Message))) < 1 || len([]rune(strings.TrimSpace(in.Message))) > 4000 {
		return nil, ErrInvalid
	}
	v := &SupportRequest{ID: newID(), CustomerID: customerID, ClaimedOrderNumber: strings.TrimSpace(in.ClaimedOrderNumber), Name: name, Email: em, PhoneRaw: strings.TrimSpace(in.Phone), PhoneNormalized: phone, Category: in.Category, Message: strings.TrimSpace(in.Message), Status: "open", Priority: "normal", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ref, x := s.nextSupportNumber(ctx, tx)
		if x != nil {
			return x
		}
		v.ReferenceNumber = ref
		if customerID != nil && v.ClaimedOrderNumber != "" {
			var oid string
			x = tx.Table("orders").Select("id").Where("customer_id = ? AND order_number = ?", *customerID, v.ClaimedOrderNumber).Scan(&oid).Error
			if x != nil {
				return x
			}
			if oid != "" {
				v.OrderID = &oid
			}
		}
		return tx.Create(v).Error
	})
	return v, err
}
func (s *Service) ListSupport(ctx context.Context, status, query string, customerID *string) ([]SupportRequest, error) {
	var out []SupportRequest
	q := s.db.WithContext(ctx).Order("created_at DESC")
	if customerID != nil {
		q = q.Where("customer_id = ?", *customerID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if query != "" {
		x := "%" + strings.TrimSpace(query) + "%"
		q = q.Where("reference_number ILIKE ? OR email ILIKE ? OR phone_normalized ILIKE ?", x, x, x)
	}
	return out, q.Find(&out).Error
}
func (s *Service) GetSupport(ctx context.Context, id string, customerID *string) (*SupportRequest, error) {
	var v SupportRequest
	q := s.db.WithContext(ctx).Preload("Entries", func(db *gorm.DB) *gorm.DB { return db.Order("created_at") })
	if customerID != nil {
		q = q.Where("customer_id = ?", *customerID)
	}
	if err := q.First(&v, "id = ?", id).Error; err != nil {
		return nil, mapNotFound(err)
	}
	return &v, nil
}
func (s *Service) UpdateSupport(ctx context.Context, id string, in UpdateSupportInput, actor string) (*SupportRequest, error) {
	v, err := s.GetSupport(ctx, id, nil)
	if err != nil {
		return nil, err
	}
	if in.Status != nil {
		st := *in.Status
		if st != "open" && st != "in_progress" && st != "waiting_for_customer" && st != "resolved" && st != "closed" && st != "rejected" {
			return nil, ErrInvalid
		}
		if st != v.Status && !validSupportTransition(v.Status, st) {
			return nil, ErrConflict
		}
		v.Status = st
		if st == "rejected" {
			if in.RejectionDisposition == nil {
				return nil, ErrInvalid
			}
			v.RejectionDisposition = in.RejectionDisposition
		} else {
			v.RejectionDisposition = nil
		}
		now := time.Now().UTC()
		if st == "resolved" {
			v.ResolvedAt = &now
		}
		if st == "closed" {
			v.ClosedAt = &now
		}
		if st == "open" {
			v.ResolvedAt, v.ClosedAt = nil, nil
		}
	}
	if in.Priority != nil {
		p := *in.Priority
		if p != "low" && p != "normal" && p != "high" && p != "urgent" {
			return nil, ErrInvalid
		}
		v.Priority = p
	}
	if in.AssignedUserID != nil {
		if *in.AssignedUserID == "" {
			v.AssignedUserID = nil
		} else {
			var count int64
			s.db.WithContext(ctx).Table("users u").Joins("JOIN admin_permissions ap ON ap.user_id=u.id AND ap.permission='support.manage'").Where("u.id=? AND u.status='active'", *in.AssignedUserID).Count(&count)
			if count == 0 {
				return nil, ErrInvalid
			}
			v.AssignedUserID = in.AssignedUserID
		}
	}
	if in.OrderID != nil {
		if *in.OrderID == "" {
			v.OrderID = nil
		} else {
			v.OrderID = in.OrderID
		}
	}
	v.NextFollowUpAt = in.NextFollowUpAt
	v.UpdatedAt = time.Now().UTC()
	meta, _ := json.Marshal(in)
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if x := tx.Save(v).Error; x != nil {
			return x
		}
		return tx.Exec("INSERT INTO admin_audit_events(id,actor_user_id,action,resource_type,resource_id,metadata) VALUES (?,?,?,?,?,?::jsonb)", newID(), actor, "update", "support_request", id, string(meta)).Error
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}
func validSupportTransition(from, to string) bool {
	allowed := map[string]map[string]bool{
		"open":                 {"in_progress": true, "rejected": true},
		"in_progress":          {"waiting_for_customer": true, "resolved": true, "rejected": true},
		"waiting_for_customer": {"in_progress": true, "resolved": true, "rejected": true},
		"resolved":             {"closed": true, "open": true},
		"closed":               {"open": true},
		"rejected":             {},
	}
	return allowed[from][to]
}
func (s *Service) AddSupportEntry(ctx context.Context, id string, in SupportEntryInput, actor string) (*SupportEntry, error) {
	body := strings.TrimSpace(in.Body)
	if len([]rune(body)) < 1 || len([]rune(body)) > 2000 || (in.EntryType != "internal_note" && in.EntryType != "contact_event") {
		return nil, ErrInvalid
	}
	if in.EntryType == "internal_note" {
		in.Channel = nil
		in.Outcome = nil
	} else {
		if in.Channel == nil {
			return nil, ErrInvalid
		}
		c := *in.Channel
		if c != "phone" && c != "email" && c != "whatsapp" && c != "social" && c != "other" {
			return nil, ErrInvalid
		}
	}
	var count int64
	s.db.WithContext(ctx).Model(&SupportRequest{}).Where("id = ?", id).Count(&count)
	if count == 0 {
		return nil, ErrNotFound
	}
	v := &SupportEntry{ID: newID(), SupportRequestID: id, EntryType: in.EntryType, Body: body, Channel: in.Channel, Outcome: cleanPtr(in.Outcome), CreatedBy: actor, CreatedAt: time.Now().UTC()}
	return v, s.db.WithContext(ctx).Create(v).Error
}
func mapNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}
