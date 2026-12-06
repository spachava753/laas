package vego

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spachava753/laas/vego/internal/logic"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

// classifiers are the functions whose result a place that refuses may hand
// unsupported as its class, besides a constant and withDetail of one.
var classifiers = map[string]bool{
	"typeClass": true, "elemClass": true, "mapClass": true, "stmtClass": true, "rangeClass": true, "unusableClass": true, "fieldClass": true, "pointerClass": true, "makeClass": true,
	"addressClass": true, "callClass": true, "varClass": true, "exprClass": true, "ownerClass": true, "recursionClass": true, "edgeClass": true, "funcValueClass": true,
}

// TestRefusalClasses holds every place in the verifier that refuses to a
// class: each call of unsupported and each unsupported value names a class
// of the table, withDetail of one, or the result of a classifier; every
// class of the table is used and described.
func TestRefusalClasses(t *testing.T) {
	parallel(t)
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	declared := map[string]bool{}
	described := map[string]bool{}
	used := map[string]bool{}
	sites, reports := 0, 0
	var parsed []*ast.File
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, file)
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				value, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				if id, ok := value.Type.(*ast.Ident); ok && id.Name == "refusal" && gen.Tok == token.CONST {
					for _, n := range value.Names {
						declared[n.Name] = true
					}
				}
				if len(value.Names) == 1 && value.Names[0].Name == "refusalClasses" {
					for _, elt := range value.Values[0].(*ast.CompositeLit).Elts {
						kv := elt.(*ast.KeyValueExpr)
						text := kv.Value.(*ast.BasicLit).Value
						// A class says in parentheses where the roadmap
						// plans what lifts it.
						if len(text) < 12 || !strings.Contains(text, "not a cause") && !strings.Contains(text, "(") {
							t.Errorf("%s: the class %s has no description that names where the roadmap plans it", fset.Position(kv.Pos()), kv.Key.(*ast.Ident).Name)
						}
						described[kv.Key.(*ast.Ident).Name] = true
					}
				}
			}
		}
	}
	// funcs holds the functions and literals of the files, innermost last,
	// with whether each has a parameter named class.
	type scope struct {
		from, to token.Pos
		class    bool
	}
	var funcs []scope
	for _, file := range parsed {
		ast.Inspect(file, func(n ast.Node) bool {
			var ft *ast.FuncType
			switch n := n.(type) {
			case *ast.FuncDecl:
				ft = n.Type
			case *ast.FuncLit:
				ft = n.Type
			}
			if ft != nil {
				has := false
				for _, field := range ft.Params.List {
					for _, name := range field.Names {
						has = has || name.Name == "class"
					}
				}
				funcs = append(funcs, scope{n.Pos(), n.End(), has})
			}
			return true
		})
	}
	// passedOn reports whether the class at a position is a parameter of
	// the innermost function around it, which refuses on behalf of its
	// caller and is held to it where that calls it.
	passedOn := func(at token.Pos) bool {
		inner := scope{}
		for _, f := range funcs {
			if f.from <= at && at < f.to && f.from >= inner.from {
				inner = f
			}
		}
		return inner.class
	}
	// check reports a class argument that is none of the accepted forms.
	var check func(e ast.Expr, at token.Pos)
	check = func(e ast.Expr, at token.Pos) {
		switch e := e.(type) {
		case *ast.Ident:
			if e.Name == "class" && passedOn(at) {
				return
			}
			if !declared[e.Name] {
				t.Errorf("%s: %s is not a class of the table", fset.Position(at), e.Name)
			}
			used[e.Name] = true
			return
		case *ast.SelectorExpr:
			if e.Sel.Name == "class" {
				// A refusal passed on from where it was made.
				return
			}
		case *ast.CallExpr:
			name := ""
			switch fun := e.Fun.(type) {
			case *ast.Ident:
				name = fun.Name
			case *ast.SelectorExpr:
				name = fun.Sel.Name
			}
			if name == "withDetail" || name == "arrayRefusal" {
				check(e.Args[0], at)
				return
			}
			if classifiers[name] {
				return
			}
		}
		t.Errorf("%s: the class of this refusal is %s, which is neither a class of the table nor a classifier's result",
			fset.Position(at), types.ExprString(e))
	}
	for _, file := range parsed {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "unsupported" {
					sites++
					if len(n.Args) != 3 {
						t.Errorf("%s: unsupported takes a position, a class, and a message", fset.Position(n.Pos()))
						return true
					}
					check(n.Args[1], n.Pos())
				}
				// Every report says what it is: an obligation, a fault of an
				// annotation, or a refusal with its class.
				name := ""
				switch fun := n.Fun.(type) {
				case *ast.SelectorExpr:
					name = fun.Sel.Name
					// The ownership walk's refusals, reported later.
					if x, ok := fun.X.(*ast.Ident); ok && x.Name == "fl" && name == "refuse" {
						name = "report"
					}
				case *ast.Ident:
					name = fun.Name
				}
				if name == "report" || name == "fault" {
					reports++
					if len(n.Args) < 3 {
						t.Errorf("%s: report takes a position, a class, and a message", fset.Position(n.Pos()))
						return true
					}
					check(n.Args[1], n.Pos())
				}
			case *ast.CompositeLit:
				if id, ok := n.Type.(*ast.Ident); ok && id.Name == "unsupported" {
					found := false
					for i, elt := range n.Elts {
						if kv, ok := elt.(*ast.KeyValueExpr); ok && kv.Key.(*ast.Ident).Name == "class" {
							check(kv.Value, n.Pos())
							found = true
						} else if id, isID := elt.(*ast.Ident); !ok && i == 2 && isID && id.Name == "class" {
							// unsupported itself, which passes its class on.
							found = true
						} else if !ok && i == 2 {
							check(elt, n.Pos())
							found = true
						}
					}
					if !found {
						t.Errorf("%s: an unsupported value without a class", fset.Position(n.Pos()))
					}
				}
			case *ast.FuncDecl:
				// What the classifiers return, and the events the census
				// notes itself, count as used.
				if n.Body != nil {
					ast.Inspect(n.Body, func(m ast.Node) bool {
						if id, ok := m.(*ast.Ident); ok && declared[id.Name] {
							used[id.Name] = true
						}
						return true
					})
				}
			}
			return true
		})
	}
	if sites < 250 || reports < 170 {
		t.Fatalf("only %d places that refuse and %d that report were found", sites, reports)
	}
	for name := range declared {
		if !described[name] {
			t.Errorf("the class %s is not in refusalClasses", name)
		}
		if !used[name] {
			t.Errorf("the class %s is used by no place that refuses", name)
		}
	}
	for class := range proofClasses {
		if !strings.HasSuffix(refusalClasses[class], "made only when a proof fails") {
			t.Errorf("the class %s is made only when a proof fails, and its description does not say so", class)
		}
	}
	for class, text := range refusalClasses {
		if strings.HasSuffix(text, "made only when a proof fails") && !proofClasses[class] {
			t.Errorf("the class %s says it is made only when a proof fails, and is not among proofClasses", class)
		}
	}
	if len(refusalClasses) != len(declared) {
		t.Errorf("refusalClasses has %d entries for %d classes", len(refusalClasses), len(declared))
	}
	seen := map[string]bool{}
	for class := range refusalClasses {
		if strings.Contains(string(class), "|") || !strings.Contains(string(class), ":") || seen[string(class)] {
			t.Errorf("the class %q is not of the form group:kind, or is there twice", class)
		}
		seen[string(class)] = true
	}
}

