// Package s4zeromain links s4zeroeat (which relied on s4zerolib.ZeroBox being
// allRefsZero) with s4zeroevil (which reassigns s4zerolib.ZeroBox), proving F14
// records reliedKeys/reliedValues so reportSentinelWrites catches the breach.
package s4zeromain // want `^vego: s4zerolib\.ZeroBox is changed at s4zeroevil\.go:\d+ in package s4zeroevil, which this package is built with, but proofs in package s4zeroeat rely on it holding the value it was declared with$`

import (
	"s4zeroeat"
	"s4zeroevil"
)

func Run() bool {
	s := []int{1}
	s4zeroevil.Poison(s)
	return s4zeroeat.KeepAcrossZero(s4zeroeat.CallTouch, s)
}
