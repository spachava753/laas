package genericcallbad

import (
	"errors"
	"genericfn"
	"net/http"
	"os"
	"strings"
	"sync"
)

// ErrBad is a sentinel error for negative error-returning generic tests.
var ErrBad = errors.New("bad")

// PosBox wraps a *Positive pointer without having an invariant of its own.
type PosBox struct {
	P *Positive
}

// StepFn is a contracted function type for rank stratification tests (S2-4).
//
// @Ensures True
type StepFn func()

// StepHolder wraps a StepFn inside a struct for cross-package generic rank tests.
type StepHolder struct {
	F StepFn
}

// Owner owns a slice field.
//
// @Owns buf
type Owner struct {
	buf []byte
}

// Positive has a type invariant.
//
// @Invariant n > 0
type Positive struct {
	n int
}

// WrapPos holds Positive by value.
type WrapPos struct {
	p Positive
}

// HasAny holds an interface field (not strictly comparable).
type HasAny struct {
	X any
}

// KStruct is a struct (unsupported as a vego map key).
type KStruct struct {
	A int
}

// HasArr holds an array by value (D6 UsesMultiSize check).
type HasArr struct {
	A [4]int
}

// Pair holds two values of T (sets UsesMultiSize on T).
type Pair[T any] struct {
	A, B T
}

// CallIdArray refuses an array type argument (D6).
//
// @Ensures True
func CallIdArray(a [2]int) (r [2]int) {
	return genericfn.Id(a) // want `array type`
}

// CallIdArrPtr refuses a pointer-to-array type argument.
//
// @Ensures True
func CallIdArrPtr(p *[2]int) (r *[2]int) {
	return genericfn.Id(p) // want `pointer to an array`
}

// CallNewZeroMutex refuses sync.Mutex by value (holdsState).
//
// @Ensures True
func CallNewZeroMutex() (r *sync.Mutex) {
	return genericfn.NewZero[sync.Mutex]() // want `holds a state`
}

// CallNewZeroOwner refuses an Owns struct by value.
//
// @Ensures True
func CallNewZeroOwner() (r *Owner) {
	return genericfn.NewZero[Owner]() // want `owns memory|holds a state`
}

// CallNewZeroBuilder refuses strings.Builder by value.
//
// @Ensures True
func CallNewZeroBuilder() (r *strings.Builder) {
	return genericfn.NewZero[strings.Builder]() // want `owns memory`
}

// CallNewZeroPositive refuses an Invariant struct by value.
//
// @Ensures True
func CallNewZeroPositive() (r *Positive) {
	return genericfn.NewZero[Positive]() // want `type invariant by value`
}

// CallNewZeroWrapPos refuses a struct holding an Invariant struct by value.
//
// @Ensures True
func CallNewZeroWrapPos() (r *WrapPos) {
	return genericfn.NewZero[WrapPos]() // want `type invariant by value`
}

// CallIdScoped refuses a scoped type (http.ResponseWriter).
//
// @Ensures True
func CallIdScoped(w http.ResponseWriter) {
	_ = genericfn.Id(w) // want `scoped type`
}

// CallNewZeroFile refuses os.File by value (pointer-keyed stateful struct).
//
// @Ensures True
func CallNewZeroFile() (r *os.File) {
	return genericfn.NewZero[os.File]() // want `stateful struct by value`
}

// CallNewZeroResp refuses http.Response by value (notWrittenBy field).
//
// @Ensures True
func CallNewZeroResp() (r *http.Response) {
	return genericfn.NewZero[http.Response]() // want `restricted fields by value`
}

// CallPrefixAny refuses any where callee executes == / != (Q1).
//
// @Ensures True
func CallPrefixAny(a, b []any) (r int) {
	return genericfn.CommonPrefixLen(a, b) // want `== may compare with a panic`
}

// CallPrefixHasAny refuses a struct holding any where callee executes == / != (Q1).
//
// @Ensures True
func CallPrefixHasAny(a, b []HasAny) (r int) {
	return genericfn.CommonPrefixLen(a, b) // want `== may compare with a panic`
}

// TransitiveEq calls genericfn.CommonPrefixLen without executing == directly (N3/N4).
//
// @Ensures 0 <= r <= |a| And r <= |b|
func TransitiveEq[T comparable](a, b []T) (r int) {
	return genericfn.CommonPrefixLen(a, b)
}

