// Package s0inertok tests the clean twin of s0inert: a logger built over inert
// operands (io.Discard) passed to s0inertq.Poke, and a logger over a local
// tally that is NOT handed to another package during init, both leave table
// settled.
package s0inertok

import (
	"io"
	"log"
	"s0inertq"
)

type cleanTally struct{}

func (*cleanTally) Write(p []byte) (int, error) { return len(p), nil }

var inertLogger = log.New(io.Discard, "", 0)

var _ = s0inertq.Poke(inertLogger)

var unhandedLogger = log.New(&cleanTally{}, "", 0)

// buildTable returns three elements.
//
// @Ensures |t| = 3
func buildTable() (t []int) {
	return []int{1, 2, 3}
}

var table = buildTable()

// third reads table[2] cleanly.
//
// @Ensures True
func third() (r int) {
	return table[2]
}
