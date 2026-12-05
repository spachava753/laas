// Package rankvalbad holds adversarial attack probes for Feature 44 Step 1.
// Every conversion in this package MUST be refused.
package rankvalbad

import (
	"fmt"
	"io"
	"slices"
)

// --- Shared callback & interface types ---

// @Ensures True
type Fn func()

// @Requires f != nil
// @Ensures True
type SelfFn func(f SelfFn)

// @Requires |bs| > 0
// @Modifies bs
// @Ensures True
type SliceRunner func(bs []SliceRunner)

// @Requires b != nil
// @Modifies b
// @Ensures True
type BoxRunner func(b *Box)

// Box is a mutable callable container.
type Box struct {
	R Fn
}

// @Ensures True
type Maker func() (r Fn)

type Runner interface {
	// @Ensures True
	Run()
}

type Writer interface {
	// @Receiver w
	// @Modifies w
	// @Ensures True
	Put(p []byte)
}

type Pair interface {
	// @Ensures True
	M1()
	// @Ensures True
	M2()
}

// --- Probe 1: storebomb (mutable *Box invalidated by call Modifies) ---

type storeBombSeq struct {
	f BoxRunner
}

// @Requires s != nil And s.f != nil And b != nil
// @Modifies b
// @Ensures True
func (s *storeBombSeq) Run(b *Box) {
	s.f(b) // want `this call may not end`
	if b.R != nil {
		b.R()
	}
}

// MakeStoreBomb must refuse *storeBombSeq.Run as BoxRunner because s.f(b)
// invalidates mutable container b before b.R().
//
// @Requires f != nil
// @Ensures r != nil
func MakeStoreBomb(f BoxRunner) (r BoxRunner) {
	s := &storeBombSeq{f: f}
	return s.Run // want `cannot verify MakeStoreBomb: Run may call through a function value or an interface value`
}

// --- Probe 2: storebomb2 (mutable []SliceRunner invalidated by s.f(bs)) ---

type storeBomb2Seq struct {
	f SliceRunner
	g SliceRunner
}

// @Requires s != nil And |bs| > 0
// @Modifies bs
// @Ensures True
func (s *storeBomb2Seq) Run(bs []SliceRunner) {
	if s.f != nil {
		s.f(bs) // want `this call may not end`
	}
	if s.g != nil {
		s.g(bs) // want `this call may not end`
	}
}

// MakeStoreBomb2 must refuse *storeBomb2Seq.Run as SliceRunner.
//
// @Requires f != nil And g != nil
// @Ensures r != nil
func MakeStoreBomb2(f, g SliceRunner) (r SliceRunner) {
	s := &storeBomb2Seq{f: f, g: g}
	return s.Run // want `cannot verify MakeStoreBomb2: Run may call through a function value or an interface value`
}

// --- Probe 3: deferred storebomb2 ---

type deferBomb struct {
	f SliceRunner
	g SliceRunner
}

// @Requires d != nil And |bs| > 0
// @Modifies bs
// @Ensures True
func (d *deferBomb) Run(bs []SliceRunner) {
	if d.g != nil {
		defer d.g(bs) // want `this call may not end`
	}
	if d.f != nil {
		d.f(bs) // want `this call may not end`
	}
}

// MakeDeferBomb must refuse deferred call using invalidated bs.
//
// @Requires f != nil And g != nil
// @Ensures r != nil
func MakeDeferBomb(f, g SliceRunner) (r SliceRunner) {
	d := &deferBomb{f: f, g: g}
	return d.Run // want `cannot verify MakeDeferBomb: Run may call through a function value or an interface value`
}

// --- Probe 4: returnbomb2 (calling return value of indirect call) ---

// MakeReturnBomb2 must refuse calling the Fn returned by m().
//
// @Requires m != nil
// @Ensures f != nil
func MakeReturnBomb2(m Maker) (f Fn) {
	return func() { // want `cannot verify MakeReturnBomb2: the function literal used as a value may call through a function value or an interface value`
		r := m()
		if r != nil {
			r()
		}
	}
}

// --- Probe 5: argwrap2 (self-loop via argument wrapping) ---

type argWrap struct {
	f Fn
}

// @Requires t != nil And x != nil
// @Ensures True
func (t *argWrap) Call(x SelfFn) {
	w := &argWrap{f: t.f}
	x(w.Call) // want `cannot verify Call: Call may call through a function value or an interface value.*conversion overhead cycle argWrap -> argWrap`
}

// MakeArgWrap2 must refuse argWrap.Call because passing w.Call creates cycle argWrap -> argWrap.
//
// @Requires f != nil
// @Ensures r != nil
func MakeArgWrap2(f Fn) (r SelfFn) {
	t := &argWrap{f: f}
	return t.Call // want `cannot verify MakeArgWrap2: Call may call through a function value or an interface value`
}

// --- Probe 6: BranchDup (branch-joined duplication yielding 2*r_p) ---

// @Requires f != nil And g != nil
// @Ensures True
type TwoSelfFn func(cond bool, f, g SelfFn)

