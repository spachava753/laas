// Package s2f7 guards F7 of F45: initialiserWhy must be enforced in
// boxedPointer (body read, &box, write), locateBoxed, and locateAssigned.
package s2f7

// Pos returns a positive number.
//
// @Ensures r > 0
type Pos func() (r int)

type Holder struct {
	N  int
	Fn Pos
}

// badBox has a failing initialiser and its address is taken (kind-3 boxed).
var badBox = Holder{N: 1, Fn: func() int { return -1 }}

// badBoxFn is a kind-3 boxed function variable with a failing initialiser.
var badBoxFn Pos = func() int { return -1 }

// badAssigned is a kind-2 assigned Holder with a failing initialiser.
var badAssigned = Holder{N: 1, Fn: func() int { return -1 }}

func takeAddrs() (*Holder, *Pos) {
	return &badBox, &badBoxFn
}

func mutateAssigned() {
	badAssigned.N = 2
}

// ReadBox reads badBox directly in a body.
//
// @Ensures r > 0
func ReadBox(_ int) (r int) {
	if badBox.Fn == nil { // want `^vego: cannot verify ReadBox: badBox cannot be relied on: its initialiser does not verify`
		return 1
	}
	return badBox.Fn()
}

// AddrBox takes &badBox and calls through the pointer.
//
// @Ensures r > 0
func AddrBox(_ int) (r int) {
	p := &badBox // want `^vego: cannot verify AddrBox: badBox cannot be relied on: its initialiser does not verify`
	if p.Fn == nil {
		return 1
	}
	return p.Fn()
}

// AddrBoxFn takes &badBoxFn and calls through the pointer.
//
// @Ensures r > 0
func AddrBoxFn(_ int) (r int) {
	p := &badBoxFn // want `^vego: cannot verify AddrBoxFn: badBoxFn cannot be relied on: its initialiser does not verify`
	if *p == nil {
		return 1
	}
	return (*p)()
}

// WriteBox partially writes badBox.N.
//
// @Modifies badBox
// @Ensures True
func WriteBox() {
	badBox.N = 5 // want `^vego: cannot verify WriteBox: badBox cannot be relied on: its initialiser does not verify`
}

// specBox mentions badBox in an annotation (locateBoxed).
//
// @Requires badBox.N >= 0 // want `^vego: in Requires annotation: badBox cannot be relied on: its initialiser does not verify`
// @Ensures True
func specBox() {}

// specAssigned mentions badAssigned in an annotation (locateAssigned).
//
// @Requires badAssigned.N >= 0 // want `^vego: in Requires annotation: badAssigned cannot be relied on: its initialiser does not verify`
// @Ensures True
func specAssigned() {}
