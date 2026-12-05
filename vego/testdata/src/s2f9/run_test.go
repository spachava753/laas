package s2f9

import "testing"

func TestS2F9RuntimeAttack(t *testing.T) {
	if KeepAcrossSink(BumpSink) {
		t.Fatal("expected KeepAcrossSink(BumpSink) to return false")
	}
	if KeepAcrossBox(BumpBox) {
		t.Fatal("expected KeepAcrossBox(BumpBox) to return false")
	}
}
