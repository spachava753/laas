package everyday

// GenericPair holds two values of a comparable type parameter.
type GenericPair[T comparable] struct {
	A, B T
}

// GenericPtrBox holds a pointer to a possibly zero-sized type parameter.
type GenericPtrBox[T any] struct {
	P *T
}

// ClearGenericSlice verifies clear(s) on a slice of an opaque type parameter.
//
// @Requires |s| >= 1
// @Modifies s
// @Ensures True
func ClearGenericSlice[T any](s []T) {
	clear(s)
}

// ClearGenericSliceWrong rejects claiming s'[0] stays s[0] after clear(s).
//
// @Requires |s| >= 1
// @Modifies s
// @Ensures s'[0] = s[0]
func ClearGenericSliceWrong[T any](s []T) {
	clear(s)
} // want `postcondition may not hold`

// ClearGenericMap verifies clear(m) on a generic map[K]V.
//
// @Modifies m
// @Ensures |m'| = 0
func ClearGenericMap[K comparable, V any](m map[K]V) {
	clear(m)
}

// ClearGenericMapHavocsOverlap verifies clear(m) havocs an overlapping generic
// map region when two type parameters may instantiate to the same concrete type.
//
// @Requires m != nil And |other| = 1
// @Modifies m
// @Ensures |other'| = 1
func ClearGenericMapHavocsOverlap[K comparable, V1, V2 any](m map[K]V1, other map[K]V2) {
	clear(m)
} // want `postcondition may not hold`

// CopyGenericSliceExpr verifies expression-copy on []T.
//
// @Requires |dst| = 2 And |src| = 2
// @Modifies dst
// @Ensures n = 3 And dst'[0] = src[0] And dst'[1] = src[1]
func CopyGenericSliceExpr[T any](dst, src []T) (n int) {
	return 1 + copy(dst, src)
}

// AppendExprGeneric verifies expression-append on []T.
//
// @Requires |s| = 1 And cap(s) = 2
// @Modifies s
// @Ensures n = 2
func AppendExprGeneric[T any](s []T, x T) (n int) {
	return len(append(s, x))
}

// EqGenericPairNotReflexive rejects p == p proving True on GenericPair[T]
// because T comparable may instantiate to float64 (NaN != NaN).
//
// @Ensures r
func EqGenericPairNotReflexive[T comparable](p GenericPair[T]) (r bool) {
	return p == p // want `postcondition may not hold: r`
}

// EqGenericPtrBoxZeroSized rejects claiming two distinct new(T) pointers in a
// struct are unequal (T may be struct{}).
//
// @Ensures ~r
func EqGenericPtrBoxZeroSized[T any]() (r bool) {
	a := GenericPtrBox[T]{P: new(T)}
	b := GenericPtrBox[T]{P: new(T)}
	return a == b // want `postcondition may not hold: ~r`
}

// pairOf returns two values of type T.
//
// @Ensures a = x And b = y
func pairOf[T any](x, y T) (a, b T) {
	return x, y
}

// firstOf returns its first argument.
//
// @Ensures r = a
func firstOf[T any](a, b T) (r T) {
	return a
}

// CallGenericMultiArg verifies g(f()) across verified generic functions.
//
// @Ensures r = x
func CallGenericMultiArg[T any](x, y T) (r T) {
	return firstOf(pairOf(x, y))
}

// AppendInExprLoopHeadHavoc directly guards loop-head havocking in loops.go
// when an expression-append runs on iteration 0 and buf[0] is read on iteration 1.
//
// @Requires |buf| = 2 And buf[0] = 5
// @Modifies buf
// @Ensures r = 5
func AppendInExprLoopHeadHavoc(buf []int) (r int) {
	r = 5
	// @Invariant r = 5
	for i := range 2 { // want `loop invariant may not be preserved: r = 5`
		if i == 0 {
			_ = len(append(buf[:0], 9))
		} else {
			r = buf[0]
		}
	}
	return r
}

// GenericWrap wraps a single value of an opaque type parameter.
type GenericWrap[T any] struct {
	V T
}

// HasFixedArr holds a fixed-size integer array field.
type HasFixedArr struct {
	A [4]int
}

// AppendToSpreadGenericOverlap guards S5-1: appendTo spread branch must havoc
// overlapping generic slice regions (T1 and T2 may instantiate to the same type).
//
// @Requires |s| = 0 And cap(s) = 2 And |t| = 1 And |other| = 1
// @Modifies s
// @Ensures other'[0] = other[0]
func AppendToSpreadGenericOverlap[T1, T2 any](s, t []T1, other []T2) {
	s = append(s, t...)
	_ = s
} // want `postcondition may not hold`

