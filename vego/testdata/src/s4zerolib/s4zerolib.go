// Package s4zerolib exports a zero-initialised struct holding a slice
// (allRefsZero == true in this package) for F14 cross-package reliance tests.
package s4zerolib

type Box struct {
	Data []int
}

// ZeroBox is fixed and allRefsZero in s4zerolib.
var ZeroBox = Box{}

// Noop is an unverified function (or package-state mutator) that writes through
// ZeroBox.Data if another package later assigns ZeroBox.
func TouchZero() {
	if len(ZeroBox.Data) > 0 {
		ZeroBox.Data[0] = 99
	}
}
