// Package s3ok tests ordinary verified uses of package-level arrays (kind 2
// assigned and kind 3 boxed/sliced, plain, struct, reference, code-holding,
// padded struct fields, and zero-sized arrays), two of each in both orders.
package s3ok

import "io"

// Item is a small stateless struct for unrolled arrays.
type Item struct {
	X int
	Y int
}

// @Requires -1000 <= it.X <= 1000 And -1000 <= it.Y <= 1000
// @Ensures r = it.X + it.Y
func (it Item) Sum() (r int) {
	return it.X + it.Y
}

// Node is a struct pointed to from unrolled reference arrays.
type Node struct {
	Val int
}

// Pos is a contracted function type returning a positive integer.
//
// @Ensures r > 0
type Pos func() (r int)

// @Ensures r = 1
func posOne() (r int) { return 1 }

// @Ensures r = 2
func posTwo() (r int) { return 2 }

// Padded places a leading byte before arrays so byte offsets are non-zero
// (testing F11.1 normalization of globalCells and F12 byte-offset alignment).
type Padded struct {
	Pad byte
	A   [4]uint32
	U   [2]Item
	R   [2]*Node
}

// @Ensures r = p.Pad
func (p Padded) GetPad() (r byte) {
	return p.Pad
}

// Counter is a named integer with a pointer-receiver method.
type Counter int

// @Requires c != nil And *c < 1000
// @Modifies c
// @Ensures *c' = *c + 1
func (c *Counter) Inc() {
	*c++
}

// --- Kind-2 assigned plain arrays (two of them, tested in both orders) ---

var (
	crc1 [4]uint32
	crc2 [4]uint32
)

// @Requires 0 <= i < 4 And v < 100
// @Modifies crc1
// @Ensures crc1'[i] = v + 1 And crc2'[0] = crc2[0]
func Kind2Plain1(i int, v uint32) {
	crc1[i] = v
	crc1[i] += 1
}

// @Requires 0 <= i < 4 And v < 100
// @Modifies crc2
// @Ensures crc2'[i] = v + 1 And crc1'[0] = crc1[0]
func Kind2Plain2(i int, v uint32) {
	crc2[i] = v
	crc2[i] += 1
}

// @Modifies crc1
// @Ensures crc1'[0] = 10 And crc1'[3] = 40
func Kind2Whole() {
	crc1 = [4]uint32{10, 20, 30, 40}
}

// @Modifies crc1
// @Ensures Forall k in [0, 4): crc1'[k] = 7
func Kind2Loop() {
	// @Invariant 0 <= i <= 4
	// @Invariant Forall k in [0, i): crc1[k] = 7
	// @Variant 4 - i
	for i := 0; i < 4; i++ {
		crc1[i] = 7
	}
}

// --- Kind-2 assigned padded structs holding arrays (two of them, both orders) ---

var (
	ps1 Padded
	ps2 Padded
)

// @Requires 0 <= i < 4 And v < 100
// @Modifies ps1.A
// @Ensures ps1'.A[i] = v + 2 And ps1'.Pad = ps1.Pad And ps2'.A[0] = ps2.A[0]
func Kind2Padded1(i int, v uint32) {
	ps1.A[i] = v
	ps1.A[i] += 2
}

// @Requires 0 <= i < 4 And v < 100
// @Modifies ps2.A
// @Ensures ps2'.A[i] = v + 2 And ps2'.Pad = ps2.Pad And ps1'.A[0] = ps1.A[0]
func Kind2Padded2(i int, v uint32) {
	ps2.A[i] = v
	ps2.A[i] += 2
}

// @Requires 0 <= i < 2 And x >= 0 And x < 100 And y >= 0 And y < 100
// @Modifies ps1.U
// @Ensures r = x + y + 1 And ps1'.Pad = ps1.Pad
func Kind2PaddedUnrolled(i, x, y int) (r int) {
	ps1.U[i].X = x
	ps1.U[i].Y = y
	ps1.U[i].X += 1
	return ps1.U[i].Sum()
}

// @Modifies ps1.R[0]
// @Ensures ps1.R[0] != nil -> ps1'.R[0].Val = v
func Kind2PaddedRef(v int) {
	if ps1.R[0] == nil {
		return
	}
	ps1.R[0].Val = v
}

// @Modifies ps1
// @Ensures r = 5
func Kind2StructMethod() (r byte) {
	ps1.Pad = 5
	return ps1.GetPad()
}

