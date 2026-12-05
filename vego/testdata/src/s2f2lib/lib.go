// Package s2f2lib guards the S0 carry-forward note #2 (F2 + F8 interaction):
// in a package with pv.hidden != "", an unexported bad variable aliased by an
// exported variable must still be checked by checkValueInitialisers and its
// failure propagated to the exported alias.
package s2f2lib

func hiddenTrigger() int {
	var fn func() int
	if fn != nil {
		return fn()
	}
	return 0
}

var _ = hiddenTrigger()

// Pos returns a positive number.
//
// @Ensures r > 0
type Pos func() (r int)

type Holder struct {
	Fn Pos
}

// badLocal is unexported and violates Pos; ExportedAlias aliases it.
var badLocal Pos = func() int { return -1 }

var ExportedAlias = badLocal

// badHolderLocal is unexported and holds a bad Pos; ExportedHolder aliases it.
var badHolderLocal = Holder{Fn: func() int { return -1 }}

var ExportedHolder = badHolderLocal

// GoodPos satisfies Pos.
//
// @Ensures r = 1
func goodOne() (r int) { return 1 }

var goodLocal Pos = goodOne

var ExportedGood = goodLocal
