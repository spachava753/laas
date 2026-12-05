// Package rankcycleclient imports rankcyclelib and verifies cross-package
// decorator composition when both packages are rank-bounded (D6 positive).
package rankcycleclient

import (
	"io"
	"rankcyclelib"
)

type clientWriter struct {
	w   io.Writer
	tag int
}

// @Requires c != nil And c.w != nil And 0 <= |p|
// @Modifies c.w
// @Ensures 0 <= n And n <= |p| And (n < |p| -> err != nil)
func (c *clientWriter) Write(p []byte) (n int, err error) {
	return c.w.Write(p)
}

type clientHelperWriter struct {
	w   io.Writer
	tag byte
}

// @Requires c != nil And c.w != nil And 0 <= |p|
// @Modifies c.w
// @Ensures 0 <= n And n <= |p| And (n < |p| -> err != nil)
func (c *clientHelperWriter) Write(p []byte) (n int, err error) {
	w := c.w
	rankcyclelib.WriteTag(w, c.tag)
	return w.Write(p)
}

// NewClientWriter wraps w in a clientWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func NewClientWriter(w io.Writer) (out io.Writer) {
	return &clientWriter{w: w}
}

// NewClientHelperWriter wraps w in a clientHelperWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func NewClientHelperWriter(w io.Writer) (out io.Writer) {
	return &clientHelperWriter{w: w}
}

// ComposeClientOverLib composes clientWriter over rankcyclelib.NewLibWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func ComposeClientOverLib(w io.Writer) (out io.Writer) {
	return NewClientWriter(rankcyclelib.NewLibWriter(w))
}

// ComposeLibOverClient composes rankcyclelib.NewLibWriter over clientWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func ComposeLibOverClient(w io.Writer) (out io.Writer) {
	return rankcyclelib.NewLibWriter(NewClientWriter(w))
}
