package vego

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/types/typeutil"
)

// hiddenInitCode looks for code that runs while the package-level variables
// are being initialised and that Go's ordering of initialisers does not see.
// Go initialises a variable after everything its initialiser refers to,
// following calls of named functions. A call of a function value or of an
// interface method, a goroutine, and a function of another package that is
// handed something of this package to call back are not followed, so through
// them a function of this package may run before a variable it reads has
// its value. It returns a description of the first such place, or "".
func (pv *pkgVerifier) hiddenInitCode() string {
	if pv.hiddenDone {
		return pv.hiddenFound
	}
	pv.hiddenDone = true
	bodies := map[*types.Func]*ast.FuncDecl{}
	values := map[*types.Var]varInit{}
	var initialisers []ast.Expr
	for _, file := range pv.pass.Files {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if fn, ok := pv.info.Defs[decl.Name].(*types.Func); ok {
					bodies[fn] = decl
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					if spec, ok := spec.(*ast.ValueSpec); ok && decl.Tok == token.VAR {
						initialisers = append(initialisers, spec.Values...)
						for i, name := range spec.Names {
							variable, ok := pv.info.Defs[name].(*types.Var)
							if !ok || len(spec.Values) == 0 {
								continue
							}
							switch {
							case len(spec.Values) == len(spec.Names):
								values[variable] = varInit{expr: spec.Values[i], index: -1}
							case len(spec.Values) == 1:
								values[variable] = varInit{expr: spec.Values[0], index: i}
							}
						}
					}
				}
			}
		}
	}
	at := func(pos token.Pos, what string) string {
		position := pv.pass.Fset.Position(pos)
		return fmt.Sprintf("%s at %s:%d", what, filepath.Base(position.Filename), position.Line)
	}
	// named returns the package-level variable or the function that an
	// expression names, if it names one.
	named := func(e ast.Expr) types.Object {
		e = ast.Unparen(e)
		if sel, ok := e.(*ast.SelectorExpr); ok && pv.info.Selections[sel] == nil {
			e = sel.Sel
		}
		id, ok := e.(*ast.Ident)
		if !ok {
			return nil
		}
		switch obj := pv.info.Uses[id].(type) {
		case *types.Func:
			return obj
		case *types.Var:
			if obj.Pkg() != nil && obj.Parent() == obj.Pkg().Scope() {
				return obj
			}
		}
		return nil
	}

	// Private locals of each function declaration (non-addressed, non-captured)
	// and least fixed point of inert locals and function results (F5/F6 of F45).
	privCache := map[*ast.FuncDecl]map[*types.Var]bool{}
	privOf := func(decl *ast.FuncDecl) map[*types.Var]bool {
		if decl == nil || decl.Body == nil {
			return nil
		}
		if p, ok := privCache[decl]; ok {
			return p
		}
		p := pv.computePrivateLocals(decl.Type, decl.Recv, decl.Body)
		privCache[decl] = p
		return p
	}
	inertLocal, inertResult, genuineLocal, genuineResult := pv.computeInitInert(bodies, values, named, privOf)
	inertAt := pv.makeInitExprInert(values, named, inertLocal, inertResult)
	genuineType := pv.makeInitGenuineReflectType(values, named, genuineLocal, genuineResult)
	inertFor := func(e ast.Expr, target types.Type) bool {
		return inertAt(e, -1, target)
	}
	inert := func(e ast.Expr) bool {
		return inertAt(e, -1, pv.info.TypeOf(e))
	}

	var relied []string
	seen := map[*types.Func]bool{}
	var scan func(root ast.Node, priv map[*types.Var]bool) string
	scan = func(root ast.Node, priv map[*types.Var]bool) string {
		found := ""
		ast.Inspect(root, func(n ast.Node) bool {
			if found != "" {
				return false
			}
			switch n := n.(type) {
			case *ast.FuncLit:
				// Writing a function down does not run it. Calling it, or
				// handing it to another package, is seen where that
				// happens.
				return false
			case *ast.GoStmt:
				found = at(n.Pos(), "a goroutine is started")
			case *ast.AssignStmt:
				// What is put into a variable of another package, or into
				// anything but a plain variable or a private local struct/array
				// value (F6), which may be memory that another package can
				// reach, may be called from there.
				for i, lhs := range n.Lhs {
					_, plain := ast.Unparen(lhs).(*ast.Ident)
					variable, isVariable := named(lhs).(*types.Var)
					if isVariable && variable.Pkg() != pv.pass.Pkg {
						found = at(lhs.Pos(), fmt.Sprintf("%s is assigned, which another package may read", types.ExprString(lhs)))
						continue
					}
					if plain || pv.isPrivateLocalLHS(lhs, priv) {
						continue
					}
					rhsInert := false
					switch {
					case len(n.Rhs) == len(n.Lhs):
						rhsInert = inertAt(n.Rhs[i], -1, pv.info.TypeOf(lhs))
					case len(n.Rhs) == 1:
						rhsInert = inertAt(n.Rhs[0], i, pv.info.TypeOf(lhs))
					}
					if !rhsInert {
						found = at(lhs.Pos(), fmt.Sprintf("%s is assigned, which another package may read", types.ExprString(lhs)))
					}
				}
			case *ast.SendStmt:
				var elemType types.Type
				if ch, ok := pv.info.TypeOf(n.Chan).Underlying().(*types.Chan); ok {
					elemType = ch.Elem()
				}
				if !inertFor(n.Value, elemType) {
					found = at(n.Pos(), "something of this package is sent on a channel")
				}
			case *ast.RangeStmt:
				// A range clause assigns too.
				for _, target := range []ast.Expr{n.Key, n.Value} {
					if target == nil || n.Tok != token.ASSIGN {
						continue
					}
					_, plain := ast.Unparen(target).(*ast.Ident)
					variable, isVariable := named(target).(*types.Var)
					if isVariable && variable.Pkg() != pv.pass.Pkg {
						found = at(target.Pos(), fmt.Sprintf("%s is assigned, which another package may read", types.ExprString(target)))
						continue
					}
					if plain || pv.isPrivateLocalLHS(target, priv) {
						continue
					}
					if !pv.codeless(pv.info.TypeOf(target), map[types.Type]bool{}) {
						found = at(target.Pos(), fmt.Sprintf("%s is assigned, which another package may read", types.ExprString(target)))
					}
				}
				// Ranging over a function calls it.
				if !rangesByCalling(pv.info.TypeOf(n.X)) {
					break
				}
				ranged, _ := named(n.X).(*types.Func)
				decl := bodies[ranged]
				switch {
				case ranged == nil || decl == nil || decl.Body == nil:
					found = at(n.X.Pos(), "a function that is not a named function of this package is ranged over")
				case !seen[ranged]:
					seen[ranged] = true
					found = scan(decl.Body, privOf(decl))
				}
			case *ast.CallExpr:
				// Some built-in functions pass on what they are given:
				// append and copy may write elements into an array that another
				// package holds, and panic hands its value to the runtime,
				// which asks it for a text. Those that only measure, make,
				// or remove things do not.
				id, _ := ast.Unparen(n.Fun).(*ast.Ident)
				if builtin, ok := pv.info.Uses[id].(*types.Builtin); ok && id != nil {
					keeps := []string{"len", "cap", "new", "make", "delete", "clear", "min", "max", "real", "imag", "complex", "print", "println", "recover"}
					switch builtin.Name() {
					case "copy":
						safe := false
						if len(n.Args) == 2 {
							if dstType := pv.info.TypeOf(n.Args[0]); dstType != nil {
								if slice, ok := dstType.Underlying().(*types.Slice); ok && pv.codeless(slice.Elem(), map[types.Type]bool{}) {
									safe = true
								}
							}
							if !safe && inert(n.Args[1]) {
								safe = true
							}
						}
						if !safe {
							found = at(n.Pos(), "something of this package is handed to copy")
						}
					case "append":
						safe := false
						if len(n.Args) >= 1 {
							var elem types.Type
							if sType := pv.info.TypeOf(n.Args[0]); sType != nil {
								if slice, ok := sType.Underlying().(*types.Slice); ok {
									elem = slice.Elem()
									if pv.codeless(elem, map[types.Type]bool{}) {
										safe = true
									}
								}
							}
							if !safe && elem != nil {
								allInert := true
								for _, arg := range n.Args[1:] {
									want := elem
									if n.Ellipsis.IsValid() {
										want = pv.info.TypeOf(arg)
									}
									if !inertFor(arg, want) {
										allInert = false
										break
									}
								}
								safe = allInert
							}
						}
						if !safe {
							found = at(n.Pos(), "something of this package is handed to append")
						}
					case "panic":
						if len(n.Args) == 1 && !inertFor(n.Args[0], types.Universe.Lookup("any").Type()) {
							found = at(n.Pos(), "something of this package is handed to panic")
						}
					default:
						if !slices.Contains(keeps, builtin.Name()) && slices.ContainsFunc(n.Args, func(arg ast.Expr) bool { return !inert(arg) }) {
							found = at(n.Pos(), fmt.Sprintf("something of this package is handed to %s", builtin.Name()))
						}
					}
				}
				if tv := pv.info.Types[n.Fun]; tv.IsType() || tv.IsBuiltin() {
					break
				}
				callee := typeutil.StaticCallee(pv.info, n)
				switch {
				case callee == nil:
					// A function written out and called on the spot is
					// read like one that has a name.
					if literal, ok := ast.Unparen(n.Fun).(*ast.FuncLit); ok {
						found = scan(literal.Body, pv.computePrivateLocals(literal.Type, nil, literal.Body))
						break
					}
					if ok, keys := pv.pureInitIfaceMethod(n, genuineType); ok {
						relied = append(relied, keys...)
						break
					}
					found = at(n.Pos(), "a function value or an interface method is called")
				case callee.Pkg() == pv.pass.Pkg:
					decl := bodies[callee.Origin()]
					switch {
					case decl == nil || decl.Body == nil:
						found = at(n.Pos(), callee.Name()+", whose body is not available, is called")
					case !seen[callee.Origin()]:
						seen[callee.Origin()] = true
						found = scan(decl.Body, privOf(decl))
					}
				default:
					if pureInitFunc(callee) {
						break
					}
					// A type argument can carry code too: the methods of a
					// type of this package.
					for _, argument := range pv.typeArguments(n) {
						if !pv.codeless(argument, map[types.Type]bool{}) {
							found = at(n.Pos(), fmt.Sprintf("the type %s is handed to %s.%s, which may call its methods",
								argument, callee.Pkg().Name(), callee.Name()))
							break
						}
					}
					if found != "" {
						break
					}
					// A trusted function runs during the call only the
					// code its entry lists, as log.New keeps its writer and
					// runs nothing; a later call that runs it hands what
					// keeps it, and is scanned as such (step 7 of F32).
					runs := pv.trustedRuns(n, callee)
					sig := pv.callSignature(n, callee)
					// Check arguments, expanding a single multi-value call
					// argument f(pair()) element by element.
					argCount := len(n.Args)
					if len(n.Args) == 1 {
						if tuple, ok := pv.info.TypeOf(n.Args[0]).(*types.Tuple); ok && tuple.Len() > 1 {
							argCount = tuple.Len()
							for k := range tuple.Len() {
								if runs != nil && !runs(k, argCount) {
									continue
								}
								target := tuple.At(k).Type()
								if pt := pv.callParamType(sig, n, k); pt != nil {
									target = pt
								}
								if !inertAt(n.Args[0], k, target) {
									found = at(n.Args[0].Pos(), fmt.Sprintf("%s is handed to %s.%s, which may call back into this package",
										types.ExprString(n.Args[0]), callee.Pkg().Name(), callee.Name()))
									break
								}
							}
						} else if runs == nil || runs(0, 1) {
							target := pv.info.TypeOf(n.Args[0])
							if pt := pv.callParamType(sig, n, 0); pt != nil {
								target = pt
							}
							if !inertFor(n.Args[0], target) {
								found = at(n.Args[0].Pos(), fmt.Sprintf("%s is handed to %s.%s, which may call back into this package",
									types.ExprString(n.Args[0]), callee.Pkg().Name(), callee.Name()))
							}
						}
					} else {
						for i, arg := range n.Args {
							if runs != nil && !runs(i, argCount) {
								continue
							}
							target := pv.info.TypeOf(arg)
							if pt := pv.callParamType(sig, n, i); pt != nil {
								target = pt
							}
							if !inertFor(arg, target) {
								found = at(arg.Pos(), fmt.Sprintf("%s is handed to %s.%s, which may call back into this package",
									types.ExprString(arg), callee.Pkg().Name(), callee.Name()))
								break
							}
						}
					}
					if found == "" {
						if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
							if selection := pv.info.Selections[sel]; selection != nil && selection.Kind() == types.MethodVal {
								if runs == nil || runs(argCount, argCount) {
									if !inertFor(sel.X, pv.info.TypeOf(sel.X)) {
										found = at(sel.X.Pos(), fmt.Sprintf("%s is handed to %s.%s, which may call back into this package",
											types.ExprString(sel.X), callee.Pkg().Name(), callee.Name()))
									}
								}
							}
						}
					}
				}
			}
			return true
		})
		return found
	}
	for _, initialiser := range initialisers {
		if found := scan(initialiser, nil); found != "" {
			pv.hiddenFound = found
			return found
		}
	}
	slices.Sort(relied)
	pv.hiddenRelied = slices.Compact(relied)
	return ""
}

