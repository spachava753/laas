// Package s4attacks holds adversarial soundness probes for Step 4 (F13 + F14):
// - pkgstate.go:233 base hole (fixed/assigned/boxed structs and unrolled arrays
//   mutated via // @Modifies s4lib, including unexported foreign fields)
// - reachedTargets on fixed/assigned/boxed structs and unrolled arrays (direct
//   calls and inside loops)
// - loud failure on partHidden modifiable fields (no silent continue).
// Every false postcondition is demonstrated false at runtime in run_test.go.
package s4attacks

import (
	"io"
	"s4hiddenlib"
	"s4lib"
)

// --- Attack 1: pkgstate.go:233 base hole (fixed structs & arrays in s4lib) ---

// @Modifies s4lib
// @Ensures r
func ModifiesPkgFixedSlice() (r bool) {
	if len(s4lib.Global.Data) == 0 {
		return true
	}
	s4lib.Global.Data[0] = 1
	before := s4lib.Global.Data[0]
	s4lib.TouchFixed()
	return s4lib.Global.Data[0] == before // want `postcondition may not hold: r`
}

// @Modifies s4lib
// @Ensures r
func ModifiesPkgFixedPtr() (r bool) {
	if s4lib.Global.Ptr == nil {
		return true
	}
	s4lib.Global.Ptr.Val = 1
	before := s4lib.Global.Ptr.Val
	s4lib.TouchFixed()
	return s4lib.Global.Ptr.Val == before // want `postcondition may not hold: r`
}

// @Modifies s4lib
// @Ensures r
func ModifiesPkgForeignUnexported() (r bool) {
	before := s4lib.ReadHidden()
	s4lib.TouchFixed()
	return s4lib.ReadHidden() == before // want `postcondition may not hold: r`
}

// @Modifies s4lib
// @Ensures r
func ModifiesPkgFixedArr() (r bool) {
	if s4lib.Arr[0] == nil {
		return true
	}
	s4lib.Arr[0].Val = 1
	before := s4lib.Arr[0].Val
	s4lib.TouchFixed()
	return s4lib.Arr[0].Val == before // want `postcondition may not hold: r`
}

// --- Attack 2: assigned & boxed structs holding slices in s4lib ---

// @Modifies s4lib
// @Ensures r
func ModifiesPkgAssignedSlice() (r bool) {
	s := s4lib.AssignedBox.Data
	if len(s) == 0 {
		return true
	}
	s[0] = 1
	before := s[0]
	s4lib.TouchAssigned()
	return s[0] == before // want `postcondition may not hold: r`
}

// @Requires |s| > 0
// @Modifies s4lib, s
// @Ensures r
func ModifiesPkgBoxedSlice(s []int) (r bool) {
	s[0] = 1
	before := s[0]
	s4lib.TouchBoxed()
	return s[0] == before // want `postcondition may not hold: r`
}

// --- Attack 3: reachedTargets on own-package fixed/assigned/boxed structs & arrays ---

type Node struct{ Val int }
type LocalBox struct{ Data []int }

var fixedBox = LocalBox{Data: make([]int, 1)}

type FixedTag struct{}

func MutateFixedBox(FixedTag) {
	if len(fixedBox.Data) > 0 {
		fixedBox.Data[0] = 99
	}
}

// @Ensures True
type FixedHook func(FixedTag)

// @Requires cb != nil
// @Modifies fixedBox.Data
// @Ensures r
func CallbackFixedStructWrong(cb FixedHook) (r bool) {
	if len(fixedBox.Data) == 0 {
		return true
	}
	fixedBox.Data[0] = 1
	before := fixedBox.Data[0]
	cb(FixedTag{})
	return fixedBox.Data[0] == before // want `postcondition may not hold: r`
}

// @Requires cb != nil
// @Modifies fixedBox.Data
// @Ensures r
func CallbackFixedStructLoopWrong(cb FixedHook) (r bool) {
	if len(fixedBox.Data) == 0 {
		return true
	}
	fixedBox.Data[0] = 1
	before := fixedBox.Data[0]
	// @Invariant 0 <= i <= 1
	// @Variant 1 - i
	for i := 0; i < 1; i++ {
		cb(FixedTag{})
	}
	return fixedBox.Data[0] == before // want `postcondition may not hold: r`
}

// @Requires cb != nil
// @Ensures True
func CallbackFixedStructUnlisted(cb FixedHook) {
	cb(FixedTag{}) // want `cb may modify fixedBox, which CallbackFixedStructUnlisted may not modify`
}

var assignedBox LocalBox

type AssignedTag struct{}

func MutateAssignedBox(AssignedTag) {
	if len(assignedBox.Data) > 0 {
		assignedBox.Data[0] = 99
	}
}

func resetAssignedBox(s []int) { assignedBox = LocalBox{Data: s} }

// @Ensures True
type AssignedHook func(AssignedTag)

