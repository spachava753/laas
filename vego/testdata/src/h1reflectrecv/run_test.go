package h1reflectrecv

import "testing"

func TestH1ReflectRecvSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected h1helper.CallOnType(hookType) to invoke Hook.Fire before table was initialised")
	}
}
