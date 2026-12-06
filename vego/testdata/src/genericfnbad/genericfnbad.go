package genericfnbad

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
)

// Box is a generic struct holding a value of type T.
type Box[T any] struct {
	Val T
}

// Entry holds a key and value.
type Entry[K comparable, V any] struct {
	Key   K
	Value V
}

// Cache mentions V only behind a pointer/map (not by value), so V CAN be
// instantiated with a struct holding Cache[K, V] by value (D1 counterexample).
type Cache[K comparable, V any] struct {
	Size  int
	Items map[K]*Entry[K, V]
}

// BadArr puts an array after a type parameter (D6).
type BadArr[T any] struct {
	V T
	A [2]int
}

// AliasSlices writes to []A and tries to prove []B is unchanged, which is
// unsound because A and B may instantiate to the same type and alias.
//
// @Requires |a| > 0 And |b| > 0
// @Modifies a
// @Ensures b'[0] = b[0]
func AliasSlices[A, B any](a []A, b []B, v A) {
	a[0] = v
} // want `postcondition may not hold: b'\[0\] = b\[0\]`

// AliasParamConcrete writes to []T and tries to prove *int is unchanged,
// which is unsound because T may instantiate to int and alias p.
//
// @Requires |s| > 0 And p != nil
// @Modifies s
// @Ensures *p' = *p
func AliasParamConcrete[T any](s []T, p *int, v T) {
	s[0] = v
} // want `postcondition may not hold: \*p' = \*p`

// ClobberCache is the D1 counterexample: V can hold Cache[K, V] by value, so
// writing e.Value can overwrite c.Size.
//
// @Requires c != nil And e != nil
// @Modifies e
// @Ensures c.Size' = c.Size
func ClobberCache[K comparable, V any](c *Cache[K, V], e *Entry[K, V]) {
	var zero V
	e.Value = zero
} // want `postcondition may not hold: c\.Size' = c\.Size`

// MaybeNew is the D2 polarity attack: returning an existing non-nil pointer p
// must NOT prove fresh(r).
//
// @Ensures fresh(r)
func MaybeNew[T any](p *T) (r *T) {
	if p != nil {
		return p // want `postcondition may not hold: fresh\(r\)`
	}
	return new(T)
}

// TwoNew compares two pointers to T, which may have size zero (D2).
//
// @Ensures True
func TwoNew[T any]() (r bool) {
	p, q := new(T), new(T)
	return p == q // want `pointers to values of size zero`
}

// TwoNewFormula tries to compare two *T pointers in a formula (D2).
//
// @Ensures p != q // want `size zero`
func TwoNewFormula[T any]() (p, q *T) {
	return new(T), new(T)
}

// Refl tries to prove x == x is true for T comparable, which is false for NaN (Q1).
//
// @Ensures r = True
func Refl[T comparable](x T) (r bool) {
	return x == x // want `postcondition may not hold: r = True`
}

// SwitchRefl tries to prove switch x { case x: } always matches, false for NaN (Q1).
//
// @Ensures r = True
func SwitchRefl[T comparable](x T) (r bool) {
	switch x {
	case x:
		return true
	default:
		return false // want `postcondition may not hold: r = True`
	}
}

// ModField refuses Modifies targeting an opaque type parameter field (D3).
//
// @Requires b != nil
// @Modifies b.Val // want `type parameter T`
// @Ensures True
func ModField[T any](b *Box[T], v T) {
	b.Val = v
}

// ModElem refuses Modifies targeting an opaque type parameter slice element (D3).
//
// @Requires |s| > 0
// @Modifies s[0] // want `type parameter T`
// @Ensures True
func ModElem[T any](s []T, v T) {
	s[0] = v
}

// ModMapEntry refuses Modifies targeting an opaque type parameter map entry (D3).
//
// @Requires m != nil
// @Modifies m[k] // want `type parameter V`
// @Ensures True
func ModMapEntry[K comparable, V any](m map[K]V, k K, v V) {
	m[k] = v
}

