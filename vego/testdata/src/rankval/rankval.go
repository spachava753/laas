// Package rankval holds ordinary rank-bounded programs exercising Feature 44
// Step 1: rank-stratified interface conversions, function values, escaping
// closures, non-owned immutable wrapper footprints, guarded field transport,
// value-receiver conversions, defined function adapters, and shipped wrappers.
package rankval

import (
	"fmt"
	"io"
)

// --- Types ---

// Step transforms an integer.
//
// @Requires 0 <= x <= 100
// @Ensures 0 <= y <= 200
type Step func(x int) (y int)

// Doubler transforms an integer by calling a Step.
//
// @Requires 0 <= x <= 100 And 0 <= delta <= 10
// @Ensures 0 <= y <= 210
type Doubler func(x, delta int) (y int)

// Emit writes a tag to a destination.
type Emit interface {
	// @Receiver e
	// @Modifies e
	// @Ensures True
	Emit()
}

// Sink receives a byte slice.
type Sink interface {
	// @Receiver s
	// @Modifies s
	// @Ensures True
	Put(p []byte)
}

// Metric computes a score.
type Metric interface {
	// @Requires 0 <= x <= 100 And 0 <= bonus <= 10
	// @Ensures 0 <= n <= 210
	Score(x, bonus int) (n int)
}

// --- 1. Unexported non-escaping pointer-receiver wrappers (both orders) ---

// Order 1: constructor before wrapper type and method.

// MakeEmitA wraps w in an unexported non-escaping pointer wrapper.
//
// @Requires w != nil
// @Ensures e != nil
func MakeEmitA(w io.Writer) (e Emit) {
	return &emitA{w: w}
}

type emitA struct {
	w   io.Writer
	buf [16]byte
}

// @Requires a != nil And a.w != nil
// @Modifies a, a.w
// @Ensures True
func (a *emitA) Emit() {
	a.buf[0] = 'a'
	_, _ = a.w.Write(a.buf[:1])
}

// Order 2: wrapper type and method before constructor.

type emitB struct {
	w   io.Writer
	buf [16]byte
}

// @Requires b != nil And b.w != nil
// @Modifies b, b.w
// @Ensures True
func (b *emitB) Emit() {
	b.buf[0] = 'b'
	_, _ = b.flush()
}

// Private helper method on *emitB (tests paramField without false self-loop).
//
// @Requires b != nil And b.w != nil
// @Modifies b.w
// @Ensures True
func (b *emitB) flush() (n int, err error) {
	return b.w.Write(b.buf[:1])
}

// MakeEmitB wraps w in emitB.
//
// @Requires w != nil
// @Ensures e != nil
func MakeEmitB(w io.Writer) (e Emit) {
	return &emitB{w: w}
}

// --- 2. Chained wrappers (WrapA(WrapB(leaf)) and WrapB(WrapA(leaf))) ---

type leafSink struct {
	count int
}

// @Requires l != nil
// @Modifies l
// @Ensures True
func (l *leafSink) Put(p []byte) {
	if l.count < 1000 {
		l.count++
	}
}

type wrapA struct {
	s Sink
}

// @Requires a != nil And a.s != nil
// @Modifies a.s
// @Ensures True
func (a *wrapA) Emit() {
	a.s.Put([]byte("a"))
}

type wrapB struct {
	w io.Writer
}

// @Requires b != nil And b.w != nil
// @Modifies b.w
// @Ensures True
func (b *wrapB) Put(p []byte) {
	_, _ = b.w.Write(p)
}

// ChainAB wraps a Writer in wrapB (Sink) and then wrapA (Emit).
//
// @Requires w != nil
// @Ensures e != nil
func ChainAB(w io.Writer) (e Emit) {
	var s Sink = &wrapB{w: w}
	return &wrapA{s: s}
}

// ChainLeaf wraps leafSink in wrapA.
//
// @Ensures e != nil
func ChainLeaf() (e Emit) {
	var s Sink = &leafSink{}
	return &wrapA{s: s}
}

// --- 3. Value-receiver struct wrappers (converted by value, both orders) ---

// ValEmitA wraps an io.Writer by value (exported struct allowed ONLY by value).
type ValEmitA struct {
	W io.Writer
}

// @Requires v.W != nil
// @Modifies v.W
// @Ensures True
func (v ValEmitA) Emit() {
	_, _ = v.W.Write([]byte("v"))
}

// MakeValEmitA converts ValEmitA by value.
//
// @Requires w != nil
// @Ensures e != nil
func MakeValEmitA(w io.Writer) (e Emit) {
	return ValEmitA{W: w}
}

