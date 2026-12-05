// Package step2imp declares an error type whose Is method calls Ping on a
// held interface, to verify that errors.Is follows visible implementations
// of Is (F43, step 2).
package step2imp

// Pinger pings.
type Pinger interface {
	// @Ensures True
	Ping() (n int)
}

// ImpErr calls P.Ping from Is; it is not verified.
type ImpErr struct{ P Pinger }

func (e ImpErr) Error() string { return "imp" }

func (e ImpErr) Is(error) bool {
	if e.P != nil {
		e.P.Ping()
	}
	return false
}

// Plain is verified so that the package builds its call graph.
//
// @Ensures True
func Plain() (n int) { return 0 }
