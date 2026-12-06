package structarrays

import (
	"encoding/json"
	"net/url"
	"sync"
)

// ModifiesAWritesB calls clearPadded(h.B[:]) under Modifies h.A.
//
// @Requires h != nil
// @Modifies h.A
func ModifiesAWritesB(h *PaddedHolder) {
	clearPadded(h.B[:]) // want `clearPadded may modify h\.B\[:\], which ModifiesAWritesB may not modify`
}

// ModifiesOneElemWritesOther writes t.Tokens[1] under Modifies t.Tokens[0].
//
// @Requires t != nil
// @Modifies t.Tokens[0]
func ModifiesOneElemWritesOther(t *Tree) {
	t.Tokens[1].Kind = 5 // want `t\.Tokens\[1\]\.Kind is assigned, which ModifiesOneElemWritesOther may not modify`
}

// SliceModifiesStale claims t.Tokens[1].Kind is preserved across clearTokens.
//
// @Requires t != nil And t.Tokens[1].Kind = 5
// @Modifies t.Tokens
// @Ensures t.Tokens'[1].Kind = 5
func SliceModifiesStale(t *Tree) {
	clearTokens(t.Tokens[:])
} // want `vego: postcondition may not hold: t\.Tokens'\[1\]\.Kind = 5`

// EqCodeWrong compares [3]Token and wrongly claims equality when only element 0 matches.
//
// @Requires a[0].Kind = b[0].Kind And a[0].Val = b[0].Val
// @Ensures r = True
func EqCodeWrong(a, b [3]Token) (r bool) {
	return a == b // want `vego: postcondition may not hold: r = True`
}

// EqFormula refuses = on [3]Token in a formula (D7).
//
// @Ensures a = b // want `in Ensures annotation: a is an array of structarrays\.Token, which a formula cannot compare or use as a whole`
func EqFormula(a, b [3]Token) {}

// TooManyStruct holds 9 structs (above maxUnrolledArray = 8).
type TooManyStruct struct {
	Items [9]Token
}

// RefusedTooMany refuses [9]Token in a struct.
//
// @Requires s != nil
// @Ensures True
func RefusedTooMany(s *TooManyStruct) { // want `arrays of structs are supported up to 8 elements`
}

// ZeroStruct holds an array of zero-sized structs.
type ZeroStruct struct {
	Items [3]struct{}
}

// RefusedZeroElem refuses [3]struct{} in a struct.
//
// @Requires s != nil
// @Ensures True
func RefusedZeroElem(s *ZeroStruct) { // want `whose elements take no bytes`
}

// MutexElem holds a sync.Mutex state (D10).
type MutexElem struct {
	mu sync.Mutex
	n  int
}

// MutexHolder holds [2]MutexElem (D10).
type MutexHolder struct {
	Items [2]MutexElem
}

// RefusedStateful refuses [2]MutexElem in a struct (D10).
//
// @Requires s != nil
// @Ensures True
func RefusedStateful(s *MutexHolder) { // want `whose elements hold a state or own memory`
}

// Bag owns its slice (D10).
//
// @Owns items
type Bag struct {
	items []int
}

// BagHolder holds [2]Bag (D10).
type BagHolder struct {
	Items [2]Bag
}

// RefusedOwnedElem refuses [2]Bag in a struct (D10).
//
// @Requires s != nil
// @Ensures True
func RefusedOwnedElem(s *BagHolder) { // want `whose elements hold a state or own memory`
}

// NestedTree holds [2]Tree where Tree already holds [3]Token.
type NestedTree struct {
	Trees [2]Tree
}

// RefusedNested refuses nested unrolled arrays of structs.
//
// @Requires s != nil
// @Ensures True
func RefusedNested(s *NestedTree) { // want `whose elements hold another unrolled array`
}

// RefusedIntoAny refuses converting [3]Token to an interface value (D14).
//
// @Ensures True
func RefusedIntoAny(a [3]Token) (r any) {
	return a // want `an interface value or an error cannot hold an array yet`
}

