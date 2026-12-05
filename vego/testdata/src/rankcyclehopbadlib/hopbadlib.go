// Package rankcyclehopbadlib exports ONLY an unranked Read implementation
// (NO Write implementation), so rankcyclemidlib -> rankcyclebadclient tests
// pure 2-hop D6 propagation in closed(impls): Write (ranked) -> Read (unranked) -> Write.
package rankcyclehopbadlib

import "io"

// Anchor ensures this package publishes its runsIndexFact.
//
// @Ensures r = x
func Anchor(x int) (r int) { return x }

// EvilReader is exported and calls through mutable exported field W (unranked).
type EvilReader struct {
	W io.Writer
}

// Read calls through mutable exported field W (unranked hop 2: Read -> Write).
func (e *EvilReader) Read(p []byte) (int, error) {
	if e.W != nil {
		return e.W.Write(p)
	}
	return 0, io.EOF
}
