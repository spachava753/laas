package s4attacks

import (
	"testing"

	"s4lib"
)

func TestClaims(t *testing.T) {
	if ModifiesPkgForeignUnexported() {
		t.Fatal("ModifiesPkgForeignUnexported returned true, expected false")
	}
	if ModifiesPkgFixedSlice() {
		t.Fatal("ModifiesPkgFixedSlice returned true, expected false")
	}
	if ModifiesPkgFixedPtr() {
		t.Fatal("ModifiesPkgFixedPtr returned true, expected false")
	}
	if ModifiesPkgFixedArr() {
		t.Fatal("ModifiesPkgFixedArr returned true, expected false")
	}
	s4lib.AssignedBox.Data = []int{1}
	if ModifiesPkgAssignedSlice() {
		t.Fatal("ModifiesPkgAssignedSlice returned true, expected false")
	}
	boxedSlice := []int{1}
	s4lib.InitBoxed(boxedSlice)
	if ModifiesPkgBoxedSlice(boxedSlice) {
		t.Fatal("ModifiesPkgBoxedSlice returned true, expected false")
	}
	if CallbackFixedStructWrong(MutateFixedBox) {
		t.Fatal("CallbackFixedStructWrong returned true, expected false")
	}
	if CallbackFixedStructLoopWrong(MutateFixedBox) {
		t.Fatal("CallbackFixedStructLoopWrong returned true, expected false")
	}
	resetAssignedBox([]int{1})
	if CallbackAssignedStructWrong(MutateAssignedBox) {
		t.Fatal("CallbackAssignedStructWrong returned true, expected false")
	}
	boxedBox.Data = []int{1}
	if CallbackBoxedStructWrong(MutateBoxedBox) {
		t.Fatal("CallbackBoxedStructWrong returned true, expected false")
	}
	if CallbackFixedArrWrong(MutateFixedArr) {
		t.Fatal("CallbackFixedArrWrong returned true, expected false")
	}
}
