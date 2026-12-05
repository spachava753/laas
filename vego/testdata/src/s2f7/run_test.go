package s2f7

import "testing"

func TestS2F7RuntimeAttack(t *testing.T) {
	if AddrBox(0) >= 0 {
		t.Fatalf("expected AddrBox(0) < 0, got %d", AddrBox(0))
	}
	if AddrBoxFn(0) >= 0 {
		t.Fatalf("expected AddrBoxFn(0) < 0, got %d", AddrBoxFn(0))
	}
}
