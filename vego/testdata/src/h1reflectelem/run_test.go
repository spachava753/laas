package h1reflectelem

import "testing"

func TestH1ReflectElemSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected h1helper.CallOnType(hookType) to invoke Hook.Fire before table was initialised")
	}
}
