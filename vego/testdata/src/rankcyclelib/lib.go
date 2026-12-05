// Package rankcyclelib exports a rank-bounded io.Writer decorator, a
// rank-bounded Write helper, and an unverified error inspector for Step 2
// cross-package tests.
package rankcyclelib

import "io"

type libWriter struct {
	w   io.Writer
	tag int
}

// @Requires l != nil And l.w != nil And 0 <= |p|
// @Modifies l.w
// @Ensures 0 <= n And n <= |p| And (n < |p| -> err != nil)
func (l *libWriter) Write(p []byte) (n int, err error) {
	return l.w.Write(p)
}

// NewLibWriter wraps w in a rank-bounded unexported writer.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func NewLibWriter(w io.Writer) (out io.Writer) {
	return &libWriter{w: w}
}

// WriteTag writes a single tag byte through w.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func WriteTag(w io.Writer, b byte) {
	_, _ = w.Write([]byte{b})
}

// InspectErr asserts err to an interface with Bump() and calls it if present.
// Used by rankcyclebad to test D7 concrete error conversion (MyErr.Bump -> Loop).
func InspectErr(err error) {
	if b, ok := err.(interface{ Bump() }); ok {
		b.Bump()
	}
}
