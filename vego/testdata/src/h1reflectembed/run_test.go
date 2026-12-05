package h1reflectembed

import "testing"

func TestH1ReflectEmbedSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected makeEvil().String() to run before table was initialised")
	}
}
