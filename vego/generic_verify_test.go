package vego

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

func typecheckTestSrc(t *testing.T, src string) *types.Package {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	conf := types.Config{Importer: importer.Default()}
	pkg, err := conf.Check("example.com/p", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatalf("typecheck: %v", err)
	}
	return pkg
}

func TestGenericVerification(t *testing.T) {
	parallel(t)

	t.Run("by-value non-containment", func(t *testing.T) {
		pkg := typecheckTestSrc(t, `package p
type Box[T any] struct { V T }
type Entry[K comparable, V any] struct { Next *Entry[K, V]; Key K; Value V }
type Cache[K comparable, V any] struct { Size int; Items map[K]*Entry[K, V] }
type Plain struct { X int }
func F[A, B any, K comparable, V any](
	a A, b B,
	bx Box[A],
	e Entry[K, V],
	c Cache[K, V],
	p Plain,
) {}
`)
		sig := pkg.Scope().Lookup("F").(*types.Func).Type().(*types.Signature)
		tpA := sig.TypeParams().At(0)
		tpB := sig.TypeParams().At(1)
		tpK := sig.TypeParams().At(2)
		tpV := sig.TypeParams().At(3)
		boxA := sig.Params().At(2).Type()
		entryKV := sig.Params().At(3).Type()
		cacheKV := sig.Params().At(4).Type()
		plain := sig.Params().At(5).Type()

		if !structContainsTypeParamByValue(entryKV, tpK) {
			t.Errorf("Entry[K, V] should contain K by value")
		}
		if !structContainsTypeParamByValue(entryKV, tpV) {
			t.Errorf("Entry[K, V] should contain V by value")
		}
		if typeMayContainByValue(tpV, entryKV) {
			t.Errorf("V cannot contain Entry[K, V] by value")
		}
		if structContainsTypeParamByValue(cacheKV, tpV) {
			t.Errorf("Cache[K, V] must NOT be reported as containing V by value")
		}
		if !typeMayContainByValue(tpV, cacheKV) {
			t.Errorf("V MAY contain Cache[K, V] by value (D1 counterexample)")
		}
		if !typesCanUnify(tpA, tpB) {
			t.Errorf("A and B must be unifiable")
		}
		if !typeMayContainByValue(tpA, plain) {
			t.Errorf("A may contain Plain by value")
		}
		if !typeMayContainByValue(tpB, boxA) {
			t.Errorf("B may contain Box[A] by value (e.g. B = Box[A])")
		}
		if typeMayContainByValue(tpA, boxA) {
			t.Errorf("A cannot contain Box[A] by value")
		}
	})

	t.Run("named underlying unification", func(t *testing.T) {
		pkg := typecheckTestSrc(t, `package p
type BoxPtr[T any] struct { P *T; n int }
type ConcreteBoxPtr struct { P *int; n int }
type GenA[T any] struct { p *T; x int }
type GenB[U any] struct { p *U; x int }
type Other struct { P *int; m int }
func F[T, U any](
	bp BoxPtr[T],
	cbp ConcreteBoxPtr,
	ga GenA[T],
	gb GenB[U],
	o Other,
) {}
`)
		sig := pkg.Scope().Lookup("F").(*types.Func).Type().(*types.Signature)
		bp := sig.Params().At(0).Type()
		cbp := sig.Params().At(1).Type()
		ga := sig.Params().At(2).Type()
		gb := sig.Params().At(3).Type()
		other := sig.Params().At(4).Type()
		if !typesCanUnify(bp, cbp) {
			t.Errorf("BoxPtr[T] and ConcreteBoxPtr must unify (S1-1)")
		}
		if !typesCanUnify(ga, gb) {
			t.Errorf("GenA[T] and GenB[U] must unify (S1-1)")
		}
		if typesCanUnify(bp, other) {
			t.Errorf("BoxPtr[T] and Other (different field name m) must not unify")
		}
	})

	t.Run("unknown region fails closed", func(t *testing.T) {
		unk := regionMeta{key: "unregistered", unknown: true, hasTypeParam: true}
		mapReg := regionMeta{key: "map map[K]V#val", isMap: true, hasTypeParam: true}
		concMapReg := regionMeta{key: "map map[string]int#val", isMap: true, hasTypeParam: false}
		elemReg := regionMeta{key: "elem int", addressable: true, cellType: types.Typ[types.Int]}
		if !regionsMayOverlap(unk, mapReg) || !regionsMayOverlap(mapReg, unk) {
			t.Errorf("unknown region must fail closed against generic map region (S1-6)")
		}
		if !regionsMayOverlap(unk, concMapReg) || !regionsMayOverlap(concMapReg, unk) {
			t.Errorf("unknown region must fail closed against concrete map region (S1-6)")
		}
		if !regionsMayOverlap(unk, elemReg) || !regionsMayOverlap(elemReg, unk) {
			t.Errorf("unknown region must fail closed against non-map region (S1-6)")
		}
	})

	t.Run("constraints", func(t *testing.T) {
		pkg := typecheckTestSrc(t, `package p
type Stringer interface { String() string }
func OKAny[T any](x T) {}
func OKComp[T comparable](x T) {}
func OKSlice[S ~[]E, E any](s S) {}
func OKMap[M ~map[K]V, K comparable, V any](m M) {}
func OKInt[T ~int](x T) {}
func OKPtr[P *int](p P) {}
func BadUnion[T ~int | ~int64](x T) {}
func BadMethod[T Stringer](x T) {}
`)
		for _, name := range []string{"OKAny", "OKComp", "OKSlice", "OKMap", "OKInt", "OKPtr"} {
			sig := pkg.Scope().Lookup(name).(*types.Func).Type().(*types.Signature)
			if why := checkGenericTypeParams(sig); why != "" {
				t.Errorf("%s: unexpected constraint refusal: %s", name, why)
			}
		}
		for _, name := range []string{"BadUnion", "BadMethod"} {
			sig := pkg.Scope().Lookup(name).(*types.Func).Type().(*types.Signature)
			if why := checkGenericTypeParams(sig); why == "" {
				t.Errorf("%s: expected constraint refusal, got none", name)
			}
		}
	})

	t.Run("sizes no panic", func(t *testing.T) {
		pkg := typecheckTestSrc(t, `package p
type Box[T any] struct { V T }
type Entry[K comparable, V any] struct { Next *Entry[K, V]; Key K; Value V }
type Cache[K comparable, V any] struct { Size int; Items map[K]*Entry[K, V] }
func F[K comparable, V any](
	v V,
	pv *V,
	sv []V,
	mv map[K]V,
	b Box[V],
	e Entry[K, V],
	c Cache[K, V],
) {}
`)
		sig := pkg.Scope().Lookup("F").(*types.Func).Type().(*types.Signature)
		for _, goarch := range []string{"amd64", "386"} {
			pv := &pkgVerifier{pass: &analysis.Pass{Pkg: pkg, TypesSizes: types.SizesFor("gc", goarch)}}
			word := pv.wordSize()
			for i := range sig.Params().Len() {
				pt := sig.Params().At(i).Type()
				sz, known := pv.knownSize(pt)
				span := pv.slotSpan(pt)
				_ = pv.sizeTerm(pt)
				if u, ok := pt.Underlying().(*types.Struct); ok {
					offs := pv.structOffsets(u)
					if len(offs) != u.NumFields() {
						t.Errorf("%s param %d: len(offs)=%d want %d", goarch, i, len(offs), u.NumFields())
					}
				}
				switch i {
				case 0:
					if known || !mayBeZeroSized(pt) {
						t.Errorf("%s V: known=%v mayBeZeroSized=%v", goarch, known, mayBeZeroSized(pt))
					}
				case 1:
					if !known || sz != word || mayBeZeroSized(pt) {
						t.Errorf("%s *V: sz=%d known=%v word=%d", goarch, sz, known, word)
					}
				case 2:
					if !known || sz != 3*word || mayBeZeroSized(pt) {
						t.Errorf("%s []V: sz=%d known=%v", goarch, sz, known)
					}
				case 3:
					if !known || sz != word || mayBeZeroSized(pt) {
						t.Errorf("%s map[K]V: sz=%d known=%v", goarch, sz, known)
					}
				case 4:
					if known || !mayBeZeroSized(pt) || span <= 0 {
						t.Errorf("%s Box[V]: known=%v mayBeZeroSized=%v span=%d", goarch, known, mayBeZeroSized(pt), span)
					}
				case 5:
					if known || mayBeZeroSized(pt) {
						t.Errorf("%s Entry[K, V]: known=%v mayBeZeroSized=%v", goarch, known, mayBeZeroSized(pt))
					}
				case 6:
					if !known || sz <= 0 || mayBeZeroSized(pt) {
						t.Errorf("%s Cache[K, V]: sz=%d known=%v", goarch, sz, known)
					}
				}
			}
		}
	})

	t.Run("holdsConcreteCode and strictlyComparableOrParam", func(t *testing.T) {
		pkg := typecheckTestSrc(t, `package p
type WithFunc[U any] struct { F func(); U U }
type WithAny[U comparable] struct { X any; U U }
type Clean[U comparable] struct { N int; U U }
func F[U any, C comparable, Fn ~func()](
	u U,
	c C,
	fn Fn,
	wf WithFunc[U],
	wa WithAny[C],
	cl Clean[C],
	a any,
) {}
`)
		sig := pkg.Scope().Lookup("F").(*types.Func).Type().(*types.Signature)
		uT := sig.Params().At(0).Type()
		cT := sig.Params().At(1).Type()
		fnT := sig.Params().At(2).Type()
		wfT := sig.Params().At(3).Type()
		waT := sig.Params().At(4).Type()
		clT := sig.Params().At(5).Type()
		anyT := sig.Params().At(6).Type()

		if holdsConcreteCode(uT, map[types.Type]bool{}) {
			t.Errorf("bare TypeParam U should not count as concrete code")
		}
		if !holdsConcreteCode(fnT, map[types.Type]bool{}) {
			t.Errorf("~func() core type must count as concrete code")
		}
		if !holdsConcreteCode(wfT, map[types.Type]bool{}) {
			t.Errorf("WithFunc[U] must count as concrete code despite holding TypeParam U")
		}
		if !holdsConcreteCode(anyT, map[types.Type]bool{}) {
			t.Errorf("any must count as concrete code")
		}
		if holdsConcreteCode(clT, map[types.Type]bool{}) {
			t.Errorf("Clean[C] should not count as concrete code")
		}
		if strictlyComparableOrParam(uT) {
			t.Errorf("unconstrained TypeParam U must not be strictlyComparableOrParam")
		}
		if !strictlyComparableOrParam(cT) {
			t.Errorf("comparable TypeParam C should be strictlyComparableOrParam")
		}
		if strictlyComparableOrParam(waT) {
			t.Errorf("WithAny[C] holding interface field must not be strictlyComparableOrParam")
		}
		if !strictlyComparableOrParam(clT) {
			t.Errorf("Clean[C] should be strictlyComparableOrParam")
		}
	})

	t.Run("spread failure across generic call", func(t *testing.T) {
		dir := t.TempDir()
		write := func(rel, content string) {
			p := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		write("go.mod", "module example.com/spread\n\ngo 1.26\n")
		write("lib/lib.go", `package lib

// @Ensures r != x
func Bad[T any](x T) (r T) {
	return x
}

// @Ensures r != x
func WrapBad(x int) (r int) {
	return Bad(x)
}
`)
		write("client/client.go", `package client

import "example.com/spread/lib"

// @Ensures r != x
func CallBad(x int) (r int) {
	return lib.Bad(x)
}

// @Ensures r != x
func CallWrapBad(x int) (r int) {
	return lib.WrapBad(x)
}
`)
		cfg := &packages.Config{
			Mode: packages.LoadAllSyntax,
			Dir:  dir,
			Env:  append(os.Environ(), "GOPROXY=off", "GOWORK=off"),
		}
		loaded, err := packages.Load(cfg, "./lib", "./client")
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		if packages.PrintErrors(loaded) > 0 {
			t.Fatal("temp module failed to compile")
		}
		graph, err := checker.Analyze([]*analysis.Analyzer{newAnalyzer()}, loaded, nil)
		if err != nil {
			t.Fatalf("analyze: %v", err)
		}
		var clientDiags []string
		for _, root := range graph.Roots {
			if root.Err != nil {
				t.Fatalf("%s: %v", root.Package.PkgPath, root.Err)
			}
			if root.Package.PkgPath == "example.com/spread/client" {
				for _, d := range root.Diagnostics {
					clientDiags = append(clientDiags, d.Message)
				}
			}
		}
		joined := strings.Join(clientDiags, "\n")
		if !strings.Contains(joined, "Bad") || !strings.Contains(joined, "WrapBad") {
			t.Fatalf("expected client diagnostics rejecting unverified Bad and WrapBad, got:\n%s", joined)
		}
	})
}