// BlankPad puts an unnamed blank padding field before an array so the first
// modelled cell has a non-zero byte offset (guards F11.1 globalCells
// normalization against lo != 0 double-shifting).
type BlankPad struct {
	_ byte
	A [4]uint32
}

var blankPad BlankPad

// @Requires 0 <= i < 4 And v < 100
// @Modifies blankPad
// @Ensures blankPad'.A[i] = v + 1
func Kind2BlankPad(i int, v uint32) {
	blankPad.A[i] = v
	blankPad.A[i] += 1
}

// --- Kind-2 assigned unrolled struct, slice, and code-holding arrays ---

var (
	items1 [2]Item
	items2 [2]Item
)

// @Requires 0 <= i < 2 And x >= 0 And x < 100
// @Modifies items1
// @Ensures r = x + 4 And items2'[0].X = items2[0].X
func Kind2Items1(i, x int) (r int) {
	items1[i].X = x
	items1[i].Y = 3
	items1[i].Y += 1
	return items1[i].Sum()
}

// @Requires 0 <= i < 2 And x >= 0 And x < 100
// @Modifies items2
// @Ensures r = x + 4 And items1'[0].X = items1[0].X
func Kind2Items2(i, x int) (r int) {
	items2[i].X = x
	items2[i].Y = 3
	items2[i].Y += 1
	return items2[i].Sum()
}

var (
	slices1 [2][]int
	slices2 [2][]int
)

// @Requires 0 <= i < 2
// @Modifies slices1
// @Ensures |slices1'[i]| = |s|
func Kind2SetSlice1(i int, s []int) {
	slices1[i] = s
}

// @Requires 0 <= i < 2
// @Modifies slices1[i]
// @Ensures |slices1[i]| > 0 -> slices1'[i][0] = v
func Kind2WriteSliceElem(i, v int) {
	if len(slices1[i]) == 0 {
		return
	}
	slices1[i][0] = v
}

var (
	fns1 = [2]Pos{posOne, posTwo}
	fns2 = [2]Pos{posTwo, posOne}
)

// @Requires 0 <= i < 2
// @Modifies fns1
// @Ensures r > 0
func Kind2CodeArray(i int) (r int) {
	fns1[0] = posTwo
	f := fns1[i]
	if f == nil {
		return 1
	}
	return f()
}

// @Requires 0 <= i < 2
// @Modifies fns2
// @Ensures r > 0
func Kind2CodeArray2(i int) (r int) {
	fns2[1] = posOne
	f := fns2[i]
	if f == nil {
		return 1
	}
	return f()
}

var writers1 [2]io.Writer

// @Requires 0 <= i < 2
// @Modifies writers1
// @Ensures True
func Kind2SetWriter(i int, w io.Writer) {
	writers1[i] = w
}

// @Modifies writers1[0]
// @Ensures True
func Kind2CallWriter() {
	if writers1[0] == nil {
		return
	}
	writers1[0].Write([]byte("ok"))
}

// --- Kind-3 boxed/sliced arrays (plain, struct, ref, code, padded, zero-sized) ---

var (
	buf1 [4]int
	buf2 [4]int
)

// @Requires |s| > 0
// @Modifies s
// @Ensures s'[0] = v
func setFirst(s []int, v int) {
	s[0] = v
}

// @Requires p != nil And *p < 1000
// @Modifies p
// @Ensures *p' = *p + 1
func incPtr(p *int) {
	*p++
}

// @Requires 0 <= i < 4 And v >= 0 And v < 100
// @Modifies buf1
// @Ensures r = v + 2 And buf1'[i] = v + 2 And buf2'[0] = buf2[0]
func Kind3Plain1(i, v int) (r int) {
	s := buf1[:]
	s[i] = v
	buf1[i] += 1
	incPtr(&buf1[i])
	return buf1[i]
}

// @Requires 0 <= i < 4 And v >= 0 And v < 100
// @Modifies buf2
// @Ensures r = v + 2 And buf2'[i] = v + 2 And buf1'[0] = buf1[0]
func Kind3Plain2(i, v int) (r int) {
	s := buf2[:]
	s[i] = v
	buf2[i] += 1
	incPtr(&buf2[i])
	return buf2[i]
}

// @Modifies buf1
// @Ensures buf1'[0] = v And buf1'[1] = w
func Kind3Subslice(v, w int) {
	setFirst(buf1[:], v)
	setFirst(buf1[1:3], w)
}

