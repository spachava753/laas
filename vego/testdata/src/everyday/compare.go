package everyday

import "errors"

// --- Struct == and != ---

// StructEq verifies equality on a plain struct.
//
// @Requires a.X = b.X And a.Y = b.Y
// @Ensures r = True
func StructEq(a, b Point) (r bool) {
	return a == b
}

// StructNeq verifies inequality when one field differs.
//
// @Requires a.X != b.X
// @Ensures r = True
func StructNeq(a, b Point) (r bool) {
	return a != b
}

// StructEqWrong fails when only one field is known equal.
//
// @Requires a.X = b.X
// @Ensures r = True
func StructEqWrong(a, b Point) (r bool) {
	return a == b // want `vego: postcondition may not hold: r = True`
}

type Nested struct {
	P    Point
	Name string
	Ref  *Inner
}

// NestedStructEq verifies equality on nested structs with strings and pointers.
//
// @Requires a.P.X = b.P.X And a.P.Y = b.P.Y And a.Name = b.Name And a.Ref = b.Ref
// @Ensures r = True
func NestedStructEq(a, b Nested) (r bool) {
	return a == b
}

// NestedStructNeqWrong catches a false inequality claim.
//
// @Requires a.P.X = b.P.X And a.P.Y = b.P.Y And a.Name = b.Name And a.Ref = b.Ref
// @Ensures r = True
func NestedStructNeqWrong(a, b Nested) (r bool) {
	return a != b // want `vego: postcondition may not hold: r = True`
}

type WithBlank struct {
	_ any
	X int
}

// StructBlankSkipped verifies Go skips blank fields in == (no panic even if _ holds a slice).
//
// @Requires a.X = b.X
// @Ensures r = True
func StructBlankSkipped(a, b WithBlank) (r bool) {
	return a == b
}

// EmptyStructEq verifies empty struct values are always equal.
//
// @Ensures r = True
func EmptyStructEq(a, b struct{}) (r bool) {
	return a == b
}

type WithFloat struct {
	X int
	F float64
}

// StructFloatNotReflexive does NOT falsely prove a == a when a struct has a float64 (NaN).
//
// @Ensures r = True
func StructFloatNotReflexive(a WithFloat) (r bool) {
	return a == a // want `vego: postcondition may not hold: r = True`
}

// StructFloatDiffInt still proves a != b when a non-float field differs.
//
// @Requires a.X != b.X
// @Ensures r = True
func StructFloatDiffInt(a, b WithFloat) (r bool) {
	return a != b
}

type WithZeroPtr struct {
	X int
	Z *struct{}
}

// StructZeroPtrNilEq proves equality when both zero-size pointers are nil.
//
// @Requires a.X = b.X And a.Z = nil And b.Z = nil
// @Ensures r = True
func StructZeroPtrNilEq(a, b WithZeroPtr) (r bool) {
	return a == b
}

// StructZeroPtrNilNeq proves inequality when one zero-size pointer is nil and the other is not.
//
// @Requires a.X = b.X And a.Z = nil And b.Z != nil
// @Ensures r = True
func StructZeroPtrNilNeq(a, b WithZeroPtr) (r bool) {
	return a != b
}

// StructZeroPtrNonNilOpaque does NOT falsely prove two non-nil *struct{} fields are equal.
//
// @Requires a.X = b.X And a.Z != nil And b.Z != nil
// @Ensures r = True
func StructZeroPtrNonNilOpaque(a, b WithZeroPtr) (r bool) {
	return a == b // want `vego: postcondition may not hold: r = True`
}

// StructZeroPtrNonNilNotUnequal does NOT falsely prove two non-nil *struct{} fields are unequal.
//
// @Requires a.X = b.X And a.Z != nil And b.Z != nil
// @Ensures r = True
func StructZeroPtrNonNilNotUnequal(a, b WithZeroPtr) (r bool) {
	return a != b // want `vego: postcondition may not hold: r = True`
}

type BigWithZero struct {
	X int
	E struct{}
}

// StructZeroPtrTwoHeapStructs does NOT falsely prove &b1.E != &b2.E on two distinct heap structs (M5).
//
// @Ensures r = True
func StructZeroPtrTwoHeapStructs() (r bool) {
	b1 := &BigWithZero{X: 1}
	b2 := &BigWithZero{X: 1}
	a := WithZeroPtr{X: 1, Z: &b1.E}
	b := WithZeroPtr{X: 1, Z: &b2.E}
	return a != b // want `vego: postcondition may not hold: r = True`
}

type Tagged struct {
	Tag int
	Val any
}

// StructIfaceShortCircuit verifies that unequal earlier field short-circuits == before an uncomparable interface field.
//
// @Ensures r = False
func StructIfaceShortCircuit() (r bool) {
	a := Tagged{Tag: 1, Val: []int{1}}
	b := Tagged{Tag: 2, Val: []int{1}}
	return a == b
}

// StructIfacePanics catches a panic when earlier fields match and interface fields hold slices.
//
// @Ensures True
func StructIfacePanics() (r bool) {
	a := Tagged{Tag: 1, Val: []int{1}}
	b := Tagged{Tag: 1, Val: []int{1}}
	return a == b // want `a\.Val == b\.Val may panic`
}

