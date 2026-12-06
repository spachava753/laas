package genericmethodbad

import (
	"cmp"
	"encoding/json"
	"fmt"
	"genericfn"
	"slices"
	"sync"
	"sync/atomic"
)

// Point is a plain concrete struct.
type Point struct{ X, Y int }

// Positive has a type invariant.
//
// @Invariant n > 0
type Positive struct{ n int }

// KStruct is a struct (unsupported as a vego map key).
type KStruct struct{ A int }

// EqBox compares two T values with == in a method (sets UsesEq on receiver T).
type EqBox[T comparable] struct {
	A, B T
}

// Equal compares A and B with ==.
//
// @Requires e != nil
// @Ensures True
func (e *EqBox[T]) Equal() (r bool) {
	return e.A == e.B
}

// OuterEq forwards to EqBox[T].Equal (transitive method UsesEq propagation).
type OuterEq[T comparable] struct {
	Inner *EqBox[T]
}

// Check calls Inner.Equal.
//
// @Requires o != nil And o.Inner != nil
// @Ensures True
func (o *OuterEq[T]) Check() (r bool) {
	return o.Inner.Equal()
}

// Checker is a contracted interface satisfied by *EqBox[T].
type Checker interface {
	// @Ensures True
	Equal() (r bool)
}

// BoolFn is a contracted function type for generic method-value tests.
//
// @Ensures True
type BoolFn func() (r bool)

// MapBox uses receiver type parameter K as a map key (sets UsesMapKey on K).
type MapBox[K comparable, V any] struct {
	m map[K]V
}

// Has reports whether k is in the map.
//
// @Requires b != nil
// @Ensures True
func (b *MapBox[K, V]) Has(k K) (r bool) {
	_, ok := b.m[k]
	return ok
}

// SamePairF tests fail-closed incomparable generic struct invariant at float64 (D8).
//
// @Invariant A = B // want `float`
type SamePairF[T any] struct {
	A, B T
}

// SamePairP tests fail-closed incomparable generic struct invariant at struct Point (D8).
//
// @Invariant A = B // want `name one of its fields`
type SamePairP[T any] struct {
	A, B T
}

// ContradictInv has contradictory invariants on a generic struct.
//
// @Invariant N > 0 // want `contradict each other`
// @Invariant N < 0
type ContradictInv[T any] struct {
	N int
	V T
}

// UnionInv declares an invariant on a generic struct with an unsupported union constraint.
//
// @Invariant N >= 0 // want `multi-term union`
type UnionInv[T ~int | ~int64] struct {
	N int
	V T
}

// NonNeg has a non-negative count invariant.
//
// @Invariant n >= 0
type NonNeg[T any] struct {
	n   int
	Val T
}

// Break violates NonNeg's invariant on return.
//
// @Requires x != nil
// @Modifies x
// @Ensures True
func (x *NonNeg[T]) Break() {
	x.n = -1
} // want `invariant of NonNeg may not hold`

// CallBoxMutex refuses sync.Mutex as receiver type arg.
//
// @Requires b != nil
// @Ensures True
func CallBoxMutex(b *genericfn.Box[sync.Mutex]) {
	_ = b.Get() // want `holds a state`
}

// CallBoxPositive refuses Positive (invariant by value) as receiver type arg.
//
// @Requires b != nil
// @Ensures True
func CallBoxPositive(b *genericfn.Box[Positive]) {
	_ = b.Get() // want `type invariant by value`
}

// CallBoxArray refuses [2]int as receiver type arg.
//
// @Requires b != nil
// @Ensures True
func CallBoxArray(b *genericfn.Box[[2]int]) {
	_ = b.Get() // want `array type`
}

// CallEqBoxAny refuses any as receiver type arg where method executes ==.
//
// @Requires e != nil
// @Ensures True
func CallEqBoxAny(e *EqBox[any]) (r bool) {
	return e.Equal() // want `== may compare with a panic`
}

// CallOuterEqAny enforces transitive UsesEq across generic method calls.
//
// @Requires o != nil And o.Inner != nil
// @Ensures True
func CallOuterEqAny(o *OuterEq[any]) (r bool) {
	return o.Check() // want `== may compare with a panic`
}

// ConvertEqBoxAnyToIface must refuse converting *EqBox[any] to Checker in madeAs!
//
// @Requires e != nil
// @Ensures True
func ConvertEqBoxAnyToIface(e *EqBox[any]) (r bool) {
	var c Checker = e // want `== may compare with a panic`
	return c.Equal()
}

// MethodValEqBoxAny must refuse converting (*EqBox[any]).Equal to BoolFn in madeAs!
//
// @Requires e != nil
// @Ensures True
func MethodValEqBoxAny(e *EqBox[any]) (r bool) {
	var f BoolFn = e.Equal // want `== may compare with a panic`
	return f()
}

