// Package refarrays exercises unrolled arrays of 1..8 references inside
// structs and as values (F42, step 3c).
package refarrays

import (
	"encoding/json"
	"io"
)

// Node is a self-recursive tree node holding [2]*Node (mirrors avltree.Node
// and regexp/syntax.Regexp).
type Node struct {
	Key      int
	Children [2]*Node
}

// clearNodes zeroes every pointer in a slice.
//
// @Modifies xs
// @Ensures Forall i in [0, |xs|) : xs'[i] = nil
func clearNodes(xs []*Node) {
	// @Invariant Forall k in [0, i) : xs[k] = nil
	for i := range xs {
		xs[i] = nil
	}
}

// SetChild writes one child slot at a dynamic index while preserving Key and
// the sibling slot.
//
// @Requires n != nil And 0 <= dir < 2
// @Modifies n.Children
// @Ensures n.Key' = n.Key And n.Children'[dir] = c And n.Children'[1-dir] = n.Children[1-dir]
func SetChild(n *Node, dir int, c *Node) {
	n.Children[dir] = c
}

// ClearChildrenField clears n.Children through a slice under Modifies
// n.Children while preserving n.Key.
//
// @Requires n != nil
// @Modifies n.Children
// @Ensures n.Key' = n.Key And n.Children'[0] = nil And n.Children'[1] = nil
func ClearChildrenField(n *Node) {
	clearNodes(n.Children[:])
}

// ClearChildrenWhole clears n.Children through a slice under Modifies n.
//
// @Requires n != nil
// @Modifies n
// @Ensures n.Key' = n.Key And n.Children'[0] = nil And n.Children'[1] = nil
func ClearChildrenWhole(n *Node) {
	clearNodes(n.Children[:])
}

// BumpChild modifies the child struct pointed to by n.Children[dir] under
// Modifies n.Children[dir], preserving n.Key when n != n.Children[dir].
//
// @Requires n != nil And 0 <= dir < 2 And n.Children[dir] != nil And n.Children[dir] != n
// @Requires n.Children[dir].Key < 1000
// @Modifies n.Children[dir]
// @Ensures n.Children'[dir].Key = n.Children[dir].Key + 1 And n.Key' = n.Key
func BumpChild(n *Node, dir int) {
	n.Children[dir].Key++
}

// ChildrenWithin checks within(n.Children[:], n) and |n.Children|.
//
// @Requires n != nil
// @Ensures within(r, n) And |r| = 2
func ChildrenWithin(n *Node) (r []*Node) {
	// @Assert |n.Children| = 2
	return n.Children[:]
}

// WriteChildViaPtr takes **Node to n.Children[0] and writes through it,
// updating n.Children[0] while keeping n.Children[1] and n.Key untouched.
//
// @Requires n != nil
// @Modifies n.Children
// @Ensures n.Children'[0] = c And n.Children'[1] = n.Children[1] And n.Key' = n.Key
func WriteChildViaPtr(n *Node, c *Node) {
	p := &n.Children[0]
	*p = c
}

// ClearChildrenLoop clears n.Children inside a loop while preserving n.Key.
//
// @Requires n != nil
// @Modifies n.Children
// @Ensures n.Key' = n.Key And n.Children'[0] = nil And n.Children'[1] = nil
func ClearChildrenLoop(n *Node) {
	// @Invariant Forall k in [0, i) : n.Children[k] = nil
	for i := range 2 {
		n.Children[i] = nil
	}
}

// BoxedLocalRefArray slices a local [2]*Node, boxing it into memory.
//
// @Ensures r = nil
func BoxedLocalRefArray(c *Node) (r *Node) {
	a := [2]*Node{c, c}
	clearNodes(a[:])
	return a[0]
}

// BufSet holds [5][]byte between small fields (386-critical: Sizeof([]byte)
// is 12 and Alignof is 4, so offset 4 is not a multiple of 12).
type BufSet struct {
	Pad  byte
	Bufs [5][]byte
	Tail int16
}

// clearBufs zeroes every slice header in xs.
//
// @Modifies xs
// @Ensures Forall i in [0, |xs|) : xs'[i] = nil
func clearBufs(xs [][]byte) {
	// @Invariant Forall k in [0, i) : xs[k] = nil
	for i := range xs {
		xs[i] = nil
	}
}

// SetBuf writes one slice slot at a dynamic index while preserving Pad, Tail,
// and the remaining slots.
//
// @Requires s != nil And 0 <= i < 5
// @Modifies s.Bufs
// @Ensures s.Pad' = s.Pad And s.Tail' = s.Tail And |s.Bufs'[i]| = |b|
func SetBuf(s *BufSet, i int, b []byte) {
	s.Bufs[i] = b
}

// WriteBufElem writes into the backing array of s.Bufs[i] under Modifies
// s.Bufs[i].
//
// @Requires s != nil And 0 <= i < 5 And |s.Bufs[i]| > 0
// @Modifies s.Bufs[i]
// @Ensures s.Bufs'[i][0] = 7 And s.Pad' = s.Pad And s.Tail' = s.Tail
func WriteBufElem(s *BufSet, i int) {
	s.Bufs[i][0] = 7
}