// TestLayoutClasses checks typeClass on a type of every kind layoutOf has no
// layout for, and that it never falls through to type:other for a type
// built of what Go source can name.
func TestLayoutClasses(t *testing.T) {
	parallel(t)
	const src = `package p

import "unsafe"

type S struct{ a [4]string }
type E interface{ error; M() }
type G[T any] struct{ x T }

var (
	pUintptr uintptr
	pComplex complex128
	pUnsafe unsafe.Pointer
	pChan chan int
	pPtrSlice *[]int
	pPtrMap *map[string]int
	pPtrPtr **S
	pPtrArray *[4]string
	pPtrIface *error
	pPtrFunc *func()
	pArrayStrings [3]string
	pArrayStruct S
	pPtrArrayStruct *S
	pMapKey map[*S]int
	pMapStruct map[struct{ x int }]bool
	pIface interface{ E }
	pErrorIface E
	pMapFloat map[float64]int
	pMapArray map[[2]int]int
	pMapIface map[any]int
	pArrayPointers [2]*S
	pArrayArrays [2][2]int
	pArrayStructs [9]struct{ x int }
	pArrayIfaces [9]any
	pBigStruct struct{ big [64]string }
)

func Generic[T any](x T, p *T) {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]refusal{
		"pUintptr": rTypeUintptr, "pComplex": rTypeComplex, "pUnsafe": rTypeUnsafe, "pChan": rChannel,
		// A pointer to a slice, a map, an interface value, or a function
		// has a layout since F42, step 2; **S does not, since S holds an
		// array.
		"pPtrPtr": rPointerTo, "pPtrArray": rPointerToArray,
		"pArrayStrings": rTypeArray, "pArrayStruct": rTypeArrayStruct, "pPtrArrayStruct": rTypeArrayStruct,
		"pMapKey": rTypeMapKey, "pMapStruct": rTypeMapKey, "pIface": rTypeIface, "pErrorIface": rTypeIface,
		"pMapFloat": rTypeMapKey, "pMapArray": rTypeMapKey, "pMapIface": rTypeMapKey,
		"pArrayPointers": rTypeArray, "pArrayArrays": rTypeArray, "pArrayStructs": rTypeArray, "pArrayIfaces": rTypeArray,
		"pBigStruct": rTypeArrayStruct,
	}
	for name, class := range want {
		typ := pkg.Scope().Lookup(name).Type()
		if _, ok := layoutOf(typ); ok {
			t.Errorf("%s: %s has a layout", name, typ)
			continue
		}
		wantDetail := withDetail(class, typ.String())
		if arrayClasses[class] {
			// The detail of an array class names what the array holds.
			wantDetail = arrayRefusal(class, typ)
		}
		if got := typeClass(typ); got != wantDetail {
			t.Errorf("%s: typeClass(%s) = %q, want %s with the type as detail", name, typ, got, class)
		}
	}
	generic := pkg.Scope().Lookup("Generic").Type().(*types.Signature)
	for param := range generic.Params().Variables() {
		// layoutOf gives a type parameter itself the layout of an
		// interface value; a pointer to one has none.
		if _, ok := layoutOf(param.Type()); ok {
			continue
		}
		if got := typeClass(param.Type()).class(); got != string(rGenericTypeParam) {
			t.Errorf("typeClass(%s) = %s, want %s", param.Type(), got, rGenericTypeParam)
		}
	}
	if got := elemClass(pkg.Scope().Lookup("pArrayStrings").Type()).class(); got != string(rTypeArrayElem) {
		t.Errorf("elemClass of an array = %s, want %s", got, rTypeArrayElem)
	}
	// Every type of the standard library's unsafe-free packages that has no
	// layout gets a class other than type:other.
	checked := 0
	for _, path := range []string{"net/http", "os", "sync", "reflect", "go/types", "encoding/json", "time"} {
		lib, err := importer.Default().Import(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range lib.Scope().Names() {
			obj := lib.Scope().Lookup(name)
			var types_ []types.Type
			types_ = append(types_, obj.Type())
			if named, ok := obj.Type().(*types.Named); ok {
				if s, ok := named.Underlying().(*types.Struct); ok {
					for field := range s.Fields() {
						types_ = append(types_, field.Type())
					}
				}
			}
			for _, typ := range types_ {
				if _, ok := layoutOf(typ); ok {
					continue
				}
				checked++
				if typeClass(typ).class() == string(rTypeOther) {
					if _, isTuple := typ.(*types.Tuple); !isTuple && !slices.Contains([]string{"invalid type"}, typ.String()) {
						t.Errorf("%s.%s: typeClass(%s) is %s", path, name, typ, rTypeOther)
					}
				}
			}
		}
	}
	if checked < 50 {
		t.Errorf("only %d types without a layout were met", checked)
	}
}

// censusRun runs the analyzer on packages of testdata/census with the
// given flags, and returns the diagnostics.
func censusCorpus(t *testing.T, flags map[string]string, patterns ...string) []string {
	t.Helper()
	diagnostics, failed := censusTrial(t, flags, patterns...)
	for _, err := range failed {
		t.Fatal(err)
	}
	return diagnostics
}

// censusTrial is censusCorpus, which returns what failed.
func censusTrial(t *testing.T, flags map[string]string, patterns ...string) (diagnostics []string, failed []error) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("testdata", "census"))
	if err != nil {
		t.Fatal(err)
	}
	analyzer := newAnalyzer()
	for name, value := range flags {
		if err := analyzer.Flags.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	config := &packages.Config{
		Mode: packages.LoadAllSyntax,
		Dir:  filepath.Join(root, "src"),
		Env:  append(os.Environ(), "GOPATH="+root, "GO111MODULE=off", "GOPROXY=off", "GOWORK=off"),
	}
	loaded, err := packages.Load(config, patterns...)
	if err != nil {
		t.Fatalf("load packages: %v", err)
	}
	if packages.PrintErrors(loaded) > 0 {
		t.Fatal("the test packages do not compile")
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, loaded, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The first package that fails says why; those that import it fail
	// for it.
	for action := range graph.All() {
		if action.Err != nil && !strings.Contains(action.Err.Error(), "failed prerequisites") {
			failed = append(failed, fmt.Errorf("analysis of %s failed: %v", action.Package.PkgPath, action.Err))
		}
	}
	for _, action := range graph.Roots {
		if action.Err != nil && len(failed) == 0 {
			failed = append(failed, fmt.Errorf("analysis of %s failed: %v", action.Package.PkgPath, action.Err))
		}
		for _, d := range action.Diagnostics {
			diagnostics = append(diagnostics, d.Message)
		}
	}
	return diagnostics, failed
}

// TestCensus runs the census on testdata/census and holds each function to
// what it must report: the classes of its causes, what it assumed, and
// whether it was looked at in full; and the first cause of each function
// of census/first, which carries the weakest contract in source, to the
// refusal the ordinary run makes of it.
func TestCensus(t *testing.T) {
	parallel(t)
	out := filepath.Join(t.TempDir(), "census.jsonl")
	// No Z3 may start: the path named is none.
	if got := censusCorpus(t, map[string]string{"census": out, "census-scope": "census", "z3": "/nonexistent/z3", "cache": ""}, "census/..."); len(got) > 0 {
		t.Fatalf("a census reports nothing, and it reported %q", got)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := map[string]censusLine{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		var line censusLine
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			t.Fatal(err)
		}
		lines[line.Package+"."+line.Function] = line
	}
	kinds := func(line censusLine, kind string) []string {
		var classes []string
		for _, e := range line.Events {
			if e.Kind == kind && !slices.Contains(classes, e.Class) {
				classes = append(classes, e.Class)
			}
		}
		slices.Sort(classes)
		return classes
	}
	type want struct {
		causes, assumed, annotate string
		partial, stopped          bool
	}
	wants := map[string]want{
		"census/through.add":                {},
		"census/through.Sum":                {assumed: "assumed:module"},
		"census/through.Index":              {},
		"census/through.Each":               {annotate: "annotate:calls"},
		"census/through.Total":              {assumed: "assumed:calls assumed:module"},
		"census/through.(*file).Next":       {},
		"census/through.Drain":              {assumed: "assumed:module-method"},
		"census/through.Open":               {},
		"census/through.Unreachable":        {},
		"census/through.AfterExit":          {},
		"census/through.Forever":            {},
		"census/through.Exit":               {},
		"census/through.Encode":             {},
		"census/stops.Channel":              {causes: "channel:use"},
		"census/stops.Address":              {},
		"census/stops.Stat":                 {causes: "no-entry:std"},
		"census/stops.Goroutine":            {causes: "channel:use goroutine:go"},
		"census/stops.Generic":              {},
		"census/stops.HandedThenExit":       {causes: "channel:use"},
		"census/stops.EncodeThenChannel":    {causes: "channel:use"},
		"census/stops.Twice":                {causes: "channel:use"},
		"census/stops.UnusableThenChannel":  {causes: "channel:use contract:unusable"},
		"census/stops.Wrap":                 {causes: "scoped:kept"},
		"census/stops.Feed":                 {causes: "channel:use"},
		"census/stops.itoa":                 {},
		"census/stops.Hidden":               {causes: "no-entry:std", assumed: "assumed:module"},
		"census/stops.HiddenDecl":           {causes: "no-entry:std", assumed: "assumed:module"},
		"census/stops.Boxed":                {causes: "closure:recursive", assumed: "assumed:closure"},
		"census/stops.AddrSlice":            {},
		"census/through.Closure":            {},
		"census/stops.Exists":               {causes: "no-entry:std"},
		"census/stops.g":                    {},
		"census/stops.Switch":               {causes: "channel:use", assumed: "assumed:module"},
		"census/stops.Loop":                 {causes: "channel:use", assumed: "assumed:module"},
		"census/stops.twoResults":           {},
		"census/stops.mustOf":               {},
		"census/stops.MustPair":             {causes: "call:multi-value-args", assumed: "assumed:module"},
		"census/stops.Map":                  {},
		"census/stops.double":               {},
		"census/stops.Doubles":              {assumed: "assumed:calls assumed:module"},
		"census/stops.Upper":                {causes: "no-entry:other"},
		"census/through.(*Request).marshal": {},
		"census/through.Send":               {assumed: "assumed:module-method"},
		"census/through.Make":               {},
		"census/stops.(*Rec).Visit":         {causes: "recursion:through-call", assumed: "assumed:module"},
		"census/stops.Inspect":              {causes: "no-entry:std"},
		"census/stops.(*Item).Each":         {annotate: "annotate:calls"},
		"census/stops.Show":                 {causes: "recursion:through-value", assumed: "assumed:calls assumed:module"},
		"census/stops.(*List).Size":         {causes: "recursion:through-method", assumed: "assumed:module-method"},
		"census/stops.errorf":               {causes: "format:slice-pack"},
		"census/stops.(*Tree).String":       {causes: "recursion:through-format", assumed: "assumed:module"},
		"census/stops.Converted":            {causes: "channel:use convert:iface-array"},
		"census/xa.Check":                   {},
		"census/xa.Plain":                   {},
		"census/xa.NewStore":                {},
		"census/xa.(*Store).Get":            {},
		"census/xb.Load":                    {assumed: "assumed:module"},
		"census/xb.IsEmpty":                 {assumed: "assumed:module"},
		"census/xb.Make":                    {},
		"census/xb.(*server).handle":        {assumed: "assumed:module"},
		"census/through.Generated":          {partial: true, stopped: true},
		"census/stops.Broken":               {causes: "annotation:broken", partial: true, stopped: true},
		"census/first.Address":              {causes: "global:assign global:read"},
		"census/first.Stat":                 {causes: "no-entry:std"},
		"census/first.Channel":              {causes: "channel:use"},
		"census/first.Mixed":                {causes: "channel:use goroutine:go"},
	}
	for name, w := range wants {
		line, ok := lines[name]
		if !ok {
			t.Errorf("%s has no line", name)
			continue
		}
		got := want{causes: strings.Join(kinds(line, "cause"), " "), assumed: strings.Join(kinds(line, "assumed"), " "),
			annotate: strings.Join(kinds(line, "annotate"), " "), partial: line.Unseen > 0, stopped: line.Stopped}
		if got != w {
			t.Errorf("%s: got %+v, want %+v (events %+v, unseen at %v)", name, got, w, line.Events, line.UnseenAt)
		}
	}
	// A cycle names the edge the call graph cannot follow (F28 of the
	// review).
	for name, detail := range map[string]string{
		"census/stops.(*Rec).Visit": "reflect.ValueOf", "census/stops.Show": "cb",
		"census/stops.(*List).Size": "(census/stops.Sizer).Size", "census/stops.(*Tree).String": "census/stops.errorf",
	} {
		found := false
		for _, e := range lines[name].Events {
			found = found || strings.HasPrefix(e.Class, "recursion:") && e.Detail == detail
		}
		if !found {
			t.Errorf("%s: no recursion event with the detail %s in %+v", name, detail, lines[name].Events)
		}
	}
	if len(lines) != len(wants) {
		t.Errorf("%d lines for %d functions", len(lines), len(wants))
	}
	// The first cause is the ordinary run's refusal of the same function.
	compared := 0
	for _, d := range censusCorpus(t, map[string]string{"cache": ""}, "census/first") {
		name, msg, ok := strings.Cut(strings.TrimPrefix(d, "vego: cannot verify "), ": ")
		if !ok || !strings.HasPrefix(d, "vego: cannot verify ") {
			continue
		}
		line := lines["census/first."+name]
		first := ""
		for _, e := range line.Events {
			if e.Kind == "cause" || e.Kind == "proof" {
				first = e.Message
				break
			}
		}
		if first != msg {
			t.Errorf("%s: the census's first cause is %q, and the ordinary run's refusal %q", name, first, msg)
		}
		compared++
	}
	if compared != 4 {
		t.Errorf("%d functions of census/first were compared with the ordinary run, not 4", compared)
	}
	// A trust file with a problem ends the census with an error that names
	// it (F20 of the review).
	bad := filepath.Join(t.TempDir(), "vego-trusted.yaml")
	if err := os.WriteFile(bad, []byte("sizes:\n  memory: 256GB\n  reason: a reason\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, failed := censusTrial(t, map[string]string{"census": filepath.Join(t.TempDir(), "bad.jsonl"), "census-scope": "census", "trusted": bad, "cache": ""}, "census/through")
	if len(failed) == 0 || !strings.Contains(failed[0].Error(), bad) || !strings.Contains(failed[0].Error(), "version") {
		t.Errorf("a census under a trust file without its version gave %v", failed)
	}
}

// TestGuideCensusLine runs the census of the example of the guide, a module of
// its own, and holds the line it writes for Load to the one the guide
// shows, but for the time it took.
func TestGuideCensusLine(t *testing.T) {
	parallel(t)
	dir, err := filepath.Abs(filepath.Join("testdata", "censusmod"))
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "census.jsonl")
	analyzer := newAnalyzer()
	for name, value := range map[string]string{"census": out, "census-scope": "example.com/stats", "z3": "/nonexistent/z3", "cache": ""} {
		if err := analyzer.Flags.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax | packages.NeedModule, Dir: dir,
		Env: append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")}, "./...")
	if err != nil || packages.PrintErrors(loaded) > 0 {
		t.Fatalf("load: %v", err)
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, loaded, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatal(action.Err)
		}
	}
	text, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile(filepath.Join("..", "docs", "verification.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		var line censusLine
		if err := json.Unmarshal([]byte(l), &line); err != nil {
			t.Fatal(err)
		}
		if line.Function != "Load" {
			continue
		}
		line.Millis = 0
		b, err := json.Marshal(line)
		if err != nil {
			t.Fatal(err)
		}
		shown := strings.Replace(string(b), `,"ms":0`, "", 1)
		if !strings.Contains(string(guide), shown) {
			t.Errorf("the guide does not show the line of Load as the census writes it, but for ms:\n%s", shown)
		}
		return
	}
	t.Fatal("the census wrote no line for Load")
}

// TestArrayKind: the detail of an array class names what the first array
// a type holds is made of, which the census counts apart.
func TestArrayKind(t *testing.T) {
	pkg := types.NewPackage("example.com/kinds", "kinds")
	field := func(name string, typ types.Type) *types.Var {
		return types.NewField(token.NoPos, pkg, name, typ, false)
	}
	for typ, want := range map[types.Type]string{
		types.NewArray(types.Typ[types.String], 2):                                                 "strings",
		types.NewArray(types.NewStruct(nil, nil), 2):                                               "zero-size",
		types.NewArray(types.NewStruct([]*types.Var{field("X", types.Typ[types.Int])}, nil), 2):    "structs",
		types.NewArray(types.NewArray(types.Typ[types.Int], 2), 2):                                 "arrays",
		types.NewArray(types.NewPointer(types.Typ[types.Int]), 8):                                  "references, N <= 8",
		types.NewArray(types.NewSlice(types.Typ[types.Int]), 9):                                    "references, N > 8",
		types.NewPointer(types.NewArray(types.Typ[types.Int], 4)):                                  "numbers",
		types.NewStruct([]*types.Var{field("A", types.NewArray(types.Typ[types.String], 4))}, nil): "strings",
		types.NewSlice(types.Typ[types.Int]):                                                       "",
	} {
		if got := arrayKind(typ, map[types.Type]bool{}); got != want {
			t.Errorf("arrayKind(%s) = %q, want %q", typ, got, want)
		}
	}
}

// TestNoteStructPerPath holds noteStruct to one entry per distinct struct on
// each path, isolated across sibling branches, and pairing bound reads with
// structs seen before and during the quantifier.
func TestNoteStructPerPath(t *testing.T) {
	parallel(t)
	pkg := types.NewPackage("example.com/notestruct", "notestruct")
	stType := types.NewStruct([]*types.Var{
		types.NewField(token.NoPos, pkg, "Buf", types.NewArray(types.Typ[types.Byte], 16), false),
		types.NewField(token.NoPos, pkg, "A", types.Typ[types.Bool], false),
		types.NewField(token.NoPos, pkg, "B", types.Typ[types.Bool], false),
	}, nil)
	pv := &pkgVerifier{pass: &analysis.Pass{Pkg: pkg, TypesSizes: types.SizesFor("gc", "amd64")}}
	v := &fnVerifier{pkgVerifier: pv}
	st := &state{noted: map[string]bool{}}

	s1 := pv.structAt(stType, logic.Const("p#0", logic.Ref), logic.IntLit(0))
	for range 100 {
		v.noteStruct(st, s1)
	}
	if len(st.structsSeen) != 1 {
		t.Fatalf("after 100 notes of one struct, structsSeen has %d entries, want 1", len(st.structsSeen))
	}
	if len(st.hyps) != 0 {
		t.Fatalf("noting one struct alone stated %d facts, want 0", len(st.hyps))
	}

	left := st.clone()
	right := st.clone()

	s2 := pv.structAt(stType, logic.Const("q#0", logic.Ref), logic.IntLit(0))
	v.noteStruct(left, s2)
	hypsAfterS2 := len(left.hyps)
	if len(left.structsSeen) != 2 || hypsAfterS2 == 0 {
		t.Fatalf("left after s2: structsSeen=%d hyps=%d, want 2 and >0", len(left.structsSeen), hypsAfterS2)
	}
	v.noteStruct(left, s1)
	v.noteStruct(left, s2)
	if len(left.structsSeen) != 2 || len(left.hyps) != hypsAfterS2 {
		t.Fatalf("re-noting s1 and s2 on left grew structsSeen=%d hyps=%d, want 2 and %d", len(left.structsSeen), len(left.hyps), hypsAfterS2)
	}

	s3 := pv.structAt(stType, logic.Const("r#0", logic.Ref), logic.IntLit(0))
	v.noteStruct(right, s3)
	if len(right.structsSeen) != 2 {
		t.Fatalf("right after s3 has %d structsSeen, want 2 (sibling s2 must not leak)", len(right.structsSeen))
	}
	for _, h := range right.hyps {
		if strings.Contains(h.String(), "q#0") {
			t.Fatalf("right path received a fact mentioning sibling q#0: %s", h)
		}
	}

	// Bound read under a quantifier pairs with structs seen on the path,
	// including one noted after OpenBound, both when sink is the path state
	// and when follow already switched sink to boundSink (F23), without
	// adding the bound struct to the path's structsSeen.
	v.boundSink = &state{noted: map[string]bool{}, collecting: true, outer: left}
	s4 := pv.structAt(stType, logic.Const("u#0", logic.Ref), logic.IntLit(0))
	v.noteStruct(left, s4)
	sBound := pv.structAt(stType, logic.Const("xs#0", logic.Ref), logic.Mul(logic.Bound("i#0", logic.Int), logic.IntLit(pv.pass.TypesSizes.Sizeof(stType))))
	v.noteStruct(left, sBound)
	if len(left.structsSeen) != 3 {
		t.Fatalf("bound struct was appended to path structsSeen: got %d, want 3", len(left.structsSeen))
	}
	var sawP, sawQ, sawU bool
	for _, h := range v.boundSink.hyps {
		s := h.String()
		sawP = sawP || strings.Contains(s, "p#0")
		sawQ = sawQ || strings.Contains(s, "q#0")
		sawU = sawU || strings.Contains(s, "u#0")
	}
	if !sawP || !sawQ || !sawU {
		t.Fatalf("boundSink hyps missed a path struct (p=%v q=%v u=%v): %v", sawP, sawQ, sawU, v.boundSink.hyps)
	}
	// Multi-hop bound path where follow passes boundSink directly (F23).
	v.boundSink = &state{noted: map[string]bool{}, collecting: true, outer: left}
	s5 := pv.structAt(stType, logic.Const("v#0", logic.Ref), logic.IntLit(0))
	v.noteStruct(left, s5)
	sBoundHop := pv.structAt(stType, logic.Select(logic.Select(logic.Const("elem ptr", logic.SeqOf(logic.SeqOf(logic.Ref))), logic.Const("ps#0", logic.Ref)), logic.Bound("i#0", logic.Int)), logic.IntLit(0))
	v.noteStruct(v.boundSink, sBoundHop)
	var hopSawP, hopSawV bool
	for _, h := range v.boundSink.hyps {
		s := h.String()
		hopSawP = hopSawP || strings.Contains(s, "p#0")
		hopSawV = hopSawV || strings.Contains(s, "v#0")
	}
	if !hopSawP || !hopSawV {
		t.Fatalf("direct boundSink noteStruct missed path structs (p=%v v=%v): %v", hopSawP, hopSawV, v.boundSink.hyps)
	}
}

// TestBranchingStructCensus is the regression test for the quadratic
// structsSeen blowup that made (*fmt).fmtInteger take minutes in the census.
func TestBranchingStructCensus(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	const src = `package branchy

type fmtState struct {
	a, b, c, d, e, f, g, h, i, j, k, l bool
	wid, prec int
	intbuf [68]byte
}

func format(s *fmtState, n int) int {
	buf := s.intbuf[0:]
	if s.a { s.wid++ }
	if s.b { s.prec++ }
	if s.c { s.a = false }
	if s.d { s.b = false }
	if s.e { s.c = false }
	if s.f { s.d = false }
	if s.g { s.e = false }
	if s.h { s.f = false }
	if s.i { s.g = false }
	if s.j { s.h = false }
	if s.k { s.i = false }
	if s.l { s.j = false }
	if n > 0 { s.wid += len(buf) }
	return s.wid + s.prec
}
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/branchy\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "branchy.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "census.jsonl")
	analyzer := newAnalyzer()
	for name, value := range map[string]string{"census": out, "census-scope": "example.com/branchy", "z3": "/nonexistent/z3", "cache": ""} {
		if err := analyzer.Flags.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax | packages.NeedModule, Dir: dir,
		Env: append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")}, "./...")
	if err != nil || packages.PrintErrors(loaded) > 0 {
		t.Fatalf("load: %v", err)
	}
	start := time.Now()
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, loaded, nil)
	if err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatal(action.Err)
		}
	}
	if elapsed > 10*time.Second {
		t.Errorf("branching struct census took %v, want < 10s", elapsed)
	}
	text, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var line censusLine
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(text))), &line); err != nil {
		t.Fatal(err)
	}
	if !line.Stopped || !slices.ContainsFunc(line.Events, func(e censusEvent) bool { return e.Class == string(rPaths) }) {
		t.Errorf("expected format to stop at %s, got stopped=%v events=%v", rPaths, line.Stopped, line.Events)
	}
}

