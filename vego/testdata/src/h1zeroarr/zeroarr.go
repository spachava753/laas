// Package h1zeroarr tests F3 of F45: [0]Hook is NOT codeless because
// reflect.TypeOf([0]Hook{}).Elem() can invoke Hook.Fire() during init.
package h1zeroarr

import "h1helper"

var sawEarly bool

type Hook struct{}

func (Hook) Fire() {
	if len(table) < 3 {
		sawEarly = true
	}
}

var _ = h1helper.CallOnZero([0]Hook{})

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: \[0\]Hook\{\} is handed to h1helper\.CallOnZero`
}
