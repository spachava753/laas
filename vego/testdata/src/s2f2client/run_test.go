package s2f2client

import "testing"

func TestS2F2AliasAttack(t *testing.T) {
	if UseAlias(0) >= 0 {
		t.Fatalf("expected UseAlias(0) < 0, got %d", UseAlias(0))
	}
	if UseHolder(0) >= 0 {
		t.Fatalf("expected UseHolder(0) < 0, got %d", UseHolder(0))
	}
	if UseGood(0) <= 0 {
		t.Fatalf("expected UseGood(0) > 0, got %d", UseGood(0))
	}
}
