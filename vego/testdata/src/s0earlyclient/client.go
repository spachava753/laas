// Package s0earlyclient imports s0earlylib and reads its exported code-holding
// variables, testing F2 of F45 S0.
package s0earlyclient

import "s0earlylib"

// UseGood calls s0earlylib.Good (verifies).
//
// @Ensures r > 0
func UseGood(_ int) (r int) {
	if s0earlylib.Good == nil {
		return 1
	}
	return s0earlylib.Good()
}

// UseGood2 calls s0earlylib.Good2 (verifies).
//
// @Ensures r > 0
func UseGood2(_ int) (r int) {
	if s0earlylib.Good2 == nil {
		return 1
	}
	return s0earlylib.Good2()
}

// UseGoodW writes to s0earlylib.GoodW (verifies).
//
// @Ensures True
func UseGoodW() {
	if s0earlylib.GoodW != nil {
		s0earlylib.GoodW.Write([]byte("ok"))
	}
}

// UseBad reads s0earlylib.Bad, whose broken initialiser must be reported.
//
// @Ensures r > 0
func UseBad(_ int) (r int) {
	if s0earlylib.Bad == nil { // want `^vego: cannot verify UseBad: s0earlylib\.Bad cannot be relied on: its initialiser does not verify, at lib\.go:\d+:\d+: postcondition may not hold: r > 0`
		return 1
	}
	return s0earlylib.Bad()
}

// UseBad2 reads s0earlylib.Bad2, from a multi-result initialiser.
//
// @Ensures r > 0
func UseBad2(_ int) (r int) {
	if s0earlylib.Bad2 == nil { // want `^vego: cannot verify UseBad2: s0earlylib\.Bad2 cannot be relied on: its initialiser does not verify, at lib\.go:\d+:\d+: Bad2 is given one result of a call with several`
		return 1
	}
	return s0earlylib.Bad2()
}

// UseBadW reads s0earlylib.BadW, whose conversion has no contract.
//
// @Modifies s0earlylib.BadW // want `^vego: in Modifies annotation: s0earlylib\.BadW cannot be relied on: its initialiser does not verify, at lib\.go:\d+:\d+: it uses Write as a method of io\.Writer, and Write has no contract`
// @Ensures True
func UseBadW() {
	if s0earlylib.BadW != nil {
		s0earlylib.BadW.Write([]byte("x"))
	}
}