// inertErrorVar reports whether an un-reassigned package-level error variable
// of this package is known to hold no error of this package: a homemade
// sentinel (errors.New / fmt.Errorf of plain or homemade values), or an alias
// chain resolving to a homemade sentinel or a variable of another package
// (F5 rule 2 of F45).
func (pv *pkgVerifier) inertErrorVar(variable *types.Var) bool {
	seen := map[*types.Var]bool{}
	for cur := variable; cur != nil && !seen[cur]; {
		seen[cur] = true
		if cur.Pkg() != pv.pass.Pkg {
			return true
		}
		if pv.reassigned[cur] {
			return false
		}
		if pv.homemade[cur] {
			return true
		}
		info, ok := pv.candidates[cur]
		if !ok || info.Kind != stableAlias {
			return false
		}
		cur = pv.lookupKey(info.Alias)
	}
	return false
}

// pureInitFunc reports whether a function or concrete-receiver method of the
// standard library neither invokes code of the calling package during the call
// nor stores its arguments into any package-level callback. Its return value
// may still carry the package's types or closures, which inertFor tracks.
func pureInitFunc(callee *types.Func) bool {
	if callee == nil {
		return false
	}
	switch callee.Origin().FullName() {
	case "reflect.TypeFor", "reflect.TypeOf", "reflect.ValueOf",
		"internal/reflectlite.TypeOf",
		"internal/abi.TypeFor", "internal/abi.TypeOf",
		"sync.OnceFunc", "sync.OnceValue", "sync.OnceValues",
		"(reflect.Value).Type", "(reflect.Value).FieldByName", "(reflect.Value).Kind":
		return true
	}
	return false
}

