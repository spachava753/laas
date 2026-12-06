package everyday

import (
	"net/http"
	"sync"
)

// --- Helpers for expression copy/append and D1 evaluation-order tests ---

// pureZero is memory-free and returns 0.
//
// @Ensures r = 0
func pureZero() (r int) { return 0 }

// pureTakeSliceLen is NOT memory-free because its parameter is a slice.
//
// @Ensures r = |s|
func takeSliceLen(s []int) (r int) { return len(s) }

// pureIntId is memory-free (int -> int).
//
// @Ensures r = x
func pureIntId(x int) (r int) { return x }

// purePairInt is memory-free (int, int -> int).
//
// @Ensures r = a
func purePairInt(a, b int) (r int) { return a }

// purePairBool is memory-free (int, bool -> bool).
//
// @Ensures r = b
func purePairBool(a int, b bool) (r bool) { return b }

// pairSlices takes two slices.
//
// @Ensures r = |a| + |b|
func pairSlices(a, b []int) (r int) { return len(a) + len(b) }

// readSliceFirst reads s[0] (NOT memory-free!).
//
// @Requires |s| > 0
// @Ensures r = s[0]
func readSliceFirst(s []int) (r int) { return s[0] }

// checkSliceNonEmpty returns |s| > 0 (NOT memory-free because parameter is a slice).
//
// @Ensures r = (|s| > 0)
func checkSliceNonEmpty(s []int) (r bool) { return len(s) > 0 }

// --- Expression-copy verifying tests ---

// CopyInArithExpr verifies copy inside an arithmetic expression.
//
// @Requires |dst| = 2 And |src| = 2
// @Modifies dst
// @Ensures r = 3 And dst'[0] = src[0] And dst'[1] = src[1]
func CopyInArithExpr(dst, src []int) (r int) {
	return 1 + copy(dst, src)
}

// CopyInVarDecl verifies var n = copy(dst, src).
//
// @Requires |dst| = 2 And |src| = 1
// @Modifies dst
// @Ensures r = 1 And dst'[0] = src[0]
func CopyInVarDecl(dst, src []int) (r int) {
	var n = copy(dst, src)
	return n
}

// CopyInMultiReturn verifies return copy(dst, src), ok.
//
// @Requires |dst| = 2 And |src| = 2
// @Modifies dst
// @Ensures n = 2 And ok And dst'[0] = src[0]
func CopyInMultiReturn(dst, src []int) (n int, ok bool) {
	return copy(dst, src), true
}

// CopyBehindAnd verifies copy guarded by && only writes when cond is true.
//
// @Requires |dst| = 2 And |src| = 2
// @Modifies dst
// @Ensures (cond -> dst'[0] = src[0]) And (~cond -> dst'[0] = dst[0])
func CopyBehindAnd(cond bool, dst, src []int) (ok bool) {
	return cond && copy(dst, src) > 0
}

// CopySequentialAnd verifies two copies ordered across && verify.
//
// @Requires |a| = 1 And |b| = 1 And |c| = 1
// @Modifies a, b
// @Ensures ok And a'[0] = c[0] And b'[0] = c[0]
func CopySequentialAnd(a, b, c []int) (ok bool) {
	return copy(a, c) > 0 && copy(b, c) > 0
}

// CopyBesidePureTargetCall verifies copy beside a pure target call.
//
// @Requires |dst| = 1 And |src| = 1 And |out| = 1
// @Modifies dst, out
// @Ensures out'[0] = 1 And dst'[0] = src[0]
func CopyBesidePureTargetCall(dst, src, out []int) {
	out[pureZero()] = copy(dst, src)
}

// --- Expression-append verifying tests ---

// AppendInLen verifies len(append(s, 1)) without branching.
//
// @Requires |s| <= 100 And cap(s) <= 100
// @Modifies s
// @Ensures r = |s| + 1
func AppendInLen(s []int) (r int) {
	return len(append(s, 1))
}

// AppendInVarDecl verifies var out = append(s, 1).
//
// @Requires |s| = 2 And cap(s) = 2
// @Ensures |r| = 3 And r[0] = s[0] And r[1] = s[1] And r[2] = 9
func AppendInVarDecl(s []int) (r []int) {
	var out = append(s, 9)
	return out
}

