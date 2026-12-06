package genericcall

import "genericfn"

// Point is a plain concrete struct.
type Point struct{ X, Y int }

// TaskResult is a concrete struct with a method (verifies callgraph skips
// method-set unresolved check for verified generic callees).
type TaskResult struct{ Score int }

func (t TaskResult) String() string { return "ok" }

// Positive is a struct with a type invariant; pointers to it (*Positive) are
// allowed as generic type arguments (only by-value is refused).
//
// @Invariant n > 0
type Positive struct{ n int }

// MyInts and MyInt exercise single-core-type constraints (~[]E, ~int).
type MyInts []int
type MyInt int

// CallIdInt calls genericfn.Id cross-package on int.
//
// @Ensures r = x
func CallIdInt(x int) (r int) {
	return genericfn.Id(x)
}

// CallIdPoint drops the incomparable r = x postcondition on struct Point.
//
// @Ensures True
func CallIdPoint(p Point) (r Point) {
	return genericfn.Id(p)
}

// CallIdFloat drops the incomparable r = x postcondition on float64.
//
// @Ensures True
func CallIdFloat(x float64) (r float64) {
	return genericfn.Id(x)
}

// CallPtrInt keeps both fresh(r) and *r = v on int.
//
// @Ensures fresh(r) And *r = v
func CallPtrInt(v int) (r *int) {
	return genericfn.Ptr(v)
}

// CallPtrPoint drops *r = v (D3 struct deref) while preserving fresh(r).
//
// @Ensures fresh(r)
func CallPtrPoint(p Point) (r *Point) {
	return genericfn.Ptr(p)
}

// CallPtrFloat drops *r = v (float incomparable) while preserving fresh(r).
//
// @Ensures fresh(r)
func CallPtrFloat(x float64) (r *float64) {
	return genericfn.Ptr(x)
}

// CallPtrEmpty proves r != nil on zero-sized struct{} without claiming disjointness.
//
// @Ensures r != nil
func CallPtrEmpty() (r *struct{}) {
	return genericfn.Ptr(struct{}{})
}

// CallSortedKeysWithMethod passes a struct with methods to verified SortedKeys.
//
// @Requires |m| <= 1024
// @Ensures |r| = |m| And fresh(r)
func CallSortedKeysWithMethod(m map[string]TaskResult) (r []string) {
	return genericfn.SortedKeys(m)
}

// CallSortedKeysAny passes any as V (no NoCode/UsesEq/UsesMapKey on V).
//
// @Requires |m| <= 1024
// @Ensures |r| = |m| And fresh(r)
func CallSortedKeysAny(m map[string]any) (r []string) {
	return genericfn.SortedKeys(m)
}

// CallShallowCloneInt evaluates elemsize(s) concretely and keeps r = s And fresh(r).
//
// @Requires |s| <= 100
// @Ensures |r| = |s| And r = s And fresh(r)
func CallShallowCloneInt(s []int) (r []int) {
	return genericfn.ShallowClone(s)
}

// CallShallowCloneFloat drops r = s while preserving |r| = |s| And fresh(r).
//
// @Requires |s| <= 100
// @Ensures |r| = |s| And fresh(r)
func CallShallowCloneFloat(s []float64) (r []float64) {
	return genericfn.ShallowClone(s)
}

// CallShallowClonePoint drops r = s while preserving |r| = |s| And fresh(r).
//
// @Requires |s| <= 32
// @Ensures |r| = |s| And fresh(r)
func CallShallowClonePoint(s []Point) (r []Point) {
	return genericfn.ShallowClone(s)
}

// CallSwapInt swaps elements via cross-package genericfn.Swap.
//
// @Requires |s| >= 2
// @Modifies s
// @Ensures s'[0] = s[1] And s'[1] = s[0]
func CallSwapInt(s []int) {
	genericfn.Swap(s, 0, 1)
}

// CallMapSetGet sets and reads back via cross-package genericfn.MapSet/MapGetOr.
//
// @Requires m != nil
// @Modifies m
// @Ensures r = 42
func CallMapSetGet(m map[string]int) (r int) {
	genericfn.MapSet(m, "k", 42)
	return genericfn.MapGetOr(m, "k", 0)
}

// CallCommonPrefix calls cross-package comparable genericfn.CommonPrefixLen.
//
// @Ensures 0 <= r <= |a| And r <= |b|
func CallCommonPrefix(a, b []int) (r int) {
	return genericfn.CommonPrefixLen(a, b)
}

// CallCloneNamedSlice exercises single-core-type ~[]E instantiation.
//
// @Requires |s| <= 100
// @Ensures |r| = |s| And r = s And fresh(r)
func CallCloneNamedSlice(s MyInts) (r MyInts) {
	return genericfn.CloneSlice(s)
}

