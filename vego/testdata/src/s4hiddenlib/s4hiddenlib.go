// Package s4hiddenlib exports a fixed struct with a non-zero partHidden
// modifiable field (map[Key]int, where Key is a struct so mapKeyed is false
// while dataType is true and holdsModifiable is true) to verify that
// stateTarget propagates structFieldTargets errors instead of silently
// continuing (F13 of F45).
package s4hiddenlib

type Key struct {
	A int
}

type Unmodelled struct {
	M map[Key]int
}

var Bad = Unmodelled{M: map[Key]int{}}

// @Ensures True
func Noop() {}
