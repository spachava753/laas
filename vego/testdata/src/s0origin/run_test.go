package s0origin

import (
	"io"
	"testing"
)

type boxMutator struct{ b *Box }

func (m boxMutator) Write(p []byte) (int, error) {
	m.b.X++
	m.b.Arr[0]++
	return len(p), nil
}

type plainMutator struct{ b *PlainBox }

func (m plainMutator) Write(p []byte) (int, error) {
	m.b.X++
	return len(p), nil
}

func TestS0OriginClaims(t *testing.T) {
	p := &Box{X: 10, Arr: [4]int{1, 2, 3, 4}}
	if !KeepParamField(io.Discard, p) {
		t.Fatal("KeepParamField returned false")
	}
	if !KeepParamArr(io.Discard, p) {
		t.Fatal("KeepParamArr returned false")
	}
	if !KeepParamArrElem(io.Discard, p) {
		t.Fatal("KeepParamArrElem returned false")
	}
	if !KeepLocalField(io.Discard) {
		t.Fatal("KeepLocalField returned false")
	}
	if !KeepLocalArr(io.Discard) {
		t.Fatal("KeepLocalArr returned false")
	}
	if !KeepLocalArrElem(io.Discard) {
		t.Fatal("KeepLocalArrElem returned false")
	}
	// Prove that each refused attack would fail at runtime if accepted.
	m := boxMutator{b: globalBox}
	if AttackPtrField(m) {
		t.Fatal("expected AttackPtrField to violate its postcondition at runtime")
	}
	if AttackPtrArr(m) {
		t.Fatal("expected AttackPtrArr to violate its postcondition at runtime")
	}
	if AttackPtrArrElem(m) {
		t.Fatal("expected AttackPtrArrElem to violate its postcondition at runtime")
	}
	if AttackGlobalStruct(plainMutator{b: &globalStruct}) {
		t.Fatal("expected AttackGlobalStruct to violate its postcondition at runtime")
	}
}
