package vego

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// The call graph of a package says which of its functions a call may lead
// to, for the recursion check and for the rule that a proof which used the
// contract of a function whose own proof failed establishes nothing. Its
// nodes are the functions of the package that have a body, verified,
// trusted, or neither, since code of the package that is not verified is
// visible and a call back through it has to be found, and every function
// literal that is used as a value. A literal called or deferred where it
// is written, bound to a variable that is only called, or handed to a
// trusted function under calls, is part of the function around it.
//
// An edge is resolved when the call or the use names its target: a static
// call, and a function or method named anywhere but as the function of a
// call, which whoever gets the value may call now. Every other call is
// unresolved, and goes to every target that it can reach by Go's types:
//
//   - a call of an interface method M goes to every method named M of a
//     type of the package whose signature, receiver aside, is identical,
//     by name alone when the receiver's type or the signature has type
//     parameters. The dynamic type of an interface value has the method,
//     and when it is a type of the package, or a type of another package
//     that embeds one, the method is declared on a type of the package;
//   - a call through a function value of signature S, and a range over a
//     function, goes to every function, method value, method expression,
//     and literal of the package that is used as a value of a type whose
//     signature is identical to S, by any signature when either has type
//     parameters. A function of the package gets into a value only by being
//     named, taken as a method value or expression, or written as a
//     literal, so inside the package each way is an escape the graph sees.
//     Code of another package can name only the exported functions, and the
//     methods with exported names, of a value of any type it gets from the
//     package, so those are escapes too;
//   - a call of a function of another package runs code that its
//     arguments, its receiver among them, can hold at any depth: a function
//     value of signature S goes as a call through a value of S does; an
//     interface value of type I goes to I's methods as a call of each does,
//     and to every method with an exported name of every type of the
//     package, which the code may find by a type assertion or reflection,
//     also of a type of another package that embeds it. A parameter that
//     the entry of the function lists under formats is given only to
//     formatting, which runs methods named String, Error, Format, and
//     GoString, at any depth.
//
// What code of another package keeps and runs at another time, at a later
// call or on another goroutine, is not followed; see "What a proof
// assumes" in the guide.

// edgeKey identifies a distinct target and kind of edge leaving a callNode.
type edgeKey struct {
	to       *callNode
	resolved bool
}

// callNode is a function of the package with a body, or a function literal
// used as a value.
type callNode struct {
	fn       *funcInfo
	lit      *ast.FuncLit
	edges    []callEdge
	resolved []callEdge
	hasEdge  map[edgeKey]bool
	// out is set when the body calls a function of another package, or
	// calls through a value or an interface value: such a call may run
	// what F33 says a call out of the package reaches (F10 of the review
	// of the design of F32).
	out bool
}

// rankEdgeKind classifies how a call-graph edge affects the value-rank measure
// on a cycle containing an unresolved edge (F44 Step 2).
//   - rankUnranked (0): may amplify or break the value-rank measure.
//   - rankPreserve: caller is strictly rank-bounded and this hop preserves rank.
//   - rankStrict: caller is strictly rank-bounded and this hop strictly decreases rank.
type rankEdgeKind uint8

const (
	rankUnranked rankEdgeKind = iota
	rankPreserve
	rankStrict
)

// callEdge is a call or a use of a function in a body.
type callEdge struct {
	to       *callNode
	at       token.Pos
	text     string
	resolved bool
	rank     rankEdgeKind
	// why says, for an edge into code of another package that only the
	// types allow, what lets that code reach the target.
	why string
	// class is, for an edge the graph cannot follow, the kind of call it
	// is, with what it calls, for the census; see edgeClass.
	class refusal
}

// callGraph holds the call graph of a package.
type callGraph struct {
	byObj map[*types.Func]*callNode
	lits  map[*ast.FuncLit]*callNode
	// escapes are the functions, methods, and literals used as values,
	// each with the type it is used as; ifaceValues the interface methods
	// used as method values, each standing for every method it may be.
	escapes     []valueEscape
	ifaceValues []*types.Func
	// sites holds the unresolved edges each call adds.
	sites map[*ast.CallExpr][]callEdge
	// outs holds what each node's own body runs of code from outside the
	// package, and summaries what each node runs with what it reaches;
	// see runs.go.
	outs      map[*callNode]*runsSet
	summaries map[*callNode]*runsSet
	// scc and sccResolved give each node's strongly connected component ID
	// over all edges and over resolved edges only, built once at the end of
	// buildGraph so cycleThrough can prune nodes outside self's component.
	scc, sccResolved map[*callNode]int
}

// valueEscape is a function of the package used as a value of a type.
type valueEscape struct {
	node *callNode
	t    types.Type
}

// name names a node in a message.
func (pv *pkgVerifier) nodeName(n *callNode) string {
	if n.fn != nil {
		return funcTitle(n.fn.obj)
	}
	at := pv.pass.Fset.Position(n.lit.Pos())
	return fmt.Sprintf("the function literal at %s:%d:%d", filepath.Base(at.Filename), at.Line, at.Column)
}

// funcTitle names a function, or a method with its receiver type.
func funcTitle(obj *types.Func) string {
	recv := obj.Type().(*types.Signature).Recv()
	if recv == nil {
		return obj.Name()
	}
	t := recv.Type()
	star := ""
	if p, ok := t.(*types.Pointer); ok {
		t, star = p.Elem(), "*"
	}
	name := types.TypeString(t, func(*types.Package) string { return "" })
	if star != "" {
		return "(" + star + name + ")." + obj.Name()
	}
	return name + "." + obj.Name()
}

// callGraph returns the call graph of the package, built when it is first
// asked for, once the annotations are collected. A package with nothing to
// verify never builds it. It reads the trust files as written and checks
// no entry, which would ask Z3.
func (pv *pkgVerifier) callGraph() *callGraph {
	if pv.graph == nil {
		pv.buildGraph()
	}
	return pv.graph
}

// buildGraph builds the call graph of the package.
func (pv *pkgVerifier) buildGraph() {
	// The graph reads what findSentinels and findFixed decide of the
	// package's variables, as which error variables are sentinels; one
	// built before them would be kept with what they had not decided.
	if pv.fixed == nil {
		panic("vego: internal error: the call graph is built before the package's variables are decided")
	}
	g := &callGraph{byObj: map[*types.Func]*callNode{}, lits: map[*ast.FuncLit]*callNode{}, sites: map[*ast.CallExpr][]callEdge{}}
	pv.graph = g
	for _, fn := range pv.order {
		if fn.decl.Body != nil {
			g.byObj[fn.obj] = &callNode{fn: fn}
		}
	}
	// The literals that are part of the function around them. A recursive
	// closure is a node of its own, in order above, and no value.
	inPlace := map[*ast.FuncLit]bool{}
	for _, rc := range pv.closures {
		inPlace[rc.lit] = true
	}
	for _, file := range pv.pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Body != nil {
					bound, _ := literalUses(pv.info, n.Body)
					for _, lit := range bound {
						inPlace[lit] = true
					}
				}
			case *ast.CallExpr:
				if lit, ok := ast.Unparen(n.Fun).(*ast.FuncLit); ok {
					inPlace[lit] = true
				}
				for _, arg := range pv.handedAsWritten(n) {
					if lit, ok := ast.Unparen(arg).(*ast.FuncLit); ok {
						inPlace[lit] = true
					}
				}
			}
			return true
		})
	}
	// Every literal used as a value is a node and an escape of its type,
	// also one that a verified function makes: the check of what such a
	// literal runs (stratification) does not count every call that the
	// graph follows, and it is not made when the verification of the
	// function stops before the literal.
	for _, file := range pv.pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if lit, ok := n.(*ast.FuncLit); ok && !inPlace[lit] {
				node := &callNode{lit: lit}
				g.lits[lit] = node
				g.escapes = append(g.escapes, valueEscape{node, pv.info.TypeOf(lit)})
			}
			return true
		})
	}
	pv.collectEscapes()
	for _, node := range g.byObj {
		pv.walkBody(node, node.fn.decl.Body)
	}
	for _, node := range g.lits {
		pv.walkBody(node, node.lit.Body)
	}
	var nodes []*callNode
	for _, fn := range pv.order {
		if node := g.byObj[fn.obj]; node != nil {
			nodes = append(nodes, node)
		}
	}
	for _, node := range g.lits {
		nodes = append(nodes, node)
	}
	g.scc = computeSCC(nodes, false)
	g.sccResolved = computeSCC(nodes, true)
}

// computeSCC assigns each node the ID of its strongly connected component
// via Tarjan's algorithm, walking either all edges or resolved edges only.
func computeSCC(nodes []*callNode, resolvedOnly bool) map[*callNode]int {
	comp := map[*callNode]int{}
	index, low := map[*callNode]int{}, map[*callNode]int{}
	onStack := map[*callNode]bool{}
	var stack []*callNode
	next, nextComp := 0, 1
	var visit func(n *callNode)
	visit = func(n *callNode) {
		index[n], low[n] = next, next
		next++
		stack = append(stack, n)
		onStack[n] = true
		edges := n.edges
		if resolvedOnly {
			edges = n.resolved
		}
		for _, e := range edges {
			if _, seen := index[e.to]; !seen {
				visit(e.to)
				low[n] = min(low[n], low[e.to])
			} else if onStack[e.to] {
				low[n] = min(low[n], index[e.to])
			}
		}
		if low[n] != index[n] {
			return
		}
		id := nextComp
		nextComp++
		for {
			m := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[m] = false
			comp[m] = id
			if m == n {
				break
			}
		}
	}
	for _, n := range nodes {
		if _, seen := index[n]; !seen {
			visit(n)
		}
	}
	return comp
}

// collectEscapes finds every function and method of the package used as a
// value, and every one that code of another package can name.
func (pv *pkgVerifier) collectEscapes() {
	g := pv.graph
	called := map[ast.Expr]bool{}
	for _, file := range pv.pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				called[ast.Unparen(call.Fun)] = true
			}
			return true
		})
	}
	for _, file := range pv.pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				selection := pv.info.Selections[n]
				method, _ := pv.info.Uses[n.Sel].(*types.Func)
				switch {
				case method == nil || called[n]:
				case selection != nil && isIfaceMethod(method):
					g.ifaceValues = append(g.ifaceValues, method)
				case g.byObj[method.Origin()] != nil:
					g.escapes = append(g.escapes, valueEscape{g.byObj[method.Origin()], pv.info.TypeOf(n)})
				}
				// The selected name is not a use of its own.
				ast.Inspect(n.X, func(m ast.Node) bool { return pv.escapeIdent(m, called) })
				return false
			}
			return pv.escapeIdent(n, called)
		})
	}
	// What code of another package can name.
	for _, fn := range pv.order {
		node := g.byObj[fn.obj]
		if node == nil || !fn.obj.Exported() {
			continue
		}
		sig := fn.obj.Type().(*types.Signature)
		if sig.Recv() == nil {
			g.escapes = append(g.escapes, valueEscape{node, sig})
			continue
		}
		g.escapes = append(g.escapes, valueEscape{node, withoutRecv(sig)})
		// As a method expression, with the receiver first, of the type and
		// of a pointer to it where the method set allows.
		recv := sig.Recv().Type()
		forms := []types.Type{recv}
		if _, isPointer := recv.(*types.Pointer); !isPointer {
			forms = append(forms, types.NewPointer(recv))
		}
		for _, form := range forms {
			params := append([]*types.Var{types.NewParam(token.NoPos, nil, "", form)}, slices.Collect(sig.Params().Variables())...)
			g.escapes = append(g.escapes, valueEscape{node, types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), sig.Results(), sig.Variadic())})
		}
	}
}

