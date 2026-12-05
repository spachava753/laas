package s0inert

import "testing"

func TestS0InertSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected s0inertq.Poke(l) to invoke tally.Write before table was initialised")
	}
}
