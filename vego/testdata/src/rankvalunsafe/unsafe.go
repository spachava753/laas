// Package rankvalunsafe imports unsafe, which must disqualify all
// unexported pointer-receiver wrappers in the package (D4).
package rankvalunsafe

import (
	"io"
	"unsafe"
)

func touchUnsafe(p *enc) unsafe.Pointer { return unsafe.Pointer(p) }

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
	_, _ = e.w.Write([]byte("u"))
}

// MakeEmit must refuse *enc because this package imports unsafe.
//
// @Requires w != nil
// @Ensures e != nil
func MakeEmit(w io.Writer) (e Emit) {
	return &enc{w: w} // want `cannot verify MakeEmit: Emit may call through a function value or an interface value`
}