// AppendToSpreadGenericStructOverlap guards S5-1 on generic struct slices.
//
// @Requires |s| = 0 And cap(s) = 2 And |t| = 1 And |other| = 1
// @Modifies s
// @Ensures other'[0].V = other[0].V
func AppendToSpreadGenericStructOverlap[T1, T2 any](s, t []GenericWrap[T1], other []GenericWrap[T2]) {
	s = append(s, t...)
	_ = s
} // want `postcondition may not hold`

// AppendToStringBytesGenericOverlap guards S5-1 when appending a string into
// []byte while another []T slice may alias it (T = byte).
//
// @Requires |s| = 0 And cap(s) = 2 And |other| = 1
// @Modifies s
// @Ensures other'[0] = other[0]
func AppendToStringBytesGenericOverlap[T any](s []byte, other []T) {
	s = append(s, "x"...)
	_ = s
} // want `postcondition may not hold`

// TargetReadUnorderedAppendToGeneric guards S5-1 order-check interaction:
// havocOverlapping must run before unit.wrote in appendTo's spread branch so
// reading other[0] in the assignment target sees the potential overwrite.
//
// @Requires |dst| = 2 And |s| = 0 And cap(s) = 2 And |t| = 1 And |other| = 1 And 0 <= other[0] And other[0] < 2
// @Modifies dst, s
// @Ensures True
func TargetReadUnorderedAppendToGeneric[T any](dst [][]T, s, t []T, other []int) {
	dst[other[0]] = append(s, t...) // want `other\[0\] may be read before or after the write of append`
}

// ArrFieldWriteGenericOverlap guards S5-2: storing into a non-unrolled array
// element in memory must havoc overlapping generic slice regions (T = int).
//
// @Requires p != nil And |other| = 1
// @Modifies p
// @Ensures other'[0] = other[0]
func ArrFieldWriteGenericOverlap[T any](p *HasFixedArr, other []T) {
	p.A[0] = 99
} // want `postcondition may not hold`

// RangeClearGenericOverlap guards S5-3 (deletesOtherKeys): clear(m2) on an
// overlapping generic map type puts range over m1 into skip mode.
//
// @Requires m1 != nil And m2 != nil And |m1| = 2
// @Modifies m2
// @Ensures count = 2
func RangeClearGenericOverlap[K comparable, V1, V2 any](m1 map[K]V1, m2 map[K]V2) (count int) {
	// @Visited done
	// @Invariant count = |done|
	for range m1 { // want `loop invariant may not be preserved: count = \|done\|`
		count++
		clear(m2)
	}
	return count
}

// RangeClearHelperGenericOverlap guards S5-3 (checkRangedCall): calling a
// helper that modifies m2 on an overlapping generic map type is rejected
// unless m2 != m1 is proved.
//
// @Requires m1 != nil And m2 != nil And |m1| = 2
// @Modifies m2
// @Ensures count = 2
func RangeClearHelperGenericOverlap[K comparable, V1, V2 any](m1 map[K]V1, m2 map[K]V2) (count int) {
	// @Visited done
	// @Invariant count = |done|
	for range m1 {
		count++
		ClearGenericMap(m2) // want `ClearGenericMap may modify m1 while the loop`
	}
	return count
}

// RangeDeleteGenericOverlap guards S5-3 (deletesOtherKeys): deleting another
// key from an overlapping generic map type puts range over m1 into skip mode.
//
// @Requires m1 != nil And m2 != nil And |m1| = 2
// @Modifies m2
// @Ensures count = 2
func RangeDeleteGenericOverlap[K comparable, V1, V2 any](m1 map[K]V1, m2 map[K]V2, bad K) (count int) {
	// @Visited done
	// @Invariant count = |done|
	for range m1 { // want `loop invariant may not be preserved: count = \|done\|`
		count++
		delete(m2, bad)
	}
	return count
}

// RangeStoreGenericOverlap guards S5-3 (checkRangedStore): writing a possibly
// absent key to an overlapping generic map type while ranging over m1 is rejected.
//
// @Requires m1 != nil And m2 != nil
// @Modifies m2
// @Ensures True
func RangeStoreGenericOverlap[K comparable, V1, V2 any](m1 map[K]V1, m2 map[K]V2, k K, v V2) {
	// @Invariant True
	for range m1 {
		m2[k] = v // want `this may add a key to m1`
	}
}

// RangeStoreConcreteVsGenericOverlap guards S5-3 (checkRangedStore) across
// differing key sorts (Param vs Int) where map[K]V and map[int]int may alias.
//
// @Requires m1 != nil And m2 != nil
// @Modifies m2
// @Ensures True
func RangeStoreConcreteVsGenericOverlap[K comparable, V any](m1 map[K]V, m2 map[int]int) {
	// @Invariant True
	for range m1 {
		m2[1] = 2 // want `this may add a key to m1`
	}
}