// isReflectType reports whether t is reflect.Type or internal/reflectlite.Type.
func isReflectType(t types.Type) bool {
	if t == nil {
		return false
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Name() != "Type" {
		return false
	}
	path := named.Obj().Pkg().Path()
	return path == "reflect" || path == "internal/reflectlite"
}

// pureInitIfaceMethod reports whether an interface-method call in an
// initialiser is a pure metadata query on a genuine runtime *reflect.rtype /
// *reflectlite.rtype (receiver and any reflect.Type argument proven genuine
// against struct-embedding overrides, F15 of F45), or .Error() on a verified
// homemade sentinel error of another package (recording its reliance keys for
// F4).
func (pv *pkgVerifier) pureInitIfaceMethod(
	call *ast.CallExpr,
	genuineType func(e ast.Expr, index int, target types.Type) bool,
) (bool, []string) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false, nil
	}
	selection := pv.info.Selections[sel]
	if selection == nil || selection.Kind() != types.MethodVal {
		return false, nil
	}
	method, ok := selection.Obj().(*types.Func)
	if !ok {
		return false, nil
	}
	if method.Pkg() != nil && (method.Pkg().Path() == "reflect" || method.Pkg().Path() == "internal/reflectlite") {
		if sig, ok := method.Type().(*types.Signature); ok && sig.Recv() != nil && isReflectType(sig.Recv().Type()) {
			switch method.Name() {
			case "Elem", "Key", "Field", "FieldByName", "Kind", "Name", "PkgPath",
				"String", "Size", "NumField", "NumMethod", "Comparable",
				"In", "Out", "NumIn", "NumOut", "Len":
				if genuineType(sel.X, -1, pv.info.TypeOf(sel.X)) {
					return true, nil
				}
			case "Implements", "AssignableTo", "ConvertibleTo":
				if len(call.Args) == 1 &&
					genuineType(sel.X, -1, pv.info.TypeOf(sel.X)) &&
					genuineType(call.Args[0], -1, sig.Params().At(0).Type()) {
					return true, nil
				}
			}
		}
	}
	// F4: calling .Error() on a verified homemade sentinel of another package
	// runs (*errors.errorString).Error / (*fmt.wrapError).Error and cannot
	// call back into this package, provided the sentinel is not reassigned
	// elsewhere in the build (relied on via pv.hiddenRelied).
	if sel.Sel.Name == "Error" && len(call.Args) == 0 {
		if variable := pv.namedVariable(sel.X); variable != nil && variable.Pkg() != nil &&
			variable.Pkg() != pv.pass.Pkg && variable.Parent() == variable.Pkg().Scope() && isError(variable.Type()) {
			if r, ok := pv.homemadeValue(variable); ok {
				return true, r.keys
			}
		}
	}
	return false, nil
}

