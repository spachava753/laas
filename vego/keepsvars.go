package vego

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// A call of a function that never assigns a variable leaves it as it was
// (S1 of F31's coder, built in F32). Modifies v of an assigned variable
// covers its storage and what it refers to; when the callee, and all it may
// run, never assigns the storage, a caller keeps it, as if the callee
// ensured v' = v, and forgets only what v refers to. Built for kind 2 and
// for variables of interface types, whose storage is reached only by name
// (V1); a struct variable whose address is taken may be written through
// any pointer that reaches it, which no syntax shows.

// mayAssign reports whether a verified function of the package, or what it
// may run, may assign the storage of an assigned variable of the package:
// an assignment of it or of a part of it, in its body or a literal there,
// deferred or not; a call into another package of an exported variable; a
// trusted call, or a call through a value or of a method of an interface,
// whose contract lists it or the state of its package; or code of the
// package that such a call may run, by the call graph, which assigns it.
func (pv *pkgVerifier) mayAssign(fn *funcInfo, variable *types.Var) bool {
	if fn == nil || fn.obj == nil || fn.obj.Pkg() != pv.pass.Pkg || fn.trust != nil || fn.valueOf != nil || fn.methodOf != nil {
		return true
	}
	start := pv.callGraph().byObj[pv.originOf(fn.obj)]
	if start == nil {
		return true
	}
	seen := map[*callNode]bool{start: true}
	work := []*callNode{start}
	for len(work) > 0 {
		node := work[len(work)-1]
		work = work[:len(work)-1]
		if pv.nodeMayAssign(node, variable) {
			return true
		}
		for _, e := range node.edges {
			if !seen[e.to] {
				seen[e.to] = true
				work = append(work, e.to)
			}
		}
	}
	return false
}

// nodeMayAssign reports whether the body of a node of the call graph
// assigns the variable, or calls what may by its contract.
func (pv *pkgVerifier) nodeMayAssign(node *callNode, variable *types.Var) bool {
	var body ast.Node
	switch {
	case node.lit != nil:
		body = node.lit.Body
	case node.fn != nil && node.fn.decl != nil:
		body = node.fn.decl.Body
	}
	if body == nil {
		return true
	}
	lists := func(contract *funcInfo) bool {
		if contract == nil {
			return true
		}
		for _, m := range contract.modifies {
			if pkg, named, _ := pv.modifiesPackage(contract, m); named {
				if slices.Contains(pv.covers(pkg), variable.Pkg().Path()) {
					return true
				}
				continue
			}
			if pv.modifiesVariableOf(contract, m) == variable {
				return true
			}
		}
		return false
	}
	found := false
	var stack []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.Ident:
			if pv.info.Uses[n] == variable {
				if change := pv.useOf(stack).change; change != "" && kindOfChange(change) == changeAssigned {
					found = true
				}
			}
		case *ast.CallExpr:
			if tv := pv.info.Types[n.Fun]; tv.IsType() || tv.IsBuiltin() {
				break
			}
			callee := pv.calleeAt(n)
			switch {
			case callee == nil:
				// A call through a value: its contract, and what of the
				// package it may run, which the graph's edges follow.
				if _, isLit := ast.Unparen(n.Fun).(*ast.FuncLit); !isLit && calledLiteral(pv.info, nil, n) == nil {
					if contract := pv.valueContract(pv.info.TypeOf(n.Fun)); contract != nil && lists(contract) {
						found = true
					}
				}
			case callee.Type().(*types.Signature).Recv() != nil && isIface(callee.Type().(*types.Signature).Recv().Type()):
				if lists(pv.methodContract(callee)) {
					found = true
				}
			case callee.Pkg() != pv.pass.Pkg:
				// Another package can assign only an exported variable, or
				// one its trusted contract lists.
				if variable.Exported() {
					found = true
				} else if contract := pv.contractOf(callee); contract != nil && contract.trust != nil && lists(contract) {
					found = true
				}
			}
		}
		return true
	})
	return found
}

// keepUnassigned drops, from what a call of a verified function writes, the
// storage of each assigned variable of the package, or of an interface type,
// that the callee lists and never assigns, and (inside method/value conversion
// checks) synthetic besideFootprint state targets when the callee never
// modifies any interface or pointer state.
func (v *fnVerifier) keepUnassigned(fn *funcInfo, written []target) []target {
	if fn.trust != nil || fn.valueOf != nil || fn.methodOf != nil || fn.obj == nil {
		return written
	}
	dropStates := v.heldReceiver != nil && !v.mayWriteStates(fn)
	samePkg := fn.obj.Pkg() == v.pass.Pkg
	if !dropStates && !samePkg {
		return written
	}
	return slices.DeleteFunc(slices.Clone(written), func(t target) bool {
		if dropStates && t.row && t.besideFootprint {
			return true
		}
		if samePkg {
			variable := v.variableOfCells(t.cells)
			return variable != nil && variable.Pkg() == v.pass.Pkg && !v.mayAssign(fn, variable)
		}
		return false
	})
}

