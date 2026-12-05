// Package s2f10mid writes s2f10lib.G.Fn (making s2f10lib.G escape even though
// s2f10lib itself published ReadOnly["G"] == true) and calls it from FireG.
package s2f10mid

import "s2f10lib"

// Ping makes s2f10mid publish runs summaries.
//
// @Ensures True
func Ping() {}

// Install sets s2f10lib.G.Fn (not verified, escapes s2f10lib.G).
func Install(fn s2f10lib.Event) {
	s2f10lib.G.Fn = fn
}

// FireG calls s2f10lib.G.Fn if set. Because s2f10lib.G escapes in Install,
// holdsSetCode(s2f10lib.G) must be true so FireG's runsSet summary is ambient.
//
// @Ensures True
func FireG() {
	if s2f10lib.G != nil && s2f10lib.G.Fn != nil {
		s2f10lib.G.Fn(0)
	}
}
