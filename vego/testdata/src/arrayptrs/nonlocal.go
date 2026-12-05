package arrayptrs

// Non-local pointers to arrays of numbers and booleans (F42, step 3d):
// parameters, receivers, results, struct fields, closure captures,
// formulas, zero-length arrays, and ownership.

// ClearWords zeroes all four words through a pointer parameter.
//
// @Requires p != nil
// @Modifies p
// @Ensures Forall i in [0, 4) : p'[i] = 0
func ClearWords(p *[4]uint32) {
	*p = [4]uint32{}
}

// CopyWords copies four words from src into dst, which must be apart.
//
// @Requires dst != nil And src != nil And apart(dst, src)
// @Modifies dst
// @Ensures *dst' = *src And *src' = *src
func CopyWords(dst, src *[4]uint32) {
	*dst = *src
}

// CopyWordsBothOrders calls CopyWords in both argument orders.
//
// @Requires a != nil And b != nil And apart(a, b)
// @Modifies a, b
// @Ensures *a' = *b And *b' = *b
func CopyWordsBothOrders(a, b *[4]uint32) {
	CopyWords(a, b)
	CopyWords(b, a)
}

// SwapTwo exchanges two apart arrays through pointer parameters.
//
// @Requires a != nil And b != nil And apart(a, b)
// @Modifies a, b
// @Ensures *a' = *b And *b' = *a
func SwapTwo(a, b *[4]int) {
	tmp := *a
	*a = *b
	*b = tmp
}

// SwapTwoBothOrders swaps two arrays and swaps them back in the reverse order.
//
// @Requires a != nil And b != nil And apart(a, b)
// @Modifies a, b
// @Ensures *a' = *a And *b' = *b
func SwapTwoBothOrders(a, b *[4]int) {
	SwapTwo(a, b)
	SwapTwo(b, a)
}

// WriteOneElem modifies a single element listed in Modifies and keeps the rest.
//
// @Requires p != nil
// @Modifies p[0]
// @Ensures p'[0] = 9 And p'[1] = p[1]
func WriteOneElem(p *[4]int) {
	p[0] = 9
}

// NilParam measures len and cap of a pointer parameter that may be nil.
//
// @Ensures |p| = 4 And cap(p) = 4 And r = 4
func NilParam(p *[4]int) (r int) {
	return len(p) + cap(p) - 4
}

// CallNilParam calls NilParam with both nil and a freshly allocated array.
//
// @Ensures r = 8
func CallNilParam() (r int) {
	a := NilParam(nil)
	b := NilParam(new([4]int))
	return a + b
}

// Header is a named array type with both pointer-receiver and value-receiver
// methods.
type Header [4]byte

// Set writes one byte of the header through a pointer receiver.
//
// @Requires h != nil And 0 <= i < 4
// @Modifies h
// @Ensures h'[i] = v And Forall k in [0, 4) : k != i -> h'[k] = h[k]
func (h *Header) Set(i int, v byte) {
	h[i] = v
}

// Get reads one byte of the header through a value receiver.
//
// @Requires 0 <= i < 4
// @Ensures r = h[i]
func (h Header) Get(i int) (r byte) {
	return h[i]
}

// IsNil reports whether the header pointer is nil.
//
// @Ensures r = (h = nil)
func (h *Header) IsNil() (r bool) {
	return h == nil
}

// CopyFrom copies src into h.
//
// @Requires h != nil And src != nil And apart(h, src)
// @Modifies h
// @Ensures *h' = *src And *src' = *src
func (h *Header) CopyFrom(src *Header) {
	*h = *src
}

// UseHeaderLocal calls pointer-receiver and value-receiver methods on a
// local named array (requiring findBoxed to box local Header).
//
// @Ensures r = 42
func UseHeaderLocal() (r byte) {
	var h Header
	h.Set(2, 42)
	return h.Get(2)
}

// UseHeaderPtr calls both pointer-receiver and value-receiver methods on
// a *Header pointer parameter.
//
// @Requires p != nil
// @Modifies p
// @Ensures r = 7 And p'[1] = 7 And p'[0] = p[0]
func UseHeaderPtr(p *Header) (r byte) {
	p.Set(1, 7)
	return p.Get(1)
}

// UseTwoHeaders copies between two local headers in both orders.
//
// @Ensures r = 9
func UseTwoHeaders() (r byte) {
	var a, b Header
	a.Set(0, 9)
	b.CopyFrom(&a)
	a.Set(0, 1)
	a.CopyFrom(&b)
	return a.Get(0)
}

