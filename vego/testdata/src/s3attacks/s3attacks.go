// Package s3attacks holds adversarial soundness probes for Step 3 (kind-2 and
// kind-3 package-level arrays, padded struct fields, slice aliasing, closed
// address checks on non-struct kind-3 globals, value-receiver methods on
// kind-2 globals, and unreliable code-holding array initialisers).
// Every false postcondition here is demonstrated false at runtime in run_test.go.
package s3attacks

import "io"

type Item struct {
	X int
	Y int
}

// @Ensures r = it.X
func (it Item) GetX() (r int) { return it.X }

type Node struct {
	Val int
}

type Padded struct {
	Pad byte
	A   [4]uint32
}

// @Ensures r = p.Pad
func (p Padded) GetPad() (r byte) { return p.Pad }

// --- Attack 1: ROADMAP:680 slice aliasing (both directions, plain/struct/ref/field) ---

var slicedArr [4]int

// @Modifies slicedArr
// @Ensures slicedArr'[0] = 99
func bumpArr() {
	slicedArr[0] = 99
}

// @Requires |s| > 0
// @Modifies s
// @Ensures s'[0] = 77
func bumpSlice(s []int) {
	s[0] = 77
}

// @Modifies slicedArr
// @Ensures r
func SliceAliasWriteA() (r bool) {
	slicedArr[0] = 1
	s := slicedArr[:]
	before := s[0]
	bumpArr()
	return s[0] == before // want `postcondition may not hold: r`
}

// @Modifies slicedArr
// @Ensures r
func SliceAliasWriteS() (r bool) {
	slicedArr[0] = 1
	s := slicedArr[:]
	before := slicedArr[0]
	bumpSlice(s)
	return slicedArr[0] == before // want `postcondition may not hold: r`
}

var slicedItems [2]Item

// @Modifies slicedItems
// @Ensures slicedItems'[0].X = 99
func bumpItems() {
	slicedItems[0].X = 99
}

// @Requires |s| > 0
// @Modifies s
// @Ensures s'[0].X = 77
func bumpItemSlice(s []Item) {
	s[0].X = 77
}

// @Modifies slicedItems
// @Ensures r
func StructArrayAliasWriteA() (r bool) {
	slicedItems[0].X = 1
	s := slicedItems[:]
	before := s[0].X
	bumpItems()
	return s[0].X == before // want `postcondition may not hold: r`
}

// @Modifies slicedItems
// @Ensures r
func StructArrayAliasWriteS() (r bool) {
	slicedItems[0].X = 1
	s := slicedItems[:]
	before := slicedItems[0].X
	bumpItemSlice(s)
	return slicedItems[0].X == before // want `postcondition may not hold: r`
}

var slicedRefs [2]*Node

// @Modifies slicedRefs
// @Ensures slicedRefs'[0] = p
func setRef0(p *Node) {
	slicedRefs[0] = p
}

// @Requires |s| > 0
// @Modifies s
// @Ensures s'[0] = p
func setRefSlice0(s []*Node, p *Node) {
	s[0] = p
}

// @Requires p != nil
// @Modifies slicedRefs
// @Ensures r
func RefArrayAliasWriteA(p *Node) (r bool) {
	slicedRefs[0] = nil
	s := slicedRefs[:]
	setRef0(p)
	return s[0] == nil // want `postcondition may not hold: r`
}

// @Requires p != nil
// @Modifies slicedRefs
// @Ensures r
func RefArrayAliasWriteS(p *Node) (r bool) {
	slicedRefs[0] = nil
	s := slicedRefs[:]
	setRefSlice0(s, p)
	return slicedRefs[0] == nil // want `postcondition may not hold: r`
}

var slicedPad Padded

// @Requires |s| > 0
// @Modifies s
// @Ensures s'[0] = 55
func bumpU32Slice(s []uint32) {
	s[0] = 55
}

