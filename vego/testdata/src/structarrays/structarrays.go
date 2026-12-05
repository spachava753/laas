// Package structarrays exercises unrolled arrays of 1..8 structs inside
// structs and as values (F42, step 3b).
package structarrays

import "encoding/json"

// Token mirrors text/template/parse.item (struct holding a string).
type Token struct {
	Kind int
	Val  string
}

// Reset clears the token through a pointer receiver.
//
// @Requires t != nil
// @Modifies t
// @Ensures t.Kind' = 0 And t.Val' = ""
func (t *Token) Reset() {
	t.Kind = 0
	t.Val = ""
}

// Tree mirrors text/template/parse.Tree (3-element lookahead buffer).
type Tree struct {
	Tag    int
	Tokens [3]Token
}

// clearTokens zeroes every token in a slice.
//
// @Modifies xs
// @Ensures Forall i in [0, |xs|) : xs'[i].Kind = 0 And xs'[i].Val = ""
func clearTokens(xs []Token) {
	// @Invariant Forall k in [0, i) : xs[k].Kind = 0 And xs[k].Val = ""
	for i := range xs {
		xs[i] = Token{}
	}
}

// SetToken writes one token at a dynamic index while preserving Tag and the
// other elements.
//
// @Requires t != nil And 0 <= i < 3
// @Modifies t.Tokens
// @Ensures t.Tag' = t.Tag And t.Tokens'[i].Kind = v.Kind And t.Tokens'[i].Val = v.Val
// @Ensures Forall k in [0, 3) : k != i -> t.Tokens'[k].Kind = t.Tokens[k].Kind
func SetToken(t *Tree, i int, v Token) {
	t.Tokens[i] = v
}

// ClearTokensField clears t.Tokens through a slice under Modifies t.Tokens,
// preserving t.Tag.
//
// @Requires t != nil
// @Modifies t.Tokens
// @Ensures t.Tag' = t.Tag And Forall k in [0, 3) : t.Tokens'[k].Kind = 0
func ClearTokensField(t *Tree) {
	clearTokens(t.Tokens[:])
}

// ClearTokensWhole clears t.Tokens through a slice under Modifies t.
//
// @Requires t != nil
// @Modifies t
// @Ensures t.Tag' = t.Tag And Forall k in [0, 3) : t.Tokens'[k].Kind = 0
func ClearTokensWhole(t *Tree) {
	clearTokens(t.Tokens[:])
}

// ResetMiddle calls a pointer-receiver method directly on t.Tokens[1].
//
// @Requires t != nil
// @Modifies t.Tokens[1]
// @Ensures t.Tokens'[1].Kind = 0 And t.Tokens'[0].Kind = t.Tokens[0].Kind And t.Tokens'[2].Kind = t.Tokens[2].Kind And t.Tag' = t.Tag
func ResetMiddle(t *Tree) {
	t.Tokens[1].Reset()
}

// SetTwoTrees writes into the first tree and keeps the second untouched.
//
// @Requires a != nil And b != nil And a != b
// @Modifies a.Tokens
// @Ensures a.Tokens'[0].Kind = 9 And b.Tokens'[0].Kind = b.Tokens[0].Kind
func SetTwoTrees(a, b *Tree) {
	a.Tokens[0].Kind = 9
}

// SetTwoTreesBothOrders calls SetTwoTrees in both argument orders.
//
// @Requires a != nil And b != nil And a != b
// @Modifies a.Tokens, b.Tokens
// @Ensures a.Tokens'[0].Kind = 9 And b.Tokens'[0].Kind = 9
func SetTwoTreesBothOrders(a, b *Tree) {
	SetTwoTrees(a, b)
	SetTwoTrees(b, a)
}

// TokenWithinTree checks within(&t.Tokens[i], t) and within(t.Tokens[:], t).
//
// @Requires t != nil And 0 <= i < 3
// @Ensures within(r, t) And r != nil
func TokenWithinTree(t *Tree, i int) (r *Token) {
	s := t.Tokens[:]
	// @Assert within(s, t) And |t.Tokens| = 3
	_ = s
	return &t.Tokens[i]
}

