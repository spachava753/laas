package vego

import (
	"go/token"
	"go/types"
	"testing"

	"github.com/spachava753/laas/vego/internal/logic"
)

// TestBoxedGlobalZeroSized verifies F12.3 of F45: noteBoxed assumes distinct
// allocations for two non-zero-sized kind-3 variables, and never assumes
// distinctness when either variable is zero-sized ([0]byte or struct{}, which
// may share runtime.zerobase).
func TestBoxedGlobalZeroSized(t *testing.T) {
	pkg := types.NewPackage("example.com/zero", "zero")
	mkVar := func(name string, typ types.Type) *types.Var {
		return types.NewVar(token.NoPos, pkg, name, typ)
	}
	arr4 := types.NewArray(types.Typ[types.Int], 4)
	arr0 := types.NewArray(types.Typ[types.Byte], 0)
	emptyStruct := types.NewStruct(nil, nil)

	a1, a2 := mkVar("a1", arr4), mkVar("a2", arr4)
	z1, z2 := mkVar("z1", arr0), mkVar("z2", arr0)
	e1, e2 := mkVar("e1", emptyStruct), mkVar("e2", emptyStruct)

	hasApart := func(st *state, x, y *types.Var) bool {
		rx, ry := boxRef(x), boxRef(y)
		want1 := logic.Not(logic.Eq(rx, ry)).String()
		want2 := logic.Not(logic.Eq(ry, rx)).String()
		for _, f := range st.hyps {
			s := f.String()
			if s == want1 || s == want2 {
				return true
			}
		}
		return false
	}

	run := func(vars ...*types.Var) *state {
		v := &fnVerifier{entryBrk: logic.Const("brk0", logic.Ref)}
		st := &state{noted: map[string]bool{}}
		for _, variable := range vars {
			v.noteBoxed(st, variable)
		}
		return st
	}

	if st := run(a1, a2); !hasApart(st, a1, a2) {
		t.Fatal("expected non-zero-sized [4]int variables to be assumed apart")
	}
	if st := run(z1, z2); hasApart(st, z1, z2) {
		t.Fatal("zero-sized [0]byte variables must not be assumed apart")
	}
	if st := run(e1, e2); hasApart(st, e1, e2) {
		t.Fatal("zero-sized struct{} variables must not be assumed apart")
	}
	if st := run(a1, z1); hasApart(st, a1, z1) {
		t.Fatal("[4]int and [0]byte must not be assumed apart (a1 before z1)")
	}
	if st := run(z1, a1); hasApart(st, z1, a1) {
		t.Fatal("[0]byte and [4]int must not be assumed apart (z1 before a1)")
	}
}
