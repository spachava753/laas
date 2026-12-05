// Package s0origin tests F1 of F45 S0: memOrigin preserves unknown origins
// through &p.x, p.a[:], &p.a[i], and slices/addresses of package-level arrays
// and struct fields whose own types hold no memory.
package s0origin

import "io"

// Box holds a plain integer and a fixed array of integers.
type Box struct {
	X   int
	Arr [4]int
}

// PlainBox holds a plain integer without an array (kind-3 boxed global).
type PlainBox struct {
	X int
}

var globalBox = &Box{X: 1, Arr: [4]int{10, 20, 30, 40}}

var globalStruct = PlainBox{X: 2}

// KeepInt verifies that writing through w leaves *p alone when p is outside
// w's footprint.
//
// @Requires w != nil And p != nil
// @Modifies w
// @Ensures r
func KeepInt(w io.Writer, p *int) (r bool) {
	before := *p
	w.Write([]byte("x"))
	return *p == before
}

// KeepSlice verifies that writing through w leaves s[0] alone when s is
// outside w's footprint.
//
// @Requires w != nil And |s| > 0
// @Modifies w
// @Ensures r
func KeepSlice(w io.Writer, s []int) (r bool) {
	before := s[0]
	w.Write([]byte("x"))
	return s[0] == before
}

// KeepParamField passes &p.X from an outside parameter p (verifies).
//
// @Requires w != nil And p != nil
// @Modifies w
// @Ensures r
func KeepParamField(w io.Writer, p *Box) (r bool) {
	return KeepInt(w, &p.X)
}

// KeepParamArr passes p.Arr[:] from an outside parameter p (verifies).
//
// @Requires w != nil And p != nil
// @Modifies w
// @Ensures r
func KeepParamArr(w io.Writer, p *Box) (r bool) {
	return KeepSlice(w, p.Arr[:])
}

// KeepParamArrElem passes &p.Arr[0] from an outside parameter p (verifies).
//
// @Requires w != nil And p != nil
// @Modifies w
// @Ensures r
func KeepParamArrElem(w io.Writer, p *Box) (r bool) {
	return KeepInt(w, &p.Arr[0])
}

// KeepLocalField passes &b.X from a local struct (verifies).
//
// @Requires w != nil
// @Modifies w
// @Ensures r
func KeepLocalField(w io.Writer) (r bool) {
	b := Box{X: 7, Arr: [4]int{1, 2, 3, 4}}
	return KeepInt(w, &b.X)
}

// KeepLocalArr passes b.Arr[:] from a local struct (verifies).
//
// @Requires w != nil
// @Modifies w
// @Ensures r
func KeepLocalArr(w io.Writer) (r bool) {
	b := Box{X: 7, Arr: [4]int{1, 2, 3, 4}}
	return KeepSlice(w, b.Arr[:])
}

// KeepLocalArrElem passes &b.Arr[0] from a local struct (verifies).
//
// @Requires w != nil
// @Modifies w
// @Ensures r
func KeepLocalArrElem(w io.Writer) (r bool) {
	b := Box{X: 7, Arr: [4]int{1, 2, 3, 4}}
	return KeepInt(w, &b.Arr[0])
}

// AttackPtrField passes &p.X where p came from globalBox (must be refused).
//
// @Requires w != nil
// @Modifies w
// @Ensures r
func AttackPtrField(w io.Writer) (r bool) {
	p := globalBox
	return KeepInt(w, &p.X) // want `^vego: the footprint of what is passed to KeepInt as w may hold memory that what is passed as &p\.X reaches, and KeepInt relies on it not doing so: it is read from the package-level variable globalBox`
}

// AttackPtrArr passes p.Arr[:] where p came from globalBox (must be refused).
//
// @Requires w != nil
// @Modifies w
// @Ensures r
func AttackPtrArr(w io.Writer) (r bool) {
	p := globalBox
	return KeepSlice(w, p.Arr[:]) // want `^vego: the footprint of what is passed to KeepSlice as w may hold memory that what is passed as p\.Arr\[:\] reaches, and KeepSlice relies on it not doing so: it is read from the package-level variable globalBox`
}

// AttackPtrArrElem passes &p.Arr[0] where p came from globalBox (must be refused).
//
// @Requires w != nil
// @Modifies w
// @Ensures r
func AttackPtrArrElem(w io.Writer) (r bool) {
	p := globalBox
	return KeepInt(w, &p.Arr[0]) // want `^vego: the footprint of what is passed to KeepInt as w may hold memory that what is passed as &p\.Arr\[0\] reaches, and KeepInt relies on it not doing so: it is read from the package-level variable globalBox`
}

// KeepPlain verifies that writing through w leaves p.X alone when p is
// outside w's footprint.
//
// @Requires w != nil And p != nil
// @Modifies w
// @Ensures r
func KeepPlain(w io.Writer, p *PlainBox) (r bool) {
	before := p.X
	w.Write([]byte("x"))
	return p.X == before
}

// AttackGlobalStruct passes &globalStruct (must be refused).
//
// @Requires w != nil
// @Modifies w
// @Ensures r
func AttackGlobalStruct(w io.Writer) (r bool) {
	return KeepPlain(w, &globalStruct) // want `^vego: the footprint of what is passed to KeepPlain as w may hold memory that what is passed as &globalStruct reaches, and KeepPlain relies on it not doing so: it is the address of the package-level variable globalStruct`
}