// AppendInMultiReturn verifies return append(s, 1), true.
//
// @Requires |s| = 1 And cap(s) = 1
// @Ensures |r| = 2 And r[0] = s[0] And r[1] = 7 And ok
func AppendInMultiReturn(s []int) (r []int, ok bool) {
	return append(s, 7), true
}

// AppendAsCallArg verifies f(append(s, 1)) where append runs strictly before f.
//
// @Requires |s| = 2 And cap(s) = 4
// @Modifies s
// @Ensures r = 3
func AppendAsCallArg(s []int) (r int) {
	return takeSliceLen(append(s, 42))
}

// AppendNested verifies append(append(s, 1), 2) (data-dependent nested appends).
//
// @Requires |s| = 1 And cap(s) = 4
// @Modifies s
// @Ensures |r| = 3 And r[0] = s[0] And r[1] = 1 And r[2] = 2
func AppendNested(s []int) (r []int) {
	return append(append(s, 1), 2)
}

// AppendNilIndexBesideImpure verifies append(nil, 42)[0] + readSliceFirst(t)
// (noteBorn keeps the fresh moved allocation readable across calls).
//
// @Requires |t| = 1 And -100 <= t[0] <= 100
// @Ensures r = 42 + t[0]
func AppendNilIndexBesideImpure(t []int) (r int) {
	return append([]int(nil), 42)[0] + readSliceFirst(t)
}

// AppendStructWithFixedArrInExpr verifies spread append on structs with fixed [3]int arrays.
//
// @Requires |s| = 1 And cap(s) = 1 And |more| = 1
// @Ensures |r| = 2 And r[0].Tag = s[0].Tag And r[0].Arr[1] = s[0].Arr[1] And r[1].Tag = more[0].Tag And r[1].Arr[2] = more[0].Arr[2]
func AppendStructWithFixedArrInExpr(s, more []CopyWithArr) (r []CopyWithArr) {
	var out = append(s, more...)
	return out
}

// AppendZeroSizedInExpr verifies append on []struct{} inside an expression.
//
// @Requires |s| <= 100
// @Ensures r = |s| + 1
func AppendZeroSizedInExpr(s []struct{}) (r int) {
	return len(append(s, struct{}{}))
}

// AppendBehindAndRule1 verifies impure(s) && len(append(s, 1)) > 0 (Rule 1 fixed behind &&!).
//
// @Requires |s| = 1 And cap(s) = 2
// @Modifies s
// @Ensures ok
func AppendBehindAndRule1(s []int) (ok bool) {
	return checkSliceNonEmpty(s) && len(append(s, 1)) > 0
}

// AppendBothMoveMultiAssign verifies two guaranteed-move appends in one multi-assignment.
//
// @Ensures |a| = 1 And |b| = 1 And a[0] = 1 And b[0] = 2
func AppendBothMoveMultiAssign() (a, b []int) {
	a, b = append([]int(nil), 1), append([]int(nil), 2)
	return a, b
}

// AppendInPlaceIndex verifies indexing an in-place expression-append immediately
// sees the appended value (operand-dependent read after unordered write).
//
// @Requires |s| = 1 And cap(s) = 2
// @Modifies s
// @Ensures r = 42
func AppendInPlaceIndex(s []int) (r int) {
	return append(s, 42)[1]
}

// AppendUnknownCapIndex verifies indexing an expression-append whose capacity
// may either fit in place or move.
//
// @Requires |s| = 1 And cap(s) <= 100
// @Modifies s
// @Ensures r = 42
func AppendUnknownCapIndex(s []int) (r int) {
	return append(s, 42)[1]
}

// CopyThenIndex verifies s[copy(s, src)-1] sees the copied element.
//
// @Requires |s| = 2 And |src| = 2
// @Modifies s
// @Ensures r = src[1]
func CopyThenIndex(s, src []int) (r int) {
	return s[copy(s, src)-1]
}

// AppendNestedMove verifies nested append(append(s, 1), 2) where the inner
// append writes in place and the outer append moves and copies it.
//
// @Requires |s| = 0 And cap(s) = 1
// @Modifies s
// @Ensures |r| = 2 And r[0] = 1 And r[1] = 2
func AppendNestedMove(s []int) (r []int) {
	var out = append(append(s, 1), 2)
	return out
}