// TestUntagged checks that untagged strips struct tags and receivers across
// composite types and aliases while returning tag-free types without copying.
func TestUntagged(t *testing.T) {
	parallel(t)
	pkg := types.NewPackage("example.com/untag", "untag")
	f := func(name string, typ types.Type) *types.Var {
		return types.NewField(token.NoPos, pkg, name, typ, false)
	}
	plain := types.NewStruct([]*types.Var{f("A", types.Typ[types.Int])}, nil)
	tagged := types.NewStruct([]*types.Var{f("A", types.Typ[types.Int])}, []string{`json:"a"`})
	if got := untagged(plain); got != plain {
		t.Errorf("untagged(plain) allocated a copy: got %p, want %p", got, plain)
	}
	if !types.Identical(untagged(tagged), plain) {
		t.Errorf("untagged(tagged) = %s, want identical to %s", untagged(tagged), plain)
	}
	nestedPlain := types.NewStruct([]*types.Var{f("Inner", plain)}, nil)
	nestedTagged := types.NewStruct([]*types.Var{f("Inner", tagged)}, nil)
	if !types.Identical(untagged(nestedTagged), nestedPlain) {
		t.Errorf("untagged(nestedTagged) = %s, want identical to %s", untagged(nestedTagged), nestedPlain)
	}
	for _, pair := range [][2]types.Type{
		{types.NewPointer(tagged), types.NewPointer(plain)},
		{types.NewSlice(tagged), types.NewSlice(plain)},
		{types.NewArray(tagged, 2), types.NewArray(plain, 2)},
		{types.NewMap(tagged, tagged), types.NewMap(plain, plain)},
		{types.NewChan(types.SendRecv, tagged), types.NewChan(types.SendRecv, plain)},
	} {
		if !types.Identical(untagged(pair[0]), pair[1]) {
			t.Errorf("untagged(%s) = %s, want identical to %s", pair[0], untagged(pair[0]), pair[1])
		}
		if got := untagged(pair[1]); got != pair[1] {
			t.Errorf("untagged(%s) allocated a copy", pair[1])
		}
	}
	alias := types.NewAlias(types.NewTypeName(token.NoPos, pkg, "Alias", nil), plain)
	if got := untagged(alias); got != plain {
		t.Errorf("untagged(alias) = %T (%s), want plain struct", got, got)
	}
	recv := types.NewVar(token.NoPos, pkg, "r", plain)
	sig := types.NewSignatureType(recv, nil, nil, types.NewTuple(types.NewParam(token.NoPos, pkg, "x", tagged)), nil, false)
	gotSig := untagged(sig).(*types.Signature)
	if gotSig.Recv() != nil || !types.Identical(gotSig.Params().At(0).Type(), plain) {
		t.Errorf("untagged(sig) = %s, want receiverless with plain param", gotSig)
	}
}

