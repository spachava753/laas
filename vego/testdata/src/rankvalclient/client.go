// Package rankvalclient imports rankvallib and verifies cross-package rank
// propagation, ReturnRank, ValRecvOnly enforcement, and cross-package field sum.
package rankvalclient

import (
	"io"
	"rankvallib"
)

// ClientAction is a named function type.
//
// @Requires s != nil
// @Ensures True
type ClientAction func(s rankvallib.Step)

// ViaRun uses rankvallib.RunStep inside a function value.
//
// @Ensures f != nil
func ViaRun() (f rankvallib.Step) {
	return func(x int) (y int) {
		return rankvallib.RunStep(idStep, x)
	}
}

// @Requires 0 <= x <= 100
// @Ensures 0 <= y <= 200
func idStep(x int) (y int) {
	return x
}

// ViaApply calls rankvallib.ApplyStep inside a ClientAction.
//
// @Ensures a != nil
func ViaApply() (a ClientAction) {
	return func(s rankvallib.Step) {
		rankvallib.ApplyStep([]int{1, 2}, s)
	}
}

// ClientWrap wraps rankvallib.NewCaller(c.s) inside its own wrapper (cross-pkg ReturnRank).
type clientWrap struct {
	s rankvallib.Step
}

// @Requires c != nil And c.s != nil
// @Ensures True
func (c *clientWrap) Run() {
	inner := rankvallib.NewCaller(c.s)
	inner.Call()
}

// LocalRunner is a client-local interface.
type LocalRunner interface {
	// @Ensures True
	Run()
}

// MakeClientWrap returns a LocalRunner wrapping another package's Caller.
//
// @Requires s != nil
// @Ensures r != nil
func MakeClientWrap(s rankvallib.Step) (r LocalRunner) {
	return &clientWrap{s: s}
}

// ValByValue converts exported rankvallib.ValWrap by value (ALLOWED).
//
// @Requires w != nil
// @Ensures e != nil
func ValByValue(w io.Writer) (e rankvallib.Emit) {
	return rankvallib.ValWrap{W: w}
}

// ValByPtr converts *rankvallib.ValWrap by pointer (REFUSED: ValRecvOnly!).
//
// @Requires w != nil
// @Ensures e != nil
func ValByPtr(w io.Writer) (e rankvallib.Emit) {
	v := rankvallib.ValWrap{W: w}
	return &v // want `cannot verify ValByPtr: Emit may call through a function value or an interface value`
}

// PairCompose wraps ValCompose with two distinct params (ALLOWED).
//
// @Requires r != nil And s != nil
// @Ensures c != nil
func PairCompose(r rankvallib.Runner, s rankvallib.Step) (c rankvallib.Caller) {
	return rankvallib.ValCompose{A: r, B: s}
}

// CrossPkgDup constructs ValCompose{A: p.R, B: p.S} from ONE composite param p
// inside a function value, doubling r_p (REFUSED!).
type pairParam struct {
	R rankvallib.Runner
	S rankvallib.Step
}

// @Requires p.R != nil And p.S != nil
// @Ensures True
type PairAction func(p pairParam)

// MakeCrossPkgDup must be refused because ValCompose.Call uses both A and B in
// one call, so passing p.R and p.S yields 2*r_p.
//
// @Ensures a != nil
func MakeCrossPkgDup() (a PairAction) {
	return func(p pairParam) { // want `cannot verify MakeCrossPkgDup: the function literal used as a value may call through a function value or an interface value`
		var c rankvallib.Caller = rankvallib.ValCompose{A: p.R, B: p.S}
		c.Call()
	}
}

// LoopStepAction takes a Step and a count.
//
// @Requires s != nil And 0 <= n <= 10
// @Ensures True
type LoopStepAction func(s rankvallib.Step, n int)

// MakeLoopImportedWrap wraps an imported Step in a loop (constPart grows 1 -> 2
// -> ...), so calling it inside a function value must be refused (tests nonzero
// exported overhead c_T >= 1 and constPart loop widening).
//
// @Ensures a != nil
func MakeLoopImportedWrap() (a LoopStepAction) {
	return func(s rankvallib.Step, n int) { // want `cannot verify MakeLoopImportedWrap: the function literal used as a value may call through a function value or an interface value`
		// @Invariant 0 <= i <= n And s != nil
		// @Variant n - i
		for i := 0; i < n; i++ {
			s = rankvallib.WrapStep(s)
		}
		_ = s(1)
	}
}

// MakeVariadicSecondImported must refuse doubling param via 2nd imported variadic arg (F5).
//
// @Ensures r != nil
func MakeVariadicSecondImported() (r rankvallib.SelfStep) {
	return func(param rankvallib.SelfStep) { // want `cannot verify MakeVariadicSecondImported: the function literal used as a value may call through a function value or an interface value`
		rankvallib.CallSecondSelf(param, nil, param)
	}
}

// MakeUnverifiedConv must refuse converting an imported type with an uncontracted
// target-interface method inside a function value (F8).
//
// @Ensures r != nil
func MakeUnverifiedConv() (r rankvallib.SelfStep) {
	return func(param rankvallib.SelfStep) { // want `cannot verify MakeUnverifiedConv: the function literal used as a value may call through a function value or an interface value`
		var c rankvallib.Caller = rankvallib.UnverifiedCaller{F: param}
		c.Call()
	}
}
