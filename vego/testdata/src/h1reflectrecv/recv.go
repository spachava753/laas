// Package h1reflectrecv guards inert(sel.X) with MethodVal: passing
// reflect.ValueOf(Hook{}).Type() to a foreign package during init must be
// caught as hidden init code.
package h1reflectrecv

import (
	"h1helper"
	"reflect"
)

var sawEarly bool

type Hook struct{}

func (Hook) Fire() {
	if len(table) < 3 {
		sawEarly = true
	}
}

var hookType = reflect.ValueOf(Hook{}).Type()

var _ = h1helper.CallOnType(hookType)

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: hookType is handed to h1helper\.CallOnType`
}