// mayWriteStates reports whether a verified function (same-package or imported)
// or anything it calls may modify interface or pointer states (stateRegion).
// Pure Go (never invokes Z3); conservatively returns true when uncertain.
func (pv *pkgVerifier) mayWriteStates(fn *funcInfo) bool {
	if fn == nil || fn.trust != nil || fn.valueOf != nil || fn.methodOf != nil || fn.obj == nil {
		return true
	}
	if fn.obj.Pkg() != pv.pass.Pkg {
		if fn.imported != nil && fn.imported.NoStateWrites {
			return false
		}
		return true
	}
	start := pv.callGraph().byObj[pv.originOf(fn.obj)]
	if start == nil {
		return true
	}
	seen := map[*callNode]bool{start: true}
	work := []*callNode{start}
	for len(work) > 0 {
		node := work[len(work)-1]
		work = work[:len(work)-1]
		if pv.nodeMayWriteStates(node) {
			return true
		}
		// Walk resolved (static) edges inside the package; interface method and
		// function value calls are checked against their contracts in
		// nodeMayWriteStates.
		for _, e := range node.resolved {
			if !seen[e.to] {
				seen[e.to] = true
				work = append(work, e.to)
			}
		}
	}
	return false
}

// nodeMayWriteStates inspects a single callNode's body for any call or range
// that may modify interface or pointer states (stateRegion).
func (pv *pkgVerifier) nodeMayWriteStates(node *callNode) bool {
	var body ast.Node
	switch {
	case node.lit != nil:
		body = node.lit.Body
	case node.fn != nil && node.fn.decl != nil:
		body = node.fn.decl.Body
	}
	if body == nil {
		return true
	}
	if node.fn != nil && pv.entryFor(node.fn.obj.FullName()) != nil {
		return pv.entryMayWriteStates(pv.entryFor(node.fn.obj.FullName()), node.fn.obj)
	}
	g := pv.callGraph()
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			// An escaping literal is not executed when this node runs.
			if g.lits[n] != nil {
				return false
			}
		case *ast.GoStmt:
			found = true
			return false
		case *ast.RangeStmt:
			if rangesByCalling(pv.info.TypeOf(n.X)) {
				found = true
				return false
			}
		case *ast.CallExpr:
			if tv := pv.info.Types[n.Fun]; tv.IsType() || tv.IsBuiltin() {
				break
			}
			callee := pv.calleeAt(n)
			switch {
			case callee == nil:
				// In-place literal bodies are walked directly by ast.Inspect.
				if _, isLit := ast.Unparen(n.Fun).(*ast.FuncLit); isLit || calledLiteral(pv.info, nil, n) != nil {
					break
				}
				if pv.funcTypeMayWriteStates(pv.info.TypeOf(n.Fun)) {
					found = true
				}
			case callee.Type().(*types.Signature).Recv() != nil && isIface(callee.Type().(*types.Signature).Recv().Type()):
				if pv.ifaceMethodMayWriteStates(callee) {
					found = true
				}
			case callee.Pkg() == pv.pass.Pkg:
				origin := pv.originOf(callee)
				if entry := pv.entryFor(origin.FullName()); entry != nil {
					if pv.entryMayWriteStates(entry, callee) {
						found = true
					}
					break
				}
				if g.byObj[origin] == nil {
					found = true
				}
			default:
				origin := pv.originOf(callee)
				if errorConstructor(origin) {
					break
				}
				if imp := pv.importedContract(origin); imp != nil && imp.imported != nil && imp.imported.NoStateWrites {
					break
				}
				if entry := pv.entryFor(origin.FullName()); entry != nil {
					if pv.entryMayWriteStates(entry, callee) {
						found = true
					}
					break
				}
				found = true
			}
		}
		return true
	})
	return found
}

// ifaceMethodMayWriteStates reports whether calling interface method m may
// modify any state in stateRegion, using only pure-Go contract/fact/entry reads.
func (pv *pkgVerifier) ifaceMethodMayWriteStates(m *types.Func) bool {
	if entry := pv.entryFor(m.FullName()); entry != nil {
		return pv.entryMayWriteStates(entry, m)
	}
	if m.Pkg() == pv.pass.Pkg {
		fn := pv.ifaceMethods[m]
		if fn == nil {
			return true
		}
		return pv.sourceModifiesStates(fn)
	}
	if m.Pkg() == nil {
		return true
	}
	fact := &contractFact{}
	if !pv.pass.ImportObjectFact(m, fact) {
		return true
	}
	if len(fact.Modifies) == 0 {
		return false
	}
	recv := m.Type().(*types.Signature).Recv()
	if recv != nil && !pv.hasStates(recv.Type()) && fact.Receiver != "" {
		allRecv := true
		for _, mod := range fact.Modifies {
			if strings.TrimSpace(mod) != fact.Receiver && strings.TrimSpace(mod) != "behind("+fact.Receiver+")" {
				allRecv = false
				break
			}
		}
		if allRecv {
			return false
		}
	}
	return true
}