// Packet embeds a named array by value.
type Packet struct {
	Tag int
	Header
}

// UseEmbeddedHeader calls promoted pointer and value methods on a local
// struct and a struct pointer embedding Header.
//
// @Requires p != nil
// @Modifies p.Header
// @Ensures p.Header'[3] = 5 And p.Tag' = p.Tag And r = 11
func UseEmbeddedHeader(p *Packet) (r byte) {
	p.Set(3, 5)
	var local Packet
	local.Set(1, 11)
	return local.Get(1)
}

// PtrPacket embeds a pointer to a named array.
type PtrPacket struct {
	Tag int
	*Header
}

// UseEmbeddedHeaderPtr calls promoted methods through an embedded *Header,
// including a nil-receiver pointer method call.
//
// @Requires p != nil And p.Header != nil
// @Modifies p.Header
// @Ensures p.Header'[0] = 3 And r = 3
func UseEmbeddedHeaderPtr(p *PtrPacket) (r byte) {
	var empty PtrPacket
	isNil := empty.IsNil()
	// @Assert isNil
	_ = isNil
	p.Set(0, 3)
	return p.Get(0)
}

// NewLiteral returns a fresh array pointer built from a composite literal.
//
// @Ensures fresh(r) And r != nil And r[0] = 1 And r[3] = 4
func NewLiteral() (r *[4]int) {
	return &[4]int{1, 2, 3, 4}
}

// NewPair allocates two distinct fresh array pointers.
//
// @Ensures fresh(a) And fresh(b) And a != b And apart(a, b)
func NewPair() (a, b *[4]int) {
	return new([4]int), new([4]int)
}

// WordPtr returns a pointer to a block's array field, placed within b.
//
// @Requires b != nil
// @Ensures within(r, b) And r != nil And r[0] = b.Word[0]
func WordPtr(b *Block) (r *[4]uint32) {
	return &b.Word
}

// HalfPtr returns a pointer to the first two elements of xs, placed within xs.
//
// @Requires |xs| >= 2
// @Ensures within(r, xs) And r != nil And r[1] = xs[1]
func HalfPtr(xs []int) (r *[2]int) {
	return (*[2]int)(xs)
}

// MaybeNil returns nil or a fresh array pointer.
//
// @Ensures flag -> (r != nil And fresh(r))
// @Ensures ~flag -> r = nil
func MaybeNil(flag bool) (r *[4]int) {
	if !flag {
		return nil
	}
	return new([4]int)
}

// Holder holds a pointer to an array in a struct field.
type Holder struct {
	Tag int
	P   *[4]int
}

// InitHolder allocates an array pointer into h.P.
//
// @Requires h != nil
// @Modifies h
// @Ensures h.P' != nil And fresh(h.P) And h.P'[0] = 5 And h.Tag' = h.Tag
func InitHolder(h *Holder) {
	p := new([4]int)
	p[0] = 5
	h.P = p
}

// WriteHolder writes through h.P.
//
// @Requires h != nil And h.P != nil
// @Modifies h.P
// @Ensures h.P'[1] = 3 And h.P' = h.P
func WriteHolder(h *Holder) {
	h.P[1] = 3
}

// NilField sets h.P to nil.
//
// @Requires h != nil
// @Modifies h
// @Ensures h.P' = nil And h.Tag' = h.Tag
func NilField(h *Holder) {
	h.P = nil
}

// WritePairHolders writes through a.P while keeping b.P unchanged.
//
// @Requires a != nil And b != nil And a.P != nil And b.P != nil And apart(a.P, b.P)
// @Modifies a.P
// @Ensures a.P'[0] = 1 And b.P'[0] = b.P[0]
func WritePairHolders(a, b *Holder) {
	a.P[0] = 1
}

// WritePairHoldersBothOrders calls WritePairHolders in both orders.
//
// @Requires a != nil And b != nil And a.P != nil And b.P != nil And apart(a.P, b.P)
// @Modifies a.P, b.P
// @Ensures a.P'[0] = 1 And b.P'[0] = 1
func WritePairHoldersBothOrders(a, b *Holder) {
	WritePairHolders(a, b)
	WritePairHolders(b, a)
}

// CapturedWrite captures a local array pointer in a function literal.
//
// @Ensures r = 7
func CapturedWrite() (r int) {
	p := new([4]int)
	f := func() {
		p[0] = 7
	}
	f()
	return p[0]
}

// CapturedParam captures a parameter array pointer in a function literal.
//
// @Requires p != nil
// @Modifies p
// @Ensures p'[2] = 11 And p'[0] = p[0]
func CapturedParam(p *[4]int) {
	f := func() {
		p[2] = 11
	}
	f()
}

