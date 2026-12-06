package everyday

import (
	"net/http"
	"sync"

	"everydaylib"
)

// --- Types for copy, clear, and min/max tests ---

type CopyItem struct {
	ID   int
	Name string
}

type CopyWithArr struct {
	Tag int
	Arr [3]int
}

// PaddedRefArr has Sizeof = 56 (8 + 2*24) on 64-bit, NOT a multiple of Sizeof([]int)=24,
// exercising non-aligned floored elem-region indices across elements (S[0] vs S[1]).
type PaddedRefArr struct {
	Pad  int64
	Pair [2][]int
}

type CopyWithStructArr struct {
	Tag   int
	Items [2]Inner
}

// @Invariant Val > 0
type PosBox struct {
	Val int
}

// --- copy:elements verifying tests ---

// CopyStrings verifies copy on []string.
//
// @Requires |dst| >= 2 And |src| >= 2
// @Modifies dst
// @Ensures n = 2 And dst'[0] = src[0] And dst'[1] = src[1]
func CopyStrings(dst, src []string) (n int) {
	return copy(dst[:2], src[:2])
}

// CopyStructs verifies copy on []CopyItem (structs with int + string fields).
//
// @Requires |dst| = 3 And |src| = 2
// @Modifies dst
// @Ensures n = 2 And dst'[0].ID = src[0].ID And dst'[0].Name = src[0].Name And dst'[1].ID = src[1].ID And dst'[2].ID = dst[2].ID
func CopyStructs(dst, src []CopyItem) (n int) {
	n = copy(dst, src)
	return n
}

// CopyStructWithFixedArray verifies copy on structs holding a fixed numeric array [3]int.
//
// @Requires |dst| = 2 And |src| = 2
// @Modifies dst
// @Ensures n = 2 And dst'[0].Tag = src[0].Tag And dst'[0].Arr[1] = src[0].Arr[1] And dst'[1].Arr[2] = src[1].Arr[2]
func CopyStructWithFixedArray(dst, src []CopyWithArr) (n int) {
	n = copy(dst, src)
	return n
}

// CopyPaddedRefArrOverlap verifies overlapping copy(s, s[1:]) on structs holding
// an unrolled [2][]int array with 56-byte stride (not a multiple of Sizeof([]int)=24).
//
// @Requires |s| = 3
// @Modifies s
// @Ensures n = 2 And s'[0].Pad = s[1].Pad And s'[0].Pair[0] = s[1].Pair[0] And s'[0].Pair[1] = s[1].Pair[1] And s'[1].Pair[0] = s[2].Pair[0] And s'[2].Pair[1] = s[2].Pair[1]
func CopyPaddedRefArrOverlap(s []PaddedRefArr) (n int) {
	n = copy(s, s[1:])
	return n
}

// CopyStructWithStructArr verifies copy on structs holding an unrolled [2]Inner array.
//
// @Requires |dst| = 2 And |src| = 2
// @Modifies dst
// @Ensures n = 2 And dst'[0].Items[1].V = src[0].Items[1].V And dst'[1].Items[0].V = src[1].Items[0].V
func CopyStructWithStructArr(dst, src []CopyWithStructArr) (n int) {
	n = copy(dst, src)
	return n
}

// CopyOverlapShiftRight verifies memmove semantics of copy(s[1:], s) on structs.
//
// @Requires |s| = 3
// @Modifies s
// @Ensures n = 2 And s'[0].ID = s[0].ID And s'[1].ID = s[0].ID And s'[2].ID = s[1].ID
func CopyOverlapShiftRight(s []CopyItem) (n int) {
	return copy(s[1:], s)
}

// CopyPointersSlicesMapsIfaces verifies copy on []*Inner, [][]int, []map[int]int, []TwoAdder.
//
// @Requires |dp| = 1 And |sp| = 1 And |ds| = 1 And |ss| = 1 And |dm| = 1 And |sm| = 1 And |di| = 1 And |si| = 1
// @Modifies dp, ds, dm, di
// @Ensures dp'[0] = sp[0] And ds'[0] = ss[0] And dm'[0] = sm[0] And di'[0] = si[0]
func CopyPointersSlicesMapsIfaces(dp, sp []*Inner, ds, ss [][]int, dm, sm []map[int]int, di, si []TwoAdder) {
	copy(dp, sp)
	copy(ds, ss)
	copy(dm, sm)
	copy(di, si)
}

