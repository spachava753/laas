// Package s4zeroevil reassigns s4zerolib.ZeroBox, violating the F14 reliance
// that s4zeroeat recorded when skipping s4zerolib.ZeroBox via allRefsZero.
package s4zeroevil

import "s4zerolib"

func Poison(s []int) {
	s4zerolib.ZeroBox = s4zerolib.Box{Data: s}
}