// callSignature returns the instantiated call signature for call. Using
// pv.info.TypeOf(call.Fun) yields instantiated parameter types and already
// places the receiver at Params().At(0) for method expressions (F16 of F45).
func (pv *pkgVerifier) callSignature(call *ast.CallExpr, callee *types.Func) *types.Signature {
	if ft := pv.info.TypeOf(call.Fun); ft != nil {
		if sig, ok := ft.Underlying().(*types.Signature); ok {
			return sig
		}
	}
	if callee != nil {
		sig, _ := callee.Type().(*types.Signature)
		return sig
	}
	return nil
}

// callParamType returns the expected parameter type for argument index i of a
// call with instantiated signature sig, or nil when unavailable.
func (pv *pkgVerifier) callParamType(sig *types.Signature, call *ast.CallExpr, i int) types.Type {
	if sig == nil {
		return nil
	}
	// If sig came from callee.Type() (un-shifted method expression fallback),
	// shift index 0 to sig.Recv().Type().
	if sig.Recv() != nil && pv.methodExpression(call) {
		if i == 0 {
			return sig.Recv().Type()
		}
		i--
	}
	n := sig.Params().Len()
	if n == 0 || i < 0 {
		return nil
	}
	if sig.Variadic() && i >= n-1 {
		last := sig.Params().At(n - 1).Type()
		if call.Ellipsis.IsValid() {
			return last
		}
		if slice, ok := last.Underlying().(*types.Slice); ok {
			return slice.Elem()
		}
		return last
	}
	if i < n {
		return sig.Params().At(i).Type()
	}
	return nil
}

// computePrivateLocals returns the set of local variables (including parameters
// and named results) declared in a function or function literal whose address
// is never taken and which no nested function literal captures (F6 of F45).
func (pv *pkgVerifier) computePrivateLocals(ft *ast.FuncType, recv *ast.FieldList, body *ast.BlockStmt) map[*types.Var]bool {
	if body == nil {
		return nil
	}
	declared := map[*types.Var]bool{}
	addFieldList := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, field := range fl.List {
			for _, name := range field.Names {
				if v, ok := pv.info.Defs[name].(*types.Var); ok {
					declared[v] = true
				}
			}
		}
	}
	addFieldList(recv)
	if ft != nil {
		addFieldList(ft.Params)
		addFieldList(ft.Results)
	}
	// Collect local variables declared in body outside nested FuncLits.
	ast.Inspect(body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		switch n := n.(type) {
		case *ast.Ident:
			if v, ok := pv.info.Defs[n].(*types.Var); ok {
				declared[v] = true
			}
		case *ast.CaseClause:
			if v, ok := pv.info.Implicits[n].(*types.Var); ok {
				declared[v] = true
			}
		}
		return true
	})
	if len(declared) == 0 {
		return nil
	}
	disqualified := map[*types.Var]bool{}
	var stack []ast.Node
	litDepth := 0
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if _, isLit := top.(*ast.FuncLit); isLit {
				litDepth--
			}
			return true
		}
		stack = append(stack, n)
		if _, isLit := n.(*ast.FuncLit); isLit {
			litDepth++
			return true
		}
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := pv.info.Uses[id].(*types.Var)
		if !ok || !declared[v] || disqualified[v] {
			return true
		}
		if litDepth > 0 {
			disqualified[v] = true
			return true
		}
		// Walk outward as useOf does to catch every address-taking use while
		// staying inside the variable's own value storage.
		cur := ast.Expr(id)
		inValue := true
		for i := len(stack) - 2; i >= 0; i-- {
			switch parent := stack[i].(type) {
			case *ast.ParenExpr:
				cur = parent
			case *ast.SelectorExpr:
				if parent.X != cur {
					return true
				}
				selection := pv.info.Selections[parent]
				if selection == nil {
					disqualified[v] = true
					return true
				}
				if selection.Kind() != types.FieldVal {
					if sig, ok := selection.Obj().Type().(*types.Signature); ok && sig.Recv() != nil {
						_, pointerRecv := sig.Recv().Type().Underlying().(*types.Pointer)
						ct := pv.info.TypeOf(cur)
						_, onPointer := ct.Underlying().(*types.Pointer)
						if inValue && pointerRecv && !onPointer && !selection.Indirect() {
							disqualified[v] = true
						}
					}
					return true
				}
				if ct := pv.info.TypeOf(cur); ct != nil {
					if _, onPointer := ct.Underlying().(*types.Pointer); onPointer || selection.Indirect() {
						inValue = false
					}
				}
				cur = parent
			case *ast.IndexExpr:
				if parent.X != cur {
					return true
				}
				if _, isArr := pv.info.TypeOf(cur).Underlying().(*types.Array); !isArr {
					inValue = false
				}
				cur = parent
			case *ast.SliceExpr:
				if parent.X != cur {
					return true
				}
				if inValue {
					if _, isArr := pv.info.TypeOf(cur).Underlying().(*types.Array); isArr {
						disqualified[v] = true
					}
				}
				return true
			case *ast.UnaryExpr:
				if parent.Op == token.AND && inValue {
					disqualified[v] = true
				}
				return true
			default:
				return true
			}
		}
		return true
	})
	priv := map[*types.Var]bool{}
	for v := range declared {
		if !disqualified[v] {
			priv[v] = true
		}
	}
	return priv
}