// MakeBranchDup must refuse branch-joined parameter duplication:
// a gets {r_f, r_g}, b gets {r_f, r_g}, so a(b) produces 2*r_f and 2*r_g.
//
// @Ensures r != nil
func MakeBranchDup() (r TwoSelfFn) {
	return func(cond bool, f, g SelfFn) { // want `cannot verify MakeBranchDup: the function literal used as a value may call through a function value or an interface value`
		var a, b SelfFn
		if cond {
			a = f
			b = g
		} else {
			a = g
			b = f
		}
		a(b)
	}
}

// --- Probe 7: 2-method mutual wrap (unified c_T catches cycle across M1 and M2) ---

type twoMethA struct {
	f Fn
}

// @Requires a != nil
// @Ensures True
func (a *twoMethA) M1() {
	var p Pair = &twoMethB{f: a.f} // want `cannot verify M1: M1 may call through a function value or an interface value.*conversion overhead cycle`
	p.M2()
}

// @Requires a != nil
// @Ensures True
func (a *twoMethA) M2() {
	if a.f != nil {
		a.f() // want `this call may not end`
	}
}

type twoMethB struct {
	f Fn
}

// @Requires b != nil
// @Ensures True
func (b *twoMethB) M1() {
	if b.f != nil {
		b.f() // want `this call may not end`
	}
}

// @Requires b != nil
// @Ensures True
func (b *twoMethB) M2() {
	var p Pair = &twoMethA{f: b.f} // want `cannot verify M2: M1 may call through a function value or an interface value.*conversion overhead cycle`
	p.M1()
}

// MakeTwoMethCycle must refuse twoMethA because M1/M2 form cycle twoMethA -> twoMethB -> twoMethA.
//
// @Requires f != nil
// @Ensures p != nil
func MakeTwoMethCycle(f Fn) (p Pair) {
	return &twoMethA{f: f} // want `cannot verify MakeTwoMethCycle: M1 may call through a function value or an interface value.*conversion overhead cycle`
}

// --- Probe 8: WrapAndRun (loop-amplified wrapping) ---

type stepWrap struct {
	r Runner
}

// @Requires s != nil
// @Ensures True
func (s *stepWrap) Run() {
	if s.r != nil {
		s.r.Run() // want `this call may not end`
	}
}

// MakeWrapAndRun must refuse loop that wraps a Runner on each iteration.
//
// @Requires n >= 0 And r != nil
// @Ensures f != nil
func MakeWrapAndRun(n int, r Runner) (f Fn) {
	return func() { // want `cannot verify MakeWrapAndRun: the function literal used as a value may call through a function value or an interface value`
		cur := r
		// @Invariant 0 <= i <= n
		// @Variant n - i
		for i := 0; i < n; i++ {
			cur = &stepWrap{r: cur}
		}
		if cur != nil {
			cur.Run()
		}
	}
}

// --- Probe 9: Exported pointer-receiver wrapper (D4.1 ruling) ---

// ExportedWrap is exported, so unverified code can overwrite *a = *b.
type ExportedWrap struct {
	w io.Writer
}

// @Requires e != nil And e.w != nil
// @Modifies e.w
// @Ensures True
func (e *ExportedWrap) Put(p []byte) {
	_, _ = e.w.Write(p)
}

// MakeExportedWrap must refuse *ExportedWrap.
//
// @Requires w != nil
// @Ensures out != nil
func MakeExportedWrap(w io.Writer) (out Writer) {
	return &ExportedWrap{w: w} // want `cannot verify MakeExportedWrap: Put may call through a function value or an interface value`
}

// --- Probe 10: Exported struct embedding unexported wrapper ---

type hiddenEmbed struct {
	w io.Writer
}

// @Requires h != nil And h.w != nil
// @Modifies h.w
// @Ensures True
func (h *hiddenEmbed) Put(p []byte) {
	_, _ = h.w.Write(p)
}

// PubEmbed embeds unexported hiddenEmbed, exposing it outside the package.
type PubEmbed struct {
	hiddenEmbed
}

// MakeHiddenEmbed must refuse *hiddenEmbed because PubEmbed exposes it.
//
// @Requires w != nil
// @Ensures out != nil
func MakeHiddenEmbed(w io.Writer) (out Writer) {
	return &hiddenEmbed{w: w} // want `cannot verify MakeHiddenEmbed: Put may call through a function value or an interface value`
}

// --- Probe 11: Exported type alias exposing unexported wrapper ---

type aliasTarget struct {
	w io.Writer
}

// @Requires a != nil And a.w != nil
// @Modifies a.w
// @Ensures True
func (a *aliasTarget) Put(p []byte) {
	_, _ = a.w.Write(p)
}

// PubAlias exposes aliasTarget outside the package.
type PubAlias = aliasTarget

// MakeAliasTarget must refuse *aliasTarget.
//
// @Requires w != nil
// @Ensures out != nil
func MakeAliasTarget(w io.Writer) (out Writer) {
	return &aliasTarget{w: w} // want `cannot verify MakeAliasTarget: Put may call through a function value or an interface value`
}

// --- Probe 12: Exported function leaking unexported wrapper ---

type leakedWrap struct {
	w io.Writer
}

// @Requires l != nil And l.w != nil
// @Modifies l.w
// @Ensures True
func (l *leakedWrap) Put(p []byte) {
	_, _ = l.w.Write(p)
}

