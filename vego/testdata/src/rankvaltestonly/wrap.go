// Package rankvaltestonly tests that same-package _test.go files (syntax-only
// during non-test analysis) disqualify unexported wrappers they reference while
// leaving unreferenced private wrappers intact (as in solver/solver_test.go).
package rankvaltestonly

import "io"

type Emit interface {
	// @Receiver e
	// @Modifies e
	// @Ensures True
	Emit()
}

type touched struct {
	w io.Writer
}

// @Requires t != nil And t.w != nil
// @Modifies t.w
// @Ensures True
func (t *touched) Emit() {
	_, _ = t.w.Write([]byte("t"))
}

// MakeTouched must be refused because wrap_test.go references touched.
//
// @Requires w != nil
// @Ensures e != nil
func MakeTouched(w io.Writer) (e Emit) {
	return &touched{w: w} // want `cannot verify MakeTouched: Emit may call through a function value or an interface value`
}

type privateOnly struct {
	w   io.Writer
	tag int
}

// @Requires p != nil And p.w != nil
// @Modifies p.w
// @Ensures True
func (p *privateOnly) Emit() {
	_, _ = p.w.Write([]byte("p"))
}

// MakePrivateOnly must succeed because wrap_test.go never mentions privateOnly
// or any declaration whose type reaches privateOnly.
//
// @Requires w != nil
// @Ensures e != nil
func MakePrivateOnly(w io.Writer) (e Emit) {
	return &privateOnly{w: w}
}
