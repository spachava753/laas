// Package s2f10lib exports code-holding globals used by s2f10client to guard
// F10 (heldcode.go readOnlyHere and refuseWriteThroughAs G2 D3 ordering).
package s2f10lib

// Event is a contracted callback type.
//
// @Ensures True
type Event func(int)

type Box struct {
	N  int
	Fn Event
}

// G is only read on its flat field N in s2f10lib (so fact.ReadOnly["G"] is true),
// but s2f10client sets G.Fn!
var G = &Box{N: 1}

// ReadGN reads G.N only (not verified, so s2f10lib publishes ReadOnly["G"] == true
// without any proof in s2f10lib relying on G staying read-only).
func ReadGN() int { return G.N }

// Ping makes s2f10lib publish package facts.
//
// @Ensures True
func Ping() {}

// Handlers is a fixed map holding callbacks.
var Handlers = map[string]Event{}

// Cfg is a fixed pointer to a Box.
var Cfg = &Box{N: 2}
