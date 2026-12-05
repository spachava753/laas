// Package s0inert tests the inert(call) soundness fix in F45 S0: log.New
// keeps &tally{} without running it during log.New, so passing l to another
// package during init must still be flagged as hidden init code.
package s0inert

import (
	"log"
	"s0inertq"
)

var sawEarly bool

type tally struct{}

func (*tally) Write(p []byte) (int, error) {
	if len(table) < 3 {
		sawEarly = true
	}
	return len(p), nil
}

var l = log.New(&tally{}, "", 0)

var _ = s0inertq.Poke(l)

// buildTable returns three elements.
//
// @Ensures |t| = 3
func buildTable() (t []int) {
	return []int{1, 2, 3}
}

var table = buildTable()

// third reads table[2], which must be refused because l was handed to s0inertq.Poke.
//
// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: l is handed to s0inertq\.Poke, which may call back into this package`
}