// escapeIdent records a function of the package named anywhere but as the
// function of a call as an escape of its type there.
func (pv *pkgVerifier) escapeIdent(n ast.Node, called map[ast.Expr]bool) bool {
	id, ok := n.(*ast.Ident)
	if !ok || called[id] {
		return true
	}
	if named, ok := pv.info.Uses[id].(*types.Func); ok {
		if node := pv.graph.byObj[named.Origin()]; node != nil {
			pv.graph.escapes = append(pv.graph.escapes, valueEscape{node, pv.info.TypeOf(id)})
		}
	}
	return true
}

// withoutRecv returns a signature without its receiver.
func withoutRecv(sig *types.Signature) *types.Signature {
	return types.NewSignatureType(nil, nil, nil, sig.Params(), sig.Results(), sig.Variadic())
}

// signatureOf returns the signature of a function type, without receiver.
func signatureOf(t types.Type) *types.Signature {
	if t == nil {
		return nil
	}
	sig, ok := t.Underlying().(*types.Signature)
	if !ok {
		return nil
	}
	return withoutRecv(sig)
}

// mentionsTypeParam reports whether a type has a type parameter in it.
func mentionsTypeParam(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := types.Unalias(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Named:
		if u.TypeParams().Len() > 0 && u.TypeArgs().Len() == 0 {
			return true
		}
		for arg := range u.TypeArgs().Types() {
			if mentionsTypeParam(arg, seen) {
				return true
			}
		}
		return false
	case *types.Pointer:
		return mentionsTypeParam(u.Elem(), seen)
	case *types.Slice:
		return mentionsTypeParam(u.Elem(), seen)
	case *types.Array:
		return mentionsTypeParam(u.Elem(), seen)
	case *types.Map:
		return mentionsTypeParam(u.Key(), seen) || mentionsTypeParam(u.Elem(), seen)
	case *types.Chan:
		return mentionsTypeParam(u.Elem(), seen)
	case *types.Signature:
		for _, tuple := range []*types.Tuple{u.Params(), u.Results()} {
			for v := range tuple.Variables() {
				if mentionsTypeParam(v.Type(), seen) {
					return true
				}
			}
		}
		return u.TypeParams().Len() > 0
	case *types.Struct:
		for field := range u.Fields() {
			if mentionsTypeParam(field.Type(), seen) {
				return true
			}
		}
	case *types.Interface:
		for method := range u.Methods() {
			if mentionsTypeParam(method.Type(), seen) {
				return true
			}
		}
	}
	return false
}

// signaturesMeet reports whether a value of one signature can be one of the
// other, matching type parameters structurally.
func signaturesMeet(a, b *types.Signature) bool {
	if a == nil || b == nil {
		return true
	}
	return sigMeets(canonSig(a), canonSig(b))
}

// methodsMatching returns the methods of the package that a call of an
// interface method of this name and signature may reach.
func (pv *pkgVerifier) methodsMatching(name string, sig *types.Signature) []*callNode {
	var found []*callNode
	for _, fn := range pv.order {
		node := pv.graph.byObj[fn.obj]
		msig := fn.obj.Type().(*types.Signature)
		if node == nil || msig.Recv() == nil || fn.obj.Name() != name {
			continue
		}
		if signaturesMeet(withoutRecv(msig), sig) {
			found = append(found, node)
		}
	}
	return found
}

// valuesMatching returns what a call through a function value of the given
// signature may reach.
func (pv *pkgVerifier) valuesMatching(sig *types.Signature) []*callNode {
	var found []*callNode
	seen := map[*callNode]bool{}
	add := func(nodes ...*callNode) {
		for _, node := range nodes {
			if !seen[node] {
				seen[node] = true
				found = append(found, node)
			}
		}
	}
	for _, escape := range pv.graph.escapes {
		if signaturesMeet(signatureOf(escape.t), sig) {
			add(escape.node)
		}
	}
	for _, method := range pv.graph.ifaceValues {
		if signaturesMeet(withoutRecv(method.Type().(*types.Signature)), sig) {
			add(pv.methodsMatching(method.Name(), withoutRecv(method.Type().(*types.Signature)))...)
		}
	}
	return found
}

// exportedMethods returns every method with an exported name of the
// package, which code of another package may find on a value it is given.
func (pv *pkgVerifier) exportedMethods() []*callNode {
	var found []*callNode
	for _, fn := range pv.order {
		if node := pv.graph.byObj[fn.obj]; node != nil && fn.obj.Type().(*types.Signature).Recv() != nil && fn.obj.Exported() {
			found = append(found, node)
		}
	}
	return found
}

// fmtMethodsMatching returns every method of the package whose name and exact
// signature package fmt may dispatch under active (or only Format/Error when
// errOnly is set).
func (pv *pkgVerifier) fmtMethodsMatching(active fmtActive, errOnly bool) []*callNode {
	var found []*callNode
	for _, fn := range pv.order {
		if node := pv.graph.byObj[fn.obj]; node != nil && isFmtMethodFor(fn.obj, active, errOnly) {
			found = append(found, node)
		}
	}
	return found
}

// codeTargets returns what code of another package may run that a value of
// the type can hold, at any depth.
func (pv *pkgVerifier) codeTargets(t types.Type, seen map[types.Type]bool) []*callNode {
	if t == nil || seen[t] {
		return nil
	}
	seen[t] = true
	if held, replaced := heldAs(t); replaced {
		return pv.codeTargets(held, seen)
	}
	switch u := t.Underlying().(type) {
	case *types.Signature:
		return pv.valuesMatching(withoutRecv(u))
	case *types.Interface:
		// What the value holds may be found by a type assertion or by
		// reflection: a value of any type of the package, with its
		// exported methods, or a function value of any type.
		found := pv.anythingTargets()
		for method := range u.Methods() {
			found = append(found, pv.methodsMatching(method.Name(), withoutRecv(method.Type().(*types.Signature)))...)
		}
		return found
	case *types.Basic:
		// An unsafe.Pointer may point to any value, which code of another
		// package can convert back to its type and call: it reaches what
		// an any reaches. The two types of the standard library whose
		// unsafe.Pointer their package fixes were walked as heldAs says
		// before they came here.
		if u.Kind() == types.UnsafePointer {
			return pv.anythingTargets()
		}
	case *types.Pointer:
		return pv.codeTargets(u.Elem(), seen)
	case *types.Slice:
		return pv.codeTargets(u.Elem(), seen)
	case *types.Array:
		return pv.codeTargets(u.Elem(), seen)
	case *types.Chan:
		return pv.codeTargets(u.Elem(), seen)
	case *types.Map:
		return append(pv.codeTargets(u.Key(), seen), pv.codeTargets(u.Elem(), seen)...)
	case *types.Struct:
		var found []*callNode
		for field := range u.Fields() {
			found = append(found, pv.codeTargets(field.Type(), seen)...)
		}
		return found
	}
	return nil
}

// anythingTargets returns what code of another package may run that a
// value which can hold anything holds: a value of any type of the package,
// found by a type assertion, by reflection, or by converting an
// unsafe.Pointer, with its exported methods, or a function value of any
// type.
func (pv *pkgVerifier) anythingTargets() []*callNode {
	return append(append(pv.exportedMethods(), pv.valuesMatching(nil)...), pv.cgoExported()...)
}

// cgoExported returns the functions of the package that a //export
// directive gives to C, which C may call by their symbol.
func (pv *pkgVerifier) cgoExported() []*callNode {
	var found []*callNode
	for _, fn := range pv.order {
		node := pv.graph.byObj[fn.obj]
		if node == nil || fn.decl.Doc == nil {
			continue
		}
		for _, c := range fn.decl.Doc.List {
			if strings.HasPrefix(c.Text, "//export ") {
				found = append(found, node)
				break
			}
		}
	}
	return found
}