// CallTransitiveEqAny must enforce UsesEq transitively across generic-to-generic calls (N3/N4).
//
// @Ensures True
func CallTransitiveEqAny(a, b []any) (r int) {
	return TransitiveEq(a, b) // want `== may compare with a panic`
}

// MakeAndGet creates a local map[K]V and reads k back (sets UsesMapKey on K
// without putting map[K]V in the signature).
//
// @Ensures r = v
func MakeAndGet[K comparable, V any](k K, v V) (r V) {
	m := make(map[K]V)
	m[k] = v
	return m[k]
}

// CallMapStructKey refuses a struct key where callee uses K as map key (Q1).
//
// @Ensures True
func CallMapStructKey(k KStruct) (r int) {
	return MakeAndGet(k, 1) // want `not a supported map key type`
}

// TransitiveMapKey forwards K to MakeAndGet (N3/N4).
//
// @Ensures r = v
func TransitiveMapKey[K comparable, V any](k K, v V) (r V) {
	return MakeAndGet(k, v)
}

// CallTransitiveMapStructKey enforces UsesMapKey transitively (N3/N4).
//
// @Ensures True
func CallTransitiveMapStructKey(k KStruct) (r int) {
	return TransitiveMapKey(k, 1) // want `not a supported map key type`
}

// MakePair puts T into a multi-field struct (sets UsesMultiSize on T, D6).
//
// @Ensures True
func MakePair[T any](x T) (r Pair[T]) {
	return Pair[T]{A: x, B: x}
}

// CallMakePairArr refuses an array-holding struct where UsesMultiSize is set (D6).
//
// @Ensures True
func CallMakePairArr(x HasArr) (r Pair[HasArr]) {
	return MakePair(x) // want `holds an array by value`
}

// TwoSlices assumes a and b are separate (same element type T), so it proves
// ~within(a, b) when both have positive capacity.
//
// @Requires cap(a) > 0 And cap(b) > 0
// @Ensures ~within(a, b)
func TwoSlices[T any](a, b []T) {}

// CallTwoEmptySlices must reject TwoSlices[struct{}](make([]struct{}, 1), make([]struct{}, 1))
// because zero-sized slices share runtime.zerobase (Watch-item #1).
//
// @Ensures True
func CallTwoEmptySlices() {
	a := make([]struct{}, 1)
	b := make([]struct{}, 1)
	TwoSlices(a, b) // want `may overlap`
}

// CallTwoEmptySlicesSame must reject TwoSlices[struct{}](a, a) so ~within(a, a)
// cannot derive ex falso quodlibet (1 = 2).
//
// @Ensures 1 = 2
func CallTwoEmptySlicesSame() {
	a := make([]struct{}, 1)
	TwoSlices(a, a) // want `may overlap`
}

// PtrEmptyNotDisjoint proves genericfn.Ptr(struct{}{}) does NOT falsely claim
// disjointness from an existing *struct{} (D2).
//
// @Requires q != nil
// @Ensures ~within(r, q)
func PtrEmptyNotDisjoint(q *struct{}) (r *struct{}) {
	return genericfn.Ptr(struct{}{}) // want `postcondition may not hold: ~within\(r, q\)`
}

// Deref dereferences a generic pointer (D7 ownership propagation check).
//
// @Requires p != nil
// @Ensures r = *p
func Deref[T any](p *T) (r T) {
	return *p
}

// SmuggleViaId attempts to return an owned field through genericfn.Id without within.
//
// @Requires o != nil
// @Ensures True
func SmuggleViaId(o *Owner) (r []byte) {
	return genericfn.Id(o.buf) // want `owns|within`
}

// SmuggleViaDeref attempts to take the address of an owned field and pass it to Deref.
//
// @Requires o != nil
// @Ensures True
func SmuggleViaDeref(o *Owner) (r []byte) {
	return Deref(&o.buf) // want `owns|address`
}

// BadPolyRec uses parameter-swapping polymorphic recursion without a Variant (must be refused).
//
// @Requires n >= 0
// @Ensures True
func BadPolyRec[A, B any](a A, b B, n int) (r int) {
	if n == 0 {
		return 0
	}
	return BadPolyRec(b, a, n-1) // want `Variant`
}

// SwapEq compares only a == b (A), then recurses swapping (B, A), so the
// GenericMeta fixed-point must propagate UsesEq from A to B (N3/N4).
//
// @Requires n >= 0
// @Variant n
// @Ensures True
func SwapEq[A, B comparable](a, b A, c, d B, n int) (r bool) {
	if n == 0 {
		return a == b
	}
	return SwapEq(c, d, a, b, n-1)
}

