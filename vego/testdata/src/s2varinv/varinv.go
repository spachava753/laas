// Package s2varinv guards G5 of F45: Invariant groups stay restricted to
// dataType variables even after code-holding globals are supported.
package s2varinv

// Pos returns a positive number.
//
// @Ensures r > 0
type Pos func() (r int)

type Holder struct {
	N  int
	Fn Pos
}

// @Invariant h.N >= 0 // want `^vego: the invariant of h cannot be relied on: h has type s2varinv\.Holder, which can hold a function value, an interface value, an error, a channel, or an unsafe\.Pointer; invariants on package-level variables of such types are not supported yet$`
var h Holder
