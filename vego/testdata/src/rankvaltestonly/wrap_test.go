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

	e := MakeTypeSwitchBox(io.Discard)
	switch typeSwitchBox := e.(type) {
	case *typeSwitchBox:
		typeSwitchBox.w = io.Discard
	}
}