// MakeValEmitB converts ValEmitB by value (declared after).
//
// @Requires w != nil
// @Ensures e != nil
func MakeValEmitB(w io.Writer) (e Emit) {
	return ValEmitB{W: w}
}

// ValEmitB wraps an io.Writer by value.
type ValEmitB struct {
	W io.Writer
}

// @Requires v.W != nil
// @Modifies v.W
// @Ensures True
func (v ValEmitB) Emit() {
	_, _ = io.WriteString(v.W, "v")
}

// --- 4. PairWrap (max) and Compose (sum) ---

type pairEmit struct {
	w1 io.Writer
	w2 io.Writer
}

// @Requires p != nil And p.w1 != nil And p.w2 != nil
// @Modifies p.w1, p.w2
// @Ensures True
func (p *pairEmit) Emit() {
	w1, w2 := p.w1, p.w2
	_, _ = w1.Write([]byte("1"))
	_, _ = w2.Write([]byte("2"))
}

// MakePairEmit wraps two writers sequentially (max rank).
//
// @Requires w1 != nil And w2 != nil
// @Ensures e != nil
func MakePairEmit(w1, w2 io.Writer) (e Emit) {
	return &pairEmit{w1: w1, w2: w2}
}

// MakePairSame wraps the SAME writer in both fields (sequential calls -> max = 1*r_w).
//
// @Requires w != nil
// @Ensures e != nil
func MakePairSame(w io.Writer) (e Emit) {
	return &pairEmit{w1: w, w2: w}
}

// --- 5. Defined function adapter types (by value and unexported non-escaping ptr) ---

// @Requires 0 <= x <= 100
// @Ensures 0 <= n <= 200
type scoreFunc func(x int) (n int)

// @Requires 0 <= x <= 100 And 0 <= bonus <= 10
// @Ensures 0 <= n <= 210
func (f scoreFunc) Score(x, bonus int) (n int) {
	if f == nil {
		return 0
	}
	return f(x) + bonus
}

// @Requires 0 <= x <= 100
// @Ensures 0 <= y <= 200
func addOne(x int) (y int) {
	return x + 1
}

// MakeScoreAdapter converts scoreFunc by value.
//
// @Ensures m != nil
func MakeScoreAdapter() (m Metric) {
	return scoreFunc(addOne)
}

// MakeScoreAdapterPtr converts unexported non-escaping *scoreFunc by pointer.
//
// @Ensures m != nil
func MakeScoreAdapterPtr() (m Metric) {
	f := scoreFunc(addOne)
	return &f
}

// --- 6. Higher-order closures, iterators, and middleware (both orders) ---

// DecorateA returns a Doubler closure capturing final Step f.
//
// @Requires f != nil
// @Ensures d != nil
func DecorateA(f Step) (d Doubler) {
	return func(x, delta int) (y int) {
		return f(x) + delta
	}
}

// DecorateB wraps a Step with a helper call.
//
// @Requires f != nil
// @Ensures d != nil
func DecorateB(f Step) (d Doubler) {
	return func(x, delta int) (y int) {
		return applyStep(f, x) + delta
	}
}

// @Requires f != nil And 0 <= x <= 100
// @Ensures 0 <= y <= 200
func applyStep(f Step, x int) (y int) {
	return f(x)
}

// Yield is an iterator callback.
//
// @Requires 0 <= x <= 100
// @Ensures True
type Yield func(x int) (ok bool)

// Seq is an iterator function type.
//
// @Requires yield != nil
// @Ensures True
type Seq func(yield Yield)