// concreteMethods returns the methods with exported names declared on a
// type that is not an interface and on the types it holds at any depth,
// through fields, elements, and pointers: what code that is given a value
// of the type can find on it by assertion or reflection. What an interface
// or a function value inside holds is codeTargets'.
func (pv *pkgVerifier) concreteMethods(t types.Type, seen map[types.Type]bool) []*callNode {
	if t == nil || seen[t] {
		return nil
	}
	seen[t] = true
	if held, replaced := heldAs(t); replaced {
		return pv.concreteMethods(held, seen)
	}
	var found []*callNode
	if named, ok := types.Unalias(t).(*types.Named); ok {
		for method := range named.Origin().Methods() {
			if node := pv.graph.byObj[method]; node != nil && method.Exported() {
				found = append(found, node)
			}
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		found = append(found, pv.concreteMethods(u.Elem(), seen)...)
	case *types.Slice:
		found = append(found, pv.concreteMethods(u.Elem(), seen)...)
	case *types.Array:
		found = append(found, pv.concreteMethods(u.Elem(), seen)...)
	case *types.Chan:
		found = append(found, pv.concreteMethods(u.Elem(), seen)...)
	case *types.Map:
		found = append(found, pv.concreteMethods(u.Key(), seen)...)
		found = append(found, pv.concreteMethods(u.Elem(), seen)...)
	case *types.Struct:
		for field := range u.Fields() {
			found = append(found, pv.concreteMethods(field.Type(), seen)...)
		}
	}
	return found
}

// formatVisitKey deduplicates formatTargetsFor recursion by type, depth>0,
// stickyRO, and skipSelf.
type formatVisitKey struct {
	t        types.Type
	depthGT0 bool
	stickyRO bool
	skipSelf bool
}

// formatTargetsResult holds what formatTargetsFor finds: same-package method
// nodes, external concrete fmt methods, and whether an interface/reflect.Value
// or external method was reached.
type formatTargetsResult struct {
	nodes           []*callNode
	extMethods      []*types.Func
	mayCallExternal bool
	hitInterface    bool
}

// Canonical method keys for package fmt's four dispatched interfaces, matching
// runs.go's runsIndexFact method keys (S2-3).
var (
	fmtMethodKeysOnce    sync.Once
	fmtMethodKeyFormat   string
	fmtMethodKeyGoString string
	fmtMethodKeyError    string
	fmtMethodKeyString   string
)

func initFmtMethodKeys() {
	fmtMethodKeysOnce.Do(func() {
		fmtPkg := types.NewPackage("fmt", "fmt")
		stateObj := types.NewTypeName(token.NoPos, fmtPkg, "State", nil)
		stateType := types.NewNamed(stateObj, types.NewInterfaceType(nil, nil).Complete(), nil)
		fmtSig := types.NewSignatureType(nil, nil, nil,
			types.NewTuple(
				types.NewVar(token.NoPos, nil, "", stateType),
				types.NewVar(token.NoPos, nil, "", types.Typ[types.Rune]),
			), nil, false)
		fmtMethodKeyFormat = "Format|" + canonSig(fmtSig)
		fmtMethodKeyGoString = "GoString|" + canonSig(goStringerType.Method(0).Type().(*types.Signature))
		fmtMethodKeyError = "Error|" + canonSig(errorType.Method(0).Type().(*types.Signature))
		fmtMethodKeyString = "String|" + canonSig(stringerType.Method(0).Type().(*types.Signature))
	})
}

// fmtImportedTargets closes active fmt interface method keys over imported
// packages' runsIndexFacts (S2-3), returning the joined summary and targets
// in this package that an imported Format/GoString/Error/String may reach.
func (pv *pkgVerifier) fmtImportedTargets(active fmtActive, errOnly bool) (*runsSet, []*callNode) {
	initFmtMethodKeys()
	var keys []string
	if active.formatter {
		keys = append(keys, fmtMethodKeyFormat)
	}
	if active.goStringer && !errOnly {
		keys = append(keys, fmtMethodKeyGoString)
	}
	if active.stringable || errOnly {
		keys = append(keys, fmtMethodKeyError)
	}
	if active.stringable && !errOnly {
		keys = append(keys, fmtMethodKeyString)
	}
	var joined *runsSet
	for _, k := range keys {
		if impls := pv.implsOf(k, ""); impls != nil {
			if joined == nil {
				joined = newRunsSet()
			}
			joined.join(impls)
		}
	}
	if joined == nil {
		return nil, nil
	}
	reach := pv.closed(joined)
	targets := pv.targetsOf(reach)
	if joined.top && joined.ambient {
		targets = append(targets, pv.anythingTargets()...)
	}
	return joined, targets
}

// isPureExternalFmtMethod reports whether m (a concrete method in another
// package) is known to run no external/callback/ambient code: either its trust
// entry lists none of runs/calls/keeps/formats/encodes/decodes AND its receiver
// holds no code (S2-1: not under runs is not not run), or it has no entry and
// its imported runs summary is empty (non-ambient).
func (pv *pkgVerifier) isPureExternalFmtMethod(m *types.Func) bool {
	if m == nil || m.Pkg() == nil || m.Pkg() == pv.pass.Pkg {
		return false
	}
	origin := pv.originOf(m)
	if entry := pv.entryFor(origin.FullName()); entry != nil {
		if recv := m.Type().(*types.Signature).Recv(); recv != nil && holdsCode(recv.Type(), map[types.Type]bool{}) {
			return false
		}
		return len(entry.runs) == 0 && len(entry.calls) == 0 && len(entry.keeps) == 0 &&
			len(entry.formats) == 0 && len(entry.encodes) == 0 && len(entry.decodes) == 0
	}
	sum := pv.importedRuns(origin)
	return sum != nil && sum.empty()
}

// formatTargetsFor returns the methods that fmt's printValue walk of t may
// invoke under active and safePtrVerbs, tracking reflect.Value flagStickyRO vs
// flagEmbedRO (D1), promoted interface methods, reflect.Value unwrapping, and
// depth>0 pointer method sets before skipping pointer dereference (D6).
func (pv *pkgVerifier) formatTargetsFor(t types.Type, depth int, stickyRO, skipSelf, safePtrVerbs bool, active fmtActive, seen map[formatVisitKey]bool) formatTargetsResult {
	var res formatTargetsResult
	if t == nil || stickyRO {
		// Once flagStickyRO is set (unexported non-embedded struct field),
		// reflect propagates it to all descendants so CanInterface() is always
		// false and handleMethods never runs.
		return res
	}
	key := formatVisitKey{t, depth > 0, stickyRO, skipSelf}
	if seen[key] {
		return res
	}
	seen[key] = true
	merge := func(sub formatTargetsResult) {
		res.nodes = append(res.nodes, sub.nodes...)
		res.extMethods = append(res.extMethods, sub.extMethods...)
		res.mayCallExternal = res.mayCallExternal || sub.mayCallExternal
		res.hitInterface = res.hitInterface || sub.hitInterface
	}
	if !skipSelf && isReflectValueType(t) {
		res.nodes = append(res.nodes, pv.fmtMethodsMatching(active, false)...)
		res.hitInterface = true
		return res
	}
	if types.IsInterface(t) {
		res.nodes = append(res.nodes, pv.fmtMethodsMatching(active, false)...)
		res.hitInterface = true
		return res
	}
	if !skipSelf {
		set := types.NewMethodSet(t)
		for selection := range set.Methods() {
			method, _ := selection.Obj().(*types.Func)
			if !isFmtMethodFor(method, active, false) {
				continue
			}
			if isIfaceMethod(method) {
				// Promoted from an embedded interface: may dispatch to any
				// package method of that exact fmt interface.
				var mActive fmtActive
				errOnly := false
				switch method.Name() {
				case "Format":
					mActive.formatter = true
				case "GoString":
					mActive.goStringer = true
				case "Error":
					errOnly = true
				case "String":
					mActive.stringable = true
				}
				res.nodes = append(res.nodes, pv.fmtMethodsMatching(mActive, errOnly)...)
				res.hitInterface = true
				continue
			}
			if node := pv.graph.byObj[method.Origin()]; node != nil {
				res.nodes = append(res.nodes, node)
			} else if !pv.isPureExternalFmtMethod(method) {
				res.extMethods = append(res.extMethods, method)
				res.mayCallExternal = true
			}
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		if _, isTP := types.Unalias(u.Elem()).(*types.TypeParam); isTP {
			// A pointer to a type parameter (*T) may instantiate to a concrete
			// pointer with pointer-receiver fmt methods at any depth (S3-1).
			res.nodes = append(res.nodes, pv.fmtMethodsMatching(active, false)...)
			res.hitInterface = true
			return res
		}
		if depth > 0 && (safePtrVerbs || isNonDerefPointee(u.Elem())) {
			// fmt/print.go:905 skips dereferencing at depth > 0 (method set of
			// the pointer itself was already checked above).
			return res
		}
		switch u.Elem().Underlying().(type) {
		case *types.Array, *types.Slice, *types.Struct, *types.Map:
			_, isUnnamedPtr := types.Unalias(t).(*types.Pointer)
			merge(pv.formatTargetsFor(u.Elem(), 1, false, isUnnamedPtr, safePtrVerbs, active, seen))
		}
	case *types.Slice:
		merge(pv.formatTargetsFor(u.Elem(), depth+1, false, false, safePtrVerbs, active, seen))
	case *types.Array:
		merge(pv.formatTargetsFor(u.Elem(), depth+1, false, false, safePtrVerbs, active, seen))
	case *types.Map:
		merge(pv.formatTargetsFor(u.Key(), depth+1, false, false, safePtrVerbs, active, seen))
		merge(pv.formatTargetsFor(u.Elem(), depth+1, false, false, safePtrVerbs, active, seen))
	case *types.Struct:
		for field := range u.Fields() {
			if field.Exported() {
				merge(pv.formatTargetsFor(field.Type(), depth+1, false, false, safePtrVerbs, active, seen))
			} else if field.Embedded() && !types.IsInterface(field.Type()) {
				// D1: unexported embedded struct sets flagEmbedRO (not
				// flagStickyRO), which clears on nested exported fields.
				merge(pv.formatTargetsFor(field.Type(), depth+1, false, true, safePtrVerbs, active, seen))
			}
		}
	}
	return res
}

// fmtGraphOutcome is the call-graph effect of one formatted operand.
type fmtGraphOutcome struct {
	targets       []*callNode
	handsCode     bool
	setsOutFormat bool
	setsOutTop    bool
	extraOut      *runsSet
	relyKeys      []string
}

// activeForVerbs computes the active fmt interfaces and safePtrVerbs flag for
// printValue walking a value of type t under ov.
func activeForVerbs(t types.Type, ov operandVerbs, wrapErrs bool) (fmtActive, bool) {
	if !ov.known {
		return fmtActive{formatter: true, goStringer: true, stringable: true}, false
	}
	ptrKind := isPointerKind(t)
	active := fmtActive{formatter: true}
	safePtrVerbs := true
	for _, u := range ov.uses {
		if u.isStar || u.verb == 'T' || (u.verb == 'p' && ptrKind) {
			continue
		}
		switch u.verb {
		case 'v', 'p', 'b', 'o', 'd', 'x', 'X':
		default:
			safePtrVerbs = false
		}
		if u.sharpV {
			active.goStringer = true
		}
		if isStringableVerb(u, wrapErrs) {
			active.stringable = true
		}
	}
	return active, safePtrVerbs
}

// analyzeConcreteFormatArg computes the call-graph effect of formatting a
// non-error-interface type t under ov (and wrapErrs). includeOwn is true when
// formattedMethods emits no resolved edge for this operand (eo.concrete of an
// error interface, or a call to a variadic formatting forwarder W), so its own
// same-package String()/Error() must stay in targets.
func (pv *pkgVerifier) analyzeConcreteFormatArg(t types.Type, ov operandVerbs, wrapErrs, verifiedNode, includeOwn bool) fmtGraphOutcome {
	plan := classifyFormatArg(t, ov, wrapErrs)
	switch plan.kind {
	case opStar, opType, opPtrAddr:
		return fmtGraphOutcome{}
	}
	if plan.why == "" && plan.call == nil {
		// plainWalkReason proved fmt calls no methods at any depth.
		return fmtGraphOutcome{}
	}
	catchPanicTargets := func() []*callNode {
		return pv.fmtMethodsMatching(fmtActive{formatter: true, stringable: true}, false)
	}
	addExternalMethod := func(out *fmtGraphOutcome, m *types.Func) {
		mSum := pv.importedRuns(pv.originOf(m))
		if mSum != nil {
			if out.extraOut == nil {
				out.extraOut = newRunsSet()
			}
			out.extraOut.join(mSum)
			reach := pv.closed(mSum)
			out.targets = append(out.targets, pv.targetsOf(reach)...)
			if mSum.top && mSum.ambient {
				out.targets = append(out.targets, pv.anythingTargets()...)
			}
		} else {
			if holdsCode(t, map[types.Type]bool{}) {
				out.setsOutTop = true
			}
			out.targets = append(out.targets, pv.codeTargets(t, map[types.Type]bool{})...)
			out.targets = append(out.targets, pv.concreteMethods(t, map[types.Type]bool{})...)
		}
	}
	if plan.kind == opMethod && plan.call != nil {
		m := plan.call.method
		if m.Pkg() == pv.pass.Pkg {
			if to := pv.graph.byObj[m.Origin()]; to != nil {
				var targets []*callNode
				if includeOwn {
					targets = []*callNode{to}
				}
				if !verifiedNode {
					// In an unverified body, m may panic and fmt.catchPanic
					// prints the panic payload with %v.
					targets = append(targets, catchPanicTargets()...)
					return fmtGraphOutcome{targets: targets, handsCode: true, setsOutFormat: true}
				}
				// When !includeOwn and verifiedNode, walkBody already emitted
				// the resolved edge to m (S2-2).
				return fmtGraphOutcome{targets: targets}
			}
			return fmtGraphOutcome{targets: catchPanicTargets(), handsCode: true, setsOutFormat: true}
		}
		if verifiedNode && pv.isPureExternalFmtMethod(m) {
			return fmtGraphOutcome{}
		}
		out := fmtGraphOutcome{handsCode: true, setsOutFormat: true}
		addExternalMethod(&out, m)
		if !verifiedNode {
			out.targets = append(out.targets, catchPanicTargets()...)
		}
		return out
	}
	active, safePtrVerbs := activeForVerbs(t, ov, wrapErrs)
	res := pv.formatTargetsFor(t, 0, false, false, safePtrVerbs, active, map[formatVisitKey]bool{})
	nodes := res.nodes
	// Only strip THIS operand's own resolved method (never another operand's, S2-2).
	if !includeOwn && plan.call != nil && plan.call.method.Pkg() == pv.pass.Pkg {
		if own := pv.graph.byObj[plan.call.method.Origin()]; own != nil {
			nodes = slices.DeleteFunc(slices.Clone(nodes), func(n *callNode) bool { return n == own })
		}
	}
	out := fmtGraphOutcome{targets: nodes}
	if res.hitInterface {
		if impOut, impTargets := pv.fmtImportedTargets(active, false); impOut != nil {
			out.extraOut = impOut
			out.targets = append(out.targets, impTargets...)
		}
	}
	for _, em := range res.extMethods {
		addExternalMethod(&out, em)
	}
	if res.mayCallExternal || res.hitInterface || holdsCode(t, map[types.Type]bool{}) {
		out.handsCode = true
		out.setsOutFormat = true
	}
	if !verifiedNode && (len(res.nodes) > 0 || res.mayCallExternal || res.hitInterface) {
		out.targets = append(out.targets, catchPanicTargets()...)
		out.handsCode = true
		out.setsOutFormat = true
	}
	return out
}

// analyzeFormatOperand computes the call-graph effect of one formatted operand
// in handedCode or at a fmtForwarder call site, combining verb awareness,
// error-origin precision (gated on verifiedNode per D6), cross-package implsOf
// closure (S2-3), and D1/D6 formatTargetsFor rules.
func (pv *pkgVerifier) analyzeFormatOperand(arg ast.Expr, ov operandVerbs, wrapErrs, spread, verifiedNode, includeOwn bool, eo errOriginResult) fmtGraphOutcome {
	allActive := fmtActive{formatter: true, goStringer: true, stringable: true}
	if spread {
		impOut, impTargets := pv.fmtImportedTargets(allActive, false)
		return fmtGraphOutcome{
			targets:       append(pv.fmtMethodsMatching(allActive, false), impTargets...),
			handsCode:     true,
			setsOutFormat: true,
			extraOut:      impOut,
		}
	}
	t := pv.info.TypeOf(arg)
	plan := classifyFormatArg(t, ov, wrapErrs)
	switch plan.kind {
	case opStar, opType, opPtrAddr:
		return fmtGraphOutcome{}
	case opError:
		if eo.known && len(eo.concrete) == 0 {
			return fmtGraphOutcome{relyKeys: eo.relyKeys}
		}
		if eo.known && len(eo.concrete) > 0 {
			out := fmtGraphOutcome{relyKeys: eo.relyKeys}
			for _, ct := range eo.concrete {
				sub := pv.analyzeConcreteFormatArg(ct, ov, wrapErrs, verifiedNode, true)
				out.targets = append(out.targets, sub.targets...)
				out.handsCode = out.handsCode || sub.handsCode
				out.setsOutFormat = out.setsOutFormat || sub.setsOutFormat
				out.setsOutTop = out.setsOutTop || sub.setsOutTop
				if sub.extraOut != nil {
					if out.extraOut == nil {
						out.extraOut = newRunsSet()
					}
					out.extraOut.join(sub.extraOut)
				}
			}
			return out
		}
		// Unknown-origin error interface.
		if verifiedNode && ov.known {
			allStringable := true
			for _, u := range ov.uses {
				if u.isStar || u.verb == 'T' {
					continue
				}
				if !isStringableVerb(u, wrapErrs) {
					allStringable = false
					break
				}
			}
			if allStringable {
				// D6 + S2-3: for stringable verbs on error in a verified node,
				// fmt can only dispatch Format(fmt.State, rune) or Error() string
				// (same-package and imported).
				errActive := fmtActive{formatter: true}
				impOut, impTargets := pv.fmtImportedTargets(errActive, true)
				return fmtGraphOutcome{
					targets:       append(pv.fmtMethodsMatching(errActive, true), impTargets...),
					handsCode:     true,
					setsOutFormat: true,
					extraOut:      impOut,
				}
			}
			active, _ := activeForVerbs(t, ov, wrapErrs)
			impOut, impTargets := pv.fmtImportedTargets(active, false)
			return fmtGraphOutcome{
				targets:       append(pv.fmtMethodsMatching(active, false), impTargets...),
				handsCode:     true,
				setsOutFormat: true,
				extraOut:      impOut,
			}
		}
		impOut, impTargets := pv.fmtImportedTargets(allActive, false)
		return fmtGraphOutcome{
			targets:       append(pv.fmtMethodsMatching(allActive, false), impTargets...),
			handsCode:     true,
			setsOutFormat: true,
			extraOut:      impOut,
		}
	}
	return pv.analyzeConcreteFormatArg(t, ov, wrapErrs, verifiedNode, includeOwn)
}

// walkBody adds the edges of a body to its node. A literal used as a value
// is a node of its own and is not walked here.
func (pv *pkgVerifier) walkBody(node *callNode, body *ast.BlockStmt) {
	g := pv.graph
	trusted := node.fn != nil && pv.entryFor(node.fn.obj.FullName()) != nil
	var bound map[*types.Var]*ast.FuncLit
	if node.fn != nil {
		bound, _ = literalUses(pv.info, node.fn.decl.Body)
	}
	seenEdges := map[edgeKey]bool{}
	edgeIdx := map[edgeKey]int{}
	siteIdx := map[*ast.CallExpr]map[*callNode]int{}
	nodeRanked := pv.callNodeRankBounded(node)
	callRank := rankUnranked
	if nodeRanked {
		callRank = rankPreserve
	}
	edge := func(to *callNode, at token.Pos, text string, resolved bool, rk rankEdgeKind) callEdge {
		e := callEdge{to: to, at: at, text: text, resolved: resolved, rank: rk}
		k := edgeKey{to, resolved}
		if idx, seen := edgeIdx[k]; !seen {
			edgeIdx[k] = len(node.edges)
			seenEdges[k] = true
			node.edges = append(node.edges, e)
			if resolved {
				node.resolved = append(node.resolved, e)
			}
		} else if e.rank < node.edges[idx].rank {
			node.edges[idx] = e
		}
		return e
	}
	unresolved := func(call *ast.CallExpr, text, why string, targets []*callNode, rk rankEdgeKind) {
		class := pv.edgeClass(call, text)
		sIdx := siteIdx[call]
		if sIdx == nil {
			sIdx = map[*callNode]int{}
			siteIdx[call] = sIdx
		}
		for _, to := range targets {
			e := callEdge{to: to, at: call.Pos(), text: text, why: why, class: class, rank: rk}
			k := edgeKey{to, false}
			if idx, seen := edgeIdx[k]; !seen {
				edgeIdx[k] = len(node.edges)
				seenEdges[k] = true
				node.edges = append(node.edges, e)
			} else if e.rank < node.edges[idx].rank {
				node.edges[idx] = e
			}
			if idx, seen := sIdx[to]; !seen {
				sIdx[to] = len(g.sites[call])
				g.sites[call] = append(g.sites[call], e)
			} else if e.rank < g.sites[call][idx].rank {
				g.sites[call][idx] = e
			}
		}
	}
	node.hasEdge = seenEdges
	pv.walking = node
	defer func() { pv.walking = nil }()
	out := g.outOf(node)
	verifiedNode := pv.nodeVerified(node)
	calledFun := map[ast.Expr]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			calledFun[ast.Unparen(call.Fun)] = true
		}
		return true
	})
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if !calledFun[n] {
				pv.methodValueTaken(n, out, unresolved)
			}
		case *ast.FuncLit:
			if slices.ContainsFunc(pv.closures, func(rc *recClosure) bool { return rc.lit == n && (node.fn == nil || node.fn.closure != rc) }) {
				return false
			}
			return g.lits[n] == nil
		case *ast.Ident:
			if named, ok := pv.info.Uses[n].(*types.Func); ok {
				if to := g.byObj[named.Origin()]; to != nil {
					edge(to, n.Pos(), named.Name(), true, callRank)
				}
			}
		case *ast.RangeStmt:
			if rangesByCalling(pv.info.TypeOf(n.X)) {
				sig := signatureOf(pv.info.TypeOf(n.X))
				out.addFunc(sig)
				for _, to := range pv.valuesMatching(sig) {
					edge(to, n.Pos(), "range over "+types.ExprString(n.X), false, rankUnranked)
				}
				if ak := pv.visibleAmbient(); !ak.empty() {
					for _, to := range pv.targetsOf(ak) {
						edge(to, n.Pos(), "range over "+types.ExprString(n.X), false, rankUnranked)
					}
				}
				if impls := pv.implsOf("", keyOfFunc(sig)); impls != nil {
					out.join(impls)
					for _, to := range pv.targetsOf(pv.closed(impls)) {
						edge(to, n.Pos(), "range over "+types.ExprString(n.X), false, rankUnranked)
					}
				}
			}
		case *ast.CallExpr:
			text := types.ExprString(n)
			for _, method := range pv.formattedMethods(n) {
				if to := g.byObj[method.Origin()]; to != nil {
					edge(to, n.Pos(), "formats with "+text, true, callRank)
				}
			}
			tv := pv.info.Types[n.Fun]
			if tv.IsType() || tv.IsBuiltin() {
				break
			}
			// json.NewEncoder(w).Encode(v) in one expression calls w.Write
			// and nothing else of w; what it encodes runs nothing of the
			// package (json.go). The NewEncoder inside it is part of it.
			if verifiedNode && pv.isEncoderInner(n) {
				break
			}
			if w := pv.encoderInPlace(n); w != nil && verifiedNode {
				node.out = true
				encode := pv.staticCalleeAt(n)
				pv.handedCode(n, encode.Type().(*types.Signature), pv.entryFor(encode.FullName()), encode.Pkg(), false, false, encode.FullName(), false, text, rankUnranked, unresolved)
				wt := pv.info.TypeOf(w)
				if obj, _, _ := types.LookupFieldOrMethod(wt, true, pv.pass.Pkg, "Write"); obj != nil {
					method := obj.(*types.Func)
					if isIface(wt) {
						unresolved(n, text, "", pv.methodsMatching("Write", withoutRecv(method.Type().(*types.Signature))), rankUnranked)
					} else if to := g.byObj[method.Origin()]; to != nil {
						edge(to, n.Pos(), text, true, callRank)
					}
				}
				// What w is, as an argument written out, is walked as any
				// expression is.
				return true
			}
			// json.NewDecoder(io.LimitReader(r, n)).Decode(v) calls r.Read
			// and nothing else of r; what it decodes into runs nothing of
			// the package (jsondecode.go).
			if _, limit, limited := pv.decoderInPlace(n); limited && verifiedNode {
				node.out = true
				decode := pv.staticCalleeAt(n)
				pv.handedCode(n, decode.Type().(*types.Signature), pv.entryFor(decode.FullName()), decode.Pkg(), false, false, decode.FullName(), false, text, rankUnranked, unresolved)
				r := limit.Args[0]
				rt := pv.info.TypeOf(r)
				if obj, _, _ := types.LookupFieldOrMethod(rt, true, pv.pass.Pkg, "Read"); obj != nil {
					method := obj.(*types.Func)
					if isIface(rt) {
						unresolved(n, text, "", pv.methodsMatching("Read", withoutRecv(method.Type().(*types.Signature))), rankUnranked)
					} else if to := g.byObj[method.Origin()]; to != nil {
						edge(to, n.Pos(), text, true, callRank)
					}
				}
				return true
			}
			if callee := pv.staticCalleeAt(n); callee != nil {
				// What a function under Calls is handed runs during the
				// call: a literal is walked as part of the body, a function
				// of the package is named, and anything else, a value from
				// outside or a function the graph does not walk, is called
				// with what the types of the parameter's parameters can
				// hold (F3 of the design review of F40).
				if own := pv.sourceCallsOf(callee); own != nil && callee.Pkg() == pv.pass.Pkg {
					sig := callee.Type().(*types.Signature)
					for _, b := range bindArgsLoose(pv.info, n, sig) {
						cb := own.calls.get(b.param)
						if cb == nil {
							continue
						}
						var handed *types.Func
						var isLit bool
						if !b.multi {
							handed, isLit = pv.handedFunc(b.expr)
						}
						if isLit || handed != nil && g.byObj[handed.Origin()] != nil {
							continue
						}
						why := fmt.Sprintf("%s is handed %s, which it calls under Calls", callee.Name(), types.ExprString(b.expr))
						if handed == nil {
							cbRk := callRank
							cbOut := newRunsSet()
							cbOut.addFunc(cb.sig)
							if pv.closed(cbOut).unranked {
								cbRk = rankUnranked
							}
							unresolved(n, text, why, pv.valuesMatching(cb.sig), cbRk)
						}
						for param := range cb.sig.Params().Variables() {
							unresolved(n, text, why, pv.codeTargets(param.Type(), map[types.Type]bool{}), rankUnranked)
						}
					}
				}
				if callee.Pkg() == pv.pass.Pkg {
					var callerFn *types.Func
					if node.fn != nil {
						callerFn = node.fn.obj
					}
					if _, fOps, fOvs, fWrapErrs, fSpread, ok := pv.forwardedCallOperands(n, callerFn); ok {
						anyHandsCode := false
						for i, fArg := range fOps {
							eo := pv.errorOriginAtCall(fArg, verifiedNode)
							// Forwarder call sites are never checked by checkFormattable,
							// so pass verifiedNode=false to keep catchPanic targets and
							// disable verified-only short-circuits (S3-2).
							fo := pv.analyzeFormatOperand(fArg, fOvs[i], fWrapErrs, fSpread, false, true, eo)
							anyHandsCode = anyHandsCode || fo.handsCode
							if verifiedNode && len(fo.relyKeys) > 0 {
								pv.rely(fo.relyKeys)
							}
							if fo.setsOutFormat {
								out.format = true
							}
							if fo.setsOutTop {
								out.top = true
							}
							if fo.extraOut != nil {
								out.join(fo.extraOut)
							}
							if len(fo.targets) > 0 {
								unresolved(n, "formats with "+text, fmt.Sprintf("formatting %s runs the methods String, Error, Format, and GoString of what it holds, "+
									"through exported fields and, for an interface value, of any type of the package", types.ExprString(fArg)),
									fo.targets, rankUnranked)
							}
						}
						if anyHandsCode {
							node.out = true
							pv.ambientAt(n, text, unresolved)
						}
					}
				}
				if callee.Pkg() == pv.pass.Pkg && g.byObj[pv.originOf(callee)] == nil && !isIfaceMethod(callee) {
					pv.outWithoutBody(n, callee, out)
				}
				if verifiedNode && callee.Pkg() != pv.pass.Pkg && pv.resultHeld(callee) {
					// What the call returns may be code that the callee kept
					// from an earlier call, which verified code of this
					// package may run (F9 of the review of step 0 of F43). In
					// code that is not verified, running what code that is not
					// verified kept is what "What a proof assumes" assumes
					// away.
					out.ambient = true
				}
				if callee.Pkg() != pv.pass.Pkg && (callee.Pkg().Path() == "C" || strings.HasPrefix(callee.Name(), "_Cfunc_")) {
					// C may call any function of the program that cgo
					// exports, whatever it is handed.
					out.top, out.ambient = true, true
				}
				if callee.Pkg() != pv.pass.Pkg {
					node.out = node.out || !pv.isolatedCall(n, callee)
					// What a call of a function of another package may run of
					// the code its arguments and receiver hold.
					origin := pv.originOf(callee)
					pv.handedCode(n, callee.Type().(*types.Signature), pv.entryFor(origin.FullName()), origin.Pkg(),
						errorConstructor(callee) && callee.Name() == "Errorf", true, origin.FullName(), false, text, callRank, unresolved)
				}
				break
			}
			switch fun := ast.Unparen(n.Fun).(type) {
			case *ast.FuncLit:
				return true
			case *ast.Ident:
				if variable, ok := pv.info.Uses[fun].(*types.Var); ok && bound[variable] != nil {
					return true
				}
				// A trusted function calls what its caller hands it under
				// calls, and that is followed where it is handed over.
				if variable, ok := pv.info.Uses[fun].(*types.Var); ok && trusted && pv.callsParam(node.fn, variable) {
					out.addFunc(signatureOf(variable.Type()))
					return true
				}
				// So does a verified one under Calls (F3 of the design
				// review of F40), where it is handed over.
				if variable, ok := pv.info.Uses[fun].(*types.Var); ok && node.fn != nil && node.fn.calls.len() > 0 {
					if cb := node.fn.calls.get(variable); cb != nil && cb.source {
						out.addFunc(signatureOf(variable.Type()))
						node.out = true
						return true
					}
				}
			}
			node.out = true
			pv.valueCallArguments(n, text, callRank, unresolved)
			if method, _ := throughValue(pv.info, n); method != nil {
				out.addMethod(method)
				unresolved(n, text, "", pv.methodsMatching(method.Name(), withoutRecv(method.Type().(*types.Signature))), callRank)
				key := ""
				if method.Exported() {
					key = method.Name() + "|" + canonSig(withoutRecv(method.Type().(*types.Signature)))
				}
				pv.implsAt(n, node, out, key, "", text, fmt.Sprintf("a method %s of a type of a package this one imports may be what %s runs", method.Name(), text), callRank, unresolved)
				pv.ambientAt(n, text, unresolved)
				break
			}
			sig := signatureOf(pv.info.TypeOf(n.Fun))
			out.addFunc(sig)
			unresolved(n, text, "", pv.valuesMatching(sig), callRank)
			pv.implsAt(n, node, out, "", keyOfFunc(sig), text, fmt.Sprintf("a function of a package this one imports may be what %s calls", text), callRank, unresolved)
			pv.ambientAt(n, text, unresolved)
		}
		return true
	})
}

