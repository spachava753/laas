package genericmethod

import (
	"cmp"
	"fmt"
	"genericfn"
	"slices"
	"sync/atomic"
)

// Point is a plain concrete struct.
type Point struct{ X, Y int }

// Node is a concrete struct with a method (verifies atomic.Pointer[Node].Load
// closes recursion:through-call via asserts: {T: []}).
type Node struct{ ID int }

func (Node) String() string { return "node" }

// LocalBox exercises pointer and value receiver methods, self-calls, and
// generic-to-generic method calls.
type LocalBox[T any] struct {
	Val T
}

// GetVal uses a value receiver on a generic struct.
//
// @Ensures r = b.Val
func (b LocalBox[T]) GetVal() (r T) {
	return b.Val
}

// GetPtr uses a pointer receiver on a generic struct.
//
// @Requires b != nil
// @Ensures r = b.Val
func (b *LocalBox[T]) GetPtr() (r T) {
	return b.Val
}

// SelfGet calls another method on the same generic receiver.
//
// @Requires b != nil
// @Ensures r = b.Val
func (b *LocalBox[T]) SelfGet() (r T) {
	return b.GetPtr()
}

// SetPtr updates the field of a generic struct.
//
// @Requires b != nil
// @Modifies b
// @Ensures b.Val' = v
func (b *LocalBox[T]) SetPtr(v T) {
	b.Val = v
}

// WrapBoxGet is a generic-to-generic method call.
//
// @Requires b != nil
// @Ensures r = b.Val
func WrapBoxGet[U any](b *LocalBox[U]) (r U) {
	return b.GetPtr()
}

// CallLocalBox exercises value, pointer, self, and cross-package generic methods.
//
// @Ensures r = 99
func CallLocalBox() (r int) {
	b := &LocalBox[int]{Val: 1}
	b.SetPtr(42)
	gb := &genericfn.Box[int]{Val: 10}
	gb.Set(57)
	return b.SelfGet() + gb.Get()
}

// CallLocalBoxVal exercises a value-receiver method on a generic struct.
//
// @Ensures r = x
func CallLocalBoxVal(x int) (r int) {
	b := LocalBox[int]{Val: x}
	return b.GetVal()
}

// Cache is a golang-lru/v2-style generic struct with an invariant and methods.
//
// @Invariant cap >= 0 And items != nil
type Cache[K comparable, V any] struct {
	cap   int
	items map[K]V
}

// NewCache builds a valid empty Cache.
//
// @Requires capacity >= 0
// @Ensures r != nil And fresh(r) And fresh(r.items) And r.cap = capacity And |r.items| = 0
func NewCache[K comparable, V any](capacity int) (r *Cache[K, V]) {
	return &Cache[K, V]{cap: capacity, items: make(map[K]V)}
}

// Len returns the number of entries in the cache.
//
// @Requires c != nil
// @Ensures r = |c.items|
func (c *Cache[K, V]) Len() (r int) {
	return len(c.items)
}

// Get looks up k in the cache.
//
// @Requires c != nil
// @Ensures ok <-> has(c.items, k)
// @Ensures ok -> val = c.items[k]
func (c *Cache[K, V]) Get(k K) (val V, ok bool) {
	val, ok = c.items[k]
	return val, ok
}

// Set stores (k, v) in the cache.
//
// @Requires c != nil
// @Modifies c.items
// @Ensures has(c.items', k) And c.items'[k] = v
func (c *Cache[K, V]) Set(k K, v V) {
	c.items[k] = v
}

// ForwardCacheSet exercises generic-to-generic calls to methods of Cache[K, V].
//
// @Requires c != nil
// @Modifies c.items
// @Ensures has(c.items', k) And c.items'[k] = v
func ForwardCacheSet[K comparable, V any](c *Cache[K, V], k K, v V) {
	c.Set(k, v)
}

// UseCache exercises NewCache, Set, Get, and Len end-to-end.
//
// @Ensures r = 7
func UseCache() (r int) {
	c := NewCache[string, int](10)
	c.Set("k", 7)
	v, ok := c.Get("k")
	if !ok {
		return 0
	}
	return v
}

// NonNeg is a generic struct with a type invariant (D8).
//
// @Invariant n >= 0
type NonNeg[T any] struct {
	n   int
	Val T
}

// Inc increments n while preserving the invariant.
//
// @Requires x != nil And x.n < 1000
// @Modifies x
// @Ensures x.n' = x.n + 1
func (x *NonNeg[T]) Inc() {
	x.n++
}

// GetCount implements NonNegGetter by value for any instantiation of NonNeg[T].
//
// @Ensures r = x.n
func (x NonNeg[T]) GetCount() (r int) {
	return x.n
}

// NonNegGetter is a contracted interface implemented by instantiated generic types.
type NonNegGetter interface {
	// @Ensures r >= 0
	GetCount() (r int)
}

// ValGetter is a contracted interface implemented by pointer-receiver *LocalBox[int].
type ValGetter interface {
	// @Ensures True
	GetPtr() (r int)
}

