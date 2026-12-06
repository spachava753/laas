// Package everyday tests Feature 49 everyday Go assignments, embedded-pointer
// LHS, non-addressable value receivers, type switches in loops, and multi-value
// map declarations.
package everyday

import "everydaylib"

type Point struct {
	X, Y int
}

// Sum returns X + Y.
//
// @Requires -1000 <= p.X <= 1000 And -1000 <= p.Y <= 1000
// @Ensures r = p.X + p.Y
func (p Point) Sum() (r int) {
	return p.X + p.Y
}

type Holder struct {
	Val Point
	Ptr *Point
}

// makePoint returns a Point value.
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r.X = x And r.Y = y
func makePoint(x, y int) (r Point) {
	return Point{X: x, Y: y}
}

// makeHolder returns a Holder with both a value field and a pointer field.
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r.Val.X = x And r.Val.Y = y And r.Ptr = p
func makeHolder(x, y int, p *Point) (r Holder) {
	return Holder{Val: Point{X: x, Y: y}, Ptr: p}
}

// --- Non-addressable value receivers (calls.go:1344) ---

// CallResultValMethod calls a value-receiver method on a function return value.
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x + y
func CallResultValMethod(x, y int) (r int) {
	return makePoint(x, y).Sum()
}

// CallResultValMethodWrong fails when claiming the wrong sum.
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x
func CallResultValMethodWrong(x, y int) (r int) {
	return makePoint(x, y).Sum() // want `vego: postcondition may not hold: r = x`
}

// LiteralValMethod calls a value-receiver method on a composite literal.
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x + y
func LiteralValMethod(x, y int) (r int) {
	return (Point{X: x, Y: y}).Sum()
}

type AliasPoint struct {
	X, Y int
}

// ConversionValMethod calls a value-receiver method on a struct conversion.
//
// @Requires -1000 <= a.X <= 1000 And -1000 <= a.Y <= 1000
// @Ensures r = a.X + a.Y
func ConversionValMethod(a AliasPoint) (r int) {
	return Point(a).Sum()
}

// CallResultValFieldMethod calls a value-receiver method on a value field of a call result (D6.1).
//
// @Requires -1000 <= x <= 1000 And -1000 <= y <= 1000
// @Ensures r = x + y
func CallResultValFieldMethod(x, y int) (r int) {
	return makeHolder(x, y, nil).Val.Sum()
}

// CallResultPtrFieldMethod calls a value-receiver method on a pointer field of a call result (D6.1).
//
// @Requires p != nil And -1000 <= p.X <= 1000 And -1000 <= p.Y <= 1000
// @Ensures r = p.X + p.Y
func CallResultPtrFieldMethod(p *Point) (r int) {
	return makeHolder(0, 0, p).Ptr.Sum()
}

// CallResultPtrFieldMethodNil catches a possible nil dereference on f().Ptr.Sum().
//
// @Requires p = nil Or (-1000 <= p.X <= 1000 And -1000 <= p.Y <= 1000)
// @Ensures True
func CallResultPtrFieldMethodNil(p *Point) (r int) {
	return makeHolder(0, 0, p).Ptr.Sum() // want `vego: pointer may be nil`
}

// ForeignGlobalValMethod calls a value-receiver method on a read-only imported global (D6.1).
//
// @Ensures r = 7
func ForeignGlobalValMethod() (r int) {
	return everydaylib.ReadOnlyBox.Get()
}

var localReadOnlyPoint = Point{X: 3, Y: 4}

// LocalGlobalValMethod calls a value-receiver method on a read-only package global.
//
// @Ensures r = 7
func LocalGlobalValMethod() (r int) {
	return localReadOnlyPoint.Sum()
}

// Grid2DValMethod refuses a 2D array element cleanly (not assign:target or panic) (D6.1).
//
// @Ensures True
func Grid2DValMethod(i, j int) (r int) {
	var a [2][2]Point // want `cannot verify Grid2DValMethod: a has unsupported type \[2\]\[2\]everyday\.Point`
	return a[i][j].Sum()
}

// --- Embedded-pointer LHS ---

type Inner struct {
	V int
}

