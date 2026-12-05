package s2f10client

import (
	"testing"

	"s2f10mid"
)

func TestS2F10AmbientCycle(t *testing.T) {
	calls := 0
	s2f10mid.Install(func(int) {
		calls++
		if calls < 3 {
			Loop(calls)
		}
	})
	Loop(0)
	if calls < 3 {
		t.Fatalf("expected Loop -> FireG -> Loop cycle to re-enter, got %d calls", calls)
	}
}