// WrapMethodVal returns a generic method value (*EqBox[T]).Equal as BoolFn.
// Its GenericMeta must inherit UsesEq from (*EqBox[T]).Equal!
//
// @Requires e != nil
// @Ensures f != nil
func WrapMethodVal[T comparable](e *EqBox[T]) (f BoolFn) {
	return e.Equal
}

// SneakViaMethodVal must refuse WrapMethodVal[any] because EqBox.Equal uses ==!
//
// @Requires e != nil
// @Ensures True
func SneakViaMethodVal(e *EqBox[any]) (r bool) {
	f := WrapMethodVal[any](e) // want `== may compare with a panic`
	return f()
}

// CallMapBoxStructKey refuses KStruct where generic method uses K as map key.
//
// @Requires b != nil
// @Ensures True
func CallMapBoxStructKey(b *MapBox[KStruct, int], k KStruct) (r bool) {
	return b.Has(k) // want `not a supported map key type`
}

// UseSamePairFloat must fail closed on incomparable generic struct invariant (D8).
//
// @Ensures True
func UseSamePairFloat(p SamePairF[float64]) { // want `float`
	_ = p
}

// UseSamePairPoint must fail closed on incomparable generic struct invariant (D8).
//
// @Ensures True
func UseSamePairPoint(p SamePairP[Point]) { // want `name one of its fields`
	_ = p
}

// WashViaBoxGet must NOT assume Positive's invariant on genericfn.Box[*Positive].Get() (S2-1).
//
// @Requires p != nil
// @Modifies p
// @Ensures p.n' > 0
func (p *Positive) WashViaBoxGet() {
	p.n = -1
	b := &genericfn.Box[*Positive]{Val: p}
	q := b.Get()
	if q.n <= 0 {
		panic("invariant broken via Box.Get") // want `panic`
	}
	p.n = 1
}

// Step1 and Runner test rank stratification cycle detection on generic structs.
//
// @Ensures True
type Step1 func(int)

// Runner is a contracted interface.
type Runner interface {
	// @Ensures True
	Run()
}

// recValDecor wraps Step1 in a generic struct with a value receiver.
type recValDecor[T any] struct {
	f   Step1
	val T
}

// Run calls d.f.
//
// @Ensures True
func (d recValDecor[T]) Run() {
	if d.f != nil {
		d.f(1) // want `this call may not end`
	}
}

// LoopValDecor creates a rank cycle through recValDecor[int] -> Runner.
//
// @Ensures True
func LoopValDecor() {
	var r Runner = recValDecor[int]{f: func(int) { LoopValDecor() }, val: 1} // want `cannot be proved to terminate`
	r.Run()
}

// ptrDecor wraps Step1 behind a pointer receiver on an unexported generic struct.
type ptrDecor[T any] struct {
	f   Step1
	val T
}

// Run calls d.f.
//
// @Requires d != nil
// @Ensures True
func (d *ptrDecor[T]) Run() {
	if d.f != nil {
		d.f(1) // want `this call may not end`
	}
}

// MutatePtrDecor mutates d.f on ptrDecor[int] (must not slip past immutableStructField!).
//
// @Ensures True
func MutatePtrDecor() {
	d := &ptrDecor[int]{val: 1}
	d.f = func(int) {}
	_ = d
}

// ConvertPtrDecor must refuse converting *ptrDecor[int] to Runner.
//
// @Requires d != nil
// @Ensures True
func ConvertPtrDecor(d *ptrDecor[int]) {
	var r Runner = d // want `cannot be proved to terminate`
	r.Run()
}

// AtomicPointerStore must remain refused (D9: Store is NOT shipped).
//
// @Requires p != nil
// @Ensures True
func AtomicPointerStore(p *atomic.Pointer[int], x *int) {
	p.Store(x) // want `with no contract`
}

// AtomicPointerLoadNil violates requires x != nil on (*sync/atomic.Pointer[T]).Load.
//
// @Ensures True
func AtomicPointerLoadNil() {
	var p *atomic.Pointer[int]
	_ = p.Load() // want `precondition of Load may not hold`
}

// AtomicPointerLoadAny refuses code-holding type arg any on atomic.Pointer[any].Load.
//
// @Requires p != nil
// @Ensures True
func AtomicPointerLoadAny(p *atomic.Pointer[any]) {
	_ = p.Load() // want `interface value`
}

// CmpOrAny refuses any on cmp.Or (comparable constraint).
//
// @Ensures True
func CmpOrAny(a, b any) (r any) {
	return cmp.Or(a, b) // want `== may compare with a panic`
}