// CopyFromAppend verifies copy(dst, append(s, 9)) reads after append completes.
//
// @Requires |dst| = 2 And |s| = 1 And cap(s) = 2
// @Modifies dst, s
// @Ensures n = 2 And dst'[0] = s[0] And dst'[1] = 9
func CopyFromAppend(dst, s []int) (n int) {
	return copy(dst, append(s, 9))
}

// AppendReturnAny verifies returning append(s, 1) as any converts cleanly.
//
// @Requires |s| = 1 And cap(s) = 1
// @Ensures r != nil
func AppendReturnAny(s []int) (r any) {
	return append(s, 1)
}

// AppendStructArrStmt verifies s = append(s, more...) on a struct with a fixed
// array field routes through exact elem-region cell offsets.
//
// @Requires |s| = 1 And cap(s) = 1 And |more| = 1
// @Ensures |r| = 2 And r[0].Tag = s[0].Tag And r[0].Arr[1] = s[0].Arr[1] And r[1].Tag = more[0].Tag And r[1].Arr[2] = more[0].Arr[2]
func AppendStructArrStmt(s, more []CopyWithArr) (r []CopyWithArr) {
	s = append(s, more...)
	return s
}

// D1ReadSiblingVsAppendIndex verifies s0[0] + append(s, 99)[0] still catches
// the unordered sibling read s0[0] even though append(s, 99)[0] is ordered.
//
// @Requires |buf| = 1 And -100 <= buf[0] <= 100
// @Modifies buf
// @Ensures True
func D1ReadSiblingVsAppendIndex(buf []int) (r int) {
	s := buf[:0]
	return buf[0] + append(s, 99)[0] // want `buf\[0\] may be read before or after`
}

// --- D1 evaluation-order soundness tests (all MUST be refused or caught!) ---

// D1UnorderedPairAppends refuses pair(append(s, 1), append(t, 2)) when both may write in place.
//
// @Requires |s| = 1 And cap(s) = 2 And |t| = 1 And cap(t) = 2
// @Modifies s, t
// @Ensures True
func D1UnorderedPairAppends(s, t []int) (r int) {
	return pairSlices(append(s, 1), append(t, 2)) // want `are not ordered by Go`
}

// D1UnorderedCopyPair refuses copy(a, x) + copy(a, y).
//
// @Requires |a| = 1 And |x| = 1 And |y| = 1
// @Modifies a
// @Ensures True
func D1UnorderedCopyPair(a, x, y []int) (r int) {
	return copy(a, x) + copy(a, y) // want `are not ordered by Go`
}

// D1PureWrappedAppendThenAppend refuses pureIntId(len(append(s, 1))) + len(append(s, 2))
// because append(s, 2) is NOT ordered after pureIntId.
//
// @Requires |s| = 1 And cap(s) = 2
// @Modifies s
// @Ensures True
func D1PureWrappedAppendThenAppend(s []int) (r int) {
	return pureIntId(len(append(s, 1))) + len(append(s, 2)) // want `are not ordered by Go`
}

// D1AppendThenImpureSibling refuses pair(len(append(s, 1)), readSliceFirst(s)).
//
// @Requires |s| = 1 And cap(s) = 2
// @Modifies s
// @Ensures True
func D1AppendThenImpureSibling(s []int) (r int) {
	return purePairInt(len(append(s, 1)), readSliceFirst(s)) // want `readSliceFirst may be called before or after`
}

// D1ImpureSiblingThenAppend refuses pair(readSliceFirst(s), len(append(s, 1))).
//
// @Requires |s| = 1 And cap(s) = 2
// @Modifies s
// @Ensures True
func D1ImpureSiblingThenAppend(s []int) (r int) {
	return purePairInt(readSliceFirst(s), len(append(s, 1))) // want `readSliceFirst may be called before or after`
}

// D1CopyThenImpureTarget refuses out[readSliceFirst(dst)] = copy(dst, src).
//
// @Requires |dst| = 1 And |src| = 1 And |out| = 1 And dst[0] = 0
// @Modifies dst, out
// @Ensures True
func D1CopyThenImpureTarget(dst, src, out []int) {
	out[readSliceFirst(dst)] = copy(dst, src) // want `readSliceFirst may be called before or after`
}

// D1CopyInTargetThenAppendTo refuses u[copy(a, b)] = append(s, 1).
//
// @Requires |a| = 1 And |b| = 1 And |s| = 1 And cap(s) = 2 And |u| = 2
// @Modifies a, s, u
// @Ensures True
func D1CopyInTargetThenAppendTo(a, b, s []int, u [][]int) {
	u[copy(a, b)] = append(s, 1) // want `are not ordered by Go`
}

