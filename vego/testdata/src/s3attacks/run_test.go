package s3attacks

import "testing"

type mutArrWriter struct{ s []int }

func (m *mutArrWriter) Write(p []byte) (int, error) {
	m.s[0]++
	return len(p), nil
}

type mutIntWriter struct{ p *int }

func (m *mutIntWriter) Write(p []byte) (int, error) {
	*m.p++
	return len(p), nil
}

func TestClaims(t *testing.T) {
	if SliceAliasWriteA() {
		t.Fatal("SliceAliasWriteA returned true, expected false")
	}
	if SliceAliasWriteS() {
		t.Fatal("SliceAliasWriteS returned true, expected false")
	}
	if StructArrayAliasWriteA() {
		t.Fatal("StructArrayAliasWriteA returned true, expected false")
	}
	if StructArrayAliasWriteS() {
		t.Fatal("StructArrayAliasWriteS returned true, expected false")
	}
	if RefArrayAliasWriteA(&Node{Val: 1}) {
		t.Fatal("RefArrayAliasWriteA returned true, expected false")
	}
	if RefArrayAliasWriteS(&Node{Val: 1}) {
		t.Fatal("RefArrayAliasWriteS returned true, expected false")
	}
	if PaddedFieldAliasWriteS() {
		t.Fatal("PaddedFieldAliasWriteS returned true, expected false")
	}
	if BlankPadAliasWrong() {
		t.Fatal("BlankPadAliasWrong returned true, expected false")
	}
	if got := PaddedCompoundWrong(); got == 1 {
		t.Fatalf("PaddedCompoundWrong = %d, expected != 1", got)
	}
	if got := Kind2CompoundWrong(); got == 10 {
		t.Fatalf("Kind2CompoundWrong = %d, expected != 10", got)
	}
	wArr := &mutArrWriter{s: slicedArr[:]}
	if EscapeSlice(wArr) {
		t.Fatal("EscapeSlice returned true, expected false")
	}
	if EscapeElemAddr(wArr) {
		t.Fatal("EscapeElemAddr returned true, expected false")
	}
	if got := Kind2StructValueMethodWrong(); got == 0 {
		t.Fatalf("Kind2StructValueMethodWrong = %d, expected -1", got)
	}
	if got := Kind2ArrValueMethodWrong(); got == 0 {
		t.Fatalf("Kind2ArrValueMethodWrong = %d, expected -1", got)
	}
	if OpenArrayNotClosed(&mutArrWriter{s: leakOpenArr()}) {
		t.Fatal("OpenArrayNotClosed returned true, expected false")
	}
	if OpenIntNotClosed(&mutIntWriter{p: leakOpenInt()}) {
		t.Fatal("OpenIntNotClosed returned true, expected false")
	}
	if got := BadCodeArray(); got > 0 {
		t.Fatalf("BadCodeArray = %d, expected <= 0", got)
	}
	if LoopReachesFixedWriterBox(TouchWriter) {
		t.Fatal("LoopReachesFixedWriterBox returned true, expected false")
	}
	LoopReachesFixedCloserState(CloseGlobal, FixedCloser)
	_ = leakInvArr()
}
