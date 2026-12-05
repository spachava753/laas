package s2f17a

import "testing"

func TestS2F17ARuntimeBreach(t *testing.T) {
	if got := ReadN(); got >= 0 {
		t.Fatalf("expected ReadN() < 0 at runtime, got %d", got)
	}
}