// @Modifies slicedPad
// @Ensures r
func PaddedFieldAliasWriteS() (r bool) {
	slicedPad.A[0] = 1
	s := slicedPad.A[:]
	before := slicedPad.A[0]
	bumpU32Slice(s)
	return slicedPad.A[0] == before // want `postcondition may not hold: r`
}

// --- Attack 2 & 3: F11.1 padded/blank-padded struct and F11.2 compound assign on kind-2 ---

type BlankPad struct {
	_ byte
	A [4]uint32
}

var blankPad BlankPad

// @Modifies blankPad
// @Ensures blankPad'.A[0] = 99
func bumpBlankPad() {
	blankPad.A[0] = 99
}

// @Modifies blankPad
// @Ensures r
func BlankPadAliasWrong() (r bool) {
	blankPad.A[0] = 1
	before := blankPad.A[0]
	bumpBlankPad()
	return blankPad.A[0] == before // want `postcondition may not hold: r`
}

var kind2Pad Padded

// @Ensures True
func PaddedUnlistedWrite() {
	kind2Pad.A[0] = 1 // want `kind2Pad\.A\[0\] is assigned, which PaddedUnlistedWrite may not modify`
}

// @Modifies kind2Pad.A
// @Ensures r = 1
func PaddedCompoundWrong() (r uint32) {
	kind2Pad.A[0] = 1
	kind2Pad.A[0] += 1
	return kind2Pad.A[0] // want `postcondition may not hold: r = 1`
}

var kind2Crc [4]uint32

// @Modifies kind2Crc
// @Ensures r = 10
func Kind2CompoundWrong() (r uint32) {
	kind2Crc[0] = 10
	kind2Crc[0] += 5
	return kind2Crc[0] // want `postcondition may not hold: r = 10`
}

// --- Attack 4: F12.2 &a[i] / a[:] / &s.a[i] footprint escape ---

// @Requires w != nil And p != nil
// @Modifies w
// @Ensures r
func keepInt(w io.Writer, p *int) (r bool) {
	before := *p
	w.Write([]byte("x"))
	return *p == before
}

// @Requires w != nil And |s| > 0
// @Modifies w
// @Ensures r
func keepSlice(w io.Writer, s []int) (r bool) {
	before := s[0]
	w.Write([]byte("x"))
	return s[0] == before
}

// @Requires w != nil
// @Modifies w
// @Ensures r
func EscapeSlice(w io.Writer) (r bool) {
	return keepSlice(w, slicedArr[:]) // want `the footprint of what is passed to keepSlice as w may hold memory that what is passed as slicedArr\[:\] reaches`
}

// @Requires w != nil
// @Modifies w
// @Ensures r
func EscapeElemAddr(w io.Writer) (r bool) {
	return keepInt(w, &slicedArr[0]) // want `the footprint of what is passed to keepInt as w may hold memory that what is passed as &slicedArr\[0\] reaches`
}

// --- Attack 6: calls.go:1327 value-receiver method on kind-2 assigned struct & array ---

var kind2Struct Padded

// @Modifies kind2Struct
// @Ensures r = 0
func Kind2StructValueMethodWrong() (r int) {
	kind2Struct.Pad = 1
	a := int(kind2Struct.GetPad())
	kind2Struct.Pad = 2
	b := int(kind2Struct.GetPad())
	return a - b // want `postcondition may not hold: r = 0`
}

var kind2Items [2]Item

// @Modifies kind2Items
// @Ensures r = 0
func Kind2ArrValueMethodWrong() (r int) {
	kind2Items[0].X = 1
	a := kind2Items[0].GetX()
	kind2Items[0].X = 2
	b := kind2Items[0].GetX()
	return a - b // want `postcondition may not hold: r = 0`
}

// --- Attack 7: boxedglobals.go:523 closedWhy on non-struct kind-3 variables ---

var openArr [4]int

func leakOpenArr() []int { return openArr[:] }

// @Requires w != nil
// @Modifies w
// @Ensures r
func OpenArrayNotClosed(w io.Writer) (r bool) {
	before := openArr[0]
	w.Write([]byte("x"))
	return openArr[0] == before // want `postcondition may not hold: r`
}

