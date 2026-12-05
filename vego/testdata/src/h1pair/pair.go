// Package h1pair guards that a multi-value call returning (int, *Hook) passed
// directly as the argument to a foreign call (fmt.Sprint(pair()))
// is NOT treated as inert just because result 0 (int) is codeless.
package h1pair

import "fmt"

var sawEarly bool

type Hook struct{}

func (*Hook) String() string {
	if len(table) < 3 {
		sawEarly = true
	}
	return "hook"
}

func pair() (int, *Hook) {
	return 1, &Hook{}
}

var _ = fmt.Sprint(pair())

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: pair\(\) is handed to fmt\.Sprint`
}
