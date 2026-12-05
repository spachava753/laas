package arrayptrs

// NilIndex indexes a nil pointer to an array, which panics.
//
// @Ensures True
func NilIndex() (r int) {
	var p *[4]int
	return p[1] // want `vego: pointer may be nil`
}

// NilDeref reads what a nil pointer to an array points to.
//
// @Ensures True
func NilDeref() (r [4]int) {
	var p *[4]int
	return *p // want `vego: pointer may be nil`
}

// NilRangeValues ranges over the values of a nil pointer to an array.
//
// @Ensures True
func NilRangeValues() (r int) {
	var p *[4]int
	// @Invariant True
	for _, x := range p { // want `vego: pointer may be nil`
		r = x
	}
	return r
}

// Short converts a slice that may be too short.
//
// @Requires |xs| >= 2
// @Ensures True
func Short(xs []int) {
	_ = (*[4]int)(xs) // want `vego: the conversion may panic`
}

// Unlisted writes through a pointer to an array of a struct it does not
// list.
//
// @Requires b != nil
// @Ensures True
func Unlisted(b *Block) {
	p := &b.Word
	p[0] = 1 // want `p\[0\] is assigned, which Unlisted may not modify`
}

// Wrong claims that a write through a pointer kept the element.
//
// @Requires b != nil And b.Word[2] = 1
// @Modifies b.Word
// @Ensures b.Word'[2] = 1
func Wrong(b *Block) {
	p := &b.Word
	p[2] = 7
} // want `vego: postcondition may not hold: b\.Word'\[2\] = 1`

// Into converts a pointer to an array to an interface value.
//
// @Ensures True
func Into() (r any) {
	return new([4]int) // want `the value converted to any has type \*\[4\]int, which is or reaches a pointer to an array`
}

// IntoHolder converts a struct holding a pointer to an array to an interface
// value (D4).
//
// @Ensures True
func IntoHolder() (r any) {
	return Holder{P: new([4]int)} // want `the value converted to any has type arrayptrs\.Holder, which is or reaches a pointer to an array`
}

// IntoHolderPtr converts a pointer to a struct holding a pointer to an array
// to an interface value (D4).
//
// @Ensures True
func IntoHolderPtr(h *Holder) (r any) {
	return h // want `the value converted to any has type \*arrayptrs\.Holder, which is or reaches a pointer to an array`
}

var (
	globalArrPtr *[4]int
	globalHolder *Holder
)

// ReadGlobalArrPtr reads a package-level pointer to an array.
//
// @Ensures True
func ReadGlobalArrPtr() (r *[4]int) {
	return globalArrPtr // want `globalArrPtr has type \*\[4\]int, which is or reaches a pointer to an array`
}

// WriteGlobalHolder writes a package-level pointer to a struct reaching a
// pointer to an array (D4).
//
// @Ensures True
func WriteGlobalHolder(h *Holder) {
	globalHolder = h // want `globalHolder has type \*arrayptrs\.Holder, which is or reaches a pointer to an array`
}

// SliceOfArrPtr takes a slice of pointers to arrays (refused by elemLayout).
//
// @Requires |xs| > 0
// @Ensures True
func SliceOfArrPtr(xs []*[4]int) (r *[4]int) {
	return xs[0] // want `indexing a \[\]\*\[4\]int is not supported`
}

// MapOfArrPtr takes a map whose values are pointers to arrays.
//
// @Ensures True
func MapOfArrPtr(m map[int]*[4]int) (r *[4]int) {
	return m[0] // want `indexing a map\[int\]\*\[4\]int is not supported`
}

// ArrPtrFn is a named function type whose signature names *[4]int (refused
// by signatureHoldsArray).
//
// @Requires p != nil
// @Ensures True
type ArrPtrFn func(p *[4]int)

// HolderFn is a named function type whose signature reaches *[4]int through
// *Holder (D4).
//
// @Requires h != nil
// @Ensures True
type HolderFn func(h *Holder)

// CallArrPtrFn takes a function value whose signature names *[4]int.
//
// @Requires f != nil
// @Ensures True
func CallArrPtrFn(f ArrPtrFn) {
	f(nil) // want `the contract of ArrPtrFn cannot be used: its signature takes or returns an array`
}

