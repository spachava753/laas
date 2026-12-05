// Package gwp imports gwg and calls both a non-matching function value (Pred,
// which must verify) and matching generic function values and interface
// methods (which must be refused as cycles; F17 of the review of step 1).
package gwp

import "cycles/runs/gwg"

// Pred is a contracted rune predicate: func(rune) bool, which no generic
// function or method of gwg can instantiate to.
//
// @Ensures True
type Pred func(r rune) (ok bool)

// T has Big, which calls X.
type T struct{}

// @Variant 1
// @Ensures True
func (T) Big() (n int) { X(nil); return 0 }

// X calls f, a func(rune) bool; both T.Big and X verify cleanly.
//
// @Variant 0
// @Ensures True
func X(f Pred) (n int) {
	if f != nil && f('a') {
		return 1
	}
	return gwg.Plain()
}

// IntFn matches (gwg.Caller[rune]).Apply as a method value.
//
// @Ensures True
type IntFn func(r rune) (n int)

// S implements gwg.StepI and calls Y.
type S struct{}

// @Variant 1
// @Ensures True
func (S) Step() (n int) { return Y(nil) } // want `this call may not end: S.Step calls Y at p.go:\d+:\d+, Y calls f\('a'\) at p.go:\d+:\d+, which may run S.Step`

// Y calls f, which may be (gwg.Caller[rune]).Apply holding an S.
//
// @Variant 0
// @Ensures True
func Y(f IntFn) (n int) {
	if f != nil {
		return f('a') // want `this call may not end: Y calls f\('a'\) at p.go:\d+:\d+, which may run S.Step, S.Step calls Y at p.go:\d+:\d+`
	}
	return gwg.Plain()
}

// Applier matches (gwg.Caller[rune]).Apply as an interface method.
type Applier interface {
	// @Ensures True
	Apply(r rune) (n int)
}

// S2 implements gwg.StepI and calls Z.
type S2 struct{}

// @Variant 1
// @Ensures True
func (S2) Step() (n int) { return Z(nil) } // want `this call may not end: S2.Step calls Z at p.go:\d+:\d+, Z calls a.Apply\('a'\) at p.go:\d+:\d+, which may run S2.Step`

// Z calls a.Apply, which may be (gwg.Caller[rune]).Apply holding an S2.
//
// @Variant 0
// @Ensures True
func Z(a Applier) (n int) {
	if a != nil {
		return a.Apply('a') // want `this call may not end: Z calls a.Apply\('a'\) at p.go:\d+:\d+, which may run S2.Step, S2.Step calls Z at p.go:\d+:\d+`
	}
	return gwg.Plain()
}

// CallFn matches gwg.Call[rune] as a function value.
//
// @Ensures True
type CallFn func(r rune, h gwg.StepI) (n int)

// S3 implements gwg.StepI and calls W.
type S3 struct{}

// @Variant 1
// @Ensures True
func (S3) Step() (n int) { return W(nil) } // want `this call may not end: S3.Step calls W at p.go:\d+:\d+, W calls f\('a', nil\) at p.go:\d+:\d+, which may run S3.Step`

// W calls f, which may be gwg.Call[rune] handed an S3.
//
// @Variant 0
// @Ensures True
func W(f CallFn) (n int) {
	if f != nil {
		return f('a', nil) // want `this call may not end: W calls f\('a', nil\) at p.go:\d+:\d+, which may run S3.Step, S3.Step calls W at p.go:\d+:\d+`
	}
	return gwg.Plain()
}

// TagFn matches gwg.CallTag[rune] as a function value, with a '|' inside
// the struct tag after the type parameter position (F18).
//
// @Ensures True
type TagFn func(r rune, s struct {
	A int `v:"a|b"`
}, h gwg.StepI) (n int)

// S4 implements gwg.StepI and calls WTag.
type S4 struct{}

// @Variant 1
// @Ensures True
func (S4) Step() (n int) { return WTag(nil) } // want `this call may not end: S4.Step calls WTag at p.go:\d+:\d+, WTag calls f\('a', s, nil\) at p.go:\d+:\d+, which may run S4.Step`

// WTag calls f, which may be gwg.CallTag[rune] handed an S4.
//
// @Variant 0
// @Ensures True
func WTag(f TagFn) (n int) {
	var s struct {
		A int `v:"a|b"`
	}
	if f != nil {
		return f('a', s, nil) // want `this call may not end: WTag calls f\('a', s, nil\) at p.go:\d+:\d+, which may run S4.Step, S4.Step calls WTag at p.go:\d+:\d+`
	}
	return gwg.Plain()
}
