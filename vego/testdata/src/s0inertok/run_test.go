package s0inertok

import "testing"

func TestS0InertOk(t *testing.T) {
	if got := third(); got != 3 {
		t.Fatalf("third() = %d, want 3", got)
	}
}
