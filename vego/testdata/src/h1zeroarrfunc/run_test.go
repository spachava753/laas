package h1zeroarrfunc

import "testing"

func TestH1ZeroArrFuncSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected h1helper.CallOnZeroFunc([0]func(Hook){}) to invoke Hook.Fire before table was initialised")
	}
}
