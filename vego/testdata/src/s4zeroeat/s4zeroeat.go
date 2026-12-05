// Package s4zeroeat verifies KeepAcrossZero relying on s4zerolib.ZeroBox being
// allRefsZero (skipped by F14 with reliedKeys/reliedValues recorded).
package s4zeroeat

import "s4zerolib"

// @Ensures True
type Hook func()

func CallTouch() {
	s4zerolib.TouchZero()
}

// @Requires cb != nil And |s| > 0
// @Ensures r
func KeepAcrossZero(cb Hook, s []int) (r bool) {
	before := s[0]
	cb()
	return s[0] == before
}
