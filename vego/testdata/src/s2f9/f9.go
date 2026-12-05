// Package s2f9 guards F9 of F45: nodeWrites and reachedTargets must use
// holdsModifiable (not holdsMemory) so unverified writes through a fixed
// io.Writer or a fixed struct holding an io.Writer are not silently dropped.
package s2f9

import "io"

type counter struct{ n int }

// Write increments c.n.
//
// @Requires c != nil
// @Modifies c
// @Ensures n = |p| And err = nil
func (c *counter) Write(p []byte) (n int, err error) {
	if c.n < 1000 {
		c.n++
	}
	return len(p), nil
}

var cnt counter

// sink is a fixed io.Writer (holdsMemory == false, holdsModifiable == true).
var sink io.Writer = &cnt

type Box struct {
	W io.Writer
}

// box is a fixed struct holding an io.Writer (holdsMemory == false, holdsModifiable == true).
var box = Box{W: &cnt}

// BumpSink writes through sink and is not verified.
func BumpSink(_ int) {
	_, _ = sink.Write([]byte("x"))
}

// BumpBox writes through box.W and is not verified.
func BumpBox() {
	_, _ = box.W.Write([]byte("x"))
}

// Callback runs arbitrary package code with signature func(int) (matches BumpSink, not BumpBox).
//
// @Ensures True
type Callback func(int)

// KeepAcrossSink would falsely hold if reachedTargets dropped sink.
//
// @Requires cb != nil
// @Modifies sink, cnt
// @Ensures r
func KeepAcrossSink(cb Callback) (r bool) {
	before := cnt.n
	cb(0)
	return cnt.n == before // want `^vego: postcondition may not hold: r$`
}

// BoxCallback may run bumpBox.
//
// @Ensures True
type BoxCallback func()

// KeepAcrossBox must NOT verify: bumpBox writes through box (holdsModifiable),
// which cannot be dropped silently.
//
// @Requires cb != nil
// @Modifies cnt
// @Ensures r
func KeepAcrossBox(cb BoxCallback) (r bool) {
	before := cnt.n
	cb() // want `^vego: cb may modify the footprint of box, which KeepAcrossBox may not modify; code of this package that the call may run writes it; list it in a // @Modifies clause$`
	return cnt.n == before // want `^vego: postcondition may not hold: r$`
}
