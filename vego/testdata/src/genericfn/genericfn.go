package genericfn

import (
	"errors"
	"slices"
)

// ErrEmpty is a sentinel error returned by generic error-returning helpers.
var ErrEmpty = errors.New("empty")

// Box is a generic struct holding a value of type T.
type Box[T any] struct {
	Val T
}

// Get returns the value stored in Box.
//
// @Requires b != nil
// @Ensures r = b.Val
func (b *Box[T]) Get() (r T) {
	return b.Val
}

// Set updates the value stored in Box.
//
// @Requires b != nil
// @Modifies b
// @Ensures b.Val' = v
func (b *Box[T]) Set(v T) {
	b.Val = v
}

// Bounded is a cross-package generic struct with a type invariant (D8).
//
// @Invariant Count > 0
type Bounded[T any] struct {
	Count int
	Val   T
}

// NewBounded constructs a valid Bounded[T] with Count = 1.
//
// @Ensures r != nil And fresh(r) And r.Count = 1 And r.Val = v
func NewBounded[T any](v T) (r *Bounded[T]) {
	return &Bounded[T]{Count: 1, Val: v}
}

// GetCount returns the positive count of Bounded[T] (by value so Bounded[T]
// satisfies NonNegGetter when boxed by value).
//
// @Ensures r = b.Count
func (b Bounded[T]) GetCount() (r int) {
	return b.Count
}

// Entry is a guaranteed-non-zero generic struct (Next is a pointer).
type Entry[K comparable, V any] struct {
	Next  *Entry[K, V]
	Key   K
	Value V
}

// Id returns its argument unchanged.
//
// @Ensures r = x
func Id[T any](x T) (r T) {
	return x
}

// Ptr returns a freshly allocated pointer to a copy of v.
//
// @Ensures fresh(r) And *r = v
func Ptr[T any](v T) (r *T) {
	return &v
}

// NewZero allocates a fresh zero-valued T.
//
// @Ensures fresh(r)
func NewZero[T any]() (r *T) {
	return new(T)
}

// Swap exchanges two elements of a generic slice.
//
// @Requires 0 <= i < |s| And 0 <= j < |s|
// @Modifies s
// @Ensures s'[i] = s[j] And s'[j] = s[i]
func Swap[T any](s []T, i, j int) {
	s[i], s[j] = s[j], s[i]
}

