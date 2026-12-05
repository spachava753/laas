package structarrays

import "sync"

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

// EqCode refuses == on [3]Token (D7).
//
// @Ensures True
func EqCode(a, b [3]Token) (r bool) {
	return a == b // want `comparing values of array type \[3\]structarrays\.Token with == is not supported yet`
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
	assignedArr[0].Kind = 1 // want `assignedArr\[0\]\.Kind is part of the package-level variable assignedArr, which a verified function cannot assign yet`
	return assignedArr[0].Kind
}