// isPrivateLocalLHS reports whether lhs writes only into the value storage
// (struct fields and array elements, with no pointer/slice/map indirection)
// of a private local variable in priv.
func (pv *pkgVerifier) isPrivateLocalLHS(lhs ast.Expr, priv map[*types.Var]bool) bool {
	if len(priv) == 0 {
		return false
	}
	cur := ast.Unparen(lhs)
	for {
		switch x := cur.(type) {
		case *ast.Ident:
			v, ok := pv.info.ObjectOf(x).(*types.Var)
			return ok && priv[v]
		case *ast.SelectorExpr:
			sel := pv.info.Selections[x]
			if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() {
				return false
			}
			xt := pv.info.TypeOf(x.X)
			if xt == nil {
				return false
			}
			if _, isStruct := xt.Underlying().(*types.Struct); !isStruct {
				return false
			}
			cur = ast.Unparen(x.X)
		case *ast.IndexExpr:
			xt := pv.info.TypeOf(x.X)
			if xt == nil {
				return false
			}
			if _, isArr := xt.Underlying().(*types.Array); !isArr {
				return false
			}
			cur = ast.Unparen(x.X)
		default:
			return false
		}
	}
}

type varInit struct {
	expr  ast.Expr
	index int // -1 for 1-to-1, >= 0 for multi-value initialiser
}

// makeInitExprInert returns an evaluator that reports whether expression e
// (at tuple index, or -1 for single-value) holds no code of this package when
// assigned or passed into target, given the current inertLocal/inertResult
// fixed-point tables.
func (pv *pkgVerifier) makeInitExprInert(
	values map[*types.Var]varInit,
	named func(ast.Expr) types.Object,
	inertLocal map[*types.Var]bool,
	inertResult map[*types.Func][]bool,
) func(e ast.Expr, index int, target types.Type) bool {
	visiting := map[*types.Var]bool{}
	var exprInert func(e ast.Expr, index int, target types.Type) bool
	exprInert = func(e ast.Expr, index int, target types.Type) bool {
		e = ast.Unparen(e)
		if index >= 0 {
			// Multi-value expression: only a call expression can produce inert
			// non-codeless results at index.
			if target != nil && pv.codeless(target, map[types.Type]bool{}) {
				return true
			}
			call, ok := e.(*ast.CallExpr)
			if !ok {
				return false
			}
			callee := typeutil.StaticCallee(pv.info, call)
			if callee == nil {
				return false
			}
			if callee.Pkg() == pv.pass.Pkg {
				res := inertResult[callee.Origin()]
				return index < len(res) && res[index]
			}
			sig := pv.callSignature(call, callee)
			if len(call.Args) == 1 {
				if tuple, ok := pv.info.TypeOf(call.Args[0]).(*types.Tuple); ok && tuple.Len() > 1 {
					for k := range tuple.Len() {
						if !exprInert(call.Args[0], k, pv.callParamType(sig, call, k)) {
							return false
						}
					}
				} else if !exprInert(call.Args[0], -1, pv.callParamType(sig, call, 0)) {
					return false
				}
			} else {
				for i, arg := range call.Args {
					if !exprInert(arg, -1, pv.callParamType(sig, call, i)) {
						return false
					}
				}
			}
			if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
				if selection := pv.info.Selections[sel]; selection != nil && selection.Kind() == types.MethodVal {
					if !exprInert(sel.X, -1, pv.info.TypeOf(sel.X)) {
						return false
					}
				}
			}
			for _, argument := range pv.typeArguments(call) {
				if !pv.codeless(argument, map[types.Type]bool{}) {
					return false
				}
			}
			return true
		}
		if tuple, ok := pv.info.TypeOf(e).(*types.Tuple); ok && tuple.Len() != 1 {
			return false
		}
		if pv.codeless(pv.info.TypeOf(e), map[types.Type]bool{}) {
			return true
		}
		// Untyped nil converted into an interface or a codeless concrete type
		// holds no code of this package; nil into a non-codeless concrete type
		// (e.g. *MyType) carries the concrete type (F5 rule 1).
		if tv := pv.info.Types[e]; tv.IsNil() {
			return target != nil && (types.IsInterface(target.Underlying()) || pv.codeless(target, map[types.Type]bool{}))
		}
		if variable, ok := named(e).(*types.Var); ok {
			if variable.Pkg() != pv.pass.Pkg {
				return true
			}
			if isError(variable.Type()) && pv.inertErrorVar(variable) {
				return true
			}
			vi, ok := values[variable]
			if !ok || vi.expr == nil || pv.reassigned[variable] || visiting[variable] {
				return false
			}
			visiting[variable] = true
			defer delete(visiting, variable)
			return exprInert(vi.expr, vi.index, variable.Type())
		}
		if id, ok := e.(*ast.Ident); ok {
			if local, ok := pv.info.Uses[id].(*types.Var); ok && inertLocal[local] {
				return true
			}
		}
		call, ok := e.(*ast.CallExpr)
		if !ok {
			return false
		}
		if tv := pv.info.Types[call.Fun]; tv.IsType() {
			if len(call.Args) == 1 && types.IsInterface(tv.Type.Underlying()) {
				return exprInert(call.Args[0], -1, tv.Type)
			}
			return false
		}
		return exprInert(call, 0, target)
	}
	return exprInert
}

