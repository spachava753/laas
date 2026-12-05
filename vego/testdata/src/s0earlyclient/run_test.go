package s0earlyclient

import (
	"s0earlylib"
	"testing"
)

func TestS0EarlyClaims(t *testing.T) {
	if got := UseGood(0); got <= 0 {
		t.Fatalf("UseGood() = %d, want > 0", got)
	}
	if got := UseGood2(0); got <= 0 {
		t.Fatalf("UseGood2() = %d, want > 0", got)
	}
	UseGoodW()
	// Confirm the refused variables violate their contracts at runtime.
	if got := s0earlylib.Bad(); got > 0 {
		t.Fatalf("expected s0earlylib.Bad() <= 0, got %d", got)
	}
	if got := s0earlylib.Bad2(); got > 0 {
		t.Fatalf("expected s0earlylib.Bad2() <= 0, got %d", got)
	}
}
