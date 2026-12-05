// Package s2f2client imports s2f2lib and tries to read ExportedAlias and
// ExportedHolder, which alias unexported bad variables in a package with
// pv.hidden != "".
package s2f2client

import "s2f2lib"

// UseAlias must be refused because badLocal failed checkValueInitialisers.
//
// @Ensures r > 0
func UseAlias(_ int) (r int) {
	if s2f2lib.ExportedAlias == nil { // want `^vego: cannot verify UseAlias: s2f2lib\.ExportedAlias cannot be relied on: its initialiser does not verify`
		return 1
	}
	return s2f2lib.ExportedAlias()
}

// UseHolder must be refused because badHolderLocal failed checkValueInitialisers.
//
// @Ensures r > 0
func UseHolder(_ int) (r int) {
	if s2f2lib.ExportedHolder.Fn == nil { // want `^vego: cannot verify UseHolder: s2f2lib\.ExportedHolder cannot be relied on: its initialiser does not verify`
		return 1
	}
	return s2f2lib.ExportedHolder.Fn()
}

// UseGood verifies cleanly.
//
// @Ensures r > 0
func UseGood(_ int) (r int) {
	if s2f2lib.ExportedGood == nil {
		return 1
	}
	return s2f2lib.ExportedGood()
}
