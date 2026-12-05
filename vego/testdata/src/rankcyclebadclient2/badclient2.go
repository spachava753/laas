// Package rankcyclebadclient2 tests 1-hop D6: a rank-bounded local decorator
// MUST be refused (both on direct c.w.Write and on trusted io.WriteString)
// when an imported package exports an unranked Write implementation.
package rankcyclebadclient2

import (
	"io"
	"rankcyclebadlib"
)

// UseBad references rankcyclebadlib.
//
// @Ensures r = x
func UseBad(x int) (r int) {
	return rankcyclebadlib.Anchor(x)
}

type clientDirectWrap struct {
	w io.Writer
}

// @Requires c != nil And c.w != nil And 0 <= |p|
// @Modifies c.w
// @Ensures 0 <= n And n <= |p|
func (c *clientDirectWrap) Write(p []byte) (n int, err error) {
	return c.w.Write(p) // want `this call may not end`
}

type clientStrWrap struct {
	w io.Writer
	s string
}

// @Requires c != nil And c.w != nil And 0 <= |p| And |c.s| <= 8
// @Modifies c.w
// @Ensures 0 <= n And n <= |p|
func (c *clientStrWrap) Write(p []byte) (n int, err error) {
	_, _ = io.WriteString(c.w, c.s) // want `this call may not end`
	return len(p), nil
}