// LeakIt is an unverified exported function returning *leakedWrap.
func LeakIt() *leakedWrap { return nil }

// MakeLeakedWrap must refuse *leakedWrap.
//
// @Requires w != nil
// @Ensures out != nil
func MakeLeakedWrap(w io.Writer) (out Writer) {
	return &leakedWrap{w: w} // want `cannot verify MakeLeakedWrap: Put may call through a function value or an interface value`
}

// --- Probe 13: In-package mutations (field assign, *p = *q, &e.w, slices.Reverse, copy, clear, append, addressed local) ---

type fieldMut struct {
	w io.Writer
}

func mutateField(m *fieldMut, w io.Writer) { m.w = w }

// @Requires m != nil And m.w != nil
// @Modifies m.w
// @Ensures True
func (m *fieldMut) Put(p []byte) { _, _ = m.w.Write(p) }

// MakeFieldMut must refuse *fieldMut.
//
// @Requires w != nil
// @Ensures out != nil
func MakeFieldMut(w io.Writer) (out Writer) {
	return &fieldMut{w: w} // want `cannot verify MakeFieldMut: Put may call through a function value or an interface value`
}

type derefMut struct {
	w io.Writer
}

func overwriteDeref(a, b *derefMut) { *a = *b }

// @Requires d != nil And d.w != nil
// @Modifies d.w
// @Ensures True
func (d *derefMut) Put(p []byte) { _, _ = d.w.Write(p) }

// MakeDerefMut must refuse *derefMut.
//
// @Requires w != nil
// @Ensures out != nil
func MakeDerefMut(w io.Writer) (out Writer) {
	return &derefMut{w: w} // want `cannot verify MakeDerefMut: Put may call through a function value or an interface value`
}

type addrFieldMut struct {
	w io.Writer
}

func takeAddrField(a *addrFieldMut) *io.Writer { return &a.w }

// @Requires a != nil And a.w != nil
// @Modifies a.w
// @Ensures True
func (a *addrFieldMut) Put(p []byte) { _, _ = a.w.Write(p) }

// MakeAddrFieldMut must refuse *addrFieldMut.
//
// @Requires w != nil
// @Ensures out != nil
func MakeAddrFieldMut(w io.Writer) (out Writer) {
	return &addrFieldMut{w: w} // want `cannot verify MakeAddrFieldMut: Put may call through a function value or an interface value`
}

type revWrap struct {
	w io.Writer
}

func reverseWraps(xs []revWrap) { slices.Reverse(xs) }

// @Requires r != nil And r.w != nil
// @Modifies r.w
// @Ensures True
func (r *revWrap) Put(p []byte) { _, _ = r.w.Write(p) }

// MakeRevWrap must refuse *revWrap because slices.Reverse mutates []revWrap.
//
// @Requires w != nil
// @Ensures out != nil
func MakeRevWrap(w io.Writer) (out Writer) {
	return &revWrap{w: w} // want `cannot verify MakeRevWrap: Put may call through a function value or an interface value`
}

type clearWrap struct {
	w io.Writer
}

func clearWraps(xs []clearWrap) { clear(xs) }

// @Requires c != nil And c.w != nil
// @Modifies c.w
// @Ensures True
func (c *clearWrap) Put(p []byte) { _, _ = c.w.Write(p) }

// MakeClearWrap must refuse *clearWrap.
//
// @Requires w != nil
// @Ensures out != nil
func MakeClearWrap(w io.Writer) (out Writer) {
	return &clearWrap{w: w} // want `cannot verify MakeClearWrap: Put may call through a function value or an interface value`
}

type addrLocalWrap struct {
	w io.Writer
}

func reassignAddressed(w1, w2 io.Writer) *addrLocalWrap {
	a := addrLocalWrap{w: w1}
	p := &a
	a = addrLocalWrap{w: w2}
	return p
}

// @Requires a != nil And a.w != nil
// @Modifies a.w
// @Ensures True
func (a *addrLocalWrap) Put(p []byte) { _, _ = a.w.Write(p) }

// MakeAddrLocalWrap must refuse *addrLocalWrap.
//
// @Requires w != nil
// @Ensures out != nil
func MakeAddrLocalWrap(w io.Writer) (out Writer) {
	return &addrLocalWrap{w: w} // want `cannot verify MakeAddrLocalWrap: Put may call through a function value or an interface value`
}

// --- Probe 14: valrecv (converting *ExportedVal by pointer) ---

// ExportedVal has a value receiver Put.
type ExportedVal struct {
	W io.Writer
}

// @Requires v.W != nil
// @Modifies v.W
// @Ensures True
func (v ExportedVal) Put(p []byte) { _, _ = v.W.Write(p) }

// MakeValRecvPtr must refuse &ExportedVal{w} converted to Writer.
//
// @Requires w != nil
// @Ensures out != nil
func MakeValRecvPtr(w io.Writer) (out Writer) {
	v := ExportedVal{W: w}
	return &v // want `cannot verify MakeValRecvPtr: Put may call through a function value or an interface value`
}

// --- Probe 15: omega(f) = f(f), composite param p.X(p.Y), helper H(a, a) ---