// StructIfaceComparable verifies == when interface fields hold ints.
//
// @Ensures r = True
func StructIfaceComparable() (r bool) {
	a := Tagged{Tag: 1, Val: 5}
	b := Tagged{Tag: 1, Val: 5}
	return a == b
}

type WithError struct {
	Tag int
	Err error
}

// StructErrorNil verifies == when one error field is known nil.
//
// @Requires a.Tag = b.Tag And a.Err = nil And b.Err = nil
// @Ensures r = True
func StructErrorNil(a, b WithError) (r bool) {
	return a == b
}

// StructErrorMade verifies == when an error field holds a made error.
//
// @Ensures r = True
func StructErrorMade() (r bool) {
	e := errors.New("boom")
	a := WithError{Tag: 1, Err: e}
	b := WithError{Tag: 1, Err: e}
	return a == b
}

// StructErrorUnknownRefused refuses == when both error fields are unknown (may panic).
//
// @Requires a.Tag = b.Tag
// @Ensures True
func StructErrorUnknownRefused(a, b WithError) (r bool) {
	return a == b // want `comparing two errors can panic`
}

// StructErrorShortCircuit verifies an unequal earlier field guards a later unknown error field.
//
// @Requires a.Tag != b.Tag
// @Ensures r = False
func StructErrorShortCircuit(a, b WithError) (r bool) {
	return a == b
}

type BadErrorIface interface {
	error
	Extra() int
}

type WithBadHidden struct {
	X int
	E BadErrorIface
}

// StructBadHiddenRefused refuses == when a partHidden field may panic on ==.
//
// @Ensures True
func StructBadHiddenRefused(a, b WithBadHidden) (r bool) {
	return a == b // want `comparing values of type WithBadHidden is not supported: comparing field E`
}

// --- Array == and != ---

// UnrolledStructArrayEq verifies == on [2]Point.
//
// @Requires a[0].X = b[0].X And a[0].Y = b[0].Y And a[1].X = b[1].X And a[1].Y = b[1].Y
// @Ensures r = True
func UnrolledStructArrayEq(a, b [2]Point) (r bool) {
	return a == b
}

// UnrolledIfaceArrayShortCircuit verifies index 0 short-circuits before index 1 on [2]any.
//
// @Ensures r = False
func UnrolledIfaceArrayShortCircuit() (r bool) {
	a := [2]any{1, []int{1}}
	b := [2]any{2, []int{1}}
	return a == b
}

// UnrolledIfaceArrayPanics catches a panic at index 1 when index 0 matches.
//
// @Ensures True
func UnrolledIfaceArrayPanics() (r bool) {
	a := [2]any{1, []int{1}}
	b := [2]any{1, []int{1}}
	return a == b // want `a\[1\] == b\[1\] may panic`
}

// FloatArrayNotReflexive does NOT falsely prove [2]float64 equality with itself (NaN).
//
// @Ensures r = True
func FloatArrayNotReflexive(a [2]float64) (r bool) {
	return a == a // want `vego: postcondition may not hold: r = True`
}

// --- switch on struct, pointer, slice, and concrete-vs-interface ---

// SwitchStruct verifies switching on a struct value.
//
// @Ensures (p.X = 0 And p.Y = 0 -> r = 1) And (p.X = 1 And p.Y = 2 -> r = 2)
func SwitchStruct(p Point) (r int) {
	switch p {
	case Point{0, 0}:
		return 1
	case Point{1, 2}:
		return 2
	default:
		return 3
	}
}

// SwitchStructWrong fails when claiming the wrong branch result.
//
// @Requires p.X = 1 And p.Y = 2
// @Ensures r = 1
func SwitchStructWrong(p Point) (r int) {
	switch p {
	case Point{0, 0}:
		return 1
	case Point{1, 2}:
		return 2 // want `vego: postcondition may not hold: r = 1`
	default:
		return 3
	}
}

// SwitchPointer verifies switching on a struct pointer with nil and non-nil cases.
//
// @Ensures (p = nil -> r = 0) And (p != nil And p = q -> r = 1)
func SwitchPointer(p, q *Inner) (r int) {
	switch p {
	case nil:
		return 0
	case q:
		return 1
	default:
		return 2
	}
}

// SwitchBoxedPointer verifies switching on a boxed scalar pointer (*int).
//
// @Requires p != nil And p = q
// @Ensures r = 1
func SwitchBoxedPointer(p, q *int) (r int) {
	switch p {
	case nil:
		return 0
	case q:
		return 1
	default:
		return 2
	}
}

// SwitchStructWithIfaceCase verifies switching on a multi-leaf struct with an interface case.
//
// @Ensures r = 1
func SwitchStructWithIfaceCase() (r int) {
	var target any = Point{X: 3, Y: 4}
	p := Point{X: 3, Y: 4}
	switch p {
	case target:
		return 1
	default:
		return 0
	}
}

// SwitchSliceNil verifies switching on a slice with a nil case.
//
// @Ensures (s = nil -> r = 0) And (s != nil -> r = 1)
func SwitchSliceNil(s []int) (r int) {
	switch s {
	case nil:
		return 0
	default:
		return 1
	}
}