// valueCallArguments adds what the implementation of a call with no static
// callee, an interface method or a function value, may run of what the
// call's arguments hold: it may be code of another package. A type entry
// of the trust file for the method or the function type may claim what it
// finds on them, as an entry for a function does.
func (pv *pkgVerifier) valueCallArguments(call *ast.CallExpr, text string, callRank rankEdgeKind, unresolved func(*ast.CallExpr, string, string, []*callNode, rankEdgeKind)) {
	var sig *types.Signature
	var entry *trustEntry
	var from *types.Package
	who, inSource := "", false
	if method, _ := throughValue(pv.info, call); method != nil {
		sig, from, who = method.Type().(*types.Signature), method.Pkg(), method.FullName()
		entry = pv.entryFor(method.FullName())
		inSource = method.Pkg() != nil && pv.inAnalysedModule(method.Pkg(), method.Pos())
	} else {
		sig = signatureOf(pv.info.TypeOf(call.Fun))
		if named, ok := types.Unalias(pv.info.TypeOf(call.Fun)).(*types.Named); ok && named.Obj().Pkg() != nil {
			entry, from, who = pv.entryFor(funcTypeKey(named.Obj())), named.Obj().Pkg(), funcTypeKey(named.Obj())
			inSource = pv.inAnalysedModule(named.Obj().Pkg(), named.Obj().Pos())
		}
	}
	if sig == nil {
		return
	}
	pv.handedCode(call, sig, entry, from, false, false, who, inSource, text, callRank, unresolved)
}