// ClearBufs clears s.Bufs[:] under Modifies s.Bufs while preserving Pad/Tail.
//
// @Requires s != nil
// @Modifies s.Bufs
// @Ensures s.Pad' = s.Pad And s.Tail' = s.Tail And Forall k in [0, 5) : s.Bufs'[k] = nil
func ClearBufs(s *BufSet) {
	clearBufs(s.Bufs[:])
}

// MapTable holds [2]map[string]int.
type MapTable struct {
	Tag int
	M   [2]map[string]int
}

// PutMapEntry writes into t.M[i] under Modifies t.M[i].
//
// @Requires t != nil And 0 <= i < 2 And t.M[i] != nil
// @Modifies t.M[i]
// @Ensures t.M'[i][k] = v And t.Tag' = t.Tag
func PutMapEntry(t *MapTable, i int, k string, v int) {
	t.M[i][k] = v
}

// WriterPool holds [2]io.Writer alongside a Tag.
type WriterPool struct {
	Tag int
	W   [2]io.Writer
}

// WriteFirst writes to p.W[0] under Modifies p.W[0].
//
// @Requires p != nil And p.W[0] != nil
// @Modifies p.W[0]
// @Ensures True
func WriteFirst(p *WriterPool, data []byte) (written int, err error) {
	return p.W[0].Write(data)
}

// WriteBesideNode writes to w under Modifies w while preserving n.Key and
// n.Children (footprint separation beside [2]*Node).
//
// @Requires w != nil And n != nil
// @Modifies w
// @Ensures n.Key' = n.Key And n.Children'[0] = n.Children[0] And n.Children'[1] = n.Children[1]
func WriteBesideNode(w io.Writer, n *Node, data []byte) (written int, err error) {
	return w.Write(data)
}

// ErrHolder holds [2]error.
type ErrHolder struct {
	Errs [2]error
}

// SetFirstErr updates h.Errs[0] under Modifies h.Errs[0], keeping h.Errs[1].
//
// @Requires h != nil
// @Modifies h.Errs[0]
// @Ensures h.Errs'[0] = err And h.Errs'[1] = h.Errs[1]
func SetFirstErr(h *ErrHolder, err error) {
	h.Errs[0] = err
}

// FnHolder holds [2]func(int) int alongside a Tag.
type FnHolder struct {
	Tag int
	Fns [2]func(int) int
}

// SetFirstFn replaces h.Fns[0] under Modifies h.Fns[0] while keeping Tag.
//
// @Requires h != nil And f != nil
// @Modifies h.Fns[0]
// @Ensures h.Fns'[0] != nil And h.Tag' = h.Tag
func SetFirstFn(h *FnHolder, f func(int) int) {
	h.Fns[0] = f
}

// IntPtrHolder holds [2]*int (3-leaf single-value pointers with #arr).
type IntPtrHolder struct {
	Tag int
	P   [2]*int
}

// SetIntPtrElem writes *h.P[i] under Modifies h.P[i] while preserving Tag.
//
// @Requires h != nil And 0 <= i < 2 And h.P[i] != nil And apart(h.P[i], h)
// @Modifies h.P[i]
// @Ensures *h.P'[i] = 99 And h.Tag' = h.Tag
func SetIntPtrElem(h *IntPtrHolder, i int) {
	*h.P[i] = 99
}

// LocalRefArrayOps exercises by-value [3]*Node literals, dynamic reads/writes,
// range, and [2]*Node(xs) slice conversion.
//
// @Requires 0 <= i < 3 And |xs| >= 2
// @Ensures r = c And s = xs[1]
func LocalRefArrayOps(i int, c *Node, xs []*Node) (r, s *Node) {
	a := [3]*Node{0: c, 2: nil}
	a[i] = c
	got := a[i]
	copied := [2]*Node(xs)
	nonNil := 0
	// @Invariant 0 <= nonNil <= k
	for k, elem := range a {
		_ = k
		if elem != nil {
			nonNil++
		}
	}
	_ = nonNil
	return got, copied[1]
}

var defaultNodes = [2]*Node{0: &Node{Key: 1}}

// ReadDefaultNode reads a read-only package-level [2]*Node table.
//
// @Ensures a != nil And b = nil
func ReadDefaultNode() (a, b *Node) {
	return defaultNodes[0], defaultNodes[1]
}

// JSONPtrDst holds an unexported [2]*Node beside an exported int.
type JSONPtrDst struct {
	X int
	p [2]*Node
}

// DecodePreservesUnexportedPtrArr verifies json.Unmarshal preserves an
// unexported [2]*Node field.
//
// @Requires |data| <= 100
// @Ensures r = c
func DecodePreservesUnexportedPtrArr(data []byte, c *Node) (x int, r *Node, err error) {
	d := JSONPtrDst{p: [2]*Node{c, nil}}
	err = json.Unmarshal(data, &d)
	return d.X, d.p[0], err
}

// OOBReflexive checks out-of-bounds formula reflexivity on [2]*Node.
//
// @Requires n != nil
// @Ensures n.Children[5] = n.Children[5]
func OOBReflexive(n *Node) {}
