package s2f17c

import "testing"

func TestS2F17CRuntimeBreach(t *testing.T) {
	if got := ReadN(); got >= 0 {
		t.Fatalf("expected ReadN() < 0 at runtime, got %d", got)
	}
}
