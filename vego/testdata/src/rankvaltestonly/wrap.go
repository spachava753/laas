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

type shadowed struct {
	w      io.Writer
	marker int64
}

// @Requires s != nil And s.w != nil
// @Modifies s.w
// @Ensures True
func (s *shadowed) Emit() {
	_, _ = s.w.Write([]byte("s"))
}

// MakeShadowed must succeed because wrap_test.go only declares a local variable
// named shadowed (`shadowed := MakeShadowed(...)`), never naming the type.
//
// @Requires w != nil
// @Ensures e != nil
func MakeShadowed(w io.Writer) (e Emit) {
	return &shadowed{w: w}
}

type shadowedRHS struct {
	w       io.Writer
	marker2 uint32
}

// @Requires s != nil And s.w != nil
// @Modifies s.w
// @Ensures True
func (s *shadowedRHS) Emit() {
	_, _ = s.w.Write([]byte("r"))
}

// MakeShadowedRHS must be refused because wrap_test.go references the type
// shadowedRHS on the RHS of `shadowedRHS := &shadowedRHS{}` before binding.
//
// @Requires w != nil
// @Ensures e != nil
func MakeShadowedRHS(w io.Writer) (e Emit) {
	return &shadowedRHS{w: w} // want `cannot verify MakeShadowedRHS: Emit may call through a function value or an interface value`
}

type typeSwitchBox struct {
	w       io.Writer
	marker3 int16
}

// @Requires b != nil And b.w != nil
// @Modifies b.w
// @Ensures True
func (b *typeSwitchBox) Emit() {
	_, _ = b.w.Write([]byte("b"))
}

// MakeTypeSwitchBox must be refused because wrap_test.go names *typeSwitchBox
// in `case *typeSwitchBox:` of `switch typeSwitchBox := e.(type)` (S3-3).
//
// @Requires w != nil
// @Ensures e != nil
func MakeTypeSwitchBox(w io.Writer) (e Emit) {
	return &typeSwitchBox{w: w} // want `cannot verify MakeTypeSwitchBox: Emit may call through a function value or an interface value`
}
