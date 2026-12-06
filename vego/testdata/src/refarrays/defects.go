package refarrays

import "encoding/json"

// ModifiesChildWritesSlot writes the slot n.Children[0] under Modifies
// n.Children[0] (which covers *n.Children[0], not the slot itself).
//
// @Requires n != nil
// @Modifies n.Children[0]
func ModifiesChildWritesSlot(n *Node, c *Node) {
	n.Children[0] = c // want `n\.Children\[0\] is assigned, which ModifiesChildWritesSlot may not modify`
}

// ModifiesErr0WritesErr1 writes h.Errs[1] under Modifies h.Errs[0].
//
// @Requires h != nil
// @Modifies h.Errs[0]
func ModifiesErr0WritesErr1(h *ErrHolder, err error) {
	h.Errs[1] = err // want `h\.Errs\[1\] is assigned, which ModifiesErr0WritesErr1 may not modify`
}

// SliceModifiesStale claims n.Children[1] is preserved across clearNodes.
//
// @Requires n != nil And n.Children[1] != nil
// @Modifies n.Children
// @Ensures n.Children'[1] != nil
func SliceModifiesStale(n *Node) {
	clearNodes(n.Children[:])
} // want `vego: postcondition may not hold: n\.Children'\[1\] != nil`

// EqCodeWrong compares [2]*Node and wrongly claims equality when only element 0 matches.
//
// @Requires a[0] = b[0]
// @Ensures r = True
func EqCodeWrong(a, b [2]*Node) (r bool) {
	return a == b // want `vego: postcondition may not hold: r = True`
}

// EqFormula refuses = on [2]*Node in a formula (D7).
//
// @Ensures a = b // want `in Ensures annotation: a is an array of \*refarrays\.Node, which a formula cannot compare or use as a whole`
func EqFormula(a, b [2]*Node) {}

// OOBNotLast checks OOB formula reads do not collapse to element N-1 (O1).
//
// @Requires n != nil
// @Ensures n.Children[5] = n.Children[1]
func OOBNotLast(n *Node) {} // want `vego: postcondition may not hold: n\.Children\[5\] = n\.Children\[1\]`

// TooManyRefs holds [9]*Node (above maxUnrolledArray = 8).
type TooManyRefs struct {
	Items [9]*Node
}

// RefusedTooManyRefs refuses [9]*Node in a struct.
//
// @Requires s != nil
// @Ensures True
func RefusedTooManyRefs(s *TooManyRefs) { // want `arrays of references are supported up to 8 elements`
}

// TooManySlices holds [9][]byte (above maxUnrolledArray = 8).
type TooManySlices struct {
	Bufs [9][]byte
}

// RefusedTooManySlices refuses [9][]byte in a struct.
//
// @Requires s != nil
// @Ensures True
func RefusedTooManySlices(s *TooManySlices) { // want `arrays of references are supported up to 8 elements`
}

// ArrPtrArray holds [2]*[4]int (excluded by design).
type ArrPtrArray struct {
	P [2]*[4]int
}

// RefusedArrPtrArray refuses [2]*[4]int in a struct.
//
// @Requires s != nil
// @Ensures True
func RefusedArrPtrArray(s *ArrPtrArray) { // want `holds an array of \*\[4\]int in field P`
}

// BadRecNode has both a valid [2]*BadRecNode and an invalid [20]*int (D12).
type BadRecNode struct {
	Good [2]*BadRecNode
	Big  [20]*int
}

// RefusedBadRec refuses *BadRecNode (cycle-safe holdsArray must return true).
//
// @Requires n != nil
// @Ensures True
func RefusedBadRec(n *BadRecNode) { // want `BadRecNode holds an array`
}

// NestedRefArr holds [2][2]*Node (nested unrolled array).
type NestedRefArr struct {
	Grid [2][2]*Node
}

// RefusedNestedRef refuses [2][2]*Node.
//
// @Requires s != nil
// @Ensures True
func RefusedNestedRef(s *NestedRefArr) { // want `holds an array of \[2\]\*refarrays\.Node in field Grid`
}

// StructWithRefArr holds [2]*Node, so [2]StructWithRefArr is nested unrolled.
type StructWithRefArr struct {
	Kids [2]*Node
}

// NestedStructWithRefArr holds [2]StructWithRefArr.
type NestedStructWithRefArr struct {
	Items [2]StructWithRefArr
}

// RefusedNestedStructRef refuses [2]StructWithRefArr.
//
// @Requires s != nil
// @Ensures True
func RefusedNestedStructRef(s *NestedStructWithRefArr) { // want `whose elements hold another unrolled array`
}

// OwnsRefArr tries to declare ownership on a [2]*Node field.
//
// @Owns kids // want `kids cannot be owned: it holds a \[2\]\*Node`
type OwnsRefArr struct {
	kids [2]*Node
}

// RefusedIntoAny refuses converting [2]*Node to any (D14).
//
// @Ensures True
func RefusedIntoAny(a [2]*Node) (r any) {
	return a // want `an interface value or an error cannot hold an array yet`
}

// RefusedSliceElem refuses indexing [][2]*Node (D14).
//
// @Requires |xs| > 0
// @Ensures True
func RefusedSliceElem(xs [][2]*Node) (r *Node) {
	return xs[0][0] // want `indexing a \[\]\[2\]\*refarrays\.Node is not supported`
}

var assignedNodes [2]*Node

// RefusedAssignedGlobal refuses assigning a package-level [2]*Node (D14).
//
// @Ensures True
func RefusedAssignedGlobal(c *Node) (r *Node) {
	assignedNodes[0] = c // want `assignedNodes\[0\] is assigned, which RefusedAssignedGlobal may not modify; list it in a // @Modifies clause`
	return assignedNodes[0]
}

// JSONSliceArrDst holds an unexported [2][]byte field.
type JSONSliceArrDst struct {
	X int
	b [2][]byte
}

// RefusedJSONUnexportedSliceArr refuses json.Unmarshal with unexported [2][]byte.
//
// @Requires |data| <= 100
// @Ensures True
func RefusedJSONUnexportedSliceArr(data []byte) (err error) {
	var d JSONSliceArrDst
	return json.Unmarshal(data, &d) // want `its field b\[0\] is a slice that Unmarshal leaves as it was`
}

// JSONFuncArrDst holds an unexported [2]func() field.
type JSONFuncArrDst struct {
	X int
	f [2]func()
}

// RefusedJSONUnexportedFuncArr refuses json.Unmarshal with unexported [2]func().
//
// @Requires |data| <= 100
// @Ensures True
func RefusedJSONUnexportedFuncArr(data []byte) (err error) {
	var d JSONFuncArrDst
	return json.Unmarshal(data, &d) // want `its field f\[0\] is a function value that Unmarshal leaves as it was`
}
