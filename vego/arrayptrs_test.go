package vego

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// TestNonLocalArrayPointers checks reachesArrayPointer, typeReaches, and
// mayLieIn for non-local pointers to arrays (F42, step 3d).
func TestNonLocalArrayPointers(t *testing.T) {
	parallel(t)
	const src = `package p

type Holder struct {
	P *[4]int
}

type Cycle struct {
	Next *Cycle
	P    *[4]int
}

type CleanCycle struct {
	Next *CleanCycle
	N    int
}

type Buf8 struct {
	Buf [8]byte
}

type Buf8Int struct {
	Buf [8]int
}

var (
	arrPtr       *[4]int
	holder       Holder
	holderPtr    *Holder
	holderSlice  []Holder
	holderMap    map[int]Holder
	holderArr    [2]Holder
	cycle        *Cycle
	cleanCycle   *CleanCycle
	bytePtr4     *[4]byte
	buf8         Buf8
	buf8Ptr      *Buf8
	buf8Slice    []Buf8
	buf8Int      Buf8Int
	intSlice     []int
	intPtr2      *[2]int
	byteSlice    []byte
)
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{}).Check("p", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	of := func(name string) types.Type { return pkg.Scope().Lookup(name).Type() }

	for _, name := range []string{"arrPtr", "holder", "holderPtr", "holderSlice", "holderMap", "holderArr", "cycle"} {
		if !reachesArrayPointer(of(name), nil) {
			t.Errorf("reachesArrayPointer(%s) = false, want true", name)
		}
	}
	for _, name := range []string{"cleanCycle", "buf8", "buf8Ptr", "intSlice"} {
		if reachesArrayPointer(of(name), nil) {
			t.Errorf("reachesArrayPointer(%s) = true, want false", name)
		}
	}

	if !typeReaches(of("bytePtr4"), of("buf8"), map[string]bool{}) {
		t.Error("typeReaches(*[4]byte, Buf8) = false, want true")
	}
	if typeReaches(of("bytePtr4"), of("buf8Int"), map[string]bool{}) {
		t.Error("typeReaches(*[4]byte, Buf8Int) = true, want false")
	}

	if !mayLieIn(of("intSlice"), of("intPtr2")) {
		t.Error("mayLieIn([]int, *[2]int) = false, want true")
	}
	if !mayLieIn(of("buf8Ptr"), of("bytePtr4")) {
		t.Error("mayLieIn(*Buf8, *[4]byte) = false, want true")
	}
	if !mayLieIn(of("buf8Slice"), of("bytePtr4")) {
		t.Error("mayLieIn([]Buf8, *[4]byte) = false, want true")
	}
	if mayLieIn(of("byteSlice"), of("intPtr2")) {
		t.Error("mayLieIn([]byte, *[2]int) = true, want false")
	}
}
