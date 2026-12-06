package genericfnbad

import (
	"encoding/json"
	"fmt"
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

// Get refuses methods of generic types in Step 1 (unlocked in Step 3).
//
// @Requires b != nil
// @Ensures r = b.Val
func (b *Box[T]) Get() (r T) { // want `methods of generic types are not supported yet`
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