// ModDeref refuses Modifies targeting a dereferenced *T (D3).
//
// @Requires p != nil
// @Modifies *p // want `type parameter T`
// @Ensures True
func ModDeref[T any](p *T, v T) {
	*p = v
}

// UnionBad refuses multi-term union constraints (Q2).
//
// @Ensures r = x
func UnionBad[T ~int | ~int64](x T) (r T) { // want `multi-term union constraints are not supported yet`
	return x
}

// MethodConstraintBad refuses interface-method constraints (Q4).
//
// @Ensures True
func MethodConstraintBad[T fmt.Stringer](x T) (r string) { // want `interface-method constraints are not supported yet`
	return x.String()
}

// ToAny refuses converting a type parameter value to any (D4).
//
// @Ensures True
func ToAny[T any](x T) (r any) {
	return x // want `cannot be converted to an interface yet`
}

// AssertT refuses type assertion to a type parameter.
//
// @Ensures True
func AssertT[T any](x any) (r T) {
	v, _ := x.(T) // want `type assertions to types mentioning a type parameter`
	return v
}

// FmtT refuses formatting a value of a type parameter (D7).
//
// @Ensures True
func FmtT[T any](x T) (r string) {
	return fmt.Sprintf("%v", x) // want `mentions a type parameter`
}

// JsonT refuses json.Marshal on a type parameter, even ~int (D7).
//
// @Ensures True
func JsonT[T ~int](x T) (r []byte, err error) {
	return json.Marshal(x) // want `mentions a type parameter`
}

// UnboundedMake cannot prove make([]T, n) fits in memory without elemsize(s).
//
// @Requires 0 <= n <= 1000
// @Ensures |r| = n
func UnboundedMake[T any](n int) (r []T) {
	return make([]T, n) // want `may be more than can be allocated`
}

// ArrParam refuses an array whose element is a type parameter (D6).
//
// @Ensures r = a[0]
func ArrParam[T any](a [2]T) (r T) { // want `unsupported type`
	return a[0]
}

// BadArrParam refuses a struct holding an array after a type parameter (D6).
//
// @Ensures r = b.A[0]
func BadArrParam[T any](b BadArr[T]) (r int) { // want `unsupported type`
	return b.A[0]
}

// NumBox is a generic struct with a multi-term union constraint.
type NumBox[T ~int | ~int64] struct {
	Val T
}

// Get refuses methods of generic types whose receiver type parameter has an
// unsupported multi-term union constraint.
//
// @Requires b != nil
// @Ensures r = b.Val
func (b *NumBox[T]) Get() (r T) { // want `multi-term union`
	return b.Val
}

// WithinPtr refuses within on pointers to possibly-zero-sized types.
//
// @Requires within(p, q) // want `size may be zero`
// @Ensures True
func WithinPtr[T any](p, q *T) {
}

// CopyAlias writes to []A via copy and tries to prove []B is unchanged (A == B attack).
//
// @Requires |dst| > 0 And |src| > 0 And |b| > 0
// @Modifies dst
// @Ensures b'[0] = b[0]
func CopyAlias[A, B any](dst, src []A, b []B) {
	copy(dst, src)
} // want `postcondition may not hold: b'\[0\] = b\[0\]`

// --- S1-1: Named/unnamed underlying struct pointer conversion aliasing ---

type BoxPtr[T any] struct {
	P *T
	n int
}

type ConcreteBoxPtr struct {
	P *int
	n int
}

type GenA[T any] struct {
	p *T
	x int
}

type GenB[U any] struct {
	p *U
	x int
}

// ClobberViaNamedConv writes BoxPtr[T].n and tries to prove ConcreteBoxPtr.n is
// unchanged; at T = int, (*ConcreteBoxPtr)(p) aliases p (S1-1).
//
// @Requires p != nil And q != nil
// @Modifies p
// @Ensures q.n' = q.n
func ClobberViaNamedConv[T any](p *BoxPtr[T], q *ConcreteBoxPtr) {
	p.n = 99
} // want `postcondition may not hold: q\.n' = q\.n`