type Wrap struct {
	*Inner
}

type Mid struct {
	*Inner
}

type Outer struct {
	*Mid
}

// makeWrap returns a Wrap pointing to in.
//
// @Ensures r.Inner = in
func makeWrap(in *Inner) (r Wrap) {
	return Wrap{Inner: in}
}

// EmbPtrAssign assigns a field promoted through an embedded pointer.
//
// @Requires w.Inner != nil
// @Modifies w.Inner
// @Ensures w.Inner.V' = 42
func EmbPtrAssign(w Wrap) {
	w.V = 42
}

// EmbPtrAssignNil catches a nil embedded pointer on assignment.
//
// @Modifies w.Inner
// @Ensures True
func EmbPtrAssignNil(w Wrap) {
	w.V = 42 // want `vego: pointer may be nil`
}

// EmbPtrAssignUnlisted catches a missing Modifies clause on embedded-pointer assignment.
//
// @Requires w.Inner != nil
// @Ensures True
func EmbPtrAssignUnlisted(w Wrap) {
	w.V = 42 // want `w\.V is assigned, which EmbPtrAssignUnlisted may not modify`
}

// EmbPtrInPlace updates a promoted field via += and ++.
//
// @Requires w.Inner != nil And 0 <= w.Inner.V <= 100
// @Modifies w.Inner
// @Ensures w.Inner.V' = w.Inner.V + 4
func EmbPtrInPlace(w Wrap) {
	w.V += 3
	w.V++
}

// EmbPtrDoubleHop assigns through two levels of embedded pointers.
//
// @Requires o.Mid != nil And o.Mid.Inner != nil
// @Modifies o.Mid.Inner
// @Ensures o.Mid.Inner.V' = 9
func EmbPtrDoubleHop(o Outer) {
	o.V = 9
}

// EmbPtrDoubleHopNilInner catches nil at the second embedded pointer hop.
//
// @Requires o.Mid != nil
// @Modifies o.Mid.Inner
// @Ensures True
func EmbPtrDoubleHopNilInner(o Outer) {
	o.V = 9 // want `vego: pointer may be nil`
}

// EmbPtrCallBase assigns through an embedded pointer on a non-addressable call result.
//
// @Requires in != nil
// @Modifies in
// @Ensures in.V' = 7
func EmbPtrCallBase(in *Inner) {
	makeWrap(in).V = 7
}

// EmbPtrCallBaseNil catches a nil embedded pointer on a call result.
//
// @Modifies in
// @Ensures True
func EmbPtrCallBaseNil(in *Inner) {
	makeWrap(in).V = 7 // want `vego: pointer may be nil`
}

// EmbPtrInLoop assigns through an embedded pointer inside a loop (loops.go).
//
// @Requires w.Inner != nil And 0 <= n <= 100
// @Modifies w.Inner
// @Ensures w.Inner.V' = n
func EmbPtrInLoop(w Wrap, n int) {
	w.V = 0
	// @Invariant 0 <= i <= n And w.Inner.V = i
	// @Variant n - i
	for i := 0; i < n; i++ {
		w.V = i + 1
	}
}

// EmbPtrInLoopStale fails when claiming w.Inner.V is unchanged across a loop writing w.V.
//
// @Requires w.Inner != nil And w.Inner.V = 5 And n = 3
// @Modifies w.Inner
// @Ensures w.Inner.V' = 5
func EmbPtrInLoopStale(w Wrap, n int) {
	// @Invariant 0 <= i <= n
	// @Variant n - i
	for i := 0; i < n; i++ {
		w.V = i + 1
	}
} // want `vego: postcondition may not hold: w\.Inner\.V' = 5`

// mutateInnerPtr mutates w.Inner so an evaluation-order hazard on w.V = mutateInnerPtr(w) is caught.
//
// @Requires w != nil
// @Modifies w
// @Ensures r = 1
func mutateInnerPtr(w *Wrap) (r int) {
	w.Inner = nil
	return 1
}

