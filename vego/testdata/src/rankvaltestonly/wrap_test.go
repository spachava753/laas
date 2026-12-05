package rankvaltestonly

import (
	"io"
	"testing"
)

func TestMutateTouched(t *testing.T) {
	var a, b touched
	p := &a
	*p = b
	_ = p

	shadowed := MakeShadowed(io.Discard)
	shadowed.Emit()

	shadowedRHS := &shadowedRHS{}
	_ = shadowedRHS
}