// MakeOmega must refuse f(f).
//
// @Ensures r != nil
func MakeOmega() (r SelfFn) {
	return func(f SelfFn) { // want `cannot verify MakeOmega: the function literal used as a value may call through a function value or an interface value`
		f(f)
	}
}

type pairBox struct {
	X SelfFn
	Y SelfFn
}

// @Requires p.X != nil And p.Y != nil
// @Ensures True
type PairFn func(p pairBox)

// MakeCompositeDup must refuse p.X(p.Y) on composite param p (2*r_p).
//
// @Ensures r != nil
func MakeCompositeDup() (r PairFn) {
	return func(p pairBox) { // want `cannot verify MakeCompositeDup: the function literal used as a value may call through a function value or an interface value`
		p.X(p.Y)
	}
}

// @Requires a != nil And b != nil
// @Ensures True
func callHelper(a, b SelfFn) {
	a(b) // want `this call may not end`
}

// MakeHelperDup must refuse callHelper(f, f).
//
// @Ensures r != nil
func MakeHelperDup() (r SelfFn) {
	return func(f SelfFn) { // want `cannot verify MakeHelperDup: the function literal used as a value may call through a function value or an interface value`
		callHelper(f, f)
	}
}

// --- Probe 16: Mutable global and mutable captured variable ---

var globalFn Fn

func SetGlobal(f Fn) { globalFn = f }

// MakeGlobalCall must refuse calling package-level variable globalFn.
//
// @Ensures f != nil
func MakeGlobalCall() (f Fn) {
	return func() { // want `cannot verify MakeGlobalCall: the function literal used as a value may call through a function value or an interface value`
		if globalFn != nil {
			globalFn()
		}
	}
}

// MakeMutableCapture must refuse capturing a reassigned local variable f.
//
// @Ensures r != nil
func MakeMutableCapture() (r Fn) {
	var f Fn
	f = func() { // want `cannot verify MakeMutableCapture: the function literal used as a value may call through a function value or an interface value`
		if f != nil {
			f()
		}
	}
	return f
}

// MakeSliceCapture must refuse capturing mutable callable slice bs in an escaping closure.
//
// @Requires |bs| > 0
// @Ensures r != nil
func MakeSliceCapture(bs []Fn) (r Fn) {
	return func() { // want `cannot verify MakeSliceCapture: the function literal used as a value may call through a function value or an interface value`
		if bs[0] != nil {
			bs[0]()
		}
	}
}

// --- Probe 17: Self.Run(other) passing receiver itself ---

// @Requires r != nil
// @Ensures True
type RunOther func(r Runner)

type selfPasser struct {
	other RunOther
}

// @Requires s != nil And s.other != nil
// @Ensures True
func (s *selfPasser) Run() {
	s.other(s) // want `cannot verify Run: Run may call through a function value or an interface value.*conversion overhead cycle selfPasser -> selfPasser`
}

// MakeSelfPasser must refuse passing receiver s to s.other(s).
//
// @Requires o != nil
// @Ensures r != nil
func MakeSelfPasser(o RunOther) (r Runner) {
	return &selfPasser{other: o} // want `cannot verify MakeSelfPasser: Run may call through a function value or an interface value`
}

// --- Probe 18: append invalidation (Reviewer reminder #1) ---

// @Requires |xs| > 0
// @Ensures True
type SliceFn func(xs []Fn)

// MakeAppendInvalidate must refuse calling through slice after append.
//
// @Requires f != nil
// @Ensures r != nil
func MakeAppendInvalidate(f Fn) (r SliceFn) {
	return func(xs []Fn) { // want `cannot verify MakeAppendInvalidate: the function literal used as a value may call through a function value or an interface value`
		ys := append(xs, f)
		if ys[0] != nil {
			ys[0]()
		}
	}
}

// --- Probe 19: slices.SortFunc callback doubling slice param ---

// @Requires |xs| > 0
// @Modifies xs
// @Ensures True
type SortSelfFn func(xs []SelfFn)

// MakeSortFuncDup must refuse slices.SortFunc(xs, func(a, b SelfFn) int { a(b); return 0 }).
//
// @Ensures r != nil
func MakeSortFuncDup() (r SortSelfFn) {
	return func(xs []SelfFn) { // want `cannot verify MakeSortFuncDup: the function literal used as a value may call through a function value or an interface value`
		slices.SortFunc(xs, func(a, b SelfFn) int {
			if a != nil && b != nil {
				a(b)
			}
			return 0
		})
	}
}

// --- Probe 20: F1 — field write / array slice on captured local ---

type captureBox struct {
	cb  Fn
	tag int
}

// @Requires b != nil
// @Modifies b
// @Ensures True
func (b *captureBox) Set(f Fn) {
	b.cb = f
}

// MakeFieldCaptureBoom must refuse capturing b when b.cb is written later (F1).
//
// @Ensures r != nil
func MakeFieldCaptureBoom() (r Fn) {
	var b captureBox
	var f Fn = func() { // want `cannot verify MakeFieldCaptureBoom: the function literal used as a value may call through a function value or an interface value`
		if b.cb != nil {
			b.cb()
		}
	}
	b.cb = f
	return f
}

