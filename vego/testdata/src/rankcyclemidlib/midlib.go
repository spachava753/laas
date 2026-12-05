// Package rankcyclemidlib defines a rank-bounded Write implementation that
// calls io.Reader.Read, while transitively importing rankcyclehopbadlib whose
// Read implementation is unranked and calls Write (testing pure 2-hop D6
// propagation in closed(impls): Write is ranked in midlib, Read is unranked).
package rankcyclemidlib

import (
	"io"
	"rankcyclehopbadlib"
)

// KeepImport references rankcyclehopbadlib so its runsIndexFact is visible.
//
// @Ensures r = x
func KeepImport(x int) (r int) {
	return rankcyclehopbadlib.Anchor(x)
}

type midWriter struct {
	r io.Reader
}

// Write calls r.Read on an immutable field (hop 1: ranked Write -> Read).
// Note: rankcyclehopbadlib.EvilReader.Read is unranked (hop 2: Read -> Write).
//
// @Requires m != nil And m.r != nil And |p| > 0
// @Modifies m.r, p
// @Ensures 0 <= n And n <= |p|
func (m *midWriter) Write(p []byte) (n int, err error) {
	return m.r.Read(p) // want `this call may not end`
}
