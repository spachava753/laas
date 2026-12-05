package h1pair

import "testing"

func TestH1PairSawEarly(t *testing.T) {
	if !sawEarly {
		t.Fatal("expected fmt.Sprintf with pair() to invoke (*Hook).String before table was initialised")
	}
}