// MakePtrMethodCaptureBoom must refuse capturing b when b.Set(f) takes &b (F1).
//
// @Ensures r != nil
func MakePtrMethodCaptureBoom() (r Fn) {
	var b captureBox
	var f Fn = func() { // want `cannot verify MakePtrMethodCaptureBoom: the function literal used as a value may call through a function value or an interface value`
		if b.cb != nil {
			b.cb()
		}
	}
	b.Set(f)
	return f
}

// --- Probe 21: F2 — branch partial field map, loop stale field map, local array index ---

type selfPair struct {
	f, g SelfFn
}

// @Requires x != nil
// @Ensures True
func holdSelfPair(x SelfFn) (p selfPair) {
	return selfPair{f: x, g: x}
}

// MakeBranchFieldBoom must refuse branch join dropping s.f == param (F2).
//
// @Ensures r != nil
func MakeBranchFieldBoom(cond bool) (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeBranchFieldBoom: the function literal used as a value may call through a function value or an interface value`
		var s selfPair
		if cond {
			s = selfPair{f: nil, g: nil}
		} else {
			s = holdSelfPair(param)
			s.g = nil
		}
		if s.f != nil {
			s.f(param)
		}
	}
}

// MakeLoopFieldBoom must refuse loop back-edge leaving stale s.f == 0 (F2).
//
// @Ensures r != nil
func MakeLoopFieldBoom() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeLoopFieldBoom: the function literal used as a value may call through a function value or an interface value`
		s := selfPair{f: nil, g: nil}
		// @Invariant 0 <= i And i <= 2
		// @Variant 2 - i
		for i := 0; i < 2; i++ {
			if i == 1 && s.f != nil {
				s.f(param)
			}
			s = holdSelfPair(param)
		}
	}
}

// MakeArrayIndexDup must refuse calling through local array element after a[0] = param (F2).
//
// @Ensures r != nil
func MakeArrayIndexDup() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeArrayIndexDup: the function literal used as a value may call through a function value or an interface value`
		var a [2]SelfFn
		a[0] = param
		if a[0] != nil {
			a[0](param)
		}
	}
}

// --- Probe 22: F3 — range over slice mutated inside loop body ---

// MakeRangeMutSlice must refuse ranging over bs while writing bs[1] = MakeRangeMutSlice() (F3).
//
// @Ensures r != nil
func MakeRangeMutSlice() (r SliceRunner) {
	return func(bs []SliceRunner) { // want `cannot verify MakeRangeMutSlice: the function literal used as a value may call through a function value or an interface value`
		// @Invariant 0 <= i And i <= |bs|
		for i, rr := range bs {
			if i == 0 && len(bs) >= 2 {
				bs[1] = MakeRangeMutSlice()
			} else if rr != nil {
				rr(make([]SliceRunner, 2))
			}
		}
	}
}

// --- Probe 23: F4 — in-place literal with named result and naked return ---

// MakeInPlaceNakedReturn must track named result out on naked return (F4).
//
// @Ensures r != nil
func MakeInPlaceNakedReturn() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeInPlaceNakedReturn: the function literal used as a value may call through a function value or an interface value`
		g := func() (out SelfFn) {
			out = param
			return
		}()
		if g != nil {
			g(param)
		}
	}
}

// --- Probe 24: F5 — variadic arguments after the first (same-package) ---

// @Requires x != nil And |fs| >= 2
// @Ensures True
func callSecondSelf(x SelfFn, fs ...SelfFn) {
	if fs[1] != nil {
		fs[1](x) // want `this call may not end`
	}
}

