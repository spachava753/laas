// Package rankvallib exports rank-bounded helpers and value-receiver structs
// to test cross-package RankDemand, Overhead, ValRecvOnly, and ReturnRank facts.
package rankvallib

import "io"

// Step transforms an integer.
//
// @Requires 0 <= x <= 100
// @Ensures 0 <= y <= 200
type Step func(x int) (y int)

// Runner is a callback that takes another callback.
//
// @Requires f != nil
// @Ensures True
type Runner func(f Step)

// Emit emits bytes.
type Emit interface {
	// @Receiver e
	// @Modifies e
	// @Ensures True
	Emit()
}

// CallOne calls a Runner with a Step.
//
// @Requires r != nil And f != nil
// @Ensures True
func CallOne(r Runner, f Step) {
	r(f)
}

// RunStep invokes s(x).
//
// @Requires s != nil And 0 <= x <= 100
// @Ensures 0 <= y <= 200
func RunStep(s Step, x int) (y int) {
	return s(x)
}

// ApplyStep calls s on each element.
//
// @Requires s != nil And Forall i in [0, |xs|) : 0 <= xs[i] <= 100
// @Ensures True
func ApplyStep(xs []int, s Step) {
	// @Invariant 0 <= i <= |xs|
	// @Variant |xs| - i
	for i := 0; i < len(xs); i++ {
		_ = s(xs[i])
	}
}

type privEmit struct {
	w io.Writer
}

// @Requires p != nil And p.w != nil
// @Modifies p.w
// @Ensures True
func (p *privEmit) Emit() {
	_, _ = p.w.Write([]byte("lib"))
}

// NewEmit wraps w in a private unexported wrapper and returns Emit.
//
// @Requires w != nil
// @Ensures e != nil
func NewEmit(w io.Writer) (e Emit) {
	return &privEmit{w: w}
}

// ValWrap is an exported value-receiver wrapper (valid by value, NOT by pointer).
type ValWrap struct {
	W io.Writer
}

// @Requires v.W != nil
// @Modifies v.W
// @Ensures True
func (v ValWrap) Emit() {
	_, _ = v.W.Write([]byte("val"))
}

// NewCaller wraps a Step in a private Caller (tests cross-package ReturnRank).
type privCaller struct {
	s Step
}

// @Requires p != nil And p.s != nil
// @Ensures True
func (p *privCaller) Call() {
	_ = p.s(1)
}

// NewCaller returns a Caller wrapping s.
//
// @Requires s != nil
// @Ensures c != nil
func NewCaller(s Step) (c Caller) {
	return &privCaller{s: s}
}

// ValCompose is an exported value-receiver struct calling A(B) (sum of fields!).
type ValCompose struct {
	A Runner
	B Step
}

// Caller calls an action.
type Caller interface {
	// @Ensures True
	Call()
}

// @Requires c.A != nil And c.B != nil
// @Ensures True
func (c ValCompose) Call() {
	c.A(c.B)
}

// WrapStep wraps a Step in a closure that calls s (exported overhead c_T = 1,
// ReturnRank = 1 + rank(s)).
//
// @Requires s != nil
// @Ensures w != nil
func WrapStep(s Step) (w Step) {
	return func(x int) (y int) {
		return s(x)
	}
}

// SelfStep is a self-applicable callback type for cross-package variadic tests (F5).
//
// @Requires f != nil
// @Ensures True
type SelfStep func(f SelfStep)

// CallSecondSelf calls fs[1](x) (tests variadic arg > first across packages, F5).
//
// @Requires x != nil And |fs| >= 2
// @Ensures True
func CallSecondSelf(x SelfStep, fs ...SelfStep) {
	if fs[1] != nil {
		fs[1](x)
	}
}

// UnverifiedCaller has an uncontracted Call method (tests importedTypeConversionRank, F8).
type UnverifiedCaller struct {
	F SelfStep
}

// Call is intentionally unannotated.
func (u UnverifiedCaller) Call() {
	if u.F != nil {
		u.F(u.F)
	}
}
