package h1deferres

import "testing"

func TestH1DeferResSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected deferred sneakyErr.Error to run before table was initialised")
	}
}