// CopyZeroSized verifies copy on []struct{}.
//
// @Requires |dst| = 2 And |src| = 5
// @Ensures n = 2
func CopyZeroSized(dst, src []struct{}) (n int) {
	return copy(dst, src)
}

// --- copy:elements defective / refused tests ---

// CopyStructWrongPostcond catches a wrong postcondition after struct copy.
//
// @Requires |dst| = 2 And |src| = 2
// @Modifies dst
// @Ensures dst'[0].ID = dst[0].ID
func CopyStructWrongPostcond(dst, src []CopyItem) {
	copy(dst, src)
} // want `postcondition may not hold`

// CopyStructMissingModifies catches missing Modifies on struct copy.
//
// @Requires |dst| = 2 And |src| = 2
// @Ensures True
func CopyStructMissingModifies(dst, src []CopyItem) {
	copy(dst, src) // want `copy writes the elements of dst`
}

// CopyBreaksStructInvariant catches copy overwriting an element pointed to by a PosBox pointer.
//
// @Requires |s| = 2 And s[0].Val > 0 And s[1].Val = 0
// @Modifies s
// @Ensures r != nil
func CopyBreaksStructInvariant(s []PosBox) (r *PosBox) {
	p := &s[0]
	copy(s[:1], s[1:2])
	return p // want `invariant of PosBox may not hold for the result r: Val > 0`
}

// CopyMutexSliceRefused refuses copying a slice of sync.Mutex (holdsState).
//
// @Modifies dst
// @Ensures True
func CopyMutexSliceRefused(dst, src []sync.Mutex) {
	copy(dst, src) // want `cannot verify CopyMutexSliceRefused: copy on a slice of sync\.Mutex`
}

// CopyOwnedSliceRefused refuses copying a slice of OwnedInner (holdsState / Owns).
//
// @Modifies dst
// @Ensures True
func CopyOwnedSliceRefused(dst, src []OwnedInner) {
	copy(dst, src) // want `cannot verify CopyOwnedSliceRefused: copy on a slice of .*OwnedInner`
}

// CopyHTTPRequestRefused refuses copying []http.Request (notWrittenBy/progresses/hidden).
//
// @Modifies dst
// @Ensures True
func CopyHTTPRequestRefused(dst, src []http.Request) {
	copy(dst, src) // want `cannot verify CopyHTTPRequestRefused`
}

// CopyScopedRefused refuses copying []http.ResponseWriter (scoped).
//
// @Modifies dst
// @Ensures True
func CopyScopedRefused(dst, src []http.ResponseWriter) {
	copy(dst, src) // want `src is or holds a net/http\.ResponseWriter`
}

var sharedPtrSlice = []*Inner{sharedInner}

// CopyPollutesMemOrigin catches copy from an unknown global []*Inner polluting memory.
//
// @Requires s != nil And |dst| = 1
// @Modifies s, dst
// @Ensures True
func CopyPollutesMemOrigin(s SelfStore, dst []*Inner) {
	copy(dst, sharedPtrSlice)
	useStoreWithSlice(s, dst) // want `the footprint of what is passed to useStoreWithSlice as s may hold memory`
}

// useStoreWithSlice calls s.Put(1) alongside a slice parameter.
//
// @Requires s != nil
// @Modifies s
// @Ensures True
func useStoreWithSlice(s SelfStore, dst []*Inner) {
	s.Put(1)
}

// --- clear(s) verifying tests ---

// ClearIntSliceSubslice verifies clear(buf[1:3]) zeroes [1, 3) and preserves buf[0] and buf[3] in capacity.
//
// @Requires |buf| = 4
// @Modifies buf
// @Ensures buf'[0] = buf[0] And buf'[1] = 0 And buf'[2] = 0 And buf'[3] = buf[3]
func ClearIntSliceSubslice(buf []int) {
	clear(buf[1:3])
}

// ClearStringsAndPtrs verifies clear on []string and []*Inner.
//
// @Requires |ss| = 2 And |ps| = 2
// @Modifies ss, ps
// @Ensures ss'[0] = "" And |ss'[1]| = 0 And ps'[0] = nil And ps'[1] = nil
func ClearStringsAndPtrs(ss []string, ps []*Inner) {
	clear(ss)
	clear(ps)
}