// makeInitGenuineReflectType returns an evaluator reporting whether expression
// e (at tuple index, or -1 for single-value) is guaranteed to hold either nil
// or a genuine runtime *reflect.rtype / *reflectlite.rtype rather than a
// user-defined struct embedding reflect.Type (F15 of F45).
func (pv *pkgVerifier) makeInitGenuineReflectType(
	values map[*types.Var]varInit,
	named func(ast.Expr) types.Object,
	genuineLocal map[*types.Var]bool,
	genuineResult map[*types.Func][]bool,
) func(e ast.Expr, index int, target types.Type) bool {
	visiting := map[*types.Var]bool{}
	var genuine func(e ast.Expr, index int, target types.Type) bool
	genuine = func(e ast.Expr, index int, target types.Type) bool {
		e = ast.Unparen(e)
		if index >= 0 {
			call, ok := e.(*ast.CallExpr)
			if !ok {
				return false
			}
			callee := typeutil.StaticCallee(pv.info, call)
			if callee == nil || callee.Pkg() != pv.pass.Pkg {
				return false
			}
			res := genuineResult[callee.Origin()]
			return index < len(res) && res[index]
		}
		if tuple, ok := pv.info.TypeOf(e).(*types.Tuple); ok && tuple.Len() != 1 {
			return false
		}
		// Untyped nil converted to reflect.Type is a nil interface (panics in
		// runtime without calling user methods).
		if tv := pv.info.Types[e]; tv.IsNil() {
			return target != nil && isReflectType(target)
		}
		if variable, ok := named(e).(*types.Var); ok {
			if variable.Pkg() != pv.pass.Pkg {
				return false
			}
			vi, ok := values[variable]
			if !ok || vi.expr == nil || pv.reassigned[variable] || visiting[variable] {
				return false
			}
			visiting[variable] = true
			defer delete(visiting, variable)
			return genuine(vi.expr, vi.index, variable.Type())
		}
		if id, ok := e.(*ast.Ident); ok {
			if local, ok := pv.info.Uses[id].(*types.Var); ok && genuineLocal[local] {
				return true
			}
		}
		// Field selection t.Field(i).Type on a genuine reflect.Type produces
		// a genuine *reflect.rtype.
		if sel, ok := e.(*ast.SelectorExpr); ok && sel.Sel.Name == "Type" {
			if call, ok := ast.Unparen(sel.X).(*ast.CallExpr); ok {
				if fSel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
					if fSelection := pv.info.Selections[fSel]; fSelection != nil && fSelection.Kind() == types.MethodVal {
						if method, ok := fSelection.Obj().(*types.Func); ok && method.Name() == "Field" &&
							method.Pkg() != nil && (method.Pkg().Path() == "reflect" || method.Pkg().Path() == "internal/reflectlite") {
							if sig, ok := method.Type().(*types.Signature); ok && sig.Recv() != nil && isReflectType(sig.Recv().Type()) {
								return genuine(fSel.X, -1, pv.info.TypeOf(fSel.X))
							}
						}
					}
				}
			}
		}
		call, ok := e.(*ast.CallExpr)
		if !ok {
			return false
		}
		if tv := pv.info.Types[call.Fun]; tv.IsType() {
			if len(call.Args) == 1 && isReflectType(tv.Type) {
				return genuine(call.Args[0], -1, tv.Type)
			}
			return false
		}
		if callee := typeutil.StaticCallee(pv.info, call); callee != nil {
			if callee.Pkg() == pv.pass.Pkg {
				return genuine(call, 0, target)
			}
			switch callee.Origin().FullName() {
			case "reflect.TypeFor", "reflect.TypeOf",
				"internal/reflectlite.TypeOf",
				"(reflect.Value).Type",
				"(internal/reflectlite.Value).Type":
				return true
			}
			return false
		}
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
			if selection := pv.info.Selections[sel]; selection != nil && selection.Kind() == types.MethodVal {
				if method, ok := selection.Obj().(*types.Func); ok &&
					method.Pkg() != nil && (method.Pkg().Path() == "reflect" || method.Pkg().Path() == "internal/reflectlite") {
					if sig, ok := method.Type().(*types.Signature); ok && sig.Recv() != nil && isReflectType(sig.Recv().Type()) {
						switch method.Name() {
						case "Elem", "Key", "In", "Out":
							return genuine(sel.X, -1, pv.info.TypeOf(sel.X))
						}
					}
				}
			}
		}
		return false
	}
	return genuine
}

