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
