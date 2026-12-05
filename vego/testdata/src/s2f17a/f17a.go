// Package s2f17a guards F17 Repro 1: once runInitialiser reads an unreliable
// variable (badBox or badFn), it must NOT assume the contract's Ensures to
// prove a downstream Requires (requirePos).
package s2f17a

// @Invariant n >= 0
var n int

// requirePos stores k into n.
//
// @Requires k > 0
// @Modifies n
// @Ensures n' = k
func requirePos(k int) (r int) {
	n = k
	return k
}

// One claims to return 1.
//
// @Ensures r = 1
type One func() (r int)

type Box struct{ Fn One }

var badBox = Box{Fn: func() int { return -1 }}

var badFn One = func() int { return -1 }

var x = requirePos(badBox.Fn()) // want `^vego: precondition of requirePos may not hold in an initialiser, where a verified function relies on it for what it writes: k > 0$`

var y = requirePos(badFn()) // want `^vego: precondition of requirePos may not hold in an initialiser, where a verified function relies on it for what it writes: k > 0$`

// ReadN reads n.
//
// @Ensures r >= 0
func ReadN() (r int) { return n }
