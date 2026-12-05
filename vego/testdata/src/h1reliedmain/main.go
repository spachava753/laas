// Package h1reliedmain builds both h1reliedp (which relies on
// h1reliedlib.ErrSample via F4 hiddenInitCode reliance) and h1reliedq (which
// reassigns h1reliedlib.ErrSample).
package h1reliedmain // want `^vego: h1reliedlib\.ErrSample is changed at q\.go:\d+ in package h1reliedq, which this package is built with, but proofs in package h1reliedp rely on it being the error it was declared with$`

import (
	"h1reliedp"
	_ "h1reliedq"
)

// @Ensures True
func Run() (r int) {
	return h1reliedp.Third()
}