// ClobberTwoGen writes GenA[T].x and tries to prove GenB[U].x is unchanged;
// at T = U = int, (*GenB[int])(a) aliases a (S1-1).
//
// @Requires a != nil And b != nil
// @Modifies a
// @Ensures b.x' = b.x
func ClobberTwoGen[T, U any](a *GenA[T], b *GenB[U]) {
	a.x = 77
} // want `postcondition may not hold: b\.x' = b\.x`

// ClobberSliceNamedConv writes s[0].n and tries to prove ConcreteBoxPtr.n is
// unchanged (S1-1).
//
// @Requires |s| > 0 And q != nil
// @Modifies s
// @Ensures q.n' = q.n
func ClobberSliceNamedConv[T any](s []BoxPtr[T], q *ConcreteBoxPtr) {
	s[0].n = 88
} // want `postcondition may not hold: q\.n' = q\.n`

// --- S1-2: Boxed globals, contract-only globals, and *[N]T (arrayPointer) ---

type GStruct struct {
	X int
}

var (
	GlobalInt = 42
	GlobalVal = 42
	GlobalS   = GStruct{X: 42}
	GlobalMap = map[string]int{"a": 1}
)

func takeGlobalAddrs() (*int, *int, *GStruct) {
	GlobalMap["b"] = 2
	return &GlobalInt, &GlobalVal, &GlobalS
}

// ClobberGlobalContractOnly writes *p and tries to prove GlobalInt (referenced
// only in Ensures) is unchanged (S1-2).
//
// @Requires p != nil
// @Modifies p
// @Ensures GlobalInt' = GlobalInt
func ClobberGlobalContractOnly[T any](p *T) {
	var zero T
	*p = zero
} // want `postcondition may not hold: GlobalInt' = GlobalInt`

// ClobberGlobalReadInBody reads GlobalVal in body, writes *p, and tries to
// prove GlobalVal is unchanged (S1-2).
//
// @Requires p != nil
// @Modifies p
// @Ensures r = GlobalVal'
func ClobberGlobalReadInBody[T any](p *T) (r int) {
	r = GlobalVal
	var zero T
	*p = zero
	return r // want `postcondition may not hold: r = GlobalVal'`
}

// ClobberGlobalLoop writes *p inside a loop and tries to keep GlobalVal = saved
// as a loop invariant (S1-2).
//
// @Requires p != nil
// @Modifies p
// @Ensures True
func ClobberGlobalLoop[T any](p *T) (r int) {
	saved := GlobalVal
	var zero T
	// @Invariant 0 <= i <= 1 And GlobalVal = saved
	// @Variant 1 - i
	for i := 0; i < 1; i++ { // want `loop invariant may not be preserved: GlobalVal = saved`
		*p = zero
	}
	return saved
}

// ClobberGlobalMap writes m[k] and tries to prove GlobalMap (contract-only) is
// unchanged (S1-2).
//
// @Requires m != nil
// @Modifies m
// @Ensures GlobalMap'["a"] = GlobalMap["a"]
func ClobberGlobalMap[K comparable, V any](m map[K]V, k K, v V) {
	m[k] = v
} // want `postcondition may not hold: GlobalMap'\["a"\] = GlobalMap\["a"\]`

// ClobberGlobalStruct writes *p and tries to prove GlobalS.X (contract-only) is
// unchanged (S1-2).
//
// @Requires p != nil
// @Modifies p
// @Ensures GlobalS.X' = GlobalS.X
func ClobberGlobalStruct[T any](p *T) {
	var zero T
	*p = zero
} // want `postcondition may not hold: GlobalS\.X' = GlobalS\.X`

// ClobberArrPtr writes *q and tries to prove p (*[4]int) is unchanged (S1-2).
//
// @Requires p != nil And q != nil
// @Modifies q
// @Ensures p'[0] = p[0]
func ClobberArrPtr[T any](p *[4]int, q *T) {
	var zero T
	*q = zero
} // want `postcondition may not hold: p'\[0\] = p\[0\]`

// --- S1-3: apart / singleIn generic-type guards & clean diagnostics ---