// ElemInFormula asserts an element value through a pointer to an array.
//
// @Requires b != nil
// @Modifies b.Word
// @Ensures b.Word'[1] = 3
func ElemInFormula(b *Block) {
	p := &b.Word
	p[1] = 3
	// @Assert p[1] = 3 And within(p, b)
}

// ElemPtrWithin checks within and apart between a single-element pointer
// and an array pointer.
//
// @Requires p != nil And q != nil And apart(p, q)
// @Ensures True
func ElemPtrWithin(p, q *[4]int) {
	e := &p[1]
	// @Assert within(e, p) And apart(e, q)
	_ = e
}

// ZeroLen checks nil comparison, length, capacity, and apart on *[0]int.
//
// @Ensures |p| = 0 And cap(p) = 0 And apart(p, q) And r != nil
func ZeroLen(p, q *[0]int) (r *[0]int) {
	return new([0]int)
}

// ZeroSliceConv checks (*[0]int)(s) for nil, empty, and non-empty slices:
// nil stays nil, non-nil stays non-nil, and a slice with cap > 0 is fresh
// (F25 of the review of step 3d).
//
// @Requires 0 < n <= 10
// @Ensures a = nil And b != nil And c != nil And fresh(c)
func ZeroSliceConv(n int) (a, b, c *[0]int) {
	var nilSlice []int
	empty := make([]int, 0)
	backed := make([]int, n)
	return (*[0]int)(nilSlice), (*[0]int)(empty), (*[0]int)(backed)
}

// Head returns a pointer into Stack's owned slice, placed within s.
//
// @Requires s != nil And |s.items| >= 2
// @Ensures within(r, s) And r != nil
func (s *Stack) Head() (r *[2]int) {
	return (*[2]int)(s.items)
}

// WriteApart writes Stack's owned slice while preserving an array pointer
// parameter (C3 assumes p apart from s.items).
//
// @Requires s != nil And p != nil And |s.items| >= 2
// @Modifies s
// @Ensures s.items'[0] = 0 And p'[0] = p[0]
func (s *Stack) WriteApart(p *[2]int) {
	s.items[0] = 0
}

// Box owns a *Block whose struct holds an inline [4]uint32 array.
//
// @Owns blk
type Box struct {
	blk *Block
}

// WriteBoxApart writes Box's owned block array while preserving an array
// pointer parameter (C3 assumes p apart from bx.blk).
//
// @Requires bx != nil And bx.blk != nil And p != nil
// @Modifies bx
// @Ensures bx.blk'.Word[0] = 5 And p'[0] = p[0]
func (bx *Box) WriteBoxApart(p *[4]uint32) {
	bx.blk.Word[0] = 5
}

// SubSliceConv writes through a pointer to a two-word sub-slice of a four-word
// array field and verifies the flanking elements stay unchanged.
//
// @Requires b != nil
// @Modifies b.Word
// @Ensures b.Word'[0] = b.Word[0] And b.Word'[1] = 10 And b.Word'[2] = 20 And b.Word'[3] = b.Word[3]
func SubSliceConv(b *Block) {
	p := (*[2]uint32)(b.Word[1:3])
	p[0] = 10
	p[1] = 20
}

// LoopCallsHeaderSet calls a pointer-receiver method on a boxed local named
// array inside a loop (verifying loops.go forget handles boxed arrays and
// keeps a second boxed array untouched).
//
// @Requires 0 <= n < 4
// @Ensures Forall k in [0, n) : r[k] = 7
func LoopCallsHeaderSet(n int) (r Header) {
	var h, other Header
	other[0] = 5
	// @Invariant Forall k in [0, i) : h[k] = 7
	for i := range n {
		h.Set(i, 7)
	}
	// @Assert other[0] = 5
	return h
}

// LoopCallsClearWords calls a function taking *[4]uint32 on a boxed local
// array and on a parameter inside a loop.
//
// @Requires p != nil And 0 <= n < 4
// @Modifies p
// @Ensures r[0] = 0 And (n > 0 -> p'[0] = 0)
func LoopCallsClearWords(p *[4]uint32, n int) (r [4]uint32) {
	var a [4]uint32
	// @Invariant 0 <= i <= n And a[0] = 0 And (i > 0 -> p[0] = 0)
	// @Variant n - i
	for i := 0; i < n; i++ {
		ClearWords(&a)
		ClearWords(p)
	}
	return a
}
