package s2ok

import "testing"

func TestS2Ok(t *testing.T) {
	if ReadTokensAB() != 30 || ReadTokensBA() != 30 {
		t.Fatal("tokens")
	}
	if UseConfigsAB(0) <= 0 || UseConfigsBA(0) <= 0 {
		t.Fatal("configs")
	}
	SetDynAB()
	if CallDynAB(0) <= 0 || CallDynBA(0) <= 0 {
		t.Fatal("dyn")
	}
	SetDynBA()
	if UseBoxAB(0) <= 0 || UseBoxBA(0) <= 0 {
		t.Fatal("box")
	}
	if !CheckLoggers() {
		t.Fatal("loggers")
	}
	PrintWithReady()
}