// EmbPtrEvalOrder catches the evaluation-order ambiguity when RHS mutates the embedded pointer.
//
// @Requires w != nil And w.Inner != nil
// @Modifies w, w.Inner
// @Ensures True
func EmbPtrEvalOrder(w *Wrap) {
	w.V = mutateInnerPtr(w) // want `may be read before or after`
}

// --- Embedded-pointer ownership checks (D6.2) ---

// @Owns items
type OwnedInner struct {
	items []int
}

type OwnedWrap struct {
	*OwnedInner
}

// EmbPtrOwnsFresh allows storing a fresh slice into an owned field through an embedded pointer.
//
// @Requires w.OwnedInner != nil
// @Modifies w.OwnedInner
// @Ensures |w.OwnedInner.items'| = 3
func EmbPtrOwnsFresh(w OwnedWrap) {
	w.items = make([]int, 3)
}

// EmbPtrOwnsParam refuses storing a parameter slice into an owned field through an embedded pointer.
//
// @Requires w.OwnedInner != nil
// @Modifies w.OwnedInner
// @Ensures True
func EmbPtrOwnsParam(w OwnedWrap, s []int) {
	w.items = s // want `items`
}

// --- S1-1 regression: self-ownership through an embedded pointer ---

type SelfStore interface {
	// @Receiver r
	// @Modifies r
	// @Ensures True
	Put(v int)
}

// @Owns sink
type selfMid struct {
	sink SelfStore
	val  int
}

// Put updates val.
//
// @Requires s != nil
// @Modifies s
// @Ensures True
func (s *selfMid) Put(v int) { s.val = v }

type selfWrap struct {
	*selfMid
}

// makeSelfWrap wraps m in a selfWrap value.
//
// @Ensures r.selfMid = m
func makeSelfWrap(m *selfMid) (r selfWrap) { return selfWrap{selfMid: m} }

// ExploitSelfOwn relies on a.sink being apart from a.
//
// @Requires a != nil And a.sink != nil
// @Modifies a
// @Ensures r = 1
func ExploitSelfOwn(a *selfMid) (r int) {
	a.val = 1
	a.sink.Put(2)
	return a.val
}

// EmbPtrSelfOwnRefused refuses storing an owner into its own owned field via a local embedded-pointer wrapper (S1-1).
//
// @Ensures r = 1
func EmbPtrSelfOwnRefused() (r int) {
	m := &selfMid{}
	w := selfWrap{selfMid: m}
	w.sink = m // want `an owner cannot own itself`
	return ExploitSelfOwn(m)
}

// EmbPtrSelfOwnViaCallRefused refuses self-ownership via a call-result embedded-pointer wrapper (S1-1).
//
// @Ensures r = 1
func EmbPtrSelfOwnViaCallRefused() (r int) {
	m := &selfMid{}
	makeSelfWrap(m).sink = m // want `an owner cannot own itself`
	return ExploitSelfOwn(m)
}

// --- S1-2 regression: embedded-pointer store of unknown memory marks polluted in memorigins ---

type NodeHolder struct {
	P *Inner
}

type NodeHolderWrap struct {
	*NodeHolder
}

var sharedInner = &Inner{V: 1}

// useStoreWithHolder requires s's footprint apart from h.
//
// @Requires s != nil And h != nil
// @Modifies s
// @Ensures True
func useStoreWithHolder(s SelfStore, h *NodeHolder) {
	s.Put(0)
}

// EmbPtrStorePollutes catches storing an unknown pointer through an embedded pointer (S1-2).
//
// @Requires s != nil And h != nil
// @Modifies s, h
// @Ensures True
func EmbPtrStorePollutes(s SelfStore, h *NodeHolder) {
	w := NodeHolderWrap{NodeHolder: h}
	w.P = sharedInner
	useStoreWithHolder(s, h) // want `the footprint of what is passed to useStoreWithHolder as s may hold memory`
}

// --- S1-3 regression: taking address of promoted field through embedded pointer in ownAddress ---

// @Owns box
type BoxOwner struct {
	box *Inner
}

type BoxOwnerWrap struct {
	*BoxOwner
}

// @Owns ptr
type IntPtrOwner struct {
	ptr *int
}

