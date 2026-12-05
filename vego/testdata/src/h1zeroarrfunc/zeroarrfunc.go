// Package h1zeroarrfunc tests F3 of F45 on [0]func(Hook): reflection can
// inspect .Elem().In(0) and invoke Hook.Fire() during init.
package h1zeroarrfunc

import "h1helper"

var sawEarly bool

type Hook struct{}

func (Hook) Fire() {
	if len(table) < 3 {
		sawEarly = true
	}
}

var _ = h1helper.CallOnZeroFunc([0]func(Hook){})

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: \[0\]func\(Hook\)\{\} is handed to h1helper\.CallOnZeroFunc`
}
