// Package h1reliedq reassigns h1reliedlib.ErrSample in init, which must be
// reported in h1reliedmain against h1reliedp's F4 reliance.
package h1reliedq

import (
	"errors"
	"h1reliedlib"
)

func init() {
	h1reliedlib.ErrSample = errors.New("mutated")
}