// TestLiteralBoxedResult checks that censusLiteral boxes named results
// whose address is taken inside a function literal (the mcp.fileResourceHandler
// shape) instead of panicking in lvalue.
func TestLiteralBoxedResult(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/litbox\n\ngo 1.26\n")
	write("litbox.go", `package litbox

func wrap(errp *error) {
	_ = errp
}

func Make() func() error {
	return func() (err error) {
		defer wrap(&err)
		return nil
	}
}
`)
	loaded, err := packages.Load(&packages.Config{
		Mode: packages.LoadAllSyntax,
		Dir:  dir,
		Env:  append(os.Environ(), "GOWORK=off"),
	}, ".")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(loaded) > 0 {
		t.Fatal("failed to load litbox")
	}
	out := filepath.Join(dir, "census.jsonl")
	analyzer := newAnalyzer()
	for name, value := range map[string]string{"census": out, "census-scope": "example.com/litbox", "z3": "/nonexistent/z3", "cache": ""} {
		if err := analyzer.Flags.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, loaded, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatal(action.Err)
		}
	}
	text, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		var line censusLine
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatal(err)
		}
		for _, ev := range line.Events {
			if ev.Class == string(rInternal) {
				t.Errorf("%s hit %s: %s", line.Function, ev.Class, ev.Detail)
			}
		}
	}
}

