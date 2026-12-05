package arrayptrs

// LenInFormula claims that the length of a nil pointer to an array is 0,
// which Go gives as 4 (not the slice's 0).
//
// @Ensures True
func LenInFormula() {
	var p *[4]int
	// @Assert |p| = 0 // want `vego: assertion may not hold: \|p\| = 0`
	_ = p
}

// TwoParamsMayAlias writes a[0] and claims b[0] kept without apart(a, b).
//
// @Requires a != nil And b != nil
// @Modifies a
// @Ensures b'[0] = b[0]
func TwoParamsMayAlias(a, b *[4]int) {
	a[0] = 1
} // want `vego: postcondition may not hold: b'\[0\] = b\[0\]`

// NilRecvValueMethod calls a value-receiver method on a possibly-nil *Header.
//
// @Ensures True
func NilRecvValueMethod(p *Header) (r byte) {
	return p.Get(0) // want `vego: pointer may be nil`
}

// ModifiesOneElemWritesOther writes p[1] under Modifies p[0].
//
// @Requires p != nil
// @Modifies p[0]
func ModifiesOneElemWritesOther(p *[4]int) {
	p[1] = 2 // want `p\[1\] is assigned, which ModifiesOneElemWritesOther may not modify`
}

// PassOwnedSliceAsArrPtr passes a slice-to-array-pointer conversion of
// s.items beside s (E/R6).
//
// @Requires s != nil And |s.items| >= 2
// @Modifies s
// @Ensures True
func PassOwnedSliceAsArrPtr(s *Stack) {
	s.WriteApart((*[2]int)(s.items)) // want `is memory that s owns, and WriteApart is handed what reaches a Stack`
}

// PassOwnedStructArrPtr passes &bx.blk.Word beside bx (E/R6).
//
// @Requires bx != nil And bx.blk != nil
// @Modifies bx
// @Ensures True
func PassOwnedStructArrPtr(bx *Box) {
	bx.WriteBoxApart(&bx.blk.Word) // want `is memory that bx owns, and WriteBoxApart is handed what reaches a Box`
}

// PassOwnedStructSliceConv passes (*[4]uint32)(bx.blk.Word[:]) beside bx (E/R6).
//
// @Requires bx != nil And bx.blk != nil
// @Modifies bx
// @Ensures True
func PassOwnedStructSliceConv(bx *Box) {
	bx.WriteBoxApart((*[4]uint32)(bx.blk.Word[:])) // want `is memory that bx owns, and WriteBoxApart is handed what reaches a Box`
}

// SmallHolder holds a *[2]int in a struct field.
type SmallHolder struct {
	P *[2]int
}

// writeWithHolder writes s.items[0] and claims h.P kept.
//
// @Requires s != nil And |s.items| >= 2 And h.P != nil
// @Modifies s
// @Ensures s.items'[0] = 0
func (s *Stack) writeWithHolder(h SmallHolder) {
	s.items[0] = 0
}

// PassOwnedInHolder passes an owned slice converted to *[2]int inside a
// struct value beside s (E/R6).
//
// @Requires s != nil And |s.items| >= 2
// @Modifies s
// @Ensures True
func PassOwnedInHolder(s *Stack) {
	s.writeWithHolder(SmallHolder{P: (*[2]int)(s.items)}) // want `is memory that s owns, and writeWithHolder is handed what reaches a Stack`
}

// LeakOwnedArrPtr returns a pointer to s's owned slice without within(r, s)
// (R4/R5).
//
// @Requires s != nil And |s.items| >= 2
// @Ensures r != nil
func LeakOwnedArrPtr(s *Stack) (r *[2]int) {
	return (*[2]int)(s.items) // want `LeakOwnedArrPtr returns memory that s owns; say so with within\(r, s\)`
}

// Aliases writes through one view of an array and reads through another.
//
// @Requires b != nil
// @Modifies b.Word
// @Ensures r = 4
func Aliases(b *Block) (r uint32) {
	p := &b.Word
	q := (*[4]uint32)(b.Word[:])
	q[2] = 4
	return p[2]
}

// LocalStruct takes the address of an array field of a local struct.
//
// @Ensures r = 2
func LocalStruct() (r uint32) {
	var x Block
	p := &x.Word
	p[0] = 2
	return x.Word[0]
}

// Moves assigns the pointer in the loop and writes through it: the loop
// forgets where it points, as it forgets a slice it assigns, and no
// formula can say, so the write is refused.
//
// @Requires b != nil And c != nil And b != c And 0 <= n < 10
// @Modifies b.Word, c.Word
// @Ensures b.N' = b.N
func Moves(b, c *Block, n int) {
	p := &b.Word
	// @Invariant True
	for range n {
		p[0] = 1 // want `vego: pointer may be nil` `p\[0\] is assigned, which Moves may not modify`
		p = &c.Word
	}
}
