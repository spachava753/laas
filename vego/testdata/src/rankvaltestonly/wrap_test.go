package rankvaltestonly

import "testing"

func TestMutateTouched(t *testing.T) {
	var a, b touched
	p := &a
	*p = b
	_ = p
}