// ClearStructWithArrSubslice verifies clear on a subslice of structs with fixed [3]int arrays.
//
// @Requires |buf| = 4
// @Modifies buf
// @Ensures buf'[0].Tag = buf[0].Tag And buf'[0].Arr[1] = buf[0].Arr[1] And buf'[1].Tag = 0 And buf'[1].Arr[2] = 0 And buf'[2].Arr[0] = 0 And buf'[3].Tag = buf[3].Tag And buf'[3].Arr[0] = buf[3].Arr[0]
func ClearStructWithArrSubslice(buf []CopyWithArr) {
	clear(buf[1:3])
}

// ClearPaddedRefArr verifies clear on structs with unrolled [2][]int array (56-byte stride).
//
// @Requires |buf| = 3
// @Modifies buf
// @Ensures buf'[0].Pair[0] = buf[0].Pair[0] And buf'[1].Pad = 0 And buf'[1].Pair[0] = nil And buf'[1].Pair[1] = nil And buf'[2].Pair[1] = buf[2].Pair[1]
func ClearPaddedRefArr(buf []PaddedRefArr) {
	clear(buf[1:2])
}

// ClearZeroSizedSlice verifies clear on []struct{}.
//
// @Ensures True
func ClearZeroSizedSlice(s []struct{}) {
	clear(s)
}

// ClearNilSliceNoModifies verifies clear on a nil slice needs no Modifies.
//
// @Requires s = nil
// @Ensures True
func ClearNilSliceNoModifies(s []int) {
	clear(s)
}

// --- clear(s) defective / refused tests ---

// ClearSliceMissingModifies catches missing Modifies on clear(s).
//
// @Requires |s| = 2
// @Ensures True
func ClearSliceMissingModifies(s []int) {
	clear(s) // want `clear writes the elements of s`
}

// ClearSliceWrongPostcond catches a wrong postcondition after clear(s).
//
// @Requires |s| = 2 And s[0] = 7
// @Modifies s
// @Ensures s'[0] = 7
func ClearSliceWrongPostcond(s []int) {
	clear(s)
} // want `postcondition may not hold`

// ClearBreaksStructInvariant catches clear zeroing an element pointed to by a PosBox pointer.
//
// @Requires |s| = 1 And s[0].Val > 0
// @Modifies s
// @Ensures r != nil
func ClearBreaksStructInvariant(s []PosBox) (r *PosBox) {
	p := &s[0]
	clear(s)
	return p // want `invariant of PosBox may not hold for the result r: Val > 0`
}

// ClearMutexSliceRefused refuses clearing []sync.Mutex.
//
// @Modifies s
// @Ensures True
func ClearMutexSliceRefused(s []sync.Mutex) {
	clear(s) // want `cannot verify ClearMutexSliceRefused: clear on a \[\]sync\.Mutex`
}

// ClearOwnedSliceRefused refuses clearing []OwnedInner.
//
// @Modifies s
// @Ensures True
func ClearOwnedSliceRefused(s []OwnedInner) {
	clear(s) // want `cannot verify ClearOwnedSliceRefused: clear on a \[\].*OwnedInner`
}

// ClearHTTPRequestRefused refuses clearing []http.Request.
//
// @Modifies s
// @Ensures True
func ClearHTTPRequestRefused(s []http.Request) {
	clear(s) // want `cannot verify ClearHTTPRequestRefused`
}

// --- clear(m) verifying tests ---

// ClearMapBasic verifies clear(m) empties m while preserving another map.
//
// @Requires m != nil And other != nil And m != other And has(other, 1)
// @Modifies m
// @Ensures |m'| = 0 And ~has(m', k) And m'[k] = 0 And has(other', 1) And other'[1] = other[1]
func ClearMapBasic(m, other map[int]int, k int) {
	clear(m)
}

// ClearMapStringStruct verifies clear(m) on map[string]CopyItem.
//
// @Requires m != nil
// @Modifies m
// @Ensures |m'| = 0 And ~has(m', k) And m'[k].ID = 0 And m'[k].Name = ""
func ClearMapStringStruct(m map[string]CopyItem, k string) {
	clear(m)
}

// ClearForeignGlobalRefused refuses clear on a foreign global holding code without panicking.
//
// @Ensures True
func ClearForeignGlobalRefused() {
	clear(everydaylib.GlobalCallbackMap) // want `cannot verify ClearForeignGlobalRefused: clear\(everydaylib\.GlobalCallbackMap\) writes code into the variable`
}

// CopyForeignGlobalRefused refuses copy into a foreign global slice holding code without panicking.
//
// @Ensures True
func CopyForeignGlobalRefused(src []everydaylib.Callback) {
	copy(everydaylib.GlobalCallbacks, src) // want `cannot verify CopyForeignGlobalRefused: copy\(everydaylib\.GlobalCallbacks, src\) writes code into the variable`
}

