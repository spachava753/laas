package h1typednil

import "testing"

func TestH1TypedNilSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected (*Hook).String on typed nil to run before table was initialised")
	}
}
