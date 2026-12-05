// Package s4ok tests ordinary verified uses of Step 4 (F13 structFieldTargets
// for fixed/assigned/boxed structs and unrolled arrays, shipped owners like
// strings.Builder, foreign unexported fields like time.Time.loc, and F14
// allRefsZero skipping zero-ref fixed globals cleanly).
package s4ok

import (
	"net/netip"
	"time"

	"s4lib"
)

type Node struct {
	Val int
}

type LocalBox struct {
	N    int
	Data []int
}

// --- Cross-package stateTarget covering fixed/assigned/boxed structs & arrays ---

// @Modifies s4lib
// @Ensures True
func CallLibAll() {
	s4lib.TouchFixed()
	s4lib.TouchAssigned()
	s4lib.TouchBoxed()
	s4lib.TouchSB()
}

// --- F14: own-package fixed globals with allRefsZero (no Modifies needed!) ---

type zeroKey struct{ A int }
type zeroHidden struct{ M map[zeroKey]int }
type zeroAny struct{ X any }

var (
	zAddr   = netip.Addr{}
	zTime   = time.Time{}
	zBox    = LocalBox{N: 5, Data: nil}
	zAlias  = zBox
	zArr    = [2]*Node{nil, nil}
	zHidden = zeroHidden{M: nil}
	zAny    = zeroAny{X: nil}
)

type ZeroTag struct{}

// TouchZeros escapes every allRefsZero global from unverified code.
func TouchZeros(ZeroTag) {
	sinkAny(zAddr, zTime, zBox, zAlias, zArr, zHidden, zAny)
}

func sinkAny(...any) {}

// @Ensures True
type ZeroHook func(ZeroTag)

// @Requires cb != nil
// @Ensures n = 2
func CallWithZeroGlobals(cb ZeroHook) (n int) {
	cb(ZeroTag{})
	// @Invariant 0 <= n <= 2
	// @Variant 2 - n
	for n < 2 {
		cb(ZeroTag{})
		n++
	}
	return n
}

// --- F13: own-package fixed struct holding a non-zero slice ---

var fixedCfg = LocalBox{N: 1, Data: make([]int, 2)}

type CfgTag struct{}

func BumpFixedCfg(CfgTag) {
	if len(fixedCfg.Data) > 0 {
		fixedCfg.Data[0] = 7
	}
}

// @Ensures True
type CfgHook func(CfgTag)

// @Requires cb != nil
// @Modifies fixedCfg.Data
// @Ensures n = 2
func CallWithFixedCfg(cb CfgHook) (n int) {
	cb(CfgTag{})
	// @Invariant 0 <= n <= 2
	// @Variant 2 - n
	for n < 2 {
		cb(CfgTag{})
		n++
	}
	return n
}

// --- F13: own-package assigned & boxed structs holding slices ---

var assignedBox LocalBox

type AssignedTag struct{}

func BumpAssignedBox(AssignedTag) {
	assignedBox.N = 1
	if len(assignedBox.Data) > 0 {
		assignedBox.Data[0] = 8
	}
}

// @Ensures True
type AssignedHook func(AssignedTag)

// @Requires cb != nil
// @Modifies assignedBox, assignedBox.Data
// @Ensures n = 1
func CallWithAssignedBox(cb AssignedHook) (n int) {
	cb(AssignedTag{})
	return 1
}

var boxedBox LocalBox

func takeBoxed() *LocalBox { return &boxedBox }

type BoxedTag struct{}

func BumpBoxedBox(BoxedTag) {
	p := takeBoxed()
	p.N = 2
	if len(p.Data) > 0 {
		p.Data[0] = 9
	}
}

// @Ensures True
type BoxedHook func(BoxedTag)

// @Requires cb != nil
// @Modifies boxedBox, boxedBox.Data
// @Ensures n = 1
func CallWithBoxedBox(cb BoxedHook) (n int) {
	cb(BoxedTag{})
	return 1
}
