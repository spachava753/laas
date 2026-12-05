package h1methodexpr

import "testing"

func TestH1MethodExprSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected (*h1helper.Box[Hook]).Do(nil) to invoke Hook.Touch before table was initialised")
	}
}
