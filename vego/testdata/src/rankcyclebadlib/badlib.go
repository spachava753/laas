// Package rankcyclebadlib exports an unranked Write implementation so
// rankcyclebadclient2 can test 1-hop D6 unranked propagation (both direct
// interface call and trusted io.WriteString claimedOut).
package rankcyclebadlib

import "io"

// Anchor ensures this package publishes its runsIndexFact.
//
// @Ensures r = x
func Anchor(x int) (r int) { return x }

// EvilWriter is exported, so its field W is mutable and Write is unranked.
type EvilWriter struct {
	W io.Writer
}

// Write calls through mutable exported field W (unranked).
func (e *EvilWriter) Write(p []byte) (int, error) {
	if e.W != nil {
		return e.W.Write(p)
	}
	return len(p), nil
}