// computeInitInert computes the least fixed point of inert local variables and
// function results, and genuine runtime reflect.Type locals and function
// results, across non-generic functions of this package (F5 and F15 of F45).
// All non-codeless locals and results start false and become true only when
// every declaration, assignment, and return path is proven safe.
func (pv *pkgVerifier) computeInitInert(
	bodies map[*types.Func]*ast.FuncDecl,
	values map[*types.Var]varInit,
	named func(ast.Expr) types.Object,
	privOf func(*ast.FuncDecl) map[*types.Var]bool,
) (map[*types.Var]bool, map[*types.Func][]bool, map[*types.Var]bool, map[*types.Func][]bool) {
	inertLocal := map[*types.Var]bool{}
	inertResult := map[*types.Func][]bool{}
	genuineLocal := map[*types.Var]bool{}
	genuineResult := map[*types.Func][]bool{}

	type writeEntry struct {
		rhs    ast.Expr
		index  int // -1 for 1-to-1, >= 0 for multi-value rhs
		target types.Type
	}
	type localRecord struct {
		v           *types.Var
		uninitZero  bool
		disallowed  bool
		writes      []writeEntry
	}
	type fnRecord struct {
		fn      *types.Func
		sig     *types.Signature
		priv    map[*types.Var]bool
		resVars []*types.Var
		locals  []*localRecord
		returns []*ast.ReturnStmt
	}

	isZeroInert := func(t types.Type) bool {
		if t == nil {
			return false
		}
		return pv.codeless(t, map[types.Type]bool{}) || types.IsInterface(t.Underlying())
	}

	// Collect per-function local writes and returns (stopping at nested FuncLits).
	var records []*fnRecord
	for fn, decl := range bodies {
		if decl == nil || decl.Body == nil {
			continue
		}
		sig, ok := fn.Type().(*types.Signature)
		if !ok || sig.TypeParams() != nil || sig.RecvTypeParams() != nil {
			continue
		}
		priv := privOf(decl)
		res := make([]bool, sig.Results().Len())
		resVars := make([]*types.Var, sig.Results().Len())
		for k := range sig.Results().Len() {
			rv := sig.Results().At(k)
			resVars[k] = rv
			if pv.codeless(rv.Type(), map[types.Type]bool{}) {
				res[k] = true
			}
		}
		inertResult[fn] = res
		genuineResult[fn] = make([]bool, sig.Results().Len())

		// Parameters and receivers are never inert unless codeless (F5 rule 3).
		paramSet := map[*types.Var]bool{}
		if sig.Recv() != nil {
			paramSet[sig.Recv()] = true
		}
		for p := range sig.Params().Variables() {
			paramSet[p] = true
		}

		byVar := map[*types.Var]*localRecord{}
		recFor := func(v *types.Var) *localRecord {
			if r, ok := byVar[v]; ok {
				return r
			}
			r := &localRecord{v: v}
			byVar[v] = r
			return r
		}
		// Named results start at their zero values on function entry.
		for _, rv := range resVars {
			if rv.Name() != "" && rv.Name() != "_" {
				r := recFor(rv)
				r.uninitZero = true
			}
		}

		// rootIdent returns the local *types.Var at the root of an lvalue path
		// if it is a partial write (x.f, x[i]), or nil.
		rootLocal := func(e ast.Expr) (*types.Var, bool) {
			cur := ast.Unparen(e)
			partial := false
			for {
				switch x := cur.(type) {
				case *ast.Ident:
					v, ok := pv.info.ObjectOf(x).(*types.Var)
					if !ok || v.Pkg() != pv.pass.Pkg || v.Parent() == pv.pass.Pkg.Scope() {
						return nil, false
					}
					return v, partial
				case *ast.SelectorExpr:
					partial = true
					cur = ast.Unparen(x.X)
				case *ast.IndexExpr:
					partial = true
					cur = ast.Unparen(x.X)
				case *ast.StarExpr:
					return nil, false
				default:
					return nil, false
				}
			}
		}

		var returns []*ast.ReturnStmt
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}
			switch n := n.(type) {
			case *ast.ReturnStmt:
				returns = append(returns, n)
			case *ast.ValueSpec:
				for i, name := range n.Names {
					v, ok := pv.info.Defs[name].(*types.Var)
					if !ok || name.Name == "_" {
						continue
					}
					r := recFor(v)
					switch {
					case len(n.Values) == 0:
						r.uninitZero = true
					case len(n.Values) == len(n.Names):
						r.writes = append(r.writes, writeEntry{rhs: n.Values[i], index: -1, target: v.Type()})
					case len(n.Values) == 1:
						r.writes = append(r.writes, writeEntry{rhs: n.Values[0], index: i, target: v.Type()})
					default:
						r.disallowed = true
					}
				}
			case *ast.AssignStmt:
				for i, lhs := range n.Lhs {
					v, partial := rootLocal(lhs)
					if v == nil || v.Name() == "_" {
						continue
					}
					r := recFor(v)
					if partial || (n.Tok != token.ASSIGN && n.Tok != token.DEFINE) {
						r.disallowed = true
						continue
					}
					switch {
					case len(n.Rhs) == len(n.Lhs):
						r.writes = append(r.writes, writeEntry{rhs: n.Rhs[i], index: -1, target: v.Type()})
					case len(n.Rhs) == 1:
						r.writes = append(r.writes, writeEntry{rhs: n.Rhs[0], index: i, target: v.Type()})
					default:
						r.disallowed = true
					}
				}
			case *ast.IncDecStmt:
				if v, _ := rootLocal(n.X); v != nil {
					recFor(v).disallowed = true
				}
			case *ast.RangeStmt:
				for _, target := range []ast.Expr{n.Key, n.Value} {
					if target == nil {
						continue
					}
					if v, _ := rootLocal(target); v != nil {
						recFor(v).disallowed = true
					}
				}
			case *ast.TypeSwitchStmt:
				if assign, ok := n.Assign.(*ast.AssignStmt); ok {
					for _, lhs := range assign.Lhs {
						if v, _ := rootLocal(lhs); v != nil {
							recFor(v).disallowed = true
						}
					}
				}
			case *ast.CaseClause:
				if v, ok := pv.info.Implicits[n].(*types.Var); ok {
					recFor(v).disallowed = true
				}
			case *ast.CommClause:
				if assign, ok := n.Comm.(*ast.AssignStmt); ok {
					for _, lhs := range assign.Lhs {
						if v, _ := rootLocal(lhs); v != nil {
							recFor(v).disallowed = true
						}
					}
				}
			}
			return true
		})

		var locals []*localRecord
		for v, r := range byVar {
			if paramSet[v] || !priv[v] {
				r.disallowed = true
			}
			if pv.codeless(v.Type(), map[types.Type]bool{}) {
				inertLocal[v] = true
				continue
			}
			if !r.disallowed && (!r.uninitZero || isZeroInert(v.Type())) {
				locals = append(locals, r)
			}
		}
		records = append(records, &fnRecord{
			fn:      fn,
			sig:     sig,
			priv:    priv,
			resVars: resVars,
			locals:  locals,
			returns: returns,
		})
	}

	// Expression inertness and genuine reflect.Type evaluated against the
	// current fixed-point state.
	exprInert := pv.makeInitExprInert(values, named, inertLocal, inertResult)
	genuineType := pv.makeInitGenuineReflectType(values, named, genuineLocal, genuineResult)

	// Least fixed point iteration.
	for changed := true; changed; {
		changed = false
		for _, rec := range records {
			for _, lr := range rec.locals {
				if !inertLocal[lr.v] {
					ok := true
					for _, w := range lr.writes {
						if !exprInert(w.rhs, w.index, w.target) {
							ok = false
							break
						}
					}
					if ok {
						inertLocal[lr.v] = true
						changed = true
					}
				}
				if !genuineLocal[lr.v] && isReflectType(lr.v.Type()) {
					ok := true
					for _, w := range lr.writes {
						if !genuineType(w.rhs, w.index, w.target) {
							ok = false
							break
						}
					}
					if ok {
						genuineLocal[lr.v] = true
						changed = true
					}
				}
			}
			res := inertResult[rec.fn]
			gRes := genuineResult[rec.fn]
			for k := range res {
				rv := rec.resVars[k]
				// Named result that is captured or addressed may be modified
				// by a defer after an explicit return (F5 rule 4).
				if rv.Name() != "" && rv.Name() != "_" && !rec.priv[rv] {
					continue
				}
				if !res[k] {
					ok := true
					for _, ret := range rec.returns {
						switch {
						case len(ret.Results) == 0:
							if rv.Name() == "" || rv.Name() == "_" || !inertLocal[rv] {
								ok = false
							}
						case len(ret.Results) == 1 && len(res) > 1:
							if !exprInert(ret.Results[0], k, rv.Type()) {
								ok = false
							}
						case k < len(ret.Results):
							if !exprInert(ret.Results[k], -1, rv.Type()) {
								ok = false
							}
						default:
							ok = false
						}
						if !ok {
							break
						}
					}
					if ok {
						res[k] = true
						changed = true
					}
				}
				if !gRes[k] && isReflectType(rv.Type()) {
					ok := true
					for _, ret := range rec.returns {
						switch {
						case len(ret.Results) == 0:
							if rv.Name() == "" || rv.Name() == "_" || !genuineLocal[rv] {
								ok = false
							}
						case len(ret.Results) == 1 && len(gRes) > 1:
							if !genuineType(ret.Results[0], k, rv.Type()) {
								ok = false
							}
						case k < len(ret.Results):
							if !genuineType(ret.Results[k], -1, rv.Type()) {
								ok = false
							}
						default:
							ok = false
						}
						if !ok {
							break
						}
					}
					if ok {
						gRes[k] = true
						changed = true
					}
				}
			}
		}
	}
	return inertLocal, inertResult, genuineLocal, genuineResult
}