// handedCode adds what code of another package may run of what a call
// gives it, its receiver too when withReceiver is set: by the entry's
// claims under asserts, formats, and calls, or else by type.
//
// who names the function, method, or function type whose entry could make
// the claim, for the advice of a report, and inSource is set for a type of
// the analysed module, whose contract is written in source and can claim
// nothing of the kind.
func (pv *pkgVerifier) handedCode(call *ast.CallExpr, sig *types.Signature, entry *trustEntry, from *types.Package, errorf, withReceiver bool,
	who string, inSource bool, text string, callRank rankEdgeKind, unresolved func(*ast.CallExpr, string, string, []*callNode, rankEdgeKind)) {
	// The node of this package that makes the call, and what it runs of
	// code from outside the package (runs.go).
	node := pv.walking
	verifiedNode := pv.nodeVerified(node)
	var out *runsSet
	if node != nil {
		out = g(pv).outOf(node)
	}
	handed := map[ast.Expr]bool{}
	for _, arg := range pv.handedAsWritten(call) {
		handed[ast.Unparen(arg)] = true
	}
	// What the callee's body may run, when its package computed it.
	var sum, reach *runsSet
	errIfaces := errorsErrMethods(pv.staticCalleeAt(call))
	// fmt.Errorf and errors.Is/As/AsType/Unwrap are read by the verifier's
	// own model below, as every run reads them, not by the summary of their
	// bodies, which a census computes.
	if withReceiver && entry == nil && !errorf && errIfaces == nil {
		sum = pv.importedRuns(pv.staticCalleeAt(call))
	}
	// A type argument is code handed to the call: generic code may run
	// the methods of a value of its type, and of what such a value holds,
	// through its constraint, through an interface, or by reflection,
	// unless the entry claims under asserts that it runs none, or a verified
	// generic function's runs summary proves it runs no outside code.
	if made := pv.instanceOf[pv.staticCalleeAt(call)]; made != nil && !(verifiedNode && errorsErrMethods(made.origin) != nil) && !(pv.isVerifiedGeneric(made.origin) && sum != nil && sum.empty()) {
		originSig := made.origin.Type().(*types.Signature)
		params := originSig.TypeParams()
		if params.Len() == 0 {
			params = originSig.RecvTypeParams()
		}
		claimed := typeParamClaims(entry, made.origin)
		var allowed map[*callNode]bool
		if pv.isVerifiedGeneric(made.origin) && sum != nil && !sum.top {
			allowed = map[*callNode]bool{}
			for _, n := range pv.targetsOf(pv.closed(sum)) {
				allowed[n] = true
			}
		}
		for i, t := range made.targs {
			if i >= params.Len() {
				break
			}
			if claimed[params.At(i)] {
				continue
			}
			if out != nil && holdsCode(t, map[types.Type]bool{}) && allowed == nil {
				out.top = true
			}
			targets := pv.concreteMethods(t, map[types.Type]bool{})
			if allowed != nil {
				targets = slices.DeleteFunc(targets, func(n *callNode) bool { return !allowed[n] })
			}
			if len(targets) > 0 {
				unresolved(call, fmt.Sprintf("%s with %s = %s", text, params.At(i).Obj().Name(), types.TypeString(t, types.RelativeTo(pv.pass.Pkg))),
					fmt.Sprintf("a generic function may run the methods of a value of its type argument %s, and of what such a value holds, "+
						"through its constraint, through an interface, or by reflection\n"+
						"if %s runs no method of a value of type %s, add \"asserts: {%s: []}\" to its entry in %s, or call it with a type that has no methods",
						params.At(i).Obj().Name(), who, params.At(i).Obj().Name(), params.At(i).Obj().Name(), TrustFileName), targets, rankUnranked)
			}
		}
	}
	fFormat, fArgs, fOvs, fWrapErrs, fSpread, fOK := pv.callFormatOperandsFor(call, sig, entry, errorf)
	fmtArgIdx := map[ast.Expr]int{}
	if fOK {
		for i, a := range fArgs {
			fmtArgIdx[a] = i
		}
	}
	// What a parameter under encodes is given runs no method of the
	// package: the walk of encoding/json refuses every type whose methods
	// encoding/json would call, but for three types of the standard
	// library (json.go), and encoding/json uses reflection on it only to
	// read it and to call those.
	encoded := map[*types.Var]bool{}
	if entry != nil {
		for _, item := range slices.Concat(entry.encodes, entry.decodes) {
			for param := range sig.Params().Variables() {
				if param.Name() == item.text {
					encoded[param] = true
				}
			}
		}
	}
	type callOperand struct {
		expr     ast.Expr
		param    *types.Var
		typ      types.Type
		passedAs types.Type
		encoded  bool
		multi    bool
	}
	var operands []callOperand
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && withReceiver {
		if selection := pv.info.Selections[sel]; selection != nil && selection.Kind() == types.MethodVal {
			// For a method promoted from an embedded field, the call is
			// given that field and nothing else of the value it is selected on.
			t := pv.info.TypeOf(sel.X)
			if len(selection.Index()) > 1 {
				t = sig.Recv().Type()
			}
			operands = append(operands, callOperand{expr: sel.X, param: sig.Recv(), typ: t})
		}
	}
	unintersected := false
	if sum != nil {
		if out != nil {
			out.join(sum)
		}
		reach = pv.closed(sum)
		if out != nil && reach.unranked {
			out.unranked = true
		}
		// The keys are intersected with the strict reading of each operand
		// unless the summary is ambient.
		if sum.ambient {
			// What the callee runs through values is taken whatever the
			// call hands it: code it reads from memory that the call did
			// not hand it may be code of this package too.
			unintersected = true
			unresolved(call, text, fmt.Sprintf("%s may run %s, and code of the package may be what it runs\nBreak the cycle, or keep what it may reach from calling back", who, reach.describe()), pv.targetsOf(reach), rankUnranked)
		}
		if sum.top && sum.ambient {
			unresolved(call, text, fmt.Sprintf("%s hands code it reads from package-level variables to code that cannot be followed\nBreak the cycle, or keep what it may reach from calling back", who), pv.anythingTargets(), rankUnranked)
		}
	}
	// What the entry claims the function finds on what it is given; a
	// claim that cannot be read is no claim.
	claim, _ := pv.assertsClaim(entry, sig, from)
	// A generic function whose entry claims under asserts that it runs
	// nothing of a value of a type parameter claims it of a parameter whose
	// type is built of such type parameters only, as s of slices.Index,
	// whose type S is a slice of E: what the parameter holds is values of
	// those types (F43, step 2).
	byTypeParams := map[*types.Var]bool{}
	if made := pv.instanceOf[pv.staticCalleeAt(call)]; made != nil && entry != nil {
		claimedTP := typeParamClaims(entry, made.origin)
		originSig := made.origin.Type().(*types.Signature)
		if originSig.Recv() != nil && sig.Recv() != nil && onlyTypeParams(originSig.Recv().Type(), claimedTP) {
			byTypeParams[sig.Recv()] = true
		}
		originParams := originSig.Params()
		for i := range min(originParams.Len(), sig.Params().Len()) {
			if onlyTypeParams(originParams.At(i).Type(), claimedTP) {
				byTypeParams[sig.Params().At(i)] = true
			}
		}
	}
	// What an argument is passed as: a value converted to an interface
	// type is one that code of the other package may assert to anything.
	boundArgs := bindArgsLoose(pv.info, call, sig)
	for _, b := range boundArgs {
		t := b.param.Type()
		if sig.Variadic() && b.param == sig.Params().At(sig.Params().Len()-1) && call.Ellipsis == token.NoPos {
			t = elemType(t)
		}
		operands = append(operands, callOperand{
			expr:     b.expr,
			param:    b.param,
			typ:      b.typ,
			passedAs: t,
			encoded:  !b.multi && encoded[b.param],
			multi:    b.multi,
		})
	}
	// If sig has no parameters (or call.Args had extras not bound above),
	// keep walking any raw call.Args only when bindArgsLoose returned none.
	if len(boundArgs) == 0 {
		for _, arg := range call.Args {
			operands = append(operands, callOperand{expr: arg, typ: pv.info.TypeOf(arg)})
		}
	}
	// A callee may enter code that cannot be followed, which may call a
	// function of a package this one imports that runs code no call hands
	// it (F14 of the review of step 1 of F43): through what it is handed,
	// when it may run it, or through code it reaches from memory no call
	// hands it, when its summary says so. A trusted callee itself does
	// not: its contract includes that it does not call back into its caller
	// by way of another package. But what it runs of what it is handed may
	// be such code.
	//
	// A callee that is handed nothing that can hold code, and whose summary
	// is not ambient, gets nothing here (F15 of the review of step 1). It can
	// come to run code that cannot be followed only through: a value from an
	// operand, but none can hold code; a value of its own package's types
	// made in its body, whose methods are nodes of its graph, which its
	// summary counts, and whose conversions in verified code are checked; a
	// fixed variable, whose initialiser holds its package's code only; the
	// result of a trusted function, which resultHeld makes ambient in a
	// verified node; the result of a summarised function, whose ambient its
	// summary joins; a settable variable, which is ambient; or a trusted
	// function it calls, which its contract keeps from calling back into its
	// verified caller by way of another package. A verified function of
	// this package calls only functions with contracts, verified or trusted,
	// so the callee is one of those, and none of these routes is open.
	var callerFn *types.Func
	if node != nil && node.fn != nil {
		callerFn = node.fn.obj
	}
	suppressSpread := fOK && fSpread && pv.isForwardedSpreadCall(callerFn, call)
	errOrigs := make([]errOriginResult, len(operands))
	fmtOps := make([]fmtGraphOutcome, len(operands))
	isFmtOp := make([]bool, len(operands))
	handsCode := false
	for i, op := range operands {
		arg := op.expr
		var eo errOriginResult
		if !op.multi {
			eo = pv.errorOriginAtCall(arg, verifiedNode)
		}
		errOrigs[i] = eo
		if fOK && !op.multi {
			if arg == fFormat {
				continue
			}
			if fIdx, ok := fmtArgIdx[arg]; ok {
				isFmtOp[i] = true
				if !suppressSpread {
					fmtOps[i] = pv.analyzeFormatOperand(arg, fOvs[fIdx], fWrapErrs, fSpread, verifiedNode, false, eo)
					handsCode = handsCode || fmtOps[i].handsCode
				}
				continue
			}
		}
		if eo.known && len(eo.concrete) == 0 {
			continue
		}
		if eo.known && len(eo.concrete) > 0 {
			for _, ct := range eo.concrete {
				if holdsCode(ct, map[types.Type]bool{}) || len(pv.concreteMethods(ct, map[types.Type]bool{})) > 0 {
					handsCode = true
					break
				}
			}
			continue
		}
		handsCode = handsCode || holdsCode(op.typ, map[types.Type]bool{}) || (op.passedAs != nil && holdsCode(op.passedAs, map[types.Type]bool{}))
	}
	ambient := withReceiver && (entry == nil && (handsCode && (sum == nil || !sum.empty()) || sum != nil && sum.ambient) || entry != nil && handsCode && (len(entry.runs) > 0 || len(entry.keeps) > 0 || len(entry.calls) > 0 || len(entry.formats) > 0 || len(entry.encodes) > 0 || len(entry.decodes) > 0))
	// The edges of what the call runs come first, so that a cycle names
	// the most precise reason; those of what code that cannot be followed
	// may call come after the operands.
	defer func() {
		if ambient {
			pv.ambientAt(call, text, unresolved)
		}
	}()
	for opIdx, op := range operands {
		arg := op.expr
		inner := ast.Unparen(arg)
		var named, method *types.Func
		if !op.multi {
			named, method = pv.valueFormOf(inner)
		}
		errOrig := errOrigs[opIdx]
		switch {
		case !op.multi && handed[inner]:
			// A handed literal is part of the body, and a handed function
			// is named, which is an edge. Any other value is called during
			// the call as a call through it is (F2 of the review of the
			// design of F43): a verified caller checks the run where it
			// hands the value over, but the body of a trusted function of
			// the package, which nobody verifies, is walked only here.
			if named, method := pv.valueFormOf(inner); named == nil && method == nil && asLit(inner) == nil {
				cbRk := callRank
				cbOut := newRunsSet()
				cbOut.addFunc(signatureOf(pv.info.TypeOf(inner)))
				if pv.closed(cbOut).unranked {
					cbRk = rankUnranked
				}
				unresolved(call, fmt.Sprintf("hands %s to %s", types.ExprString(arg), text), "", pv.valuesMatching(signatureOf(pv.info.TypeOf(inner))), cbRk)
				if out != nil {
					out.addFunc(signatureOf(pv.info.TypeOf(inner)))
				}
			}
		case op.param != nil && byTypeParams[op.param]:
			// The entry claims that it runs nothing of what the parameter
			// holds.
		case !op.multi && fOK && arg == fFormat:
			// Format string parameter holds no code.
		case errOrig.known && len(errOrig.concrete) == 0:
			// An error of known origin holds a type of the standard
			// library, and nothing of this package.
			if verifiedNode && len(errOrig.relyKeys) > 0 {
				pv.rely(errOrig.relyKeys)
			}
		case op.encoded && verifiedNode:
			// It hands nothing of the package that can run: the walk of
			// encoding/json refuses in a verified function every type whose
			// methods encoding/json would call. A body that is not verified
			// was not walked, so there it is read as any argument is.
		case isFmtOp[opIdx]:
			fo := fmtOps[opIdx]
			if verifiedNode && len(fo.relyKeys) > 0 {
				pv.rely(fo.relyKeys)
			}
			if out != nil {
				if fo.setsOutFormat {
					out.format = true
				}
				if fo.setsOutTop {
					out.top = true
				}
				if fo.extraOut != nil {
					out.join(fo.extraOut)
				}
			}
			if len(fo.targets) > 0 {
				unresolved(call, "formats with "+text, fmt.Sprintf("formatting %s runs the methods String, Error, Format, and GoString of what it holds, "+
					"through exported fields and, for an interface value, of any type of the package", types.ExprString(arg)),
					fo.targets, rankUnranked)
			}
		case !op.multi && g(pv).lits[asLit(inner)] != nil:
			// A literal written here is the code the argument holds.
			unresolved(call, fmt.Sprintf("hands the function literal to %s", text), "", []*callNode{g(pv).lits[asLit(inner)]}, callRank)
		case claim != nil && op.param != nil && claimFor(claim, op.param) != nil:
			// The entry claims what the function finds on it.
			claimedOut := newRunsSet()
			if holdsCode(op.typ, map[types.Type]bool{}) {
				seen := map[types.Type]bool{}
				claimedOut.addClaimed(op.param.Type(), seen)
				for _, t := range claimFor(claim, op.param) {
					claimedOut.addClaimed(t, seen)
				}
				if out != nil {
					out.join(claimedOut)
				}
			}
			claimRk := callRank
			if !claimedOut.empty() && pv.closed(claimedOut).unranked {
				claimRk = rankUnranked
				if out != nil {
					out.unranked = true
				}
			}
			unresolved(call, fmt.Sprintf("hands %s to %s", types.ExprString(arg), text), "",
				pv.claimedTargets(op.param, claimFor(claim, op.param)), claimRk)
		case named != nil || method != nil:
			// So is a function or a method named here.
			target := named
			if method != nil {
				target = method
			}
			if to := g(pv).byObj[target.Origin()]; to != nil {
				unresolved(call, fmt.Sprintf("hands %s to %s", types.ExprString(arg), text), "", []*callNode{to}, callRank)
			}
		case !op.multi && withReceiver && entry == nil && errIfaces != nil && len(call.Args) > 0 && arg == call.Args[0]:
			// errors.Is, errors.As, errors.AsType, and errors.Unwrap call
			// only Is/As and Unwrap on their first argument (errors/wrap.go,
			// Go 1.26.6 and 1.27.3).
			var targets []*callNode
			for _, iface := range errIfaces {
				if out != nil {
					out.addClaimed(iface, map[types.Type]bool{})
				}
				targets = append(targets, pv.staticTargets(iface, map[types.Type]bool{})...)
				for m := range iface.Underlying().(*types.Interface).Methods() {
					key := m.Name() + "|" + canonSig(withoutRecv(m.Type().(*types.Signature)))
					pv.implsAt(call, pv.walking, out, key, "", fmt.Sprintf("hands %s to %s", types.ExprString(arg), text),
						fmt.Sprintf("a method %s of a type of a package this one imports may be what %s runs", m.Name(), text), rankUnranked, unresolved)
				}
			}
			unresolved(call, fmt.Sprintf("hands %s to %s", types.ExprString(arg), text), "", targets, rankUnranked)
		case !op.multi && withReceiver && entry == nil && errIfaces != nil && verifiedNode && len(call.Args) > 1 && arg == call.Args[1]:
			// In a verified function, errorsIs and errorsAs require the first
			// argument to have a known origin, whose Is/As methods do not call
			// methods on target; errors.Is and errors.As themselves only
			// compare or assign to target. An unverified body was not checked,
			// so there target is read strictly.
		case unintersected && !sum.top:
			// The edges of what the callee runs are added above.
		default:
			t := op.typ
			if sum == nil && out != nil && holdsCode(t, map[types.Type]bool{}) {
				// Code that cannot be followed may run anything it is
				// handed.
				out.top = true
			}
			var targets []*callNode
			if errOrig.known && len(errOrig.concrete) > 0 {
				if verifiedNode && len(errOrig.relyKeys) > 0 {
					pv.rely(errOrig.relyKeys)
				}
				for _, ct := range errOrig.concrete {
					targets = append(targets, pv.concreteMethods(ct, map[types.Type]bool{})...)
					targets = append(targets, pv.codeTargets(ct, map[types.Type]bool{})...)
				}
			} else {
				targets = pv.codeTargets(t, map[types.Type]bool{})
			}
			why := fmt.Sprintf("%s holds an interface value or a function value, which may hold a value of any type of the package or any function it lets out, "+
				"and code of another package may call that, or an exported method of it, by a type assertion or reflection", types.ExprString(arg))
			switch {
			case types.IsInterface(t):
				why = fmt.Sprintf("%s is an interface value, which may hold a value of any type of the package or any function it lets out, "+
					"and code of another package may call that, or an exported method of it, by a type assertion or reflection", types.ExprString(arg))
			case heldCode(t, map[types.Type]bool{}) == "an unsafe.Pointer":
				why = fmt.Sprintf("%s holds an unsafe.Pointer, which may point to a value of any type of the package or any function it lets out, "+
					"and code of another package may convert it back and call that, or an exported method of it", types.ExprString(arg))
			}
			if as := op.passedAs; as != nil && types.IsInterface(as) && !types.IsInterface(t) {
				if len(targets) == 0 {
					why = fmt.Sprintf("%s is converted to %s there, and code of another package may call the exported methods of its type, "+
						"and of what it holds, by a type assertion or reflection", types.ExprString(arg), as)
				}
				// A value of a type that is not an interface, converted to
				// one here, has that type as its dynamic type: what the
				// other package can find on it by assertion or reflection
				// are the methods of that type and of the types it holds.
				targets = append(targets, pv.concreteMethods(t, map[types.Type]bool{})...)
			}
			defRk := rankUnranked
			if sum != nil && !sum.top && !unintersected {
				// (A'): what the callee's body may run of what it is handed.
				keep := map[*callNode]bool{}
				for _, n := range pv.targetsOf(reach) {
					keep[n] = true
				}
				targets = slices.DeleteFunc(targets, func(n *callNode) bool { return !keep[n] })
				why += fmt.Sprintf("; %s may run %s", who, reach.describe())
				if !reach.unranked {
					defRk = callRank
				}
			}
			// What can be done: an entry that says what the code finds on
			// the parameter, where an entry can be written.
			advice := "Hand that code a value whose type holds no interface value and no function value, or keep what it may reach from calling back"
			if param := op.param; param != nil && param.Name() != "" && who != "" {
				kind := "the methods of " + types.TypeString(param.Type(), types.RelativeTo(pv.pass.Pkg))
				switch {
				case inSource:
					advice = fmt.Sprintf("the contract of %s in source cannot say what its implementations find on %s; "+
						"hand it a value whose type holds no interface value and no function value, or keep what it may reach from calling back", who, param.Name())
				case sum != nil:
					// The callee's body was summarised already; an entry is not
					// what narrows it.
				case entry != nil:
					advice = fmt.Sprintf("the entry of %s has no asserts for %s; if it calls only %s, add \"asserts: {%s: []}\" to its entry in %s",
						who, param.Name(), kind, param.Name(), TrustFileName)
				default:
					advice = fmt.Sprintf("%s has no entry that says what it finds on %s; if it calls only %s, give it an entry with \"asserts: {%s: []}\" in %s",
						who, param.Name(), kind, param.Name(), TrustFileName)
				}
			}
			unresolved(call, fmt.Sprintf("hands %s to %s", types.ExprString(arg), text), why+"\n"+advice, targets, defRk)
		}
	}
}

