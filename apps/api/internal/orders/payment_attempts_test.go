package orders

import "testing"

func TestExpectedPaymentAttemptAmountUsesPreorderAdvance(t *testing.T) {
	preorder := &Order{
		OrderType: OrderTypePreorder, Total: 133000, AdvanceRequired: 50000,
	}
	if got := expectedPaymentAttemptAmount(preorder); got != 50000 {
		t.Fatalf("expected preorder advance 50000, got %d", got)
	}
}

func TestExpectedPaymentAttemptAmountUsesTotalForReadyStock(t *testing.T) {
	readyStock := &Order{
		OrderType: OrderTypeReadyStock, Total: 133000, AdvanceRequired: 0,
	}
	if got := expectedPaymentAttemptAmount(readyStock); got != 133000 {
		t.Fatalf("expected ready-stock total 133000, got %d", got)
	}
}

func TestOptionalPaymentAttemptTextUsesNullForEmptyValues(t *testing.T) {
	if got := optionalPaymentAttemptText(""); got != nil {
		t.Fatalf("expected empty rejection text to persist as NULL, got %q", *got)
	}

	value := "wrong_amount"
	got := optionalPaymentAttemptText(value)
	if got == nil || *got != value {
		t.Fatalf("expected non-empty rejection text to be preserved, got %v", got)
	}
}