// D1AppendVsReadAfterPureCall catches h(len(append(t, 1)), s[pureZero()]) when t[:1] aliases s
// (guards u.after clamping to earliest live unordered write's beforeVersion).
//
// @Requires |buf| = 2
// @Modifies buf
// @Ensures True
func D1AppendVsReadAfterPureCall(buf []int) (r int) {
	t := buf[:0]
	s := buf
	return purePairInt(len(append(t, 1)), s[pureZero()]) // want `s\[pureZero\(\)\] may be read before or after`
}

// D1AppendVsReadBehindAnd catches h(len(append(t, 1)), cond && s[0] > 0) when t[:0] aliases s
// (guards u.floor clamping to earliest live unordered write's beforeVersion).
//
// @Requires |buf| = 2
// @Modifies buf
// @Ensures True
func D1AppendVsReadBehindAnd(cond bool, buf []int) (ok bool) {
	t := buf[:0]
	s := buf
	return purePairBool(len(append(t, 1)), cond && s[0] > 0) // want `s\[0\] may be read before or after`
}

// D1ReadBeforePureCallVsLaterAppend catches pureIntId(s[0]) + len(append(t, 1)) when t[:0] aliases s
// (guards r.extra propagation across reached ceilings).
//
// @Requires |buf| = 2 And -100 <= buf[0] <= 100
// @Modifies buf
// @Ensures True
func D1ReadBeforePureCallVsLaterAppend(buf []int) (r int) {
	t := buf[:0]
	s := buf
	return pureIntId(s[0]) + len(append(t, 1)) // want `s\[0\] may be read before or after`
}

// D1ReadInsideMoveAppendVsLaterCopy catches pair(len(append(nil, s[0])), copy(s, x))
// (guards r.extra propagation for internal non-event ceilings).
//
// @Requires |s| = 1 And |x| = 1
// @Modifies s
// @Ensures True
func D1ReadInsideMoveAppendVsLaterCopy(s, x []int) (r int) {
	return purePairInt(len(append([]int(nil), s[0])), copy(s, x)) // want `s\[0\] may be read before or after`
}

// D1EitherModeAppendVsRead catches h(len(append(t, 1)), s[pureZero()]) when cap(t) is unknown
// (both in-place and move possible — must STILL register unordered write!).
//
// @Requires |buf| >= 1 And cap(buf) >= 1
// @Modifies buf
// @Ensures True
func D1EitherModeAppendVsRead(buf []int) (r int) {
	t := buf[:0]
	s := buf
	return purePairInt(len(append(t, 1)), s[pureZero()]) // want `s\[pureZero\(\)\] may be read before or after`
}

// --- Loop effects, frame, and D4 checks for expression-append ---

// AppendInExprLoopHavocs catches a loop invariant assuming buf[0] is unchanged when f(append(buf[:0], 1)) runs.
//
// @Requires |buf| = 2 And buf[0] = 5
// @Modifies buf
// @Ensures buf'[0] = 5
func AppendInExprLoopHavocs(buf []int) {
	// @Invariant buf[0] = 5
	for range 2 { // want `loop invariant may not be preserved: buf\[0\] = 5`
		_ = takeSliceLen(append(buf[:0], 9))
	}
}

// AppendInExprMissingModifies catches missing Modifies when in-place append is possible.
//
// @Requires |s| = 1 And cap(s) = 2
// @Ensures True
func AppendInExprMissingModifies(s []int) (r int) {
	return len(append(s, 1)) // want `append may write into the capacity of s`
}

// AppendInExprMutexRefused refuses expression-append on []sync.Mutex.
//
// @Modifies s
// @Ensures True
func AppendInExprMutexRefused(s []sync.Mutex) (r int) {
	return len(append(s, sync.Mutex{})) // want `cannot verify AppendInExprMutexRefused`
}

// AppendInExprHTTPRequestRefused refuses expression-append on []http.Request.
//
// @Modifies s
// @Ensures True
func AppendInExprHTTPRequestRefused(s []http.Request, req http.Request) (r int) {
	return len(append(s, req)) // want `cannot verify AppendInExprHTTPRequestRefused`
}