// Event mirrors crypto/tls.QUICEvent (struct holding a byte slice).
type Event struct {
	Kind int
	Data []byte
}

// QuicState holds the maximum 8 unrolled struct elements.
type QuicState struct {
	Head   int
	Events [8]Event
}

// PushEvent writes an event at dynamic index i and checks slice length.
//
// @Requires q != nil And 0 <= i < 8
// @Modifies q.Events
// @Ensures q.Head' = q.Head And q.Events'[i].Kind = e.Kind And |q.Events'[i].Data| = |e.Data|
func PushEvent(q *QuicState, i int, e Event) {
	q.Events[i] = e
}

// WriteEventData writes through a slice inside an element of [8]Event.
//
// @Requires q != nil And |q.Events[0].Data| > 0
// @Modifies q.Events[0].Data
// @Ensures q.Events'[0].Data[0] = 42 And q.Head' = q.Head
func WriteEventData(q *QuicState) {
	q.Events[0].Data[0] = 42
}

// Padded has trailing padding (Sizeof = 16, Flag at 8, padding 9..15).
type Padded struct {
	X    int64
	Flag byte
}

// PaddedHolder holds two [3]Padded arrays side by side (D8).
type PaddedHolder struct {
	A [3]Padded
	B [3]Padded
}

// clearPadded zeroes every element of a []Padded slice.
//
// @Modifies xs
// @Ensures Forall i in [0, |xs|) : xs'[i].X = 0 And xs'[i].Flag = 0
func clearPadded(xs []Padded) {
	// @Invariant Forall k in [0, i) : xs[k].X = 0 And xs[k].Flag = 0
	for i := range xs {
		xs[i] = Padded{}
	}
}

// ClearPaddedA clears h.A[:] under Modifies h.A (trailing padding covered
// by D8) while keeping h.B untouched.
//
// @Requires h != nil
// @Modifies h.A
// @Ensures Forall k in [0, 3) : h.A'[k].X = 0 And h.B'[k].X = h.B[k].X
func ClearPaddedA(h *PaddedHolder) {
	clearPadded(h.A[:])
}

// ClearPaddedB clears h.B[:] under Modifies h.B (reverse order) while
// keeping h.A untouched.
//
// @Requires h != nil
// @Modifies h.B
// @Ensures Forall k in [0, 3) : h.B'[k].X = 0 And h.A'[k].X = h.A[k].X
func ClearPaddedB(h *PaddedHolder) {
	clearPadded(h.B[:])
}

// WideElem holds a numberArray inside an element struct (386-critical when
// Sizeof(WideElem) % 8 != 0).
type WideElem struct {
	Id int32
	W  [2]int64
}

// WideHolder holds [4]WideElem between small fields.
type WideHolder struct {
	Pad   byte
	Items [4]WideElem
	Tail  int16
}

// WriteWideElem writes into a nested numberArray inside [4]WideElem.
//
// @Requires h != nil And 0 <= i < 4 And 0 <= j < 2
// @Modifies h.Items
// @Ensures h.Items'[i].W[j] = v And h.Pad' = h.Pad And h.Tail' = h.Tail
func WriteWideElem(h *WideHolder, i, j int, v int64) {
	h.Items[i].W[j] = v
}

// Pair has two exported int fields in the same "place int" region (D6).
type Pair struct {
	A, B int
}

// PairHolder holds [3]Pair so Pair appears only inside an array (D6).
type PairHolder struct {
	Items [3]Pair
}

// PairWriteAKeepsB writes p.A and preserves h.Items[1].B: holdsRepeated
// recurses into [3]Pair so statePairs pairs p with every h.Items[k], ruling
// out partial overlap where p.A collides with h.Items[1].B.
//
// @Requires h != nil And p != nil
// @Modifies p.A
// @Ensures p.A' = 7 And h.Items'[1].B = h.Items[1].B
func PairWriteAKeepsB(h *PairHolder, p *Pair) {
	p.A = 7
}

