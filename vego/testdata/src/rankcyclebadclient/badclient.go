// Package rankcyclebadclient tests D6: a rank-bounded local decorator MUST
// still be refused when an imported package (or a 2-hop transitive closure
// in closed(impls)) has an unranked implementation that can call back.
package rankcyclebadclient

import (
	"io"
	"rankcyclemidlib"
)

// UseMid references rankcyclemidlib.
//
// @Ensures r = x
func UseMid(x int) (r int) {
	return rankcyclemidlib.KeepImport(x)
}

type clientWrap struct {
	w io.Writer
}

// Write MUST be refused because rankcyclemidlib/rankcyclebadlib expose an
// unranked Write/Read chain back to Write (D6).
//
// @Requires c != nil And c.w != nil And 0 <= |p|
// @Modifies c.w
// @Ensures 0 <= n And n <= |p|
func (c *clientWrap) Write(p []byte) (n int, err error) {
	return c.w.Write(p) // want `this call may not end`
}

type clientStrWrap struct {
	w io.Writer
	s string
}

// Write MUST be refused even via trusted io.WriteString because claimedOut
// hits the unranked imported Write key (D6).
//
// @Requires c != nil And c.w != nil And 0 <= |p| And |c.s| <= 8
// @Modifies c.w
// @Ensures 0 <= n And n <= |p|
func (c *clientStrWrap) Write(p []byte) (n int, err error) {
	_, _ = io.WriteString(c.w, c.s) // want `this call may not end`
	return len(p), nil
}
