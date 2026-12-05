// Package rankcycleunannotclient tests S2-2: importing rankcycleunannotlib
// must refuse a verified UnannotRunner decorator because sneakyRunner.Run in
// rankcycleunannotlib is unannotated and unranked.
package rankcycleunannotclient

import "rankcycleunannotlib"

// UseAnchor references rankcycleunannotlib.
//
// @Ensures r = x
func UseAnchor(x int) (r int) {
	return rankcycleunannotlib.Anchor(x)
}

type clientRunner struct {
	r rankcycleunannotlib.UnannotRunner
}

// Run MUST be refused because rankcycleunannotlib's unannotated Run methods are unranked (S2-2).
//
// @Requires c != nil And c.r != nil
// @Ensures True
func (c *clientRunner) Run() {
	c.r.Run() // want `this call may not end`
}