// handedAsWritten returns the arguments of a call that the entry of its
// callee, as written and unchecked, gives a contract under calls.
func (pv *pkgVerifier) handedAsWritten(call *ast.CallExpr) []ast.Expr {
	callee := pv.staticCalleeAt(call)
	if callee == nil {
		return nil
	}
	sig := callee.Type().(*types.Signature)
	bound, _ := bindArgs(pv.info, call, paramsOf(sig), sig.Variadic())
	if own := pv.sourceCallsOf(callee); own != nil {
		var handed []ast.Expr
		for _, b := range bound {
			if cb := own.calls.get(b.param); !b.packed && cb != nil {
				handed = append(handed, b.expr)
			}
		}
		return handed
	}
	entry := pv.entryFor(pv.originOf(callee).FullName())
	if entry == nil || len(entry.calls) == 0 {
		return nil
	}
	var handed []ast.Expr
	for _, b := range bound {
		if !b.packed && slices.ContainsFunc(entry.calls, func(c trustCall) bool { return c.name == b.param.Name() }) {
			handed = append(handed, b.expr)
		}
	}
	return handed
}

var (
	errorsIfacesOnce   sync.Once
	errorsIsIface      types.Type
	errorsAsIface      types.Type
	errorsUnwrapOne    types.Type
	errorsUnwrapMulti  types.Type
)