// MakeSeq returns an iterator calling yield on 0..n-1.
//
// @Requires 0 <= n <= 100
// @Ensures s != nil
func MakeSeq(n int) (s Seq) {
	return func(yield Yield) {
		// @Invariant 0 <= i <= n
		// @Variant n - i
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

// NamedSeq is a named iterator function used as a Seq value.
//
// @Requires yield != nil
// @Ensures True
func NamedSeq(yield Yield) {
	_ = yield(1)
	_ = yield(2)
}

// GetNamedSeq returns NamedSeq as a Seq value.
//
// @Ensures s != nil
func GetNamedSeq() (s Seq) {
	return NamedSeq
}

// --- 7. Trusted runs+asserts (fmt.Fprintf, io.WriteString) and shipped keeps ---

type fmtEmit struct {
	w io.Writer
}

// @Requires f != nil And f.w != nil
// @Modifies f.w
// @Ensures True
func (f *fmtEmit) Emit() {
	_, _ = fmt.Fprintf(f.w, "ok")
}

// MakeFmtEmit wraps w and formats into it via fmt.Fprintf.
//
// @Requires w != nil
// @Ensures e != nil
func MakeFmtEmit(w io.Writer) (e Emit) {
	return &fmtEmit{w: w}
}

// MakeMultiEmit wraps w in io.MultiWriter inside emitA (shipped keeps ReturnRank).
//
// @Requires w1 != nil And w2 != nil
// @Ensures e != nil
func MakeMultiEmit(w1, w2 io.Writer) (e Emit) {
	mw := io.MultiWriter(w1, w2)
	return &emitA{w: mw}
}

// --- 8. Footprint soundness of non-owned wrapper (D5) ---

// MakeEmitFreshFail must NOT falsely prove fresh(e) because e's footprint
// contains w's footprint.
//
// @Requires w != nil
// @Ensures e != nil And fresh(e)
func MakeEmitFreshFail(w io.Writer) (e Emit) {
	return &emitA{w: w} // want `postcondition may not hold: fresh\(e\)`
}

// MakeEmitFreshAB proves fresh(e1, w1) and fresh(e2, w2) for non-owned
// stateless-interface wrappers (F7, order AB).
//
// @Requires w1 != nil And w2 != nil
// @Ensures e1 != nil And e2 != nil And fresh(e1, w1) And fresh(e2, w2)
func MakeEmitFreshAB(w1, w2 io.Writer) (e1, e2 Emit) {
	return &emitA{w: w1}, &emitB{w: w2}
}

// MakeEmitFreshBA proves fresh(e1, w1) and fresh(e2, w2) in reverse order (F7, order BA).
//
// @Requires w1 != nil And w2 != nil
// @Ensures e1 != nil And e2 != nil And fresh(e1, w1) And fresh(e2, w2)
func MakeEmitFreshBA(w1, w2 io.Writer) (e1, e2 Emit) {
	return &emitB{w: w1}, &emitA{w: w2}
}

// MakeValEmitFreshAB proves fresh(e1, w1) and fresh(e2, w2) for value-receiver
// wrappers (F7).
//
// @Requires w1 != nil And w2 != nil
// @Ensures e1 != nil And e2 != nil And fresh(e1, w1) And fresh(e2, w2)
func MakeValEmitFreshAB(w1, w2 io.Writer) (e1, e2 Emit) {
	return ValEmitA{W: w1}, ValEmitB{W: w2}
}

// UseEmitFresh calls e.Emit() on a wrapper returned with fresh(e1, w) under
// Modifies w and proves a separate counter c is unchanged (F7 end-to-end).
//
// @Requires w != nil And c != nil
// @Modifies w
// @Ensures c'.n = c.n
func UseEmitFresh(w io.Writer, c *countWriter) {
	e1, _ := MakeEmitFreshAB(w, w)
	e1.Emit()
}

type countWriter struct {
	n int
}

// @Requires c != nil
// @Modifies c
// @Ensures n = |p| And err = nil
func (c *countWriter) Write(p []byte) (n int, err error) {
	if c.n < 1000000 {
		c.n++
	}
	return len(p), nil
}

// CounterInvalidated must NOT falsely prove c'.n is unchanged across e.Emit().
//
// @Requires c != nil
// @Modifies c
// @Ensures c'.n = c.n
func CounterInvalidated(c *countWriter) {
	var e Emit = &emitA{w: c}
	e.Emit()
} // want `postcondition may not hold: c'.n = c.n`

// NilWrapperFails must reject converting nil *emitA (guarded transport must not
// assert anything false when kept == nil).
//
// @Ensures e != nil
func NilWrapperFails() (e Emit) {
	var a *emitA
	return a // want `precondition of Emit may not hold: a != nil`
}

// MethodValueEmit converts a.Emit as a function value (tests madeFrom transport).
//
// @Ensures True
type Action func()

// MakeAction uses a method value on an unexported non-escaping wrapper whose
// method writes nothing.
type pureRead struct {
	s Step
}

// @Requires p != nil And p.s != nil
// @Ensures True
func (p *pureRead) Run() {
	_ = p.s(1)
}

// MakeActionFromMethodValue tests guarded immutable field transport in madeFrom.
//
// @Requires s != nil
// @Ensures a != nil
func MakeActionFromMethodValue(s Step) (a Action) {
	p := &pureRead{s: s}
	return p.Run
}