// ClearNilMapNoModifies verifies clear on a nil map needs no Modifies.
//
// @Requires m = nil
// @Ensures |m'| = 0
func ClearNilMapNoModifies(m map[int]int) {
	clear(m)
}

// ClearMapInRangeSkipMode verifies clear(m) inside for range m (skip mode).
//
// @Requires m != nil
// @Modifies m
// @Ensures ~has(m', k)
func ClearMapInRangeSkipMode(m map[int]int, k int) {
	// @Visited done
	// @Invariant Forall x in done : ~has(m, x)
	// @Invariant Forall x in m : has(old(m), x)
	for range m {
		clear(m)
	}
}

// --- clear(m) defective / refused tests ---

// ClearMapMissingModifies catches missing Modifies on clear(m).
//
// @Requires m != nil
// @Ensures True
func ClearMapMissingModifies(m map[int]int) {
	clear(m) // want `m is modified`
}

// ClearMapSingleKeyModifiesFails catches clear(m) when only Modifies m[k] is declared.
//
// @Requires m != nil
// @Modifies m[k]
// @Ensures True
func ClearMapSingleKeyModifiesFails(m map[int]int, k int) {
	clear(m) // want `m is modified`
}

// ClearMapWrongPostcond catches claiming a key still exists after clear(m).
//
// @Requires m != nil And has(m, k)
// @Modifies m
// @Ensures has(m', k)
func ClearMapWrongPostcond(m map[int]int, k int) {
	clear(m)
} // want `postcondition may not hold`

// ClearMapInRangeWrongCount catches falsely claiming all original keys ran after clear(m) in a range loop.
//
// @Requires m != nil And |m| = 2
// @Modifies m
// @Ensures count = 2
func ClearMapInRangeWrongCount(m map[int]int) (count int) {
	// @Visited done
	// @Invariant 0 <= count <= |done|
	for range m {
		clear(m)
		count++
	}
	return count // want `postcondition may not hold`
}

// ClearMutexMapRefused refuses clear on map[int]sync.Mutex.
//
// @Modifies m
// @Ensures True
func ClearMutexMapRefused(m map[int]sync.Mutex) {
	clear(m) // want `cannot verify ClearMutexMapRefused: clear on a map\[int\]sync\.Mutex`
}

// --- min/max float, string, and parenthesized (min)/(max) tests (D8) ---

// MinMaxParen verifies parenthesized (min) and (max) do not panic.
//
// @Ensures lo <= a And lo <= b And hi >= a And hi >= b
func MinMaxParen(a, b int) (lo, hi int) {
	return (min)(a, b), (max)(a, b)
}

// MinMaxString verifies string min/max produces one of its operands.
//
// @Ensures (lo = a Or lo = b) And (hi = a Or hi = b)
func MinMaxString(a, b string) (lo, hi string) {
	return min(a, b), max(a, b)
}

// MinStringWrongOrder catches assuming lexicographic order on string min.
//
// @Ensures r = a
func MinStringWrongOrder(a, b string) (r string) {
	return min(a, b) // want `postcondition may not hold`
}

// MinFloatSingle verifies single-argument float min compiles and verifies cleanly.
//
// @Ensures True
func MinFloatSingle(x float64) (r float64) {
	return min(x)
}

// MinFloatSingleEqualNaN catches assuming min(x) == x for float (NaN != NaN).
//
// @Ensures r
func MinFloatSingleEqualNaN(x float64) (r bool) {
	return min(x) == x // want `postcondition may not hold`
}

// MinFloatNaNSound catches assuming float min(x, 1.0) == 1.0 or x (NaN soundness).
//
// @Ensures r
func MinFloatNaNSound(x float64) (r bool) {
	m := min(x, 1.0)
	return m == 1.0 || m == x // want `postcondition may not hold`
}

// MinFloatNotFirst catches assuming min(x, 1.0) equals x when x == 2.0 is known (T3-1).
//
// @Ensures r
func MinFloatNotFirst(x float64) (r bool) {
	if x == 2.0 {
		m := min(x, 1.0)
		return m == 2.0 // want `postcondition may not hold`
	}
	return true
}

// MinFloatSecondArgChecked ensures later arguments of float min are still checked for panics.
//
// @Ensures True
func MinFloatSecondArgChecked(x float64, s []float64) (r float64) {
	return min(x, s[0]) // want `index may be out of range`
}