// EmbPtrAddrOfOwnedRefused catches taking the address of a field inside an owned struct through an embedded pointer (S1-3).
//
// @Requires w.BoxOwner != nil And w.BoxOwner.box != nil And dst != nil
// @Modifies dst
// @Ensures True
func EmbPtrAddrOfOwnedRefused(w BoxOwnerWrap, dst *IntPtrOwner) {
	p := &w.BoxOwner.box.V
	dst.ptr = p // want `ptr`
}

type innerBox struct {
	V int
}

// @Owns innerBox
type EmbeddedBoxOwner struct {
	*innerBox
}

// EmbPtrAddrPromotedOwnedRefused refuses storing &o.V (promoted through owned *innerBox) into another owner (S1-3).
//
// @Requires o != nil And o.innerBox != nil And dst != nil
// @Modifies dst
// @Ensures True
func EmbPtrAddrPromotedOwnedRefused(o *EmbeddedBoxOwner, dst *IntPtrOwner) {
	dst.ptr = &o.V // want `ptr`
}

type wrapInner struct {
	*innerBox
	tag int
}

// EmbPtrAddrParamHopRefused refuses storing &w.V (where w is an unboxed local wrapping parameter m) into an owned *int field (S1-3).
//
// @Requires m != nil And dst != nil
// @Modifies dst
// @Ensures True
func EmbPtrAddrParamHopRefused(m *innerBox, dst *IntPtrOwner) {
	w := wrapInner{innerBox: m, tag: 1}
	dst.ptr = &w.V // want `ptr`
}

// EmbPtrAddrReturnOwned refuses returning &o.V (promoted through owned *innerBox), guarding ownAddress directly (M3).
//
// @Requires o != nil And o.innerBox != nil
// @Ensures True
func EmbPtrAddrReturnOwned(o *EmbeddedBoxOwner) (r *int) {
	return &o.V // want `returns memory that o owns`
}

// --- Type switch inside a loop (loops.go:245) ---

// TypeSwitchInLoop sums int elements from a slice of any inside a loop.
//
// @Requires |xs| <= 100
// @Requires Forall i in [0, |xs|) : holds(xs[i], int) -> 0 <= xs[i].(int) <= 10
// @Ensures 0 <= sum <= 10 * |xs|
func TypeSwitchInLoop(xs []any) (sum int) {
	// @Invariant 0 <= i <= |xs| And 0 <= sum <= 10 * i
	// @Variant |xs| - i
	for i := 0; i < len(xs); i++ {
		switch v := xs[i].(type) {
		case int:
			sum += v
		}
	}
	return sum
}

// TypeSwitchInLoopWrong catches an invalid postcondition for a type switch in a loop.
//
// @Requires |xs| <= 100
// @Requires Forall i in [0, |xs|) : holds(xs[i], int) -> 0 <= xs[i].(int) <= 10
// @Ensures sum > 0
func TypeSwitchInLoopWrong(xs []any) (sum int) {
	// @Invariant 0 <= i <= |xs| And 0 <= sum <= 10 * i
	// @Variant |xs| - i
	for i := 0; i < len(xs); i++ {
		switch v := xs[i].(type) {
		case int:
			sum += v
		}
	}
	return sum // want `vego: postcondition may not hold: sum > 0`
}

// --- Multi-value var declaration from map lookup (assign.go declare) ---

// VarMapCommaOk reads a map key using var v, ok = m[k].
//
// @Requires has(m, k) And m[k] = 10
// @Ensures v = 10 And ok = True
func VarMapCommaOk(m map[string]int, k string) (v int, ok bool) {
	var got, found = m[k]
	return got, found
}

// VarMapCommaOkAbsent verifies that a missing key returns zero and false.
//
// @Requires ~has(m, k)
// @Ensures v = 0 And ok = False
func VarMapCommaOkAbsent(m map[string]int, k string) (v int, ok bool) {
	var got, found = m[k]
	return got, found
}

// VarMapCommaOkWrong fails when claiming ok = True without k in m.
//
// @Ensures ok = True
func VarMapCommaOkWrong(m map[string]int, k string) (v int, ok bool) {
	var got, found = m[k]
	return got, found // want `vego: postcondition may not hold: ok = True`
}
