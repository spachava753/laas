package s2f17b

import "testing"

func TestS2F17BRuntimeBreach(t *testing.T) {
	if x >= 0 || y >= 0 || z >= 0 {
		t.Fatalf("expected x, y, z < 0 at runtime, got %d, %d, %d", x, y, z)
	}
}
