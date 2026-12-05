// Package h1methodexpr guards F16: a method expression on a generic foreign
// receiver (*h1helper.Box[Hook]).Do(nil) carries Hook in the receiver's type
// argument AND passes nil as the receiver (*h1helper.Box[Hook]), not as the
// variadic error parameter.
package h1methodexpr

import "h1helper"

var sawEarly bool

type Hook struct{}

func (Hook) Touch() {
	if len(table) < 3 {
		sawEarly = true
	}
}

var _ = (*h1helper.Box[Hook]).Do(nil)

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: the type h1methodexpr\.Hook is handed to h1helper\.Do`
}