// errorsErrMethods returns the interfaces that errors.Is, errors.As,
// errors.AsType, and errors.Unwrap assert their first argument to and call
// (errors/wrap.go, Go 1.26.6 and 1.27.3), or nil for any other function.
func errorsErrMethods(callee *types.Func) []types.Type {
	if callee == nil || callee.Pkg() == nil || callee.Pkg().Path() != "errors" {
		return nil
	}
	errorsIfacesOnce.Do(func() {
		must := func(s string) types.Type {
			t, problem := resolveListed(nil, s)
			if problem != "" {
				panic("vego: internal error: " + problem)
			}
			return t
		}
		errorsIsIface = must("interface{ Is(error) bool }")
		errorsAsIface = must("interface{ As(any) bool }")
		errorsUnwrapOne = must("interface{ Unwrap() error }")
		errorsUnwrapMulti = must("interface{ Unwrap() []error }")
	})
	switch callee.Name() {
	case "Is":
		return []types.Type{errorsIsIface, errorsUnwrapOne, errorsUnwrapMulti}
	case "As", "AsType":
		return []types.Type{errorsAsIface, errorsUnwrapOne, errorsUnwrapMulti}
	case "Unwrap":
		return []types.Type{errorsUnwrapOne}
	}
	return nil
}

// claimFor returns the types a claim lists for a parameter, compared by
// position and name, since a generic function's instantiation has
// parameters of its own; nil when the claim has no key for it.
func claimFor(claim map[*types.Var][]types.Type, param *types.Var) []types.Type {
	for p, listed := range claim {
		if p == param || (p.Name() == param.Name() && p.Pos() == param.Pos()) {
			return listed
		}
	}
	return nil
}

