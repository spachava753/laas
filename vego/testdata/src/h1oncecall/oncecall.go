// Package h1oncecall guards that a sync.OnceValue closure handed to another
// package during init is caught as hidden init code.
package h1oncecall

import (
	"h1helper"
	"sync"
)

var sawEarly bool

type checker interface{ check() }

type probe struct{}

func (probe) check() {
	if len(table) < 3 {
		sawEarly = true
	}
}

var lazy = sync.OnceValue(func() int {
	var c checker = probe{}
	c.check()
	return 0
})

var _ = h1helper.RunInt(lazy)

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: lazy is handed to h1helper\.RunInt`
}