// funcTypeMayWriteStates reports whether calling a function value of type t
// may modify any state in stateRegion (pure Go).
func (pv *pkgVerifier) funcTypeMayWriteStates(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return true
	}
	if entry := pv.entryFor(funcTypeKey(named.Obj())); entry != nil {
		return len(entry.modifies) > 0
	}
	if named.Obj().Pkg() == pv.pass.Pkg {
		fn := pv.funcTypes[named.Obj()]
		if fn == nil {
			return true
		}
		return pv.sourceModifiesStates(fn)
	}
	fact := &contractFact{}
	if !pv.pass.ImportObjectFact(named.Obj(), fact) {
		return true
	}
	return len(fact.Modifies) > 0
}

// sourceModifiesStates reports whether a source-declared interface method or
// func-type contract's Modifies clauses may touch stateRegion.
func (pv *pkgVerifier) sourceModifiesStates(fn *funcInfo) bool {
	for _, m := range fn.modifies {
		if m.behind {
			continue
		}
		if m.pkgPath != "" {
			return true
		}
		final := coveredType(fn, m)
		if final == nil {
			return true
		}
		if isIface(final) {
			if fn.receiver != nil && m.name == fn.receiver.Name() && !pv.hasStates(final) {
				continue
			}
			return true
		}
		if pv.typeMayHaveStates(final) {
			return true
		}
	}
	return false
}

// entryMayWriteStates reports whether a trust entry's modifies/calls clauses
// allow it to modify interface or pointer states (pure Go).
func (pv *pkgVerifier) entryMayWriteStates(entry *trustEntry, origin *types.Func) bool {
	if entry == nil || len(entry.calls) > 0 {
		return true
	}
	sig, ok := origin.Type().(*types.Signature)
	if !ok {
		return true
	}
	paramType := func(name string) (types.Type, bool) {
		if sig.Recv() != nil && (sig.Recv().Name() == name || (entry.receiver.text != "" && entry.receiver.text == name)) {
			return sig.Recv().Type(), true
		}
		for p := range sig.Params().Variables() {
			if p.Name() == name {
				return p.Type(), false
			}
		}
		return nil, false
	}
	for _, m := range entry.modifies {
		text := strings.TrimSpace(m.text)
		if strings.HasPrefix(text, "behind(") && strings.HasSuffix(text, ")") {
			continue
		}
		// Any dotted path or package name is treated conservatively.
		if strings.ContainsAny(text, "./") {
			return true
		}
		t, isRecv := paramType(text)
		if t == nil {
			return true
		}
		if isIface(t) {
			if isRecv && !pv.hasStates(t) {
				continue
			}
			return true
		}
		if pv.typeMayHaveStates(t) {
			return true
		}
	}
	return false
}

// typeMayHaveStates reports whether modifying a value of type t may touch
// stateRegion (e.g. a pointer to a stateful type, an embedded mutex, an
// interface, a type parameter, or an owner/container reaching any of them).
func (pv *pkgVerifier) typeMayHaveStates(t types.Type) bool {
	return pv.typeMayHaveStatesSeen(t, map[types.Type]bool{})
}

// typeMayHaveStatesSeen is the cycle-guarded recursive worker for typeMayHaveStates.
func (pv *pkgVerifier) typeMayHaveStatesSeen(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return true
	}
	t = types.Unalias(t)
	if seen[t] {
		return false
	}
	seen[t] = true
	if pv.pointerKeyed(t) || pv.pointerKeyed(types.NewPointer(t)) {
		return true
	}
	switch u := t.Underlying().(type) {
	case *types.TypeParam:
		return true
	case *types.Interface:
		return true
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	case *types.Pointer:
		return pv.typeMayHaveStatesSeen(u.Elem(), seen)
	case *types.Slice:
		return pv.typeMayHaveStatesSeen(u.Elem(), seen)
	case *types.Array:
		return pv.typeMayHaveStatesSeen(u.Elem(), seen)
	case *types.Map:
		return pv.typeMayHaveStatesSeen(u.Key(), seen) || pv.typeMayHaveStatesSeen(u.Elem(), seen)
	case *types.Struct:
		for field := range u.Fields() {
			if pv.typeMayHaveStatesSeen(field.Type(), seen) {
				return true
			}
		}
		return false
	}
	return false
}