// @Modifies buf1
// @Ensures Forall k in [0, 4): buf1'[k] = 3
func Kind3Loop() {
	// @Invariant 0 <= i <= 4
	// @Invariant Forall k in [0, i): buf1[k] = 3
	// @Variant 4 - i
	for i := 0; i < 4; i++ {
		buf1[i] = 3
	}
}

var ctrs [4]Counter

// @Requires 0 <= i < 4
// @Modifies ctrs
// @Ensures ctrs[i] < 1000 -> ctrs'[i] = ctrs[i] + 1
func Kind3ElemPtrMethod(i int) {
	if ctrs[i] >= 1000 {
		return
	}
	ctrs[i].Inc()
}

var (
	bpad1 Padded
	bpad2 Padded
)

// @Requires 0 <= i < 4 And v < 100
// @Modifies bpad1.A
// @Ensures bpad1'.A[i] = v + 1 And bpad1'.Pad = bpad1.Pad And bpad2'.A[0] = bpad2.A[0]
func Kind3Padded1(i int, v uint32) {
	s := bpad1.A[:]
	s[i] = v
	p := &bpad1.A[i]
	*p += 1
}

// @Requires 0 <= i < 4 And v < 100
// @Modifies bpad2.A
// @Ensures bpad2'.A[i] = v + 1 And bpad2'.Pad = bpad2.Pad And bpad1'.A[0] = bpad1.A[0]
func Kind3Padded2(i int, v uint32) {
	s := bpad2.A[:]
	s[i] = v
	p := &bpad2.A[i]
	*p += 1
}

var (
	bu1 [2]Item
	bu2 [2]Item
)

// @Requires 0 <= i < 2 And x >= 0 And x < 100
// @Modifies bu1
// @Ensures bu1'[i].X = x + 1 And bu2'[0].X = bu2[0].X
func Kind3UnrolledStruct1(i, x int) {
	s := bu1[:]
	s[i].X = x
	incPtr(&bu1[i].X)
}

// @Requires 0 <= i < 2 And x >= 0 And x < 100
// @Modifies bu2
// @Ensures bu2'[i].X = x + 1 And bu1'[0].X = bu1[0].X
func Kind3UnrolledStruct2(i, x int) {
	s := bu2[:]
	s[i].X = x
	incPtr(&bu2[i].X)
}

var (
	br1 [2]*Node
	br2 [2]*Node
)

// @Requires 0 <= i < 2
// @Modifies br1
// @Ensures br1'[i] = p And br2'[0] = br2[0]
func Kind3UnrolledRef1(i int, p *Node) {
	s := br1[:]
	s[i] = p
}

// @Requires 0 <= i < 2
// @Modifies br2
// @Ensures br2'[i] = p And br1'[0] = br1[0]
func Kind3UnrolledRef2(i int, p *Node) {
	s := br2[:]
	s[i] = p
}

var bfns = [2]Pos{posOne, posTwo}

// @Requires 0 <= i < 2
// @Modifies bfns
// @Ensures r > 0
func Kind3CodeArray(i int) (r int) {
	s := bfns[:]
	s[0] = posTwo
	f := bfns[i]
	if f == nil {
		return 1
	}
	return f()
}

var (
	zero1 [0]byte
	zero2 [0]byte
)

// @Ensures n = 0 And nonNil
func Kind3ZeroSized() (n int, nonNil bool) {
	s1 := zero1[:]
	s2 := zero2[:]
	return len(s1) + len(s2), s1 != nil && s2 != nil
}

// --- F20: loop calling callback that may reach a fixed io.Closer global ---

type nopReader struct{}

// @Requires r != nil
// @Ensures n = 0 And err = nil
func (r *nopReader) Read(p []byte) (n int, err error) {
	return 0, nil
}

var fixedCloser io.Closer = io.NopCloser(&nopReader{})

type F20Tag struct{}

func CloseFixedCloser(F20Tag) {
	_ = fixedCloser.Close()
}

// @Ensures True
type F20Hook func(F20Tag)

// @Requires cb != nil
// @Modifies fixedCloser
// @Ensures n = 2
func LoopReachesFixedCloser(cb F20Hook) (n int) {
	// @Invariant 0 <= n <= 2
	// @Variant 2 - n
	for n < 2 {
		cb(F20Tag{})
		n++
	}
	return n
}