// CallAddNamedInt exercises single-core-type ~int instantiation.
//
// @Requires 0 <= a <= 50 And 0 <= b <= 50
// @Ensures r = a + b
func CallAddNamedInt(a, b MyInt) (r MyInt) {
	return genericfn.AddInt(a, b)
}

// WrapPtr is a generic-to-generic cross-package call.
//
// @Ensures fresh(r) And *r = v
func WrapPtr[T any](v T) (r *T) {
	return genericfn.Ptr(v)
}

// WrapClone is a generic-to-generic call preserving elemsize preconditions.
//
// @Requires |s| * elemsize(s) <= 1024
// @Ensures |r| = |s| And r = s And fresh(r)
func WrapClone[T any](s []T) (r []T) {
	return genericfn.ShallowClone(s)
}

// WrapMapSet is a generic-to-generic map mutation call.
//
// @Requires m != nil
// @Modifies m
// @Ensures has(m', k) And m'[k] = v
func WrapMapSet[K comparable, V any](m map[K]V, k K, v V) {
	genericfn.MapSet(m, k, v)
}

// WrapPrefix is a generic-to-generic comparable call.
//
// @Ensures 0 <= r <= |a| And r <= |b|
func WrapPrefix[T comparable](a, b []T) (r int) {
	return genericfn.CommonPrefixLen(a, b)
}

// SumLens takes two slices of distinct type parameters (not assumed separate).
//
// @Requires |a| <= 100 And |b| <= 100
// @Ensures r = |a| + |b|
func SumLens[A, B any](a []A, b []B) (r int) {
	return len(a) + len(b)
}

// CallAliasedDistinctParams passes the same slice for A and B (overlapping fix).
//
// @Requires |xs| <= 100
// @Ensures r = 2 * |xs|
func CallAliasedDistinctParams(xs []int) (r int) {
	return SumLens(xs, xs)
}

// PolyCountdown exercises parameter-swapping polymorphic recursion ([A, B] -> [B, A]) with Variant.
//
// @Requires n >= 0
// @Variant n
// @Ensures r = 0
func PolyCountdown[A, B any](a A, b B, n int) (r int) {
	if n == 0 {
		return 0
	}
	return PolyCountdown(b, a, n-1)
}

// Ping and Pong exercise mutual generic recursion with Variant.
//
// @Requires n >= 0
// @Variant n
// @Ensures r = 0
func Ping[T any](x T, n int) (r int) {
	if n == 0 {
		return 0
	}
	return Pong(x, n-1)
}

// Pong is the mutual recursion partner of Ping.
//
// @Requires n >= 0
// @Variant n
// @Ensures r = 0
func Pong[U any](y U, n int) (r int) {
	if n == 0 {
		return 0
	}
	return Ping(y, n-1)
}

// CallIdPositivePtr verifies *Positive (pointer to invariant struct) IS allowed.
//
// @Ensures r = p
func CallIdPositivePtr(p *Positive) (r *Positive) {
	return genericfn.Id(p)
}

// StepFn is a contracted function type for testing rank stratification and
// incomparable function-value postcondition dropping (S2-4, N2-1).
//
// @Ensures True
type StepFn func()

// LegitDecoratorCallingLibId calls a cross-package verified generic function on
// a non-code type (int) alongside calling f; rank stratification must treat
// genericfn.Id[int] as bounded (S2-4).
//
// @Requires f != nil
// @Ensures True
func LegitDecoratorCallingLibId(f StepFn) {
	_ = genericfn.Id[int](42)
	f()
}

// CallerOfLegitDecorator calls LegitDecoratorCallingLibId with a local literal (S2-4).
//
// @Ensures True
func CallerOfLegitDecorator() {
	var noop StepFn = func() {}
	LegitDecoratorCallingLibId(noop)
}

// CallIdStepFn drops the incomparable r = x postcondition on function type StepFn (N2-1).
//
// @Ensures True
func CallIdStepFn(f StepFn) (r StepFn) {
	return genericfn.Id(f)
}

// CallCheckZero calls cross-package error-returning genericfn.CheckZero (S2-3).
//
// @Ensures err = nil And r = 7
func CallCheckZero() (r int, err error) {
	return genericfn.CheckZero(7, true)
}

// CallCheckNonEmpty calls cross-package error-returning genericfn.CheckNonEmpty (S2-3).
//
// @Requires |xs| > 0
// @Ensures err = nil
func CallCheckNonEmpty(xs []int) (err error) {
	return genericfn.CheckNonEmpty(xs)
}

// CallMapLookupErr calls cross-package error-returning genericfn.MapLookupErr (S2-3).
//
// @Requires has(m, "a")
// @Ensures err = nil And r = m["a"]
func CallMapLookupErr(m map[string]int) (r int, err error) {
	return genericfn.MapLookupErr(m, "a")
}