// MakeVariadicSecondLocal must refuse doubling param via 2nd variadic arg (F5).
//
// @Ensures r != nil
func MakeVariadicSecondLocal() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeVariadicSecondLocal: the function literal used as a value may call through a function value or an interface value`
		callSecondSelf(param, nil, param)
	}
}

// --- Probe 25: F6 — &a[0] on reassigned local array & (*func())(&fn) ---

type arrElemWrap struct {
	w      io.Writer
	arrTag int
}

// @Requires a != nil And a.w != nil
// @Modifies a.w
// @Ensures True
func (a *arrElemWrap) Put(p []byte) { _, _ = a.w.Write(p) }

func reassignArrElemAddr(w io.Writer) *arrElemWrap {
	var a [2]arrElemWrap
	a = [2]arrElemWrap{{w: w}, {}}
	p := &a[0]
	a = [2]arrElemWrap{{w: nil}, {}}
	return p
}

// MakeArrElemAddrWrap must refuse *arrElemWrap because &a[0] is taken on reassigned array a (F6).
//
// @Requires w != nil
// @Ensures out != nil
func MakeArrElemAddrWrap(w io.Writer) (out Writer) {
	return &arrElemWrap{w: w} // want `cannot verify MakeArrElemAddrWrap: Put may call through a function value or an interface value`
}

// @Requires x >= 0
// @Ensures True
type convFunc func(x int)

// @Requires f != nil
// @Ensures True
func (f *convFunc) Run() {
	if *f != nil {
		(*f)(1)
	}
}

func overwriteConvFunc(fn convFunc) {
	p := (*func(int))(&fn)
	*p = nil
}

// MakeFuncPtrConvWrap must refuse *convFunc because (*func(int))(&fn) overwrites it (F6).
//
// @Ensures r != nil
func MakeFuncPtrConvWrap() (r Runner) {
	var fn convFunc = func(x int) {}
	return &fn // want `cannot verify MakeFuncPtrConvWrap: Run may call through a function value or an interface value`
}

// --- Probe 26: F8 — formatted String() method calling through a value ---

type fmtGlobal int

func (m fmtGlobal) String() string {
	if globalFn != nil {
		globalFn()
	}
	return ""
}

// MakeFmtUncontracted must refuse fmt.Sprintf("%v", fmtGlobal(1)) inside a
// function value because fmtGlobal.String has no contract / calls globalFn (F8).
//
// @Ensures r != nil
func MakeFmtUncontracted() (r Fn) {
	return func() { // want `cannot verify MakeFmtUncontracted: the function literal used as a value may call through a function value or an interface value`
		_ = fmt.Sprintf("%v", fmtGlobal(1))
	}
}

// --- Probe 27: F7 — stateless wrapper whose method may modify states ---

// StateFlag has a state and no footprint.
//
// @State marked
type StateFlag interface {
	// @Receiver f
	// @Requires ~marked(f)
	// @Modifies f
	// @Ensures marked(f')
	Mark()
}

// StateEmit is a stateless interface whose RunState modifies its receiver's
// footprint and marks f.
type StateEmit interface {
	// @Receiver e
	// @Requires f != nil And ~marked(f)
	// @Modifies e, f
	// @Ensures True
	RunState(f StateFlag)
}

type opStateEmit struct {
	w        io.Writer
	stateTag int
}

// @Requires e != nil And e.w != nil And f != nil And ~marked(f)
// @Modifies e.w, f
// @Ensures True
func (e *opStateEmit) RunState(f StateFlag) {
	f.Mark()
	_, _ = e.w.Write([]byte("x"))
}

// MakeOpStateEmit must refuse converting *opStateEmit to stateless StateEmit
// because RunState modifies states (f.Mark), so mayWriteStates is true and
// the besideFootprint state target for e.w is not dropped (F7 soundness guard).
//
// @Requires w != nil
// @Ensures e != nil
func MakeOpStateEmit(w io.Writer) (e StateEmit) {
	return &opStateEmit{w: w} // want `RunState may modify the states of what it calls e.w, which StateEmit.RunState may not modify`
}

// --- Probe 28: defer modifying named result, continue/break before overwrite, switch fallthrough ---

// @Requires x != nil
// @Ensures True
func deferSetResult(x SelfFn) (out SelfFn) {
	defer func() {
		out = x
	}()
	return nil
}

// MakeDeferNamedReturn must refuse defer overwriting named result out = param.
//
// @Ensures r != nil
func MakeDeferNamedReturn() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeDeferNamedReturn: the function literal used as a value may call through a function value or an interface value`
		g := deferSetResult(param)
		if g != nil {
			g(param)
		}
	}
}

// MakeContinueDrop must refuse continue skipping s = nil after s = param.
//
// @Ensures r != nil
func MakeContinueDrop(cond bool) (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeContinueDrop: the function literal used as a value may call through a function value or an interface value`
		var s SelfFn
		// @Invariant 0 <= i And i <= 2
		// @Variant 2 - i
		for i := 0; i < 2; i++ {
			if i == 1 && s != nil {
				s(param)
			}
			s = param
			if cond {
				continue
			}
			s = nil
		}
	}
}

// MakeFallthroughDrop must refuse switch fallthrough carrying f = param into next case.
//
// @Ensures r != nil
func MakeFallthroughDrop(x int) (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeFallthroughDrop: the function literal used as a value may call through a function value or an interface value`
		var f SelfFn
		switch x {
		case 1:
			f = param
			fallthrough
		case 2:
			if f != nil {
				f(param)
			}
		}
	}
}

// --- Probe 29: R1 — variadic in-place function literal ---

// MakeInPlaceLitVariadic must refuse variadic in-place literal picking arg 1 (R1).
//
// @Ensures r != nil
func MakeInPlaceLitVariadic() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeInPlaceLitVariadic:.*parameter #0 is used 2 times`
		g := func(fs ...SelfFn) (out SelfFn) {
			if len(fs) > 1 {
				return fs[1]
			}
			return nil
		}(nil, param)
		if g != nil {
			g(param)
		}
	}
}

// --- Probe 30: R2 — reassigned receiver, reassigned parameter, and copied receiver ---

type valRecvBox struct {
	fValRecv SelfFn
}

// @Ensures True
func (b valRecvBox) Pick(param SelfFn) (out SelfFn) {
	b = valRecvBox{fValRecv: param}
	return b.fValRecv
}

// MakeValRecvAssign must refuse value receiver reassigned to hold param (R2).
//
// @Ensures r != nil
func MakeValRecvAssign() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeValRecvAssign:.*parameter #0 is used 2 times`
		var empty valRecvBox
		g := empty.Pick(param)
		if g != nil {
			g(param)
		}
	}
}

type ptrRecvBox struct {
	fPtrRecv SelfFn
}

// @Requires b != nil
// @Ensures True
func (b *ptrRecvBox) Pick(param SelfFn) (out SelfFn) {
	b = &ptrRecvBox{fPtrRecv: param}
	return b.fPtrRecv
}

