// Package h1typednil tests F5 rule 1: a typed nil pointer *Hook boxed into any
// still carries (*Hook).String(), which fmt.Sprintf calls during init.
package h1typednil

import "fmt"

var sawEarly bool

type Hook struct{}

func (*Hook) String() string {
	if len(table) < 3 {
		sawEarly = true
	}
	return "hook"
}

func nilHook() *Hook {
	var p *Hook = nil
	return p
}

func run() int {
	p := nilHook()
	_ = fmt.Sprintf("%v", p)
	return 0
}

var _ = run()

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: p is handed to fmt\.Sprintf`
}
