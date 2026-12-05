package h1ok

import "testing"

func TestH1OkClaims(t *testing.T) {
	v, ok := ReadFirst()
	if !ok || v != 30 {
		t.Fatalf("ReadFirst() = (%d, %v), want (30, true)", v, ok)
	}
	ok2, v2 := ReadSecond()
	if !ok2 || v2 != 10 {
		t.Fatalf("ReadSecond() = (%v, %d), want (true, 10)", ok2, v2)
	}
	if oidGood != 7 || eofText == "" || len(lazyNums()) != 3 || hookTypeFor == nil || hookElemType == nil || hookValType == nil {
		t.Fatal("unexpected init state")
	}
	a, b := lazyPair()
	if a != 4 || b != 5 || len(loopbackIP) != 16 || z4 == z6 || noCmpText == "" || handlerA.fn() != 1 || handlerB.fn() != 2 || hookKind == 0 {
		t.Fatal("unexpected init state 2")
	}
}
