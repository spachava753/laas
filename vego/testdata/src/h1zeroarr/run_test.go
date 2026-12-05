package h1zeroarr

import "testing"

func TestH1ZeroArrSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected h1helper.CallOnZero([0]Hook{}) to invoke Hook.Fire before table was initialised")
	}
}