// SortedKeys returns the sorted keys of a string-keyed map with any value type.
//
// @Requires |m| <= 1024
// @Ensures |r| = |m| And fresh(r)
func SortedKeys[V any](m map[string]V) (r []string) {
	keys := make([]string, 0, len(m))
	// @Visited seen
	// @Invariant 0 <= |keys| <= |m| And cap(keys) = |m| And fresh(keys)
	// @Invariant |keys| = |seen|
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// ShallowClone returns a fresh copy of s.
//
// @Requires |s| * elemsize(s) <= 1024
// @Ensures |r| = |s| And r = s And fresh(r)
func ShallowClone[T any](s []T) (r []T) {
	out := make([]T, len(s))
	copy(out, s)
	return out
}

// CommonPrefixLen returns the length of the common prefix of two slices.
//
// @Ensures 0 <= r <= |a| And r <= |b|
func CommonPrefixLen[T comparable](a, b []T) (r int) {
	n := min(len(a), len(b))
	// @Invariant 0 <= i <= n
	// @Variant n - i
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

// MapGetOr looks up k in m, returning fallback if absent.
//
// @Ensures (has(m, k) -> r = m[k]) And (~has(m, k) -> r = fallback)
func MapGetOr[K comparable, V any](m map[K]V, k K, fallback V) (r V) {
	v, ok := m[k]
	if !ok {
		return fallback
	}
	return v
}

// MapSet inserts (k, v) into m while preserving all other entries.
//
// @Requires m != nil
// @Modifies m
// @Ensures has(m', k) And m'[k] = v And (Forall j in m : j != k -> has(m', j) And m'[j] = m[j])
func MapSet[K comparable, V any](m map[K]V, k K, v V) {
	m[k] = v
}

// MapDelete removes k from m while preserving all other entries.
//
// @Modifies m
// @Ensures ~has(m', k) And (Forall j in m : j != k -> has(m', j) And m'[j] = m[j])
func MapDelete[K comparable, V any](m map[K]V, k K) {
	delete(m, k)
}

// MergeMaps copies every entry of src into dst.
//
// @Requires dst != nil And dst != src
// @Modifies dst
// @Ensures Forall k in src : has(dst', k) And dst'[k] = src[k]
func MergeMaps[K comparable, V any](dst, src map[K]V) {
	// @Visited seen
	// @Invariant Forall k in seen : has(dst, k) And dst[k] = src[k]
	for k, v := range src {
		dst[k] = v
	}
}

// CloneSlice copies a slice of a single-core-type constraint ~[]E.
//
// @Requires |s| * elemsize(s) <= 1024
// @Ensures |r| = |s| And r = s And fresh(r)
func CloneSlice[S ~[]E, E any](s S) (r S) {
	out := make(S, len(s))
	copy(out, s)
	return out
}

// MapKeys returns the keys of a map with single-core-type constraint ~map[string]V.
//
// @Requires |m| <= 1024
// @Ensures |r| = |m| And fresh(r)
func MapKeys[M ~map[string]V, V any](m M) (r []string) {
	keys := make([]string, 0, len(m))
	// @Visited seen
	// @Invariant 0 <= |keys| <= |m| And cap(keys) = |m| And fresh(keys)
	// @Invariant |keys| = |seen|
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// AddInt adds two values of a ~int type parameter.
//
// @Requires 0 <= a <= 100 And 0 <= b <= 100
// @Ensures r = a + b
func AddInt[T ~int](a, b T) (r T) {
	return a + b
}

// NonZeroPtrEq compares pointers to a guaranteed-non-zero generic struct.
//
// @Ensures r = (a = b)
func NonZeroPtrEq[K comparable, V any](a, b *Entry[K, V]) (r bool) {
	return a == b
}

// AppendOne appends x to s when s has spare capacity.
//
// @Requires |s| < cap(s)
// @Modifies s
// @Ensures |r| = |s| + 1 And r[|s|] = x
func AppendOne[T any](s []T, x T) (r []T) {
	return append(s, x)
}

// FreshStructWrite allocates a local Box[T], writes a field, and reads it back.
//
// @Ensures r = v
func FreshStructWrite[T any](v T) (r T) {
	b := &Box[T]{}
	b.Val = v
	return b.Val
}

// SwitchComparable switches on a comparable type parameter.
//
// @Ensures 1 <= r <= 3
func SwitchComparable[T comparable](x, a, b T) (r int) {
	switch x {
	case a:
		return 1
	case b:
		return 2
	default:
		return 3
	}
}

// First returns the first element of a non-empty generic slice.
//
// @Requires |xs| > 0
// @Ensures r = xs[0]
func First[T any](xs []T) (r T) {
	return xs[0]
}

// CheckZero tests error-returning generic verification on a value parameter T (S2-3).
//
// @Ensures ~ok -> is(err, ErrEmpty)
// @Ensures ok -> err = nil And r = x
func CheckZero[T any](x T, ok bool) (r T, err error) {
	if !ok {
		var z T
		return z, ErrEmpty
	}
	return x, nil
}

// PairPtrWithErr tests error-returning generic verification on a pointer parameter *T (S2-3).
//
// @Requires p != nil
// @Ensures ~ok -> is(err, ErrEmpty)
// @Ensures ok -> err = nil And r = *p
func PairPtrWithErr[T any](p *T, ok bool) (r T, err error) {
	if !ok {
		var z T
		return z, ErrEmpty
	}
	return *p, nil
}

// CheckNonEmpty tests the always-fails check on []T with symbolic $sizeof (S2-3).
//
// @Ensures |xs| = 0 -> is(err, ErrEmpty)
// @Ensures |xs| > 0 -> err = nil
func CheckNonEmpty[T any](xs []T) (err error) {
	if len(xs) == 0 {
		return ErrEmpty
	}
	return nil
}

// MapLookupErr tests error-returning generic verification on map[K]V (S2-3).
//
// @Ensures ~has(m, k) -> is(err, ErrEmpty)
// @Ensures has(m, k) -> err = nil And r = m[k]
func MapLookupErr[K comparable, V any](m map[K]V, k K) (r V, err error) {
	v, ok := m[k]
	if !ok {
		var z V
		return z, ErrEmpty
	}
	return v, nil
}

// MapPurge tests ranging over a generic map[K]V and deleting each visited key.
//
// @Modifies m
// @Ensures |m'| = 0
func MapPurge[K comparable, V any](m map[K]V) {
	// @Visited done
	// @Invariant Forall k in done : ~has(m, k)
	// @Invariant |m| = |old(m)| - |done|
	for k := range m {
		delete(m, k)
	}
}
