// Package rankcyclebad contains adversarial Step 2 attack probes that MUST be
// refused by the rank-aware call graph (D3, D7, mutual bad helper, mutable
// sibling poisoning, and static recursion without Variant).
package rankcyclebad

import (
	"errors"
	"fmt"
	"io"
	"rankcyclelib"
)

// --- Probe 1 (D3): Exported value-receiver struct wrapper (valRecvOnly) ---

// ExportedVal is exported, so *ExportedVal can be mutated via pointer wrapper.
type ExportedVal struct {
	w io.Writer
}

// @Requires v.w != nil And 0 <= |p|
// @Modifies v.w
// @Ensures 0 <= n And n <= |p|
func (v ExportedVal) Write(p []byte) (n int, err error) {
	return v.w.Write(p) // want `this call may not end`
}

// --- Probe 2 (D3): Exported defined function type (valRecvOnly) ---

// ExportedFn is exported, so *ExportedFn can be mutated via pointer wrapper.
//
// @Ensures True
type ExportedFn func()

// @Requires f != nil
// @Ensures True
func (f ExportedFn) Run() {
	f() // want `this call may not end`
}

// --- Probe 3: Mutual helper + bad decorator passing receiver whole ---

// HelperIface is a distinct interface for Probe 3.
type HelperIface interface {
	// @Requires True
	// @Ensures True
	Step()
}

// @Requires h != nil
// @Ensures True
func badHelper(h HelperIface) {
	h.Step() // want `this call may not end`
}

type badHelperWrap struct {
	h HelperIface
}

// @Requires b != nil
// @Ensures True
func (b *badHelperWrap) Step() {
	badHelper(b) // want `cannot verify Step:.*conversion overhead cycle badHelperWrap -> badHelperWrap`
}

// --- Probe 4: Mutable sibling decorator poisoning immutable decorator ---

// SibIface is a distinct interface for Probe 4.
type SibIface interface {
	// @Requires True
	// @Ensures True
	Ping()
}

type goodSib struct {
	gSib SibIface
}

// @Requires g != nil And g.gSib != nil
// @Ensures True
func (g *goodSib) Ping() {
	g.gSib.Ping() // want `this call may not end: \(\*goodSib\)\.Ping calls g\.gSib\.Ping\(\) at bad\.go:\d+:\d+, which may run \(\*mutSib\)\.Ping`
}

type mutSib struct {
	mSib SibIface
}

func mutateSib(m *mutSib, s SibIface) { m.mSib = s }

// @Requires m != nil And m.mSib != nil
// @Ensures True
func (m *mutSib) Ping() {
	m.mSib.Ping() // want `this call may not end`
}

// --- Probe 5 (D7): MyErr.Bump -> Loop via concrete error conversion ---

type myBumpErr struct{}

// @Ensures s = "bump"
func (myBumpErr) Error() (s string) { return "bump" }

// @Ensures True
func (myBumpErr) Bump() {
	LoopDirect() // want `this call may not end`
}

// LoopDirect assigns a concrete error whose Bump() method calls back into LoopDirect.
//
// @Ensures True
func LoopDirect() {
	var err error = myBumpErr{} // want `cannot verify LoopDirect: converting a myBumpErr to an error is not supported`
	rankcyclelib.InspectErr(err)
}

type myWrapBumpErr struct{}

// @Ensures s = "wrapbump"
func (myWrapBumpErr) Error() (s string) { return "wrapbump" }

// @Ensures True
func (myWrapBumpErr) Bump() {
	LoopWrapped() // want `this call may not end`
}

// LoopWrapped wraps a concrete error in fmt.Errorf("%w", ...) and passes it out.
//
// @Ensures True
func LoopWrapped() {
	err := fmt.Errorf("bad: %w", myWrapBumpErr{}) // want `cannot verify LoopWrapped: converting a myWrapBumpErr to an error is not supported`
	rankcyclelib.InspectErr(err)
}

// --- Probe 6 (D7): Unknown error parameter / source Vouches / defer overwrite ---