// SlicesIsSortedFloat refuses []float64 on slices.IsSorted.
//
// @Ensures True
func SlicesIsSortedFloat(xs []float64) (r bool) {
	return slices.IsSorted(xs) // want `float`
}

// SlicesIsSortedString refuses []string on slices.IsSorted.
//
// @Ensures True
func SlicesIsSortedString(xs []string) (r bool) {
	return slices.IsSorted(xs) // want `no order`
}

// --- S3-1: handOver must normalize and check generic method values ---

// CmpBox compares two T values with == (UsesEq on receiver T).
type CmpBox[T comparable] struct{}

// Eq compares a and b.
//
// @Ensures True
func (CmpBox[T]) Eq(a, b T) (ok bool) {
	return a == b
}

// Apply2 calls f(a, b) via a Calls contract.
//
// @Calls f(u, v) When True
// @Ensures True
func Apply2(a, b any, f func(any, any) bool) (ok bool) {
	return f(a, b)
}

// SmuggleMethodValToSourceCalls must refuse handing CmpBox[any].Eq (S3-1).
//
// @Ensures True
func SmuggleMethodValToSourceCalls(a, b any) (ok bool) {
	var c CmpBox[any]
	return Apply2(a, b, c.Eq) // want `== may compare with a panic`
}

// CmpPosZero constructs a zero T in Eq (tests holdsInvariantByValue via handOver).
type CmpPosZero[T any] struct{}

// Eq ignores its args and constructs a zero T.
//
// @Ensures True
func (CmpPosZero[T]) Eq(a, b T) (ok bool) {
	var z T
	_ = z
	return true
}

// SmuggleMethodValPosToSlices must refuse handing CmpPosZero[Positive].Eq to slices.EqualFunc (S3-1).
//
// @Ensures True
func SmuggleMethodValPosToSlices(xs, ys []Positive) (ok bool) {
	var c CmpPosZero[Positive]
	return slices.EqualFunc(xs, ys, c.Eq) // want `type invariant by value`
}

// --- S3-2: typedError must check generic error methods ---

// EvilErr compares two T fields with == in Error().
type EvilErr[T comparable] struct{ a, b T }

// Error compares e.a and e.b.
//
// @Ensures True
func (e *EvilErr[T]) Error() (s string) {
	if e == nil {
		return "nil"
	}
	if e.a == e.b {
		return "same"
	}
	return "diff"
}

// MakeEvilErr must refuse converting *EvilErr[error] to error (S3-2).
//
// @Ensures ok -> err = nil
// @Ensures ~ok -> err != nil
func MakeEvilErr(ok bool, a, b error) (err error) {
	if ok {
		return nil
	}
	return &EvilErr[error]{a: a, b: b} // want `== may compare with a panic`
}

// --- S3-3: checkFormattable must check generic String/Error methods ---

// EvilStr compares two T fields with == in String().
type EvilStr[T comparable] struct{ a, b T }

// String compares e.a and e.b.
//
// @Ensures |s| <= 4
func (e EvilStr[T]) String() (s string) {
	if e.a == e.b {
		return "same"
	}
	return "diff"
}

// BoomFmt must refuse formatting EvilStr[any] via fmt.Sprint (S3-3).
//
// @Ensures True
func BoomFmt(a, b any) (s string) {
	return fmt.Sprint(EvilStr[any]{a: a, b: b}) // want `== may compare with a panic`
}

// ZeroStr constructs a zero T in String().
type ZeroStr[T any] struct{ v T }

// String constructs a zero T.
//
// @Ensures |s| <= 4
func (z ZeroStr[T]) String() (s string) {
	var zero T
	_ = zero
	return "ok"
}

// BoomFmtPos must refuse formatting ZeroStr[Positive] via fmt.Sprint (S3-3).
//
// @Ensures True
func BoomFmtPos(p Positive) (s string) {
	return fmt.Sprint(ZeroStr[Positive]{v: p}) // want `type invariant by value`
}

// --- Audit fix: json.go routeMethod must check generic Write methods ---

// EvilWriter compares two T fields with == in Write.
type EvilWriter[T comparable] struct{ a, b T }

// Write compares w.a and w.b.
//
// @Requires w != nil
// @Ensures n = |p| And err = nil
func (w *EvilWriter[T]) Write(p []byte) (n int, err error) {
	if w.a == w.b {
		return len(p), nil
	}
	return len(p), nil
}

// BoomJsonEncoder must refuse json.NewEncoder(&EvilWriter[any]{}).Encode(1).
//
// @Ensures True
func BoomJsonEncoder(a, b any) (err error) {
	w := &EvilWriter[any]{a: a, b: b}
	return json.NewEncoder(w).Encode(1) // want `== may compare with a panic`
}
