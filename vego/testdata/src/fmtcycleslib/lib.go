package fmtcycleslib

import "fmt"

// Wrapper holds a fmt.Stringer and calls Inner.String() in its own String().
// Used to test S2-1 ("not under runs is NOT not run"): a trust entry with
// modifies: [] and no runs MUST NOT treat (*Wrapper).String as pure.
type Wrapper struct {
	Inner fmt.Stringer
}

func (w *Wrapper) String() string {
	if w == nil || w.Inner == nil {
		return ""
	}
	return w.Inner.String()
}
