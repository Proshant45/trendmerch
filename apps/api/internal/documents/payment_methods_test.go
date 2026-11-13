package documents

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestNormalizeManualPaymentMethods(t *testing.T) {
	methods, err := normalizeManualPaymentMethods([]ManualPaymentMethodInput{
		{Method: ManualPaymentBKash, Enabled: true, DisplayLabel: " bKash ", Destination: "01712-345678", Instructions: " Send Money "},
		{Method: ManualPaymentNagad, Enabled: false, DisplayLabel: "Nagad"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if methods[0].DisplayLabel != "bKash" || methods[0].Instructions != "Send Money" {
		t.Fatalf("expected normalized display fields, got %#v", methods[0])
	}
}

func TestNormalizeManualPaymentMethodsRejectsUnsafeConfiguration(t *testing.T) {
	cases := [][]ManualPaymentMethodInput{
		{{Method: ManualPaymentBKash, Enabled: true, DisplayLabel: "bKash"}, {Method: ManualPaymentNagad, DisplayLabel: "Nagad"}},
		{{Method: ManualPaymentBKash, DisplayLabel: "bKash", Destination: "not-a-wallet"}, {Method: ManualPaymentNagad, DisplayLabel: "Nagad"}},
		{{Method: ManualPaymentBKash, DisplayLabel: "bKash"}, {Method: ManualPaymentBKash, DisplayLabel: "Duplicate"}},
	}
	for _, input := range cases {
		if _, err := normalizeManualPaymentMethods(input); !errors.Is(err, ErrInvalidPaymentConfiguration) {
			t.Fatalf("expected invalid configuration, got %v", err)
		}
	}
}

func TestPublicManualPaymentMethodHasDisplayFieldsOnly(t *testing.T) {
	public := PublicManualPaymentMethod{Method: ManualPaymentBKash, DisplayLabel: "bKash", Destination: "01712345678", Instructions: "Send Money"}
	body, err := json.Marshal(public)
	if err != nil {
		t.Fatal(err)
	}
	serialized := string(body)
	for _, forbidden := range []string{"enabled", "created_at", "updated_at", "secret", "credential"} {
		if strings.Contains(serialized, forbidden) {
			t.Fatalf("public response leaked %q: %s", forbidden, serialized)
		}
	}
}

func TestPublicManualPaymentMethodsOmitDisabledMethods(t *testing.T) {
	methods := toPublicManualPaymentMethods([]ManualPaymentMethod{
		{Method: ManualPaymentBKash, Enabled: true, DisplayLabel: "bKash", Destination: "01712345678"},
		{Method: ManualPaymentNagad, Enabled: false, DisplayLabel: "Nagad", Destination: "01812345678"},
	})
	if len(methods) != 1 || methods[0].Method != ManualPaymentBKash {
		t.Fatalf("expected only enabled bKash method, got %#v", methods)
	}
	if empty := toPublicManualPaymentMethods(nil); len(empty) != 0 {
		t.Fatalf("expected no configured methods, got %#v", empty)
	}
}
