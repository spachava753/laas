// Package s4lib exports fixed, assigned, and boxed structs and unrolled arrays
// holding modifiable references (including unexported fields and std structs
// time.Time and netip.Addr) for Step 4 tests (F13 + F14).
package s4lib

import (
	"net/netip"
	"strings"
	"time"
)

type Node struct {
	Val int
}

type Box struct {
	Data []int
	Ptr  *Node
}

type Secret struct {
	inner []int
	tag   int
}

// Global is a fixed struct holding a non-zero slice and pointer.
var Global = Box{
	Data: make([]int, 1),
	Ptr:  &Node{Val: 1},
}

// Hidden is a fixed struct holding an unexported slice field.
var Hidden = Secret{
	inner: make([]int, 1),
}

// Arr is a fixed unrolled array of pointers.
var Arr = [2]*Node{&Node{Val: 1}, &Node{Val: 2}}

// AssignedBox is a kind-2 assigned struct holding a slice.
var AssignedBox Box

// BoxedBox is a kind-3 boxed struct holding a slice.
var BoxedBox Box

// SB is a kind-3 boxed shipped owner (strings.Builder); stateTarget must cover
// its owned buf without stumbling on its unexported self-pointer addr.
var SB strings.Builder

// ZeroBox, ZeroTime, and ZeroAddr are fixed structs whose modifiable leaves are
// all statically zero (skipped by F14 allRefsZero).
var ZeroBox = Box{}
var ZeroTime time.Time
var ZeroAddr netip.Addr

// EpochTime is a fixed non-zero time.Time (unexported *time.Location field).
var EpochTime = time.Unix(0, 0)

func takeBoxed() *Box { return &BoxedBox }

// InitBoxed sets BoxedBox.Data from unverified test setup.
func InitBoxed(s []int) {
	p := takeBoxed()
	p.Data = s
}

// BoxedBoxSlice returns BoxedBox.Data.
func BoxedBoxSlice() []int {
	return takeBoxed().Data
}

// @Modifies Global.Data, Global.Ptr, Hidden.inner, Arr[0]
// @Ensures True
func TouchFixed() {
	if len(Global.Data) > 0 {
		Global.Data[0] = 99
	}
	if Global.Ptr != nil {
		Global.Ptr.Val = 99
	}
	if len(Hidden.inner) > 0 {
		Hidden.inner[0] = 99
	}
	if Arr[0] != nil {
		Arr[0].Val = 99
	}
}

// @Ensures True
func ReadHidden() (r int) {
	if len(Hidden.inner) == 0 {
		return 0
	}
	return Hidden.inner[0]
}

// @Modifies AssignedBox, AssignedBox.Data
// @Ensures True
func TouchAssigned() {
	AssignedBox.Ptr = nil
	if len(AssignedBox.Data) > 0 {
		AssignedBox.Data[0] = 99
	}
}

// @Modifies BoxedBox, BoxedBox.Data
// @Ensures True
func TouchBoxed() {
	BoxedBox.Ptr = nil
	if len(BoxedBox.Data) > 0 {
		BoxedBox.Data[0] = 99
	}
}

// @Modifies SB
// @Ensures True
func TouchSB() {
	if SB.Len() < 100 {
		SB.WriteString("x")
	}
}