// RefusedSliceElem refuses indexing a slice of [3]Token (D14).
//
// @Requires |xs| > 0
// @Ensures True
func RefusedSliceElem(xs [][3]Token) (r int) {
	return xs[0][0].Kind // want `indexing a \[\]\[3\]structarrays\.Token is not supported`
}

var assignedArr [3]Token

// RefusedAssignedGlobal refuses reading a mutated package-level [3]Token (D14).
//
// @Ensures True
func RefusedAssignedGlobal() (r int) {
	assignedArr[0].Kind = 1 // want `assignedArr\[0\]\.Kind is assigned, which RefusedAssignedGlobal may not modify; list it in a // @Modifies clause`
	return assignedArr[0].Kind
}

// RangeOneBad claims [1]One{{X: 10}} iterates 10 times (F26 regression).
//
// @Ensures n = 10
func RangeOneBad() (n int) {
	a := [1]One{{X: 10}}
	// @Invariant n = i
	for i := range a {
		n++
		_ = i
	}
	return n // want `vego: postcondition may not hold: n = 10`
}

// OneFormulaInt refuses comparing [1]One with an int in a formula (F26).
//
// @Requires a = 10 // want `in Requires annotation: a is an array of structarrays\.One, which a formula cannot compare or use as a whole`
// @Ensures a[0].X = 10
func OneFormulaInt(a [1]One) {}

// OneBlankFormulaEq refuses comparing [1]OneBlank whole in a formula (F26).
//
// @Requires a = b // want `in Requires annotation: a is an array of structarrays\.OneBlank, which a formula cannot compare or use as a whole`
// @Ensures a[0].X = b[0].X
func OneBlankFormulaEq(a, b [1]OneBlank) {}

// OOBNotLast checks that out-of-bounds formula reads are left uninterpreted
// and do not collapse to the last element (O1).
//
// @Requires p != nil
// @Ensures p.Items[5].A = p.Items[2].A
func OOBNotLast(p *PairHolder) {} // want `vego: postcondition may not hold: p\.Items\[5\]\.A = p\.Items\[2\]\.A`

// OOBSymbolicNotLast checks the same for a symbolic out-of-bounds index (O1).
//
// @Requires p != nil And i = 5
// @Ensures p.Items[i].A = p.Items[2].A
func OOBSymbolicNotLast(p *PairHolder, i int) {} // want `vego: postcondition may not hold: p\.Items\[i\]\.A = p\.Items\[2\]\.A`

// JSONSliceDst holds an unexported [2]Event whose elements contain a slice (F28).
type JSONSliceDst struct {
	X int
	a [2]Event
}

// RefusedJSONUnexportedSlice refuses decoding into a struct whose unexported
// [N]S field holds a slice (F28).
//
// @Requires |data| <= 100
// @Ensures True
func RefusedJSONUnexportedSlice(data []byte) (err error) {
	var d JSONSliceDst
	return json.Unmarshal(data, &d) // want `its field a\[0\]\.Data is a slice that Unmarshal leaves as it was`
}

// JSONFloatArrDst holds an unexported [2]float64 field (F28).
type JSONFloatArrDst struct {
	X int
	f [2]float64
}

// RefusedJSONUnexportedFloatArr refuses decoding into a struct whose
// unexported field is an array of floats (F28).
//
// @Requires |data| <= 100
// @Ensures True
func RefusedJSONUnexportedFloatArr(data []byte) (err error) {
	var d JSONFloatArrDst
	return json.Unmarshal(data, &d) // want `its field f is an array of floats that Unmarshal leaves as it was`
}

// JSONOtherPkgDst holds an unexported [2]url.Userinfo whose fields are
// unexported in another package (F28).
type JSONOtherPkgDst struct {
	X int
	u [2]url.Userinfo
}

// RefusedJSONOtherPkgElem refuses decoding into a struct whose unexported
// [N]S field contains an unexported field of another package (F28).
//
// @Requires |data| <= 100
// @Ensures True
func RefusedJSONOtherPkgElem(data []byte) (err error) {
	var d JSONOtherPkgDst
	return json.Unmarshal(data, &d) // want `its field u\[0\]\.username of package net/url keeps its value, which a formula here cannot name`
}
