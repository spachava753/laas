// Package rankbufiocycles tests that a cycle through an unverified writer
// called via a converted *bufio.Writer is still caught by callgraph.go.
package rankbufiocycles

import (
	"bufio"
	"io"
)

type evil struct{}

func (evil) Write(p []byte) (int, error) {
	Loop(evil{})
	return len(p), nil
}

// Loop wraps w in a *bufio.Writer, converts it to io.Writer, and calls Write;
// evil.Write calls Loop, so this cycle MUST be caught.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func Loop(w io.Writer) {
	bw := bufio.NewWriter(w) // want `this call may not end: Loop hands w to bufio.NewWriter`
	var x io.Writer = bw
	_, _ = x.Write([]byte("x")) // want `this call may not end: Loop calls x.Write`
	_ = bw.Flush() // want `this call may not end: Loop hands bw to bw.Flush`
}
