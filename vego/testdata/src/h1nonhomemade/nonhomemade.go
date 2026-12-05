// Package h1nonhomemade tests F5 rule 2: a wrapped sentinel holding an
// own-package error type is in pv.sentinels but NOT pv.homemade, so formatting
// it during init must be flagged.
package h1nonhomemade

import "fmt"

var sawEarly bool

type localErr struct{}

func (localErr) Error() string {
	if len(table) < 3 {
		sawEarly = true
	}
	return "local"
}

var errWrap = fmt.Errorf("wrap: %w", localErr{})

var _ = fmt.Sprintf("%v", errWrap)

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: localErr\{\} is handed to fmt\.Errorf`
}
