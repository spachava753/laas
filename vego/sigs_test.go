package vego

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestCanonSigMeets(t *testing.T) {
	const src = `package p

type MyInt int
type Pred func(r rune) bool
type Box[T any] struct{ V T }
type Pair[K comparable, V any] struct{ K K; V V }
type I interface{ Big() int }
type GI[T any] interface{ Do(T) int }
type Alias[T any] = []T

func Run[T any](x T, f func(T) int, h I) int { return 0 }
func ConcreteRun(x string, f func(string) int, h I) int { return 0 }
func PredFn(r rune) bool { return false }
func Int32Fn(r int32) bool { return false }
func RetInt(r rune) int { return 0 }
func OneArg[T any](x T) int { return 0 }
func PtrSwap[T any](p *T) *T { return p }
func PtrSwapInt(p *int) *int { return p }
func SliceFn[T any](s []T) int { return 0 }
func SliceAlias[T any](s Alias[T]) int { return 0 }
func SliceInt(s []int) int { return 0 }
func VarGen[T any](xs ...T) {}
func VarInt(xs ...int) {}
func NonVarSliceInt(xs []int) {}
func MapGen[K comparable, V any](m map[K]V) {}
func MapStrInt(m map[string]int) {}
func ChanSend[T any](c chan<- T) {}
func ChanRecv[T any](c <-chan T) {}
func ChanSendInt(c chan<- int) {}
func BoxGen[T any](b Box[T]) {}
func BoxInt(b Box[int]) {}
func BoxStr(b Box[string]) {}
func PairLeft[T comparable](p Pair[T, int]) {}
func PairRight[T any](p Pair[string, T]) {}
func PairStrInt(p Pair[string, int]) {}
func PairIntStr(p Pair[int, string]) {}
func StructTagA(s struct{ X int ` + "`json:\"a?b,omitempty\"`" + ` }) {}
func StructTagB(s struct{ X int ` + "`json:\"aXb,omitempty\"`" + ` }) {}
func StructGen[T any](s struct{ X T ` + "`json:\"a?b,omitempty\"`" + ` }) {}
func IfaceGen[T any](x interface{ A(T); B(int) }) {}
func IfaceStr(x interface{ B(int); A(string) }) {}
func IfaceShort(x interface{ A(string) }) {}
func AnyFn(x any) {}
func EmptyIfaceFn(x interface{}) {}
func MyIntFn(x MyInt) {}
func PlainIntFn(x int) {}
func ZeroGen[T any]() int { return 0 }
func ZeroInt() int { return 0 }
func RetLeft[T any](x T) int { return 0 }
func RetRight[U any](x int) U { var u U; return u }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{Importer: importer.Default()}
	pkg, err := conf.Check("example.com/p", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	sigOf := func(name string) string {
		obj := pkg.Scope().Lookup(name)
		if obj == nil {
			t.Fatalf("missing %s", name)
		}
		return canonSig(obj.Type().(*types.Signature))
	}

	// StructTagA has '?' in its tag, which must be escaped so '?' only
	// appears as a type wildcard.
	if strings.Contains(sigOf("StructTagA"), "?") {
		t.Fatalf("literal ? leaked into canonical signature: %s", sigOf("StructTagA"))
	}
	if !strings.Contains(sigOf("Run"), "?") {
		t.Fatalf("expected structural wildcard in Run: %s", sigOf("Run"))
	}

	cases := []struct {
		a, b string
		want bool
	}{
		{"Run", "ConcreteRun", true},
		{"Run", "PredFn", false},
		{"PredFn", "Int32Fn", true},
		{"OneArg", "RetInt", true},
		{"OneArg", "PredFn", false},
		{"PtrSwap", "PtrSwapInt", true},
		{"PtrSwap", "PredFn", false},
		{"PtrSwap", "RetInt", false},
		{"SliceFn", "SliceInt", true},
		{"SliceAlias", "SliceInt", true},
		{"SliceFn", "RetInt", false},
		{"VarGen", "VarInt", true},
		{"VarGen", "NonVarSliceInt", false},
		{"VarInt", "NonVarSliceInt", false},
		{"MapGen", "MapStrInt", true},
		{"MapGen", "NonVarSliceInt", false},
		{"ChanSend", "ChanSendInt", true},
		{"ChanSend", "ChanRecv", false},
		{"BoxGen", "BoxInt", true},
		{"BoxGen", "BoxStr", true},
		{"BoxInt", "BoxStr", false},
		{"PairLeft", "PairRight", true},
		{"PairLeft", "PairStrInt", true},
		{"PairRight", "PairStrInt", true},
		{"PairLeft", "PairIntStr", false},
		{"StructTagA", "StructTagB", false},
		{"StructGen", "StructTagA", true},
		{"StructGen", "StructTagB", false},
		{"IfaceGen", "IfaceStr", true},
		{"IfaceGen", "IfaceShort", false},
		{"AnyFn", "EmptyIfaceFn", true},
		{"MyIntFn", "PlainIntFn", false},
		{"ZeroGen", "ZeroInt", true},
		{"RetLeft", "RetRight", true},
	}
	for _, tc := range cases {
		sa, sb := sigOf(tc.a), sigOf(tc.b)
		if got := sigMeets(sa, sb); got != tc.want {
			t.Errorf("sigMeets(%s=%q, %s=%q) = %v, want %v", tc.a, sa, tc.b, sb, got, tc.want)
		}
		if got := sigMeets(sb, sa); got != tc.want {
			t.Errorf("sigMeets(%s=%q, %s=%q) = %v, want %v (symmetry)", tc.b, sb, tc.a, sa, got, tc.want)
		}
	}
	if !sigMeets("*", sigOf("PredFn")) || !sigMeets(sigOf("PredFn"), "*") {
		t.Error("* must meet any signature")
	}
	if canonSig(nil) != "*" {
		t.Errorf("canonSig(nil) = %q, want *", canonSig(nil))
	}
}