var openInt int

func leakOpenInt() *int { return &openInt }

// @Requires w != nil
// @Modifies w
// @Ensures r
func OpenIntNotClosed(w io.Writer) (r bool) {
	before := openInt
	w.Write([]byte("x"))
	return openInt == before // want `postcondition may not hold: r`
}

// @Invariant invArr[0] >= 0 // want `the invariant of invArr cannot be relied on:.*only a struct variable can have a closed address`
var invArr [4]int

func leakInvArr() []int { return invArr[:] }

// --- Attack 8: F12.4 parameterPath advice on unlisted write to kind-3 array ---

// @Ensures True
func UnlistedBoxedArrayWrite() {
	slicedArr[0] = 1 // want `slicedArr\[0\] is assigned, which UnlistedBoxedArrayWrite may not modify; list it in a // @Modifies clause, as slicedArr`
}

// --- Attack 9: F7 unreliable code-holding array initialiser ---

// @Ensures r > 0
type Pos func() (r int)

// @Ensures r = 1
func posOne() (r int) { return 1 }

var badFns = [2]Pos{func() int { return -1 }, posOne}

// @Modifies badFns
// @Ensures r > 0
func BadCodeArray() (r int) {
	badFns[1] = posOne
	f := badFns[0] // want `cannot verify BadCodeArray: badFns cannot be relied on:`
	if f == nil {
		return 1
	}
	return f()
}

// --- Attack 10: kind-2 unrolled array unlisted write & Modifies element error ---

// @Requires 0 <= i < 2
// @Ensures True
func UnlistedUnrolledWrite(i int) {
	kind2Items[i].X = 1 // want `kind2Items\[i\]\.X is assigned, which UnlistedUnrolledWrite may not modify`
}

// @Modifies kind2Items[0] // want `kind2Items\[0\] is an element of an array; Modifies names the array, kind2Items`
// @Ensures True
func ModifiesKind2StructElem() {
	kind2Items[0].X = 1
}

// --- Attack 11 (F20): loop calling callback reaching fixed io.Closer & io.Writer globals ---

type nopReader struct{}

// @Requires r != nil
// @Ensures n = 0 And err = nil
func (r *nopReader) Read(p []byte) (n int, err error) {
	return 0, nil
}

var FixedCloser io.Closer = io.NopCloser(&nopReader{})

type F20Tag struct{}

func CloseGlobal(F20Tag) {
	_ = FixedCloser.Close()
}

type MutBox struct {
	N int
}

// @Requires m != nil
// @Modifies m
// @Ensures m'.N = 1 And err = nil And n = |p|
func (m *MutBox) Write(p []byte) (n int, err error) {
	m.N = 1
	return len(p), nil
}

var FixedMutBox = &MutBox{}
var FixedWriter io.Writer = FixedMutBox

func TouchWriter(F20Tag) {
	_, _ = FixedWriter.Write([]byte("a"))
}

// @Ensures True
type F20Hook func(F20Tag)

// @Requires cb != nil And c != nil And ~closed(c)
// @Modifies c, FixedCloser, FixedWriter
// @Ensures ~closed(c')
func LoopReachesFixedCloserState(cb F20Hook, c io.Closer) {
	// @Invariant 0 <= i <= 1
	// @Variant 1 - i
	for i := 0; i < 1; i++ {
		cb(F20Tag{})
	}
} // want `postcondition may not hold: ~closed\(c'\)`

// @Requires cb != nil
// @Modifies FixedCloser, FixedWriter, FixedMutBox
// @Ensures r
func LoopReachesFixedWriterBox(cb F20Hook) (r bool) {
	FixedMutBox.N = 0
	before := FixedMutBox.N
	// @Invariant 0 <= i <= 1
	// @Variant 1 - i
	for i := 0; i < 1; i++ {
		cb(F20Tag{})
	}
	return FixedMutBox.N == before // want `postcondition may not hold: r`
}
