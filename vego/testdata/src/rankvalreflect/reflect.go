// Package rankvalreflect imports reflect, which must disqualify all
// unexported pointer-receiver wrappers in the package (D4).
package rankvalreflect

import (
	"io"
	"reflect"
)

func touchReflect(x any) reflect.Value { return reflect.ValueOf(x) }

type Emit interface {
	// @Receiver e
	// @Modifies e
	// @Ensures True
	Emit()
}

type enc struct {
	w io.Writer
}

// @Requires e != nil And e.w != nil
// @Modifies e.w
// @Ensures True
func (e *enc) Emit() {
	_, _ = e.w.Write([]byte("r"))
}

// MakeEmit must refuse *enc because this package imports reflect.
//
// @Requires w != nil
// @Ensures e != nil
func MakeEmit(w io.Writer) (e Emit) {
	return &enc{w: w} // want `cannot verify MakeEmit: Emit may call through a function value or an interface value`
}
