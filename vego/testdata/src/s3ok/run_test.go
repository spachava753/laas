package s3ok

import (
	"bytes"
	"testing"
)

func TestClaims(t *testing.T) {
	Kind2Plain1(2, 10)
	if crc1[2] != 11 {
		t.Fatalf("crc1[2] = %d, want 11", crc1[2])
	}
	Kind2Plain2(1, 20)
	if crc2[1] != 21 || crc1[2] != 11 {
		t.Fatalf("crc2[1]=%d crc1[2]=%d", crc2[1], crc1[2])
	}
	Kind2Whole()
	if crc1 != [4]uint32{10, 20, 30, 40} {
		t.Fatalf("crc1 = %v", crc1)
	}
	Kind2Loop()
	if crc1 != [4]uint32{7, 7, 7, 7} {
		t.Fatalf("crc1 = %v", crc1)
	}

	ps1.Pad = 3
	Kind2Padded1(3, 50)
	if ps1.A[3] != 52 || ps1.Pad != 3 {
		t.Fatalf("ps1 = %+v", ps1)
	}
	Kind2Padded2(0, 40)
	if ps2.A[0] != 42 || ps1.A[3] != 52 {
		t.Fatalf("ps2 = %+v", ps2)
	}
	if got := Kind2PaddedUnrolled(1, 10, 20); got != 31 {
		t.Fatalf("Kind2PaddedUnrolled = %d, want 31", got)
	}
	n := &Node{Val: 0}
	ps1.R[0] = n
	Kind2PaddedRef(99)
	if n.Val != 99 {
		t.Fatalf("n.Val = %d, want 99", n.Val)
	}
	if got := Kind2StructMethod(); got != 5 {
		t.Fatalf("Kind2StructMethod = %d, want 5", got)
	}
	Kind2BlankPad(0, 12)
	if blankPad.A[0] != 13 {
		t.Fatalf("blankPad.A[0] = %d, want 13", blankPad.A[0])
	}

	if got := Kind2Items1(0, 7); got != 11 {
		t.Fatalf("Kind2Items1 = %d, want 11", got)
	}
	if got := Kind2Items2(1, 8); got != 12 {
		t.Fatalf("Kind2Items2 = %d, want 12", got)
	}
	sl := []int{1, 2}
	Kind2SetSlice1(0, sl)
	Kind2WriteSliceElem(0, 77)
	if sl[0] != 77 {
		t.Fatalf("sl[0] = %d, want 77", sl[0])
	}
	if got := Kind2CodeArray(0); got <= 0 {
		t.Fatalf("Kind2CodeArray = %d", got)
	}
	if got := Kind2CodeArray2(1); got <= 0 {
		t.Fatalf("Kind2CodeArray2 = %d", got)
	}
	var out bytes.Buffer
	Kind2SetWriter(0, &out)
	Kind2CallWriter()
	if out.String() != "ok" {
		t.Fatalf("out = %q", out.String())
	}

	if got := Kind3Plain1(1, 5); got != 7 {
		t.Fatalf("Kind3Plain1 = %d, want 7", got)
	}
	if got := Kind3Plain2(2, 6); got != 8 {
		t.Fatalf("Kind3Plain2 = %d, want 8", got)
	}
	Kind3Subslice(11, 22)
	if buf1[0] != 11 || buf1[1] != 22 {
		t.Fatalf("buf1 = %v", buf1)
	}
	Kind3Loop()
	if buf1 != [4]int{3, 3, 3, 3} {
		t.Fatalf("buf1 = %v", buf1)
	}
	ctrs[2] = 10
	Kind3ElemPtrMethod(2)
	if ctrs[2] != 11 {
		t.Fatalf("ctrs[2] = %d, want 11", ctrs[2])
	}
	bpad1.Pad = 9
	Kind3Padded1(2, 30)
	if bpad1.A[2] != 31 || bpad1.Pad != 9 {
		t.Fatalf("bpad1 = %+v", bpad1)
	}
	Kind3Padded2(1, 40)
	if bpad2.A[1] != 41 || bpad1.A[2] != 31 {
		t.Fatalf("bpad2 = %+v", bpad2)
	}
	Kind3UnrolledStruct1(1, 15)
	if bu1[1].X != 16 {
		t.Fatalf("bu1 = %+v", bu1)
	}
	Kind3UnrolledStruct2(0, 25)
	if bu2[0].X != 26 || bu1[1].X != 16 {
		t.Fatalf("bu2 = %+v", bu2)
	}
	Kind3UnrolledRef1(0, n)
	Kind3UnrolledRef2(1, n)
	if br1[0] != n || br2[1] != n {
		t.Fatalf("br1=%v br2=%v", br1, br2)
	}
	if got := Kind3CodeArray(0); got <= 0 {
		t.Fatalf("Kind3CodeArray = %d", got)
	}
	if n, ok := Kind3ZeroSized(); n != 0 || !ok {
		t.Fatalf("Kind3ZeroSized = %d, %v", n, ok)
	}
	if n := LoopReachesFixedCloser(CloseFixedCloser); n != 2 {
		t.Fatalf("LoopReachesFixedCloser = %d, want 2", n)
	}
}
