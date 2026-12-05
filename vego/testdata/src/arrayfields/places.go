package arrayfields

// Under the floor a place and an element can share a position: in Shorts,
// b is the place at 2 and c[0] the element at ⌊4/2⌋ = 2. A pointer says
// which of the two it points to by #arr, which every check compares beside
// the position (condition 1 of the ruling on step 3a).
type Shorts struct {
	A, B int16
	C    [4]int16
}

// setFirst writes what p points to.
//
// @Requires p != nil And q != nil
// @Modifies p
// @Ensures *p' = 1
func setFirst(p, q *int16) {
	*p = 1
}

// PlaceKeepsElement writes s.B through a pointer and keeps s.C[0], which
// lies at the same position in another region.
//
// @Requires s != nil
// @Modifies s.B
// @Ensures s.B' = 1 And s.C'[0] = s.C[0]
func PlaceKeepsElement(s *Shorts) {
	setFirst(&s.B, &s.C[0])
}

// ElementKeepsPlace writes s.C[0] through a pointer and keeps s.B.
//
// @Requires s != nil
// @Modifies s.C
// @Ensures s.C'[0] = 1 And s.B' = s.B
func ElementKeepsPlace(s *Shorts) {
	setFirst(&s.C[0], &s.B)
}

// keepsOther writes what p points to and keeps what q points to, which it
// requires to be another value.
//
// @Requires p != nil And q != nil And apart(p, q)
// @Modifies p
// @Ensures *p' = 1 And *q' = *q
func keepsOther(p, q *int16) {
	*p = 1
}

// ApartAtOnePosition hands keepsOther a place and an element at one
// position, which are apart.
//
// @Requires s != nil
// @Modifies s.B
// @Ensures s.C'[0] = s.C[0]
func ApartAtOnePosition(s *Shorts) {
	keepsOther(&s.B, &s.C[0])
}

// ApartAtOnePositionReverse hands keepsOther an element and a place at one
// position, in the opposite order.
//
// @Requires s != nil
// @Modifies s.C
// @Ensures s.B' = s.B
func ApartAtOnePositionReverse(s *Shorts) {
	keepsOther(&s.C[0], &s.B)
}

// PlaceNeqElement checks that a place and an element at colliding position
// 2 compare unequal in both code and formulas (R3).
//
// @Requires s != nil
// @Ensures result
func PlaceNeqElement(s *Shorts) (result bool) {
	p, q := &s.B, &s.C[0]
	// @Assert p != q
	return p != q
}

// OnlyPlace holds int16 places only, with B at position 2.
type OnlyPlace struct {
	A, B int16
}

// OnlyArr holds an int16 array only, with C[0] at position 0.
type OnlyArr struct {
	C [4]int16
}

// WithinOnlyPlace confirms that a place pointer lies within OnlyPlace and
// []OnlyPlace, and an element pointer is apart from OnlyPlace (#arr in singleIn).
//
// @Requires op != nil And s != nil And |xs| > 0
// @Ensures True
func WithinOnlyPlace(op *OnlyPlace, s *Shorts, xs []OnlyPlace) {
	p, q, e := &op.B, &xs[0].B, &s.C[0]
	// @Assert within(p, op) And within(q, xs) And apart(e, op) And apart(e, xs)
	_, _, _ = p, q, e
}

// WithinOnlyArr confirms that an element pointer lies within OnlyArr and
// []OnlyArr, and a place pointer is apart from OnlyArr (#arr in singleIn).
//
// @Requires oa != nil And s != nil And |xs| > 0
// @Ensures True
func WithinOnlyArr(oa *OnlyArr, s *Shorts, xs []OnlyArr) {
	p, q, pl := &oa.C[0], &xs[0].C[0], &s.B
	// @Assert within(p, oa) And within(q, xs) And apart(pl, oa) And apart(pl, xs)
	_, _, _ = p, q, pl
}

// ShortBag owns a slice of int16 elements (#arr in withinOwned).
//
// @Owns items
type ShortBag struct {
	items []int16
}

// pickShort returns a pointer into b's owned slice, hiding #arr behind its
// contract's within(result, b).
//
// @Requires b != nil And |b.items| > 0
// @Ensures within(result, b)
func pickShort(b *ShortBag) (result *int16) {
	return &b.items[0]
}

// WriteWithinOwnedShorts writes through a pointer known only by within(p, b),
// whose #arr withinOwned forces true, preserving s.B at colliding position 2.
//
// @Requires b != nil And s != nil And |b.items| > 0
// @Modifies b
// @Ensures s.B' = s.B
func WriteWithinOwnedShorts(b *ShortBag, s *Shorts) {
	p := pickShort(b)
	*p = 1
	// @Assert *p = 1
}

// LoopKeepsElement writes s.B through a pointer in a loop and keeps s.C[0].
//
// @Requires s != nil And 0 <= n < 100
// @Modifies s.B
// @Ensures s.C'[0] = s.C[0]
func LoopKeepsElement(s *Shorts, n int) {
	p := &s.B
	// @Invariant True
	for range n {
		*p = 2
	}
}