// UseNonNegAsIface converts NonNeg[int] (by value), cross-package
// genericfn.Bounded[string] (by value), and *LocalBox[int] (by pointer) to
// contracted interfaces and calls through them.
//
// @Requires x != nil And x.n < 100
// @Modifies x
// @Ensures r >= 0
func UseNonNegAsIface(x *NonNeg[int]) (r int) {
	x.Inc()
	var g NonNegGetter = *x
	b := genericfn.NewBounded("hi")
	var g2 NonNegGetter = *b
	_ = g2.GetCount()
	lb := &LocalBox[int]{Val: 5}
	var vg ValGetter = lb
	_ = vg.GetPtr()
	return g.GetCount()
}

// SamePair has a generic struct invariant comparing two T-typed fields (D8).
//
// @Invariant A = B
type SamePair[T any] struct {
	A, B T
}

// UseSamePairInt instantiates SamePair at comparable int.
//
// @Ensures r = p.B
func UseSamePairInt(p SamePair[int]) (r int) {
	return p.A
}

// IntFn is a contracted function type for generic method-value tests.
//
// @Ensures True
type IntFn func() (r int)

// UseGenericMethodVal exercises converting an instantiated generic method value
// to a contracted function type.
//
// @Ensures True
func UseGenericMethodVal() (r int) {
	b := &LocalBox[int]{Val: 42}
	var f IntFn = b.GetPtr
	return f()
}

// Step1 is a contracted function type for rank stratification tests.
//
// @Ensures True
type Step1 func(int)

// Runner is a contracted interface implemented by a generic decorator struct.
type Runner interface {
	// @Ensures True
	Run()
}

// valDecor wraps a Step1 alongside a generic payload T, with a value receiver.
type valDecor[T any] struct {
	f   Step1
	val T
}

// Run invokes d.f when non-nil.
//
// @Ensures True
func (d valDecor[T]) Run() {
	if d.f != nil {
		d.f(1)
	}
}

// UseDecorAsRunner verifies rank stratification on instantiated valDecor[int] -> Runner.
//
// @Ensures True
func UseDecorAsRunner() {
	var noop Step1 = func(int) {}
	var r Runner = valDecor[int]{f: noop, val: 1}
	r.Run()
}

// UseAtomicPointerLoad exercises shipped (*sync/atomic.Pointer[T]).Load.
//
// @Requires pi != nil And pn != nil
// @Ensures True
func UseAtomicPointerLoad(pi *atomic.Pointer[int], pn *atomic.Pointer[Node]) (ok bool) {
	a := pi.Load()
	b := pn.Load()
	return a != nil && b != nil
}

// UseCmpOr exercises shipped cmp.Or on int, string, struct Point, and float64.
//
// @Ensures r = a Or r = b
func UseCmpOr(a, b int) (r int) {
	return cmp.Or(a, b)
}

// UseCmpOrIncomparable verifies cmp.Or drops compares cleanly on Point and float64.
//
// @Ensures True
func UseCmpOrIncomparable(p1, p2 Point, f1, f2 float64) {
	_ = cmp.Or(p1, p2)
	_ = cmp.Or(f1, f2)
}

// UseSlicesIsSorted exercises shipped slices.IsSorted on []int.
//
// @Requires |xs| >= 2
// @Ensures r -> xs[0] <= xs[1]
func UseSlicesIsSorted(xs []int) (r bool) {
	return slices.IsSorted(xs)
}

// UseSlicesEqualFunc exercises shipped slices.EqualFunc on []Point.
//
// @Ensures r -> |a| = |b|
func UseSlicesEqualFunc(a, b []Point) (r bool) {
	return slices.EqualFunc(a, b, func(x, y Point) bool {
		return x.X == y.X && x.Y == y.Y
	})
}

// CmpBox compares two T values with == (tests handing a valid generic method
// value to slices.EqualFunc identically on Go 1.26.6 and Go 1.27.3, S3-1).
type CmpBox[T comparable] struct{}

// Eq compares a and b.
//
// @Ensures True
func (CmpBox[T]) Eq(a, b T) (ok bool) {
	return a == b
}

// UseGenericMethodValHandOver hands CmpBox[int].Eq to slices.EqualFunc.
//
// @Ensures r -> |xs| = |ys|
func UseGenericMethodValHandOver(xs, ys []int) (r bool) {
	var c CmpBox[int]
	return slices.EqualFunc(xs, ys, c.Eq)
}

// GoodStr formats a strictly comparable generic value via fmt.Sprint (S3-3).
type GoodStr[T comparable] struct{ a, b T }

// String returns "same" or "diff".
//
// @Ensures |s| <= 4
func (e GoodStr[T]) String() (s string) {
	if e.a == e.b {
		return "same"
	}
	return "diff"
}

// UseFmtGenericStr formats GoodStr[int] with fmt.Sprint.
//
// @Ensures True
func UseFmtGenericStr(a, b int) (s string) {
	return fmt.Sprint(GoodStr[int]{a: a, b: b})
}

// GoodErr is a valid generic error type (S3-2).
type GoodErr[T comparable] struct{ a, b T }

// Error returns "same" or "diff".
//
// @Ensures |s| <= 4
func (e *GoodErr[T]) Error() (s string) {
	if e == nil {
		return "nil"
	}
	if e.a == e.b {
		return "same"
	}
	return "diff"
}

// UseGenericErr converts *GoodErr[int] to error.
//
// @Ensures ok -> err = nil
// @Ensures ~ok -> err != nil
func UseGenericErr(ok bool, a, b int) (err error) {
	if ok {
		return nil
	}
	return &GoodErr[int]{a: a, b: b}
}
