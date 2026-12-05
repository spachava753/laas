package vego

import (
	"go/constant"
	"go/token"
	"go/types"
	"testing"
)

func TestAllRefsZero(t *testing.T) {
	// Build a minimal interface type matching io.Closer (one method Close() error).
	errType := types.Universe.Lookup("error").Type()
	closeSig := types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(types.NewVar(token.NoPos, nil, "", errType)), false)
	closeMethod := types.NewFunc(token.NoPos, nil, "Close", closeSig)
	closerIface := types.NewInterfaceType([]*types.Func{closeMethod}, nil).Complete()

	boxStruct := types.NewStruct([]*types.Var{
		types.NewField(token.NoPos, nil, "C", closerIface, false),
	}, nil)
	arrType := types.NewArray(closerIface, 1)

	constVal := knownConstantOf(constant.MakeInt64(0))
	zeroVal := knownValue{Kind: knownZero}

	if allRefsZero(constVal, closerIface) {
		t.Fatal("allRefsZero(knownConstant, io.Closer) = true, want false (F21)")
	}
	if allRefsZero(knownValue{Kind: knownStruct, Parts: []knownValue{constVal}}, boxStruct) {
		t.Fatal("allRefsZero(knownStruct{knownConstant}, struct{C io.Closer}) = true, want false (F21)")
	}
	if allRefsZero(knownValue{Kind: knownArray, Len: 1, Elems: []knownValue{constVal}, Indices: []int64{0}}, arrType) {
		t.Fatal("allRefsZero(knownArray{knownConstant}, [1]io.Closer) = true, want false (F21)")
	}
	if !allRefsZero(zeroVal, closerIface) {
		t.Fatal("allRefsZero(knownZero, io.Closer) = false, want true")
	}
	if !allRefsZero(constVal, types.Typ[types.Int]) {
		t.Fatal("allRefsZero(knownConstant, int) = false, want true")
	}
}
