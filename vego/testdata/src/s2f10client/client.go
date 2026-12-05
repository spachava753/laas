// Package s2f10client guards F10 of F45:
// 1. holdsSetCode must use readOnlyHere (not raw fact.ReadOnly), so
//    s2f10mid.FireG (which reads s2f10lib.G after s2f10mid escapes it) is
//    ambient and Loop's cycle through s2f10mid.FireG is caught.
// 2. refuseWriteThroughAs must refuse writing code through foreign globals
//    (Handlers["x"] = ..., Cfg.Fn = ...) with G2 D3's message BEFORE the
//    fixed-variable inMemory pass-through.
package s2f10client

import (
	"s2f10lib"
	"s2f10mid"
)

// Loop calls s2f10mid.FireG (no arguments, handsCode == false). Because
// s2f10mid.FireG is ambient (via holdsSetCode(s2f10lib.G)), vego must see the
// cycle back to exported Loop and require @Decreases.
//
// @Ensures True
func Loop(n int) {
	s2f10mid.FireG() // want `^vego: this call may not end: Loop calls s2f10mid\.FireG\(\)`
}

// SetHandler must be refused by G2 D3 in refuseWriteThroughAs.
//
// @Modifies s2f10lib.Handlers
// @Ensures True
func SetHandler() {
	s2f10lib.Handlers["x"] = func(int) {} // want `^vego: cannot verify SetHandler: s2f10lib\.Handlers\["x"\] writes code into the variable s2f10lib\.Handlers of package s2f10lib, and code of this package stored there would be run by that package at times no contract describes; keeping code to run later is not supported yet$`
}

// SetCfgFn must be refused by G2 D3 in refuseWriteThroughAs.
//
// @Modifies s2f10lib.Cfg
// @Ensures True
func SetCfgFn() {
	s2f10lib.Cfg.Fn = func(int) {} // want `^vego: cannot verify SetCfgFn: s2f10lib\.Cfg\.Fn writes code into the variable s2f10lib\.Cfg of package s2f10lib, and code of this package stored there would be run by that package at times no contract describes; keeping code to run later is not supported yet$`
}

// SetCfgN writes a dataType field (int) of s2f10lib.Cfg, which stays allowed.
//
// @Requires s2f10lib.Cfg != nil
// @Modifies s2f10lib.Cfg
// @Ensures s2f10lib.Cfg.N' = 9
func SetCfgN() {
	s2f10lib.Cfg.N = 9
}
