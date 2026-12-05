// Package s0inertq is not verified. Poke prints to a *log.Logger when handed one.
package s0inertq

import "log"

// Poke calls l.Print if x is a *log.Logger.
func Poke(x any) int {
	if l, ok := x.(*log.Logger); ok && l != nil {
		l.Print("hi")
	}
	return 0
}