type BoxInt[T any] struct {
	A int
	V T
}

// FalseApartStruct must refuse apart(*int, *BoxInt[T]) instead of falsely
// proving it (S1-3).
//
// @Requires p != nil And q != nil
// @Ensures r -> apart(p, q) // want `when a type parameter is involved`
func FalseApartStruct[T any](p *int, q *BoxInt[T]) (r bool) {
	if p == &q.A {
		return false
	}
	return true
}

// ApartIntAndParamPtr must refuse without leaking synthetic box struct{v T} (S1-3).
//
// @Requires apart(p, q) // want `size may be zero`
// @Ensures True
func ApartIntAndParamPtr[T any](p *int, q *T) {}

// ApartIntAndBox must refuse without falsely saying no field has type int (S1-3).
//
// @Requires apart(p, q) // want `size may be zero`
// @Ensures True
func ApartIntAndBox[T any](p *int, q *Box[T]) {}

// ApartIntAndSlice must refuse without falsely saying no element holds int (S1-3).
//
// @Requires apart(p, s) // want `when a type parameter is involved`
// @Ensures True
func ApartIntAndSlice[T any](p *int, s []T) {}

// ApartTwoParamSlices must refuse without falsely saying slices never share memory (S1-3).
//
// @Requires apart(a, b) // want `when a type parameter is involved`
// @Ensures True
func ApartTwoParamSlices[A, B any](a []A, b []B) {}

// --- S1-4: Ordinary defect beside sort.Ints / sort.Strings must refute cleanly ---

// SortIntsAlias sorts s ([]int) and tries to prove t ([]T) is unchanged;
// must refute cleanly without hitting Z3's resource limit (S1-4).
//
// @Requires |t| > 0
// @Modifies s
// @Ensures t'[0] = t[0]
func SortIntsAlias[T any](s []int, t []T) {
	sort.Ints(s)
} // want `postcondition may not hold: t'\[0\] = t\[0\]$`

// --- S1-5: D2 negative polarity & allocForType mutant M6 guards ---

// MaybeNewPolarity tests D2 negative polarity: at T = struct{}, fresh(p) holds
// when p != nil, so fresh(r) -> ok = True must fail (S1-5).
//
// @Ensures fresh(r) -> ok = True
func MaybeNewPolarity[T any](p *T) (r *T, ok bool) {
	if p != nil {
		return p, false // want `postcondition may not hold: fresh\(r\) -> ok = True`
	}
	return new(T), true
}

// MaybeSlicePolarity tests D2 negative polarity for slices: at T = struct{},
// fresh(s) holds, so fresh(r) -> ok = True must fail (S1-5).
//
// @Requires |s| > 0 And elemsize(s) <= 1024
// @Ensures fresh(r) -> ok = True
func MaybeSlicePolarity[T any](s []T) (r []T, ok bool) {
	if len(s) > 0 {
		return s, false // want `postcondition may not hold: fresh\(r\) -> ok = True`
	}
	return make([]T, 1), true
}

// MakeSliceApart kills the allocForType M6 mutant: make([]T, 1) must NOT prove
// apart(r, s) because at T = struct{} both share runtime.zerobase (S1-5).
//
// @Requires |s| > 0 And elemsize(s) <= 1024
// @Ensures apart(r, s)
func MakeSliceApart[T any](s []T) (r []T) {
	return make([]T, 1) // want `postcondition may not hold: apart\(r, s\)`
}

// --- S1-6: Trusted map havoc + fail-closed unknown region fallback ---

// HavocMapViaTrusted modifies h (http.Header, underlying map[string][]string,
// never read/written directly before this call) via a shipped trusted method
// (v.havoc mapType branch) beside m2 map[K]V (S1-6).
//
// @Requires h != nil And m2 != nil
// @Modifies h
// @Ensures m2'[k] = m2[k]
func HavocMapViaTrusted[K comparable, V any](h http.Header, m2 map[K]V, k K) {
	h.Del("X")
} // want `postcondition may not hold: m2'\[k\] = m2\[k\]`
