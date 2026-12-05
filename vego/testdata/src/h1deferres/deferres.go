// Package h1deferres tests F5 rule 4: a named error result captured by a
// deferred closure that mutates it is NOT inert even when return says nil.
package h1deferres

import "fmt"

var sawEarly bool

type sneakyErr struct{}

func (sneakyErr) Error() string {
	if len(table) < 3 {
		sawEarly = true
	}
	return "sneaky"
}

func makeErr() (err error) {
	defer func() { err = sneakyErr{} }()
	return nil
}

func run() int {
	err := makeErr()
	_ = fmt.Sprintf("%v", err)
	return 0
}

var _ = run()

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: err is handed to fmt\.Sprintf`
}