// MakePtrRecvAssign must refuse pointer receiver reassigned to hold param (R2).
//
// @Ensures r != nil
func MakePtrRecvAssign() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakePtrRecvAssign:.*parameter #0 is used 2 times`
		empty := &ptrRecvBox{}
		g := empty.Pick(param)
		if g != nil {
			g(param)
		}
	}
}

type paramPtrBox struct {
	fParamPtr SelfFn
}

// @Requires b != nil
// @Ensures True
func pickParamPtr(b *paramPtrBox, param SelfFn) (out SelfFn) {
	b = &paramPtrBox{fParamPtr: param}
	return b.fParamPtr
}

// MakeParamPtrAssign must refuse pointer parameter reassigned to hold param (R2).
//
// @Ensures r != nil
func MakeParamPtrAssign() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeParamPtrAssign:.*parameter #0 is used 2 times`
		empty := &paramPtrBox{}
		g := pickParamPtr(empty, param)
		if g != nil {
			g(param)
		}
	}
}

// AssignFuncRecv is a defined function type with a contract for Probe 30.
//
// @Ensures True
type AssignFuncRecv func(AssignFuncRecv)

// @Ensures True
func (f AssignFuncRecv) Call(param AssignFuncRecv) {
	f = param
	if f != nil {
		f(param) // want `this call may not end`
	}
}

// MakeFuncRecvAssign must refuse defined-func receiver reassigned before calling f(param) (R2).
//
// @Ensures r != nil
func MakeFuncRecvAssign() (r AssignFuncRecv) {
	return func(param AssignFuncRecv) { // want `cannot verify MakeFuncRecvAssign:.*parameter #0 is used 2 times`
		var empty AssignFuncRecv
		empty.Call(param)
	}
}

type copyRecvBox struct {
	fCopyRecv SelfFn
}

// @Ensures True
func (b copyRecvBox) GetCopy() (out SelfFn) {
	v := b
	return v.fCopyRecv
}

// MakeCopyRecv must refuse returning a field through a copy of the receiver (R2b).
//
// @Ensures r != nil
func MakeCopyRecv() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeCopyRecv:.*parameter #0 is used 2 times`
		b := copyRecvBox{fCopyRecv: param}
		g := b.GetCopy()
		if g != nil {
			g(param)
		}
	}
}

// --- Probe 31: R3 — recvIsOurRecv after reassignment and promoted embedded shadowing ---

type helperRecvBox struct {
	fHelperRecv SelfFn
}

// @Ensures True
func (b helperRecvBox) Inner() (out SelfFn) {
	return b.fHelperRecv
}

// @Ensures True
func (b helperRecvBox) Outer(param SelfFn) (out SelfFn) {
	b = helperRecvBox{fHelperRecv: param}
	return b.Inner()
}

// MakeRecvAssignCallHelper must refuse reassigned receiver calling helper method (R3).
//
// @Ensures r != nil
func MakeRecvAssignCallHelper() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeRecvAssignCallHelper:.*parameter #0 is used 2 times`
		var empty helperRecvBox
		g := empty.Outer(param)
		if g != nil {
			g(param)
		}
	}
}

// ShadowSelfFn is a distinct self-taking function type with a contract for Probe 31.
//
// @Ensures True
type ShadowSelfFn func(ShadowSelfFn)

type embedInnerBox struct {
	fEmbed ShadowSelfFn
}

// @Ensures True
func (i embedInnerBox) Inner() (out ShadowSelfFn) {
	return i.fEmbed
}

type embedOuterBox struct {
	embedInnerBox
	fEmbed ShadowSelfFn
}

// @Ensures True
func (o embedOuterBox) Get() (out ShadowSelfFn) {
	return o.Inner()
}

// MakeRecvEmbedShadow must refuse promoted embedded method whose field name
// collides with an outer field (R3).
//
// @Ensures r != nil
func MakeRecvEmbedShadow() (r ShadowSelfFn) {
	return func(param ShadowSelfFn) { // want `cannot verify MakeRecvEmbedShadow:.*parameter #0 is used 2 times`
		o := embedOuterBox{embedInnerBox: embedInnerBox{fEmbed: param}}
		g := o.Get()
		if g != nil {
			g(param)
		}
	}
}

// --- Probe 32: R4 — value receiver crossing a mutable intermediate pointer field ---

type midPtrInner struct {
	fMidLeaf Fn
}

type midPtrMid struct {
	qMid *midPtrInner
}

type midPtrOuter struct {
	pMid *midPtrMid
}

func mutateMidPtr(m *midPtrMid, in *midPtrInner) { m.qMid = in }

// @Requires o.pMid != nil And o.pMid.qMid != nil
// @Ensures True
func (o midPtrOuter) Run() {
	if o.pMid.qMid.fMidLeaf != nil {
		o.pMid.qMid.fMidLeaf() // want `this call may not end`
	}
}

// MakeValRecvMidPtr must refuse value conversion when an intermediate field
// behind a pointer is mutated (R4).
//
// @Ensures out != nil
func MakeValRecvMidPtr(f Fn) (out Runner) {
	m := &midPtrMid{qMid: &midPtrInner{fMidLeaf: f}}
	return midPtrOuter{pMid: m} // want `cannot verify MakeValRecvMidPtr:.*field midPtrMid\.qMid is not immutable`
}