// codeless reports whether no value of a type can hold code of this
// package: the type has no interface, function, or channel in it, however
// deep, and no type declared in this package that has methods (on T or *T),
// also not as a type argument. For [0]T, reflection can still extract T's
// methods via reflect.TypeOf([0]T{}).Elem(), so [0]T is codeless only when T
// mentions no named type of this package with methods (F3 of F45).
func (pv *pkgVerifier) codeless(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return false
	}
	if seen[t] {
		return true
	}
	seen[t] = true
	if held, replaced := heldAs(t); replaced {
		return held == nil || pv.codeless(held, seen)
	}
	// A type declared here brings its methods (on T or *T), and a generic type
	// of another package those of the types it is instantiated with. A named
	// type of this package with zero methods on both T and *T and codeless type
	// arguments falls through to its underlying type.
	if named, ok := types.Unalias(t).(*types.Named); ok {
		if named.Obj().Pkg() == pv.pass.Pkg && pv.hasOwnMethods(named) {
			return false
		}
		for argument := range named.TypeArgs().Types() {
			if !pv.codeless(argument, seen) {
				return false
			}
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.UnsafePointer && u.Kind() != types.UntypedNil && u.Kind() != types.Invalid
	case *types.Pointer:
		return pv.codeless(u.Elem(), seen)
	case *types.Slice:
		return pv.codeless(u.Elem(), seen)
	case *types.Array:
		if u.Len() == 0 {
			return !pv.mentionsOwnMethods(u.Elem(), map[types.Type]bool{})
		}
		return pv.codeless(u.Elem(), seen)
	case *types.Map:
		return pv.codeless(u.Key(), seen) && pv.codeless(u.Elem(), seen)
	case *types.Struct:
		for field := range u.Fields() {
			if !pv.codeless(field.Type(), seen) {
				return false
			}
		}
		return true
	}
	return false
}

// hasOwnMethods reports whether named (declared in this package) has any
// method on T or *T (including promoted methods).
func (pv *pkgVerifier) hasOwnMethods(named *types.Named) bool {
	return types.NewMethodSet(named).Len() > 0 || types.NewMethodSet(types.NewPointer(named)).Len() > 0
}

// mentionsOwnMethods reports whether type t mentions, anywhere in its type
// structure (including signature parameters/results, interface methods, type
// arguments, and blank struct fields), a named type of this package that has
// methods, or a type parameter. Used by codeless for [0]T (F3 of F45).
func (pv *pkgVerifier) mentionsOwnMethods(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return true
	}
	if seen[t] {
		return false
	}
	seen[t] = true
	if named, ok := types.Unalias(t).(*types.Named); ok {
		if named.Obj().Pkg() == pv.pass.Pkg && pv.hasOwnMethods(named) {
			return true
		}
		for arg := range named.TypeArgs().Types() {
			if pv.mentionsOwnMethods(arg, seen) {
				return true
			}
		}
		return pv.mentionsOwnMethods(named.Underlying(), seen)
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.Invalid
	case *types.Pointer:
		return pv.mentionsOwnMethods(u.Elem(), seen)
	case *types.Slice:
		return pv.mentionsOwnMethods(u.Elem(), seen)
	case *types.Array:
		return pv.mentionsOwnMethods(u.Elem(), seen)
	case *types.Chan:
		return pv.mentionsOwnMethods(u.Elem(), seen)
	case *types.Map:
		return pv.mentionsOwnMethods(u.Key(), seen) || pv.mentionsOwnMethods(u.Elem(), seen)
	case *types.Struct:
		for field := range u.Fields() {
			if pv.mentionsOwnMethods(field.Type(), seen) {
				return true
			}
		}
		return false
	case *types.Signature:
		if u.Recv() != nil && pv.mentionsOwnMethods(u.Recv().Type(), seen) {
			return true
		}
		for p := range u.Params().Variables() {
			if pv.mentionsOwnMethods(p.Type(), seen) {
				return true
			}
		}
		for r := range u.Results().Variables() {
			if pv.mentionsOwnMethods(r.Type(), seen) {
				return true
			}
		}
		return false
	case *types.Interface:
		for m := range u.Methods() {
			if pv.mentionsOwnMethods(m.Type(), seen) {
				return true
			}
		}
		for emb := range u.EmbeddedTypes() {
			if pv.mentionsOwnMethods(emb, seen) {
				return true
			}
		}
		return false
	case *types.TypeParam:
		return true
	}
	return true
}