// CallHolderFn takes a function value whose signature reaches *[4]int (D4).
//
// @Requires f != nil
// @Ensures True
func CallHolderFn(f HolderFn) {
	f(nil) // want `the contract of HolderFn cannot be used: its signature takes or returns an array`
}

// HolderIface is an interface whose method signature reaches *[4]int (D4).
type HolderIface interface {
	// @Requires h != nil
	// @Ensures True
	Take(h *Holder)
}

// CallHolderIface calls a method of an interface whose signature reaches
// *[4]int (D4).
//
// @Requires x != nil And h != nil
// @Ensures True
func CallHolderIface(x HolderIface, h *Holder) {
	x.Take(h) // want `the contract of HolderIface\.Take cannot be used: its signature takes or returns an array`
}

// ModifiesDeref lists *p in Modifies instead of p.
//
// @Requires p != nil
// @Modifies *p // want `in Modifies annotation: Modifies names what a pointer points to by the pointer: write p, not \*p`
// @Ensures True
func ModifiesDeref(p *[4]int) {
	p[0] = 1
}

// ZeroEq compares two pointers to zero-length arrays in code.
//
// @Ensures True
func ZeroEq(p, q *[0]int) (r bool) {
	return p == q // want `pointers to values of size zero may or may not be equal`
}

// ZeroEqFormula compares two pointers to zero-length arrays in a formula.
//
// @Ensures p = q // want `pointers to values of size zero may or may not be equal`
func ZeroEqFormula(p, q *[0]int) {}

// ZeroFresh claims new([0]int) is fresh (in Go it points to zerobase).
//
// @Ensures fresh(r)
func ZeroFresh() (r *[0]int) {
	return new([0]int) // want `vego: postcondition may not hold: fresh\(r\)`
}

// SneakyZeroFresh converts make([]int, n) with n = 0 to *[0]int and claims
// it is fresh (F25: in Go both point to runtime.zerobase).
//
// @Requires n = 0
// @Ensures fresh(r)
func SneakyZeroFresh(n int) (r *[0]int) {
	s := make([]int, n)
	return (*[0]int)(s) // want `vego: postcondition may not hold: fresh\(r\)`
}

// TooLargeLit takes the address of an array literal larger than MaxAlloc
// (F24).
//
// @Ensures True
func TooLargeLit() {
	_ = &[1 << 49]byte{} // want `cannot verify TooLargeLit: \[562949953421312\]byte is 562949953421312 bytes, more than one allocation can be`
}

// NilFresh claims a nil pointer to an array is fresh (D1).
//
// @Ensures fresh(r)
func NilFresh() (r *[4]int) {
	return nil // want `vego: postcondition may not hold: fresh\(r\)`
}

// NilWithin claims a nil pointer to an array lies within a block (D1).
//
// @Requires b != nil
// @Ensures True
func NilWithin(b *Block) {
	var p *[4]uint32
	// @Assert within(p, b) // want `vego: assertion may not hold: within\(p, b\)`
	_ = p
}

// NilRangeWrite writes through a nil pointer to an array in a range over
// its indices: Go runs the loop four times, and the first write panics.
//
// @Ensures True
func NilRangeWrite() {
	var p *[4]int
	// @Invariant True
	for i := range p {
		p[i] = 1 // want `vego: pointer may be nil`
	}
}

// Stack owns its items.
//
// @Owns items
type Stack struct {
	items []int
}

// Clear zeroes the first item.
//
// @Requires s != nil And |s.items| > 0
// @Modifies s
// @Ensures s.items'[0] = 0 And |s.items'| = |s.items|
func (s *Stack) Clear() {
	s.items[0] = 0
}

// Stale reads the first item through a pointer to the items' array after
// a method changed it, and claims the old value.
//
// @Requires s != nil And |s.items| >= 2 And s.items[0] = 5
// @Modifies s
// @Ensures r = 5
func (s *Stack) Stale() (r int) {
	p := (*[2]int)(s.items)
	s.Clear()
	return p[0] // want `vego: postcondition may not hold: r = 5`
}
