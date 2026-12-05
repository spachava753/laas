package s4zeromain

import "testing"

func TestClaims(t *testing.T) {
	if Run() {
		t.Fatal("Run() returned true, expected false (s4zeroevil poisoned s4zerolib.ZeroBox)")
	}
}