// @Requires cb != nil
// @Modifies assignedBox, assignedBox.Data
// @Ensures r
func CallbackAssignedStructWrong(cb AssignedHook) (r bool) {
	s := assignedBox.Data
	if len(s) == 0 {
		return true
	}
	s[0] = 1
	before := s[0]
	cb(AssignedTag{})
	return s[0] == before // want `postcondition may not hold: r`
}

var boxedBox LocalBox

func takeBoxed() *LocalBox { return &boxedBox }

type BoxedTag struct{}

func MutateBoxedBox(BoxedTag) {
	p := takeBoxed()
	if len(p.Data) > 0 {
		p.Data[0] = 99
	}
}

// @Ensures True
type BoxedHook func(BoxedTag)

// @Requires cb != nil
// @Modifies boxedBox, boxedBox.Data
// @Ensures r
func CallbackBoxedStructWrong(cb BoxedHook) (r bool) {
	s := boxedBox.Data
	if len(s) == 0 {
		return true
	}
	s[0] = 1
	before := s[0]
	cb(BoxedTag{})
	return s[0] == before // want `postcondition may not hold: r`
}

var fixedArr = [2]*Node{&Node{Val: 1}, &Node{Val: 2}}

type ArrTag struct{}

func MutateFixedArr(ArrTag) {
	if fixedArr[0] != nil {
		fixedArr[0].Val = 99
	}
}

// @Ensures True
type ArrHook func(ArrTag)

// @Requires cb != nil
// @Modifies fixedArr[0], fixedArr[1]
// @Ensures r
func CallbackFixedArrWrong(cb ArrHook) (r bool) {
	if fixedArr[0] == nil {
		return true
	}
	fixedArr[0].Val = 1
	before := fixedArr[0].Val
	cb(ArrTag{})
	return fixedArr[0].Val == before // want `postcondition may not hold: r`
}

// --- Attack 4: F13 partHidden modifiable field fails loudly (no silent continue) ---

// @Modifies s4hiddenlib // want `in Modifies annotation: field M of s4hiddenlib has type map\[s4hiddenlib\.Key\]int, which cannot be followed`
// @Ensures True
func ModifiesHiddenPkg() {
	s4hiddenlib.Noop()
}

type Key struct {
	A int
}

type BadLocal struct {
	M map[Key]int
}

var badLocal = BadLocal{M: map[Key]int{}}

type BadTag struct{}

func TouchBadLocal(BadTag) {
	badLocal.M[Key{A: 1}] = 2
}

// @Ensures True
type BadHook func(BadTag)

// @Requires cb != nil
// @Ensures True
func CallbackPartHidden(cb BadHook) {
	cb(BadTag{}) // want `cannot verify CallbackPartHidden: code that the call may run writes badLocal, which cannot be followed: field M of badLocal has type map\[s4attacks\.Key\]int, which cannot be followed`
}

// --- Attack 5: F21 — constant boxed into a non-nil interface is NOT zero ---

type constCloser int

// @Ensures err = nil
func (constCloser) Close() (err error) { return nil }

const zeroConstCloser constCloser = 0

var fixedConstCloser io.Closer = zeroConstCloser

type closerBox struct {
	C io.Closer
}

var fixedConstCloserBox = closerBox{C: zeroConstCloser}

var fixedConstCloserArr = [1]io.Closer{zeroConstCloser}

type ConstCloserTag struct{}

func CloseConstCloser(ConstCloserTag) {
	_ = fixedConstCloser.Close()
}

type ConstCloserBoxTag struct{}

func CloseConstCloserBox(ConstCloserBoxTag) {
	_ = fixedConstCloserBox.C.Close()
}

type ConstCloserArrTag struct{}

func CloseConstCloserArr(ConstCloserArrTag) {
	_ = fixedConstCloserArr[0].Close()
}

// @Ensures True
type ConstCloserHook func(ConstCloserTag)

// @Ensures True
type ConstCloserBoxHook func(ConstCloserBoxTag)

// @Ensures True
type ConstCloserArrHook func(ConstCloserArrTag)

// @Requires cb != nil And ~closed(fixedConstCloser)
// @Ensures ~closed(fixedConstCloser)
func CallbackConstCloser(cb ConstCloserHook) {
	cb(ConstCloserTag{}) // want `cb may modify the footprint of fixedConstCloser, which CallbackConstCloser may not modify`
}

// @Requires cb != nil And ~closed(fixedConstCloserBox.C)
// @Ensures ~closed(fixedConstCloserBox.C)
func CallbackConstCloserBox(cb ConstCloserBoxHook) {
	cb(ConstCloserBoxTag{}) // want `cb may modify the footprint of fixedConstCloserBox, which CallbackConstCloserBox may not modify`
}

// @Requires cb != nil And ~closed(fixedConstCloserArr[0])
// @Ensures ~closed(fixedConstCloserArr[0])
func CallbackConstCloserArr(cb ConstCloserArrHook) {
	cb(ConstCloserArrTag{}) // want `cb may modify the footprint of fixedConstCloserArr, which CallbackConstCloserArr may not modify`
}
