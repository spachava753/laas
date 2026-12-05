// Package h1reflectembed guards F15 Route A: a user struct embedding
// reflect.Type can override String()/Kind()/Elem() and run package code during
// init before package variables are initialised.
package h1reflectembed

import "reflect"

var sawEarly bool

type panicType struct{ reflect.Type }

func (panicType) String() string {
	if len(table) < 3 {
		sawEarly = true
	}
	return "boom"
}

func makeEvil() reflect.Type {
	return panicType{}
}

var _ = makeEvil().String()

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: a function value or an interface method is called`
}
