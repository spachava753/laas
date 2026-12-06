package vego

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
)

// TestCopyMisaligned386 verifies copy on a struct whose Sizeof is divisible by
// its array element's Sizeof while its Alignof is not (on GOARCH=386, int64 has
// Sizeof=8, Alignof=4, so S has Sizeof=24 and Alignof=4, and Outer.Items starts
// at byte 4). Confirming the true postcondition verifies and the misaligned-slot
// false postcondition is rejected guards copyInto's alignment condition (S3-1).
func TestCopyMisaligned386(t *testing.T) {
	parallel(t)
	src := `package p

type S struct {
	A   int32
	Arr [2]int64
	B   int32
}

type Outer struct {
	Pad   int32
	Items [2]S
}

// @Ensures r = 111
func CopyOK() (r int64) {
	var o Outer
	src := make([]S, 1)
	src[0].Arr[0] = 111
	src[0].Arr[1] = 222
	copy(o.Items[0:1], src)
	return o.Items[0].Arr[0]
}

// @Ensures r = 222
func CopyWrong() (r int64) {
	var o Outer
	src := make([]S, 1)
	src[0].Arr[0] = 111
	src[0].Arr[1] = 222
	copy(o.Items[0:1], src)
	return o.Items[0].Arr[0]
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	sizes := types.SizesFor("gc", "386")
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Scopes:     map[ast.Node]*types.Scope{},
		Instances:  map[*ast.Ident]types.Instance{},
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil), Sizes: sizes}
	pkg, err := conf.Check("p", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatalf("typecheck: %v", err)
	}
	var diags []analysis.Diagnostic
	pass := &analysis.Pass{
		Analyzer:   Analyzer,
		Fset:       fset,
		Files:      []*ast.File{file},
		Pkg:        pkg,
		TypesInfo:  info,
		TypesSizes: sizes,
		ReadFile:   func(string) ([]byte, error) { return []byte(src), nil },
		Report:     func(d analysis.Diagnostic) { diags = append(diags, d) },
		ImportObjectFact: func(types.Object, analysis.Fact) bool {
			return false
		},
		ImportPackageFact: func(*types.Package, analysis.Fact) bool {
			return false
		},
		ExportObjectFact:  func(types.Object, analysis.Fact) {},
		ExportPackageFact: func(analysis.Fact) {},
		AllObjectFacts:    func() []analysis.ObjectFact { return nil },
		AllPackageFacts:   func() []analysis.PackageFact { return nil },
	}
	if _, err := Analyzer.Run(pass); err != nil {
		t.Fatalf("Analyzer.Run: %v", err)
	}
	var gotOK, gotWrong []string
	for _, d := range diags {
		line := fset.Position(d.Pos).Line
		switch {
		case line >= 14 && line <= 22:
			gotOK = append(gotOK, d.Message)
		case line >= 24 && line <= 33:
			gotWrong = append(gotWrong, d.Message)
		default:
			t.Errorf("unexpected diagnostic at line %d: %s", line, d.Message)
		}
	}
	if len(gotOK) != 0 {
		t.Errorf("CopyOK on 386 failed to verify: %v", gotOK)
	}
	if len(gotWrong) != 1 || !strings.Contains(gotWrong[0], "postcondition may not hold") {
		t.Errorf("CopyWrong on 386 diagnostics = %v, want 1 postcondition failure", gotWrong)
	}
}
