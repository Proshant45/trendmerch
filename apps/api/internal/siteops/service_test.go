package siteops

import (
	"testing"
	"time"
)

func TestValidateAnnouncementRequiresCompleteAction(t *testing.T) {
	label := "Shop"
	if err := validateAnnouncement(AnnouncementInput{Message: "New drop", ActionLabel: &label}); err != ErrInvalid {
		t.Fatalf("expected incomplete action to be invalid, got %v", err)
	}
	url := "/drops/new"
	if err := validateAnnouncement(AnnouncementInput{Message: "New drop", ActionLabel: &label, ActionURL: &url}); err != nil {
		t.Fatalf("expected complete action to be valid, got %v", err)
	}
}

func TestValidateAnnouncementRejectsInvalidSchedule(t *testing.T) {
	start := time.Now().UTC()
	end := start.Add(-time.Minute)
	if err := validateAnnouncement(AnnouncementInput{Message: "New drop", StartsAt: &start, EndsAt: &end}); err != ErrInvalid {
		t.Fatalf("expected invalid schedule, got %v", err)
	}
}

func TestNormalizeBangladeshSupportPhone(t *testing.T) {
	got, err := normalizePhone("01712-345678")
	if err != nil || got != "+8801712345678" {
		t.Fatalf("expected normalized phone, got %q / %v", got, err)
	}
	if _, err := normalizePhone("01234567890"); err != ErrInvalid {
		t.Fatalf("expected invalid operator prefix, got %v", err)
	}
}

func TestEmailNormalization(t *testing.T) {
	got, err := email(" Subscriber@Example.COM ")
	if err != nil || got != "subscriber@example.com" {
		t.Fatalf("expected normalized email, got %q / %v", got, err)
	}
}

func TestSupportLifecycleTransitions(t *testing.T) {
	if !validSupportTransition("open", "in_progress") || !validSupportTransition("resolved", "open") {
		t.Fatal("expected normal progression and reopening")
	}
	if validSupportTransition("open", "closed") || validSupportTransition("rejected", "open") {
		t.Fatal("expected skipped and rejected transitions to be blocked")
	}
}
