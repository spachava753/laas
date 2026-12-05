package s4ok

import (
	"testing"

	"s4lib"
)

func TestClaims(t *testing.T) {
	s4lib.AssignedBox.Data = []int{1}
	s4lib.InitBoxed([]int{1})
	CallLibAll()
	if s4lib.Global.Data[0] != 99 || s4lib.Global.Ptr.Val != 99 || s4lib.ReadHidden() != 99 || s4lib.Arr[0].Val != 99 {
		t.Fatal("TouchFixed did not mutate expected targets")
	}
	if n := CallWithZeroGlobals(TouchZeros); n != 2 {
		t.Fatalf("CallWithZeroGlobals = %d, want 2", n)
	}
	if n := CallWithFixedCfg(BumpFixedCfg); n != 2 || fixedCfg.Data[0] != 7 {
		t.Fatalf("CallWithFixedCfg: n=%d data=%v", n, fixedCfg.Data)
	}
	assignedBox.Data = []int{0}
	if n := CallWithAssignedBox(BumpAssignedBox); n != 1 || assignedBox.Data[0] != 8 {
		t.Fatalf("CallWithAssignedBox: n=%d data=%v", n, assignedBox.Data)
	}
	boxedBox.Data = []int{0}
	if n := CallWithBoxedBox(BumpBoxedBox); n != 1 || boxedBox.Data[0] != 9 {
		t.Fatalf("CallWithBoxedBox: n=%d data=%v", n, boxedBox.Data)
	}
	if s4lib.SB.Len() == 0 {
		t.Fatal("CallLibAll did not write s4lib.SB")
	}
}