// g returns the call graph.
func g(pv *pkgVerifier) *callGraph { return pv.callGraph() }

// asLit returns an expression as a function literal, or nil.
func asLit(e ast.Expr) *ast.FuncLit {
	lit, _ := e.(*ast.FuncLit)
	return lit
}

// valueFormOf returns the function or the method that an expression names
// as a value, if it does: a function's name, or a method value.
func (pv *pkgVerifier) valueFormOf(e ast.Expr) (named, method *types.Func) {
	switch e := e.(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
		return explicitInstance(pv.info, e), nil
	case *ast.Ident:
		named, _ = pv.info.Uses[e].(*types.Func)
	case *ast.SelectorExpr:
		if selection := pv.info.Selections[e]; selection != nil && selection.Kind() == types.MethodVal {
			method, _ = selection.Obj().(*types.Func)
			if isIfaceMethod(method) {
				method = nil
			}
			return nil, method
		}
		named, _ = pv.info.Uses[e.Sel].(*types.Func)
	}
	return named, method
}

// bindArgsLoose pairs the arguments of a call with the parameters they are
// given to, expanding a multi-value call g(f()) into one entry per result
// of f, and pairing variadic arguments with the last parameter.
func bindArgsLoose(info *types.Info, call *ast.CallExpr, sig *types.Signature) []struct {
	param *types.Var
	expr  ast.Expr
	typ   types.Type
	multi bool
} {
	var bound []struct {
		param *types.Var
		expr  ast.Expr
		typ   types.Type
		multi bool
	}
	params := sig.Params()
	if params.Len() == 0 {
		return bound
	}
	if inner, tuple, ok := multiArgCall(info, call); ok {
		for i := range tuple.Len() {
			at := i
			if at >= params.Len() {
				at = params.Len() - 1
			}
			bound = append(bound, struct {
				param *types.Var
				expr  ast.Expr
				typ   types.Type
				multi bool
			}{params.At(at), inner, tuple.At(i).Type(), true})
		}
		return bound
	}
	for i, arg := range call.Args {
		at := i
		if at >= params.Len() {
			at = params.Len() - 1
		}
		bound = append(bound, struct {
			param *types.Var
			expr  ast.Expr
			typ   types.Type
			multi bool
		}{params.At(at), arg, info.TypeOf(arg), false})
	}
	return bound
}

// cycle is a way back from a call to the function it is made in.
type cycle struct {
	steps []callEdge
	from  []*callNode
}

// cycleCacheKey keys fnVerifier.cycleCache by caller node, call expression,
// callee contract, and whether only resolved edges are allowed.
type cycleCacheKey struct {
	self         *callNode
	call         *ast.CallExpr
	callee       *funcInfo
	wantResolved bool
}

// cycleFor returns cycleThrough for a call, caching the result on v so
// unmerged paths of a function do not repeat the graph search for the same
// call site.
func (v *fnVerifier) cycleFor(self *callNode, call *ast.CallExpr, callee *funcInfo, wantResolved bool) *cycle {
	key := cycleCacheKey{self, call, callee, wantResolved}
	if c, done := v.cycleCache[key]; done {
		return c
	}
	if v.cycleCache == nil {
		v.cycleCache = map[cycleCacheKey]*cycle{}
	}
	c := v.cycleThrough(self, v.callEdgesFrom(self, call, callee), wantResolved)
	v.cycleCache[key] = c
	return c
}

// cycleThrough looks for a way from the targets of a call back to the
// node, and returns the shortest one, first among those that go only
// through resolved edges when wantResolved is set, and otherwise among
// those that go through at least one unresolved edge and at least one
// unranked edge (a cycle whose edges are all ranked terminates by value-rank
// stratification). first is the edge of the call itself. When every edge of
// first is already an edge of self in the graph, any cycle through it stays
// inside self's strongly connected component, so nodes outside that component
// are pruned.
func (pv *pkgVerifier) cycleThrough(self *callNode, first []callEdge, wantResolved bool) *cycle {
	type state struct {
		node       *callNode
		unresolved bool
		unranked   bool
	}
	type visit struct {
		state
		prev *visit
		edge callEdge
		from *callNode
	}
	g := pv.callGraph()
	comp := g.scc
	if wantResolved {
		comp = g.sccResolved
	}
	myComp := comp[self]
	prune := myComp != 0
	if prune {
		for _, e := range first {
			if wantResolved && !e.resolved {
				continue
			}
			if !self.hasEdge[edgeKey{e.to, e.resolved}] {
				prune = false
				break
			}
		}
	}
	seen := map[state]bool{}
	var queue []*visit
	for _, e := range first {
		s := state{e.to, !e.resolved, !wantResolved && e.rank == rankUnranked}
		if wantResolved && s.unresolved || prune && comp[e.to] != myComp || seen[s] {
			continue
		}
		seen[s] = true
		queue = append(queue, &visit{state: s, edge: e, from: self})
	}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		if v.node == self {
			if wantResolved && !v.unresolved || !wantResolved && v.unresolved && v.unranked {
				c := &cycle{}
				for at := v; at != nil; at = at.prev {
					c.steps = append([]callEdge{at.edge}, c.steps...)
					c.from = append([]*callNode{at.from}, c.from...)
				}
				return c
			}
			continue
		}
		edges := v.node.edges
		if wantResolved {
			edges = v.node.resolved
		}
		for _, e := range edges {
			s := state{e.to, v.unresolved || !e.resolved, !wantResolved && (v.unranked || e.rank == rankUnranked)}
			if prune && comp[e.to] != myComp || seen[s] {
				continue
			}
			seen[s] = true
			queue = append(queue, &visit{state: s, prev: v, edge: e, from: v.node})
		}
	}
	return nil
}

// describe writes a cycle out, one call after another.
func (pv *pkgVerifier) describeCycle(c *cycle) string {
	var parts []string
	for i, step := range c.steps {
		at := pv.pass.Fset.Position(step.at)
		where := fmt.Sprintf("%s:%d:%d", filepath.Base(at.Filename), at.Line, at.Column)
		from := pv.nodeName(c.from[i])
		switch {
		case step.resolved:
			parts = append(parts, fmt.Sprintf("%s calls %s at %s", from, pv.nodeName(step.to), where))
		case strings.HasPrefix(step.text, "hands ") || strings.HasPrefix(step.text, "formats with "):
			parts = append(parts, fmt.Sprintf("%s %s at %s, which may run %s", from, step.text, where, pv.nodeName(step.to)))
		default:
			parts = append(parts, fmt.Sprintf("%s calls %s at %s, which may run %s", from, step.text, where, pv.nodeName(step.to)))
		}
	}
	return strings.Join(parts, ", ")
}

// callEdges returns the edges a call makes, from the graph where the call
// is in it, and otherwise from its contract: a call that a function used
// as a value or a run of a trusted function makes is not in a body.
func (pv *pkgVerifier) callEdges(call *ast.CallExpr, fn *funcInfo) []callEdge {
	return pv.callEdgesFrom(nil, call, fn)
}

// callEdgesFrom is callEdges with the calling node known so static resolved
// edges inherit the caller's value-rank status for cycleThrough.
func (pv *pkgVerifier) callEdgesFrom(self *callNode, call *ast.CallExpr, fn *funcInfo) []callEdge {
	g := pv.callGraph()
	var edges []callEdge
	switch {
	case fn.methodOf != nil:
		if sites, ok := g.sites[call]; ok {
			return sites
		}
		for _, to := range pv.methodsMatching(fn.methodOf.Name(), withoutRecv(fn.methodOf.Type().(*types.Signature))) {
			edges = append(edges, callEdge{to: to, at: call.Pos(), text: types.ExprString(call)})
		}
		return edges
	case fn.valueOf != nil:
		if sites, ok := g.sites[call]; ok {
			return sites
		}
		for _, to := range pv.valuesMatching(signatureOf(fn.valueOf.Type())) {
			edges = append(edges, callEdge{to: to, at: call.Pos(), text: types.ExprString(call)})
		}
		return edges
	}
	if to := byFunc(g.byObj, pv.originOf(fn.obj)); to != nil {
		rk := rankUnranked
		if pv.callNodeRankBounded(self) {
			rk = rankPreserve
		}
		edges = append(edges, callEdge{to: to, at: call.Pos(), text: fn.obj.Name(), resolved: true, rank: rk})
	}
	return append(edges, g.sites[call]...)
}

// spreadCallees returns the functions of the package a function may lead
// to directly, for the rule that failure spreads from callee to caller.
func (pv *pkgVerifier) spreadCallees(fn *funcInfo) []*funcInfo {
	node := pv.callGraph().byObj[fn.obj]
	if node == nil {
		return nil
	}
	var callees []*funcInfo
	seen := map[*callNode]bool{}
	var visit func(n *callNode)
	visit = func(n *callNode) {
		for _, e := range n.edges {
			if seen[e.to] {
				continue
			}
			seen[e.to] = true
			if e.to.fn != nil {
				callees = append(callees, e.to.fn)
			} else {
				// A literal used as a value is called through it.
				visit(e.to)
			}
		}
	}
	visit(node)
	return callees
}