// CallSwapEqAny passes any for B (not directly compared in SwapEq, only via
// recursive swap into A); must be refused by GenericMeta fixed-point!
//
// @Ensures True
func CallSwapEqAny(x, y any) (r bool) {
	return SwapEq(1, 2, x, y, 1) // want `== may compare with a panic`
}

// CallCloneTooBig violates genericfn.ShallowClone's elemsize precondition at int.
//
// @Requires |s| <= 200
// @Ensures |r| = |s|
func CallCloneTooBig(s []int) (r []int) {
	return genericfn.ShallowClone(s) // want `precondition of ShallowClone may not hold`
}

// ReqEq has a precondition comparing two T values.
//
// @Requires x = y
// @Ensures True
func ReqEq[T any](x, y T) {}

// CallReqEqFloat must NOT drop an incomparable Requires clause!
//
// @Ensures True
func CallReqEqFloat(a, b float64) {
	ReqEq(a, b) // want `float`
}

// CallReqEqStruct must NOT drop an incomparable Requires clause on a struct!
//
// @Ensures True
func CallReqEqStruct(a, b KStruct) {
	ReqEq(a, b) // want `struct`
}

// CallReqEqStepFn must NOT drop an incomparable Requires clause on a function value (N2-1)!
//
// @Ensures True
func CallReqEqStepFn(f, g StepFn) {
	ReqEq(f, g) // want `function value`
}

// WashViaFirst must NOT assume Positive's invariant on the result of First[*Positive] (S2-1).
//
// @Requires p != nil
// @Modifies p
// @Ensures p.n' > 0
func (p *Positive) WashViaFirst() {
	p.n = -1
	xs := []*Positive{p}
	q := genericfn.First[*Positive](xs)
	if q.n <= 0 {
		panic("invariant broken via First") // want `panic`
	}
	p.n = 1
}

// WashViaMapGet must NOT assume Positive's invariant on the result of MapGetOr[int, *Positive] (S2-1).
//
// @Requires p != nil
// @Modifies p
// @Ensures p.n' > 0
func (p *Positive) WashViaMapGet() {
	p.n = -1
	m := map[int]*Positive{0: p}
	q := genericfn.MapGetOr[int, *Positive](m, 0, nil)
	if q == nil || q.n <= 0 {
		panic("invariant broken via MapGetOr") // want `panic`
	}
	p.n = 1
}

// WashViaBoxDeref must NOT assume Positive's invariant through Deref[PosBox] (S2-1).
//
// @Requires p != nil
// @Modifies p
// @Ensures p.n' > 0
func (p *Positive) WashViaBoxDeref() {
	p.n = -1
	b := PosBox{P: p}
	q := Deref(&b)
	if q.P == nil || q.P.n <= 0 {
		panic("invariant broken via Deref") // want `panic`
	}
	p.n = 1
}

// ApplyWithCalls refuses Calls annotations on generic functions cleanly without panicking (S2-2).
//
// @Calls f(a) When True // want `Calls annotations on generic functions are not supported yet`
// @Ensures True
func ApplyWithCalls[T any](x T, f func(T)) {
	f(x)
}

// ForEachIdxWithCalls refuses Calls annotations on generic functions even when f does not mention T (S2-2).
//
// @Calls f(i) When 0 <= i And i < |xs| // want `Calls annotations on generic functions are not supported yet`
// @Ensures True
func ForEachIdxWithCalls[T any](xs []T, f func(int)) {
	for i := range xs {
		f(i)
	}
}

// AlwaysFailsGeneric must still be rejected by the always-fails check (S2-3).
//
// @Ensures is(err, ErrBad)
func AlwaysFailsGeneric[T any](xs []T) (err error) { // want `always returns an error`
	return ErrBad
}

// LoopCrossId passes itself through cross-package genericfn.Id[StepFn] and calls
// the result; rank stratification must detect the unbounded cycle (S2-4).
//
// @Ensures True
func LoopCrossId() {
	var f StepFn = LoopCrossId // want `cannot be proved to terminate`
	g := genericfn.Id[StepFn](f)
	g()
}

// LoopCrossPtr passes itself inside StepHolder through genericfn.Ptr and calls it (S2-4).
//
// @Ensures True
func LoopCrossPtr() {
	h := genericfn.Ptr(StepHolder{F: LoopCrossPtr}) // want `cannot be proved to terminate`
	h.F()
}