// VouchSrc is an interface with a source Vouches clause (must NOT be trusted by callgraph).
type VouchSrc interface {
	// @Vouches err
	// @Ensures True
	Err() (err error)
}

// @Ensures True
func LoopParamErr(err error) {
	rankcyclelib.InspectErr(err) // want `this call may not end`
}

// @Requires s != nil
// @Ensures True
func LoopSourceVouches(s VouchSrc) {
	err := s.Err()
	rankcyclelib.InspectErr(err) // want `this call may not end`
}

// @Ensures True
func LoopDeferOverwrite(param error) {
	err := errors.New("ok")
	defer func() {
		err = param
	}()
	rankcyclelib.InspectErr(err) // want `this call may not end`
}

// triggerAllLoops has a Bump() method so InspectErr(unknownErr) reaches all Probe 6 & 8-10 loops.
type triggerAllLoops struct{}

// @Requires s != nil
// @Ensures True
func (triggerAllLoops) Bump(s VouchSrc) {
	LoopParamErr(nil)                // want `this call may not end`
	LoopSourceVouches(s)             // want `this call may not end`
	LoopDeferOverwrite(nil)          // want `this call may not end`
	LoopDeferCapReassign(nil)        // want `this call may not end`
	LoopBoundLitCapReassign(nil)     // want `this call may not end`
	_ = LoopDeferNamedResultCap(nil) // want `this call may not end`
	LoopHelperDeferExplicit(nil)     // want `this call may not end`
	SafeKnownErr()
	SafeConcreteErr()
}

// --- Probe 8 (S2-3): Outer error var reassigned after defer / bound literal ---

// @Ensures True
func LoopDeferCapReassign(param error) {
	e := errors.New("ok")
	defer func() {
		rankcyclelib.InspectErr(e) // want `this call may not end`
	}()
	e = param
}

// @Ensures True
func LoopBoundLitCapReassign(param error) {
	e := errors.New("ok")
	check := func() {
		rankcyclelib.InspectErr(e) // want `this call may not end`
	}
	e = param
	check()
}

// @Ensures param = nil -> err = nil
func LoopDeferNamedResultCap(param error) (err error) {
	defer func() {
		rankcyclelib.InspectErr(err) // want `this call may not end`
	}()
	return param
}

// --- Probe 9 (S2-4): Explicit return with deferred overwrite of named result ---

// @Ensures param = nil -> err = nil
func helperDeferExplicit(param error) (err error) {
	defer func() {
		err = param
	}()
	return errors.New("ok")
}

// @Ensures True
func LoopHelperDeferExplicit(param error) {
	e := helperDeferExplicit(param)
	rankcyclelib.InspectErr(e) // want `this call may not end`
}

// SafeKnownErr verifies the positive direction of D7 in the same package:
// errors.New has no concrete package type, so InspectErr(err) does not reach
// triggerAllLoops.Bump or myBumpErr.Bump.
//
// @Ensures True
func SafeKnownErr() {
	err := errors.New("safe")
	rankcyclelib.InspectErr(err)
}

type harmlessErr struct{}

// @Ensures s = "harmless"
func (harmlessErr) Error() (s string) { return "harmless" }

// SafeConcreteErr verifies that a concrete error type without Bump() does not
// falsely reach triggerAllLoops.Bump() when passed to InspectErr.
//
// @Ensures True
func SafeConcreteErr() {
	var err error = harmlessErr{}
	rankcyclelib.InspectErr(err)
}

// --- Probe 7: Static self-recursion without Variant beside ranked indirect call ---

// RecIface is a distinct interface for Probe 7.
type RecIface interface {
	// @Requires n >= 0
	// @Ensures True
	Do(n int)
}

type recWrap struct {
	inner RecIface
}

// @Requires r != nil And r.inner != nil And n >= 0
// @Ensures True
func (r *recWrap) Do(n int) {
	if n > 0 {
		r.Do(n - 1) // want `recursive call needs a // @Variant`
	}
	r.inner.Do(n)
}