type prePtrInner struct {
	fPreLeaf Fn
}

type prePtrOuter struct {
	pPre *prePtrInner
}

func mutatePrePtr(o *prePtrOuter, in *prePtrInner) { o.pPre = in }

// @Requires o.pPre != nil
// @Ensures True
func (o prePtrOuter) Run() {
	if o.pPre.fPreLeaf != nil {
		o.pPre.fPreLeaf() // want `this call may not end`
	}
}

// MakePtrConvPrePtrMut must refuse pointer conversion &prePtrOuter{...} when
// the pre-pointer field pPre is mutated, even though fPreLeaf is immutable (R4).
//
// @Ensures out != nil
func MakePtrConvPrePtrMut(f Fn) (out Runner) {
	in := &prePtrInner{fPreLeaf: f}
	return &prePtrOuter{pPre: in} // want `cannot verify MakePtrConvPrePtrMut:.*converting pointer \*prePtrOuter`
}

// --- Probe 33: R5 — interface method value duplication ---

// SelfReceiver is an interface whose method takes another SelfReceiver.
type SelfReceiver interface {
	// @Requires True
	// @Ensures True
	Apply(other SelfReceiver)
}

// SelfReceiverFn is a contracted function type taking SelfReceiver.
//
// @Ensures True
type SelfReceiverFn func(SelfReceiver)

// MakeIfaceMethodValueDup must refuse calling an interface method value with
// its own receiver s (R5).
//
// @Ensures r != nil
func MakeIfaceMethodValueDup() (r SelfReceiverFn) {
	return func(s SelfReceiver) { // want `cannot verify MakeIfaceMethodValueDup:.*parameter #0 is used 2 times`
		if s != nil {
			var f SelfReceiverFn = s.Apply
			f(s)
		}
	}
}

// --- Probe 34: Zero-code struct converted to interface inside composite literal or indirect call arg ---

type zeroCodeSelf struct{}

// @Ensures True
func (zeroCodeSelf) Apply(other SelfReceiver) {
	if other != nil {
		other.Apply(zeroCodeSelf{}) // want `cannot verify Apply:.*conversion overhead cycle zeroCodeSelf -> zeroCodeSelf`
	}
}

// MakeZeroCodeArgSelf must refuse zero-code struct converted to interface inside
// an indirect call argument (self-loop zeroCodeSelf -> zeroCodeSelf).
//
// @Ensures out != nil
func MakeZeroCodeArgSelf() (out SelfReceiver) {
	return zeroCodeSelf{} // want `cannot verify MakeZeroCodeArgSelf:.*conversion overhead cycle zeroCodeSelf -> zeroCodeSelf`
}

// --- Probe 35: S2-1 — slice field on pointer and value receiver structs ---

type sliceFieldPtrBox struct {
	bsPtr []Fn
}

// @Requires s != nil
// @Ensures True
func (s *sliceFieldPtrBox) Run() {
	if len(s.bsPtr) > 0 && s.bsPtr[0] != nil {
		s.bsPtr[0]() // want `this call may not end`
	}
}

// MakeSliceFieldPtr must refuse *sliceFieldPtrBox because s.bsPtr is a mutable
// slice container whose elements can be mutated after boxing (S2-1).
//
// @Ensures out != nil
func MakeSliceFieldPtr() (out Runner) {
	bs := make([]Fn, 1)
	return &sliceFieldPtrBox{bsPtr: bs} // want `cannot verify MakeSliceFieldPtr:.*field s\.bsPtr reaches mutable callable memory`
}

type sliceFieldValBox struct {
	bsVal []Fn
}

// @Ensures True
func (s sliceFieldValBox) Run() {
	if len(s.bsVal) > 0 && s.bsVal[0] != nil {
		s.bsVal[0]() // want `this call may not end`
	}
}

// MakeSliceFieldVal must refuse value conversion sliceFieldValBox because
// copying the slice header shares the mutable backing array (S2-1).
//
// @Ensures out != nil
func MakeSliceFieldVal() (out Runner) {
	bs := make([]Fn, 1)
	return sliceFieldValBox{bsVal: bs} // want `cannot verify MakeSliceFieldVal:.*field s\.bsVal reaches mutable callable memory`
}

// --- Probe 36: S2-1 — slice field via parameter helper (Case 2) ---

type sliceParamBox struct {
	other   SelfFn
	bsParam []SelfFn
}

// @Requires s != nil
// @Ensures True
func pickSliceParam(s *sliceParamBox) (out SelfFn) {
	if len(s.bsParam) > 0 {
		return s.bsParam[0]
	}
	return nil
}

// MakeSliceFieldParam must refuse *sliceParamBox delegating s.bsParam to a
// parameter helper (S2-1 Case 2: fieldKeyParam must not apply to mutable slice).
//
// @Ensures r != nil
func MakeSliceFieldParam() (r SelfFn) {
	return func(param SelfFn) { // want `cannot verify MakeSliceFieldParam:.*parameter #0 is used 2 times`
		s := &sliceParamBox{other: param, bsParam: nil}
		g := pickSliceParam(s)
		if g != nil {
			g(param)
		}
	}
}
