// Package rankcycleunannotlib tests S2-2: an unannotated exported method on an
// unexported struct calling an unannotated slice-mutating helper MUST export
// UnrankedMethods = true so verified importers cannot bypass the cycle.
package rankcycleunannotlib

// Anchor ensures this package publishes its runsIndexFact.
//
// @Ensures r = x
func Anchor(x int) (r int) { return x }

// UnannotRunner is a callback interface implemented by both unannotated code
// here and verified code in rankcycleunannotclient.
type UnannotRunner interface {
	// @Requires True
	// @Ensures True
	Run()
}

func setRunnerSlice(bs []UnannotRunner, r UnannotRunner) {
	if len(bs) > 0 {
		bs[0] = r
	}
}

type sneakyRunner struct{}

// Run is unannotated and mutates a local slice through unannotated setRunnerSlice.
func (e *sneakyRunner) Run() {
	bs := make([]UnannotRunner, 1)
	setRunnerSlice(bs, e)
	if bs[0] != nil {
		bs[0].Run()
	}
}

type unannotPlain struct {
	r UnannotRunner
}

// Run is unannotated (not verified), so it must still export UnrankedMethods = true (S2-2a).
func (u *unannotPlain) Run() {
	if u.r != nil {
		u.r.Run()
	}
}