// LocalValueOps exercises by-value [3]Token literals, dynamic reads/writes,
// range, and slice-to-array conversion.
//
// @Requires 0 <= i < 3 And |xs| >= 3 And 0 <= xs[2].Kind <= 100
// @Ensures r = 10 + xs[2].Kind
func LocalValueOps(i int, xs []Token) (r int) {
	a := [3]Token{{Kind: 1, Val: "a"}, 2: {Kind: 3, Val: "c"}}
	a[i].Kind = 10
	got := a[i].Kind
	copied := [3]Token(xs)
	sum := 0
	// @Invariant 0 <= sum <= k
	for k, tok := range a {
		_ = k
		if tok.Kind > 0 {
			sum++
		}
	}
	_ = sum
	return got + copied[2].Kind
}

// BoxedLocalLoop mutates an unrolled array inside a boxed local struct in a
// loop while preserving its Tag field.
//
// @Ensures r = 42
func BoxedLocalLoop() (r int) {
	var t Tree
	t.Tag = 42
	// @Invariant t.Tag = 42
	for i := range 3 {
		t.Tokens[i].Kind = i + 1
	}
	t.Tokens[0].Reset()
	return t.Tag
}

var defaultTokens = [2]Token{{Kind: 1, Val: "ok"}, {Kind: 2, Val: "done"}}

// ReadDefaultToken reads a read-only package-level [2]Token table.
//
// @Ensures r = 2
func ReadDefaultToken() (r int) {
	return defaultTokens[1].Kind
}

// One has a single modelled field (F26 regression: sortOf([1]One) must be false).
type One struct{ X int }

// OneBlank has a single modelled field plus a blank field (F26 regression).
type OneBlank struct {
	X int
	_ int
}

// RangeOne ranges over [1]One{{X: 10}} and proves exactly 1 iteration (F26).
//
// @Ensures n = 1
func RangeOne() (n int) {
	a := [1]One{{X: 10}}
	// @Invariant n = i
	for i := range a {
		n++
		_ = i
	}
	return n
}

// JSONDst holds an unexported [2]Token and a json:"-" [2]Pair beside an
// exported int field (F28 regression).
type JSONDst struct {
	X int
	a [2]Token
	B [2]Pair `json:"-"`
}

// DecodeWithUnexportedArr verifies json.Unmarshal into a struct with
// unexported and skipped [N]S fields and preserves those fields (F28).
//
// @Requires |data| <= 100
// @Ensures k = 7 And p = 9
func DecodeWithUnexportedArr(data []byte) (x, k, p int, err error) {
	d := JSONDst{a: [2]Token{{Kind: 7, Val: "keep"}}, B: [2]Pair{{A: 9, B: 1}}}
	err = json.Unmarshal(data, &d)
	return d.X, d.a[0].Kind, d.B[0].A, err
}

// ChainWrites executes sequential dynamic field writes on a local [8]Pair
// without term blowup (F29 regression).
//
// @Requires 0 <= i0 < 8 And 0 <= i1 < 8 And 0 <= i2 < 8 And 0 <= i3 < 8 And 0 <= i4 < 8 And 0 <= i5 < 8
// @Ensures r = 6 And b = 0
func ChainWrites(i0, i1, i2, i3, i4, i5 int) (r, b int) {
	var a [8]Pair
	a[i0].A = 1
	a[i1].A = 2
	a[i2].A = 3
	a[i3].A = 4
	a[i4].A = 5
	a[i5].A = 6
	return a[i5].A, a[i0].B
}

// OOBReflexive checks that an out-of-bounds formula read still satisfies
// reflexivity (O1).
//
// @Requires p != nil
// @Ensures p.Items[5].A = p.Items[5].A
func OOBReflexive(p *PairHolder) {}