// TestUnmodelledMapAndChanAssignClasses verifies that unmodelled map writes,
// map comma-ok reads, and channel comma-ok receives classify by their true
// root cause (type:map-key / type:chan) rather than assign:target or
// assign:multi-value.
func TestUnmodelledMapAndChanAssignClasses(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/assignclass\n\ngo 1.26\n")
	write("assignclass.go", `package assignclass

type Key struct{ A, B int }

func MapWrite(m map[Key]int, k Key) {
	m[k] = 1
}

func MapCommaOk(m map[Key]int, k Key) (int, bool) {
	v, ok := m[k]
	return v, ok
}

func ChanCommaOk(ch chan int) (int, bool) {
	v, ok := <-ch
	return v, ok
}
`)
	loaded, err := packages.Load(&packages.Config{
		Mode: packages.LoadAllSyntax,
		Dir:  dir,
		Env:  append(os.Environ(), "GOWORK=off"),
	}, ".")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(loaded) > 0 {
		t.Fatal("failed to load assignclass")
	}
	out := filepath.Join(dir, "census.jsonl")
	analyzer := newAnalyzer()
	for name, value := range map[string]string{"census": out, "census-scope": "example.com/assignclass", "z3": "/nonexistent/z3", "cache": ""} {
		if err := analyzer.Flags.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, loaded, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range graph.Roots {
		if action.Err != nil {
			t.Fatal(action.Err)
		}
	}
	text, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"MapWrite":    string(rTypeMapKey),
		"MapCommaOk":  string(rTypeMapKey),
		"ChanCommaOk": string(rChannel),
	}
	seen := map[string]bool{}
	for _, raw := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		var line censusLine
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatal(err)
		}
		wantClass, ok := want[line.Function]
		if !ok {
			continue
		}
		seen[line.Function] = true
		found := false
		for _, ev := range line.Events {
			if ev.Class == string(rAssignTarget) || ev.Class == string(rAssignMulti) {
				t.Errorf("%s misclassified as %s (%s)", line.Function, ev.Class, ev.Detail)
			}
			if ev.Class == wantClass {
				found = true
			}
		}
		if !found {
			t.Errorf("%s did not record expected class %s; events=%+v", line.Function, wantClass, line.Events)
		}
	}
	for fn := range want {
		if !seen[fn] {
			t.Errorf("missing census entry for %s", fn)
		}
	}
}
