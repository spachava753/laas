package h1oncecall

import "testing"

func TestH1OnceCallSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected h1helper.RunInt(lazy) to run before table was initialised")
	}
}
