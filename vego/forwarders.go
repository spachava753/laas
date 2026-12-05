package vego

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// Unexported, non-escaping variadic formatting forwarders (F47 step 3).
//
// Real Go packages commonly define package-private wrappers such as
//
//	func (l *lexer) errorf(format string, args ...any) { l.err = fmt.Errorf(format, args...) }
//	func debugf(format string, args ...any)            { fmt.Printf(format, args...) }
//
// In the call graph, rank analysis, and value-caller analysis, a naive walk of
// errorf's body sees fmt.Errorf(format, args...) with a spread []any and adds
// edges to every String/Error/Format/GoString method in the package, creating
// false recursion:through-format cycles even when every caller passes plain
// ints and strings.
//
// When a package-local function or method W is unexported, never escapes as a
// value or method expression, cannot be dispatched through any interface in the
// package, has a variadic ...any last parameter args whose only uses in W are
// builtin len(args) and forwarding via args... into formatting calls (or
// acyclic chains of other such forwarders), and does not capture args in any
// nested function literal, we move the formatting effect of args... from inside
// W to W's call sites (leaving all non-args operands inside W intact).

// fmtForwarder summarizes a qualified unexported non-escaping variadic
// formatting forwarder W.
type fmtForwarder struct {
	fn          *types.Func
	argsParam   *types.Var
	formatParam *types.Var // string parameter forwarded unchanged, or nil
	hasFormat   bool       // true if any forwarding site takes a format string
	formatClean bool       // true if every site uses the same unmutated formatParam (or no site takes a format)
	wrapErrs    bool       // true if any forwarding site wraps errors (e.g. fmt.Errorf)
	allShipped  bool       // true if every forwarding site reaches only shipped entries / fmt.Errorf
	fwdCalls    map[*ast.CallExpr]bool
}

// fwdSite is one forwarding call inside a candidate forwarder W.
type fwdSite struct {
	call       *ast.CallExpr
	targetFwd  *types.Func // non-nil when forwarding to another candidate forwarder W2
	formatExpr ast.Expr    // nil for no-format calls (Print/Println/Sprint/Sprintln/...)
	hasFormat  bool
	wrapErrs   bool
	shipped    bool
}

// fmtForwarders computes and caches the package's qualified variadic
// formatting forwarders.
func (pv *pkgVerifier) fmtForwarders() map[*types.Func]*fmtForwarder {
	if pv.forwarders != nil {
		return pv.forwarders
	}
	result := map[*types.Func]*fmtForwarder{}
	pv.forwarders = result

	ifaceNames := pv.pkgIfaceMethodNames()
	linknamed := pv.pkgLinknameNames()
	candidates := map[*types.Func]*funcInfo{}
	argsOf := map[*types.Func]*types.Var{}
	for _, fn := range pv.order {
		if fn.decl == nil || fn.decl.Body == nil || fn.closure != nil {
			continue
		}
		obj := fn.obj
		if obj == nil || obj.Exported() || (fn.annotated() && !fn.censusMade) || isGeneric(obj) || pv.entryFor(obj.FullName()) != nil {
			continue
		}
		if linknamed[obj.Name()] {
			continue
		}
		sig, ok := obj.Type().(*types.Signature)
		if !ok || !sig.Variadic() || sig.Params().Len() == 0 {
			continue
		}
		if sig.Recv() != nil && ifaceNames[obj.Name()] {
			// An interface in this package declares a method of this name, so
			// obj may be reached through interface dispatch (D8).
			continue
		}
		last := sig.Params().At(sig.Params().Len() - 1)
		if !isAnyParam(sig, last) {
			continue
		}
		candidates[obj] = fn
		argsOf[obj] = last
	}
	if len(candidates) == 0 {
		return result
	}

	// Disqualify any candidate referenced anywhere outside a direct static
	// function call or MethodVal call (rejects function values, method values,
	// and method expressions; D8).
	directCallIdents := map[*ast.Ident]bool{}
	for _, file := range pv.pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fun := ast.Unparen(call.Fun).(type) {
			case *ast.Ident:
				directCallIdents[fun] = true
			case *ast.SelectorExpr:
				if sel := pv.info.Selections[fun]; sel != nil && sel.Kind() == types.MethodVal {
					directCallIdents[fun.Sel] = true
				}
			}
			return true
		})
	}
	for _, file := range pv.pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || directCallIdents[id] {
				return true
			}
			if fnObj, ok := pv.info.Uses[id].(*types.Func); ok {
				delete(candidates, fnObj.Origin())
			}
			return true
		})
	}

	// Inspect each surviving candidate's body to ensure argsParam is only used
	// in len(args) or as args... in formatting/forwarder calls (never inside a
	// nested FuncLit, never assigned/addressed/indexed/sliced/appended).
	sitesOf := map[*types.Func][]fwdSite{}
	for obj, fn := range candidates {
		sites, ok := pv.inspectForwarderBody(fn, argsOf[obj], candidates)
		if !ok || len(sites) == 0 {
			delete(candidates, obj)
			continue
		}
		sitesOf[obj] = sites
	}

	// Prune candidates forwarding into disqualified targets until fixed point.
	for changed := true; changed; {
		changed = false
		for obj := range candidates {
			for _, s := range sitesOf[obj] {
				if s.targetFwd != nil && candidates[s.targetFwd] == nil {
					delete(candidates, obj)
					changed = true
					break
				}
			}
		}
	}

	// Disqualify any candidate participating in or reaching a cycle of
	// forwarders (W1 -> W2 -> W1; D8).
	const (
		unvisited = 0
		visiting  = 1
		acyclic   = 2
		cyclic    = 3
	)
	color := map[*types.Func]int{}
	var order []*types.Func
	var dfs func(obj *types.Func) bool
	dfs = func(obj *types.Func) bool {
		switch color[obj] {
		case visiting, cyclic:
			return false
		case acyclic:
			return true
		}
		color[obj] = visiting
		for _, s := range sitesOf[obj] {
			if s.targetFwd != nil && !dfs(s.targetFwd) {
				color[obj] = cyclic
				return false
			}
		}
		color[obj] = acyclic
		order = append(order, obj)
		return true
	}
	for _, fn := range pv.order {
		if candidates[fn.obj] != nil {
			if !dfs(fn.obj) {
				delete(candidates, fn.obj)
			}
		}
	}

	// Build fmtForwarder summaries bottom-up in topological order (callees before callers).
	for _, obj := range order {
		fn := candidates[obj]
		if fn == nil {
			continue
		}
		mutated := pv.mutatedVars(fn.decl.Body)
		fwd := &fmtForwarder{
			fn:         obj,
			argsParam:  argsOf[obj],
			allShipped: true,
			fwdCalls:   map[*ast.CallExpr]bool{},
		}
		allNoFormat := true
		allCleanSameParam := true
		var commonParam *types.Var
		sig := obj.Type().(*types.Signature)
		isOwnStringParam := func(e ast.Expr) *types.Var {
			id, ok := ast.Unparen(e).(*ast.Ident)
			if !ok {
				return nil
			}
			v, ok := pv.info.Uses[id].(*types.Var)
			if !ok || v == fwd.argsParam || mutated[v] || !types.Identical(v.Type(), types.Typ[types.String]) {
				return nil
			}
			for i := range sig.Params().Len() - 1 {
				if sig.Params().At(i) == v {
					return v
				}
			}
			return nil
		}
		for _, s := range sitesOf[obj] {
			fwd.fwdCalls[s.call] = true
			siteHasFormat := s.hasFormat
			siteFormatExpr := s.formatExpr
			siteFormatClean := true
			siteWrapErrs := s.wrapErrs
			siteShipped := s.shipped
			if s.targetFwd != nil {
				calleeFwd := result[s.targetFwd]
				siteHasFormat = calleeFwd.hasFormat
				siteFormatClean = calleeFwd.formatClean
				siteWrapErrs = calleeFwd.wrapErrs
				siteShipped = calleeFwd.allShipped
				siteFormatExpr = nil
				if calleeFwd.hasFormat && calleeFwd.formatClean && calleeFwd.formatParam != nil {
					cSig := s.targetFwd.Type().(*types.Signature)
					if bound, ok := bindArgs(pv.info, s.call, paramsOf(cSig), cSig.Variadic()); ok {
						for _, b := range bound {
							if b.param == calleeFwd.formatParam {
								siteFormatExpr = b.expr
								break
							}
						}
					}
				}
			}
			fwd.wrapErrs = fwd.wrapErrs || siteWrapErrs
			fwd.allShipped = fwd.allShipped && siteShipped
			if siteHasFormat {
				allNoFormat = false
				if !siteFormatClean || siteFormatExpr == nil {
					allCleanSameParam = false
				} else if p := isOwnStringParam(siteFormatExpr); p == nil {
					allCleanSameParam = false
				} else if commonParam == nil {
					commonParam = p
				} else if commonParam != p {
					allCleanSameParam = false
				}
			} else {
				allCleanSameParam = false
			}
		}
		if allNoFormat {
			fwd.hasFormat = false
			fwd.formatClean = true
		} else {
			fwd.hasFormat = true
			if allCleanSameParam && commonParam != nil {
				fwd.formatParam = commonParam
				fwd.formatClean = true
			}
		}
		result[obj] = fwd
	}
	return result
}

// pkgIfaceMethodNames collects every method name declared by any interface type
// reachable from pv.pass's type info or package scope (D8).
func (pv *pkgVerifier) pkgIfaceMethodNames() map[string]bool {
	names := map[string]bool{}
	seen := map[types.Type]bool{}
	var walk func(t types.Type)
	walk = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		t = types.Unalias(t)
		switch u := t.(type) {
		case *types.Interface:
			for m := range u.Methods() {
				names[m.Name()] = true
				walk(m.Type())
			}
			for et := range u.EmbeddedTypes() {
				walk(et)
			}
		case *types.Named:
			walk(u.Underlying())
			if args := u.TypeArgs(); args != nil {
				for arg := range args.Types() {
					walk(arg)
				}
			}
		case *types.Pointer:
			walk(u.Elem())
		case *types.Slice:
			walk(u.Elem())
		case *types.Array:
			walk(u.Elem())
		case *types.Chan:
			walk(u.Elem())
		case *types.Map:
			walk(u.Key())
			walk(u.Elem())
		case *types.Struct:
			for f := range u.Fields() {
				walk(f.Type())
			}
		case *types.Signature:
			for p := range u.Params().Variables() {
				walk(p.Type())
			}
			for r := range u.Results().Variables() {
				walk(r.Type())
			}
		case *types.Tuple:
			for v := range u.Variables() {
				walk(v.Type())
			}
		case *types.Union:
			for term := range u.Terms() {
				walk(term.Type())
			}
		case *types.TypeParam:
			walk(u.Constraint())
		}
	}
	if pv.pass.Pkg != nil {
		for _, name := range pv.pass.Pkg.Scope().Names() {
			walk(pv.pass.Pkg.Scope().Lookup(name).Type())
		}
	}
	for _, obj := range pv.info.Defs {
		if obj != nil {
			walk(obj.Type())
		}
	}
	for _, obj := range pv.info.Uses {
		if obj != nil {
			walk(obj.Type())
		}
	}
	for _, tv := range pv.info.Types {
		walk(tv.Type)
	}
	return names
}

// pkgLinknameNames collects local function or method names mentioned as the
// first argument of any //go:linkname directive (1-arg or 2-arg).
func (pv *pkgVerifier) pkgLinknameNames() map[string]bool {
	names := map[string]bool{}
	for _, file := range pv.pass.Files {
		for _, group := range file.Comments {
			for _, c := range group.List {
				if !strings.HasPrefix(c.Text, "//go:linkname ") && !strings.HasPrefix(c.Text, "//go:linkname\t") {
					continue
				}
				fields := strings.Fields(strings.TrimPrefix(c.Text, "//go:linkname"))
				if len(fields) == 0 {
					continue
				}
				local := fields[0]
				names[local] = true
				if dot := strings.LastIndex(local, "."); dot >= 0 {
					names[local[dot+1:]] = true
				}
			}
		}
	}
	return names
}

// mutatedVars returns every variable assigned, ranged into, inc/dec'd, or
// addressed anywhere inside body (including inside nested function literals).
func (pv *pkgVerifier) mutatedVars(body *ast.BlockStmt) map[*types.Var]bool {
	mut := map[*types.Var]bool{}
	mark := func(e ast.Expr) {
		if id, ok := ast.Unparen(e).(*ast.Ident); ok {
			if v, ok := pv.info.Uses[id].(*types.Var); ok && !v.IsField() {
				mut[v] = true
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				mark(lhs)
			}
		case *ast.IncDecStmt:
			mark(n.X)
		case *ast.RangeStmt:
			mark(n.Key)
			mark(n.Value)
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				mark(n.X)
			}
		}
		return true
	})
	return mut
}

// inspectForwarderBody checks that argsParam is never referenced inside a
// nested FuncLit, never mutated/addressed, and every use of argsParam in
// fn.decl.Body is either builtin len(argsParam) or a spread argsParam... into
// a formatting call or another candidate forwarder.
func (pv *pkgVerifier) inspectForwarderBody(fn *funcInfo, argsParam *types.Var, candidates map[*types.Func]*funcInfo) ([]fwdSite, bool) {
	allowedUses := map[*ast.Ident]bool{}
	var sites []fwdSite
	disqualified := false
	inLit := 0

	var walk func(n ast.Node)
	walk = func(n ast.Node) {
		if n == nil || disqualified {
			return
		}
		if _, isLit := n.(*ast.FuncLit); isLit {
			inLit++
			ast.Inspect(n, func(inner ast.Node) bool {
				if id, ok := inner.(*ast.Ident); ok && pv.info.Uses[id] == argsParam {
					disqualified = true
					return false
				}
				return true
			})
			inLit--
			return
		}
		if call, ok := n.(*ast.CallExpr); ok && inLit == 0 {
			// Check builtin len(argsParam).
			if tv := pv.info.Types[call.Fun]; tv.IsBuiltin() && len(call.Args) == 1 {
				if funID, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && pv.info.Uses[funID] == types.Universe.Lookup("len") {
					if argID, ok := ast.Unparen(call.Args[0]).(*ast.Ident); ok && pv.info.Uses[argID] == argsParam {
						allowedUses[argID] = true
					}
				}
			} else if call.Ellipsis.IsValid() && len(call.Args) > 0 {
				if argID, ok := ast.Unparen(call.Args[len(call.Args)-1]).(*ast.Ident); ok && pv.info.Uses[argID] == argsParam {
					if site, ok := pv.matchForwardSite(call, argsParam, candidates); ok {
						allowedUses[argID] = true
						sites = append(sites, site)
					}
				}
			}
		}
		ast.Inspect(n, func(child ast.Node) bool {
			if child == n {
				return true
			}
			if disqualified {
				return false
			}
			switch child.(type) {
			case *ast.FuncLit, *ast.CallExpr:
				walk(child)
				return false
			}
			return true
		})
	}
	walk(fn.decl.Body)
	if disqualified || len(sites) == 0 {
		return nil, false
	}

	// Every remaining Ident referencing argsParam anywhere in Body must be in allowedUses.
	ast.Inspect(fn.decl.Body, func(n ast.Node) bool {
		if disqualified {
			return false
		}
		if id, ok := n.(*ast.Ident); ok && pv.info.Uses[id] == argsParam && !allowedUses[id] {
			disqualified = true
			return false
		}
		return true
	})
	if disqualified {
		return nil, false
	}
	return sites, true
}

// matchForwardSite checks whether call spreads argsParam into either a direct
// formatting call (fmt.Errorf or trusted entry.formats) or another candidate
// forwarder W2.
func (pv *pkgVerifier) matchForwardSite(call *ast.CallExpr, argsParam *types.Var, candidates map[*types.Func]*funcInfo) (fwdSite, bool) {
	callee := pv.staticCalleeAt(call)
	if callee == nil || pv.methodExpression(call) {
		return fwdSite{}, false
	}
	// Reject calls where argsParam also appears in another argument position.
	for i := 0; i < len(call.Args)-1; i++ {
		if id, ok := ast.Unparen(call.Args[i]).(*ast.Ident); ok && pv.info.Uses[id] == argsParam {
			return fwdSite{}, false
		}
	}
	if errorConstructor(callee) && callee.Name() == "Errorf" && len(call.Args) == 2 {
		return fwdSite{
			call:       call,
			formatExpr: call.Args[0],
			hasFormat:  true,
			wrapErrs:   true,
			shipped:    true,
		}, true
	}
	origin := pv.originOf(callee)
	if entry := pv.entryFor(origin.FullName()); callee.Pkg() != pv.pass.Pkg && entry != nil && len(entry.formats) > 0 {
		sig := callee.Type().(*types.Signature)
		bound, ok := bindArgs(pv.info, call, paramsOf(sig), sig.Variadic())
		if !ok {
			return fwdSite{}, false
		}
		var fmtExpr ast.Expr
		var spreadParam *types.Var
		otherFmt := false
		for _, b := range bound {
			if !slices.ContainsFunc(entry.formats, func(f trustFormula) bool { return f.text == b.param.Name() }) {
				continue
			}
			if isString(b.param.Type()) && types.Identical(b.param.Type(), types.Typ[types.String]) {
				if fmtExpr != nil {
					otherFmt = true
				} else {
					fmtExpr = b.expr
				}
				continue
			}
			if isAnyParam(sig, b.param) && b.spread {
				if id, ok := ast.Unparen(b.expr).(*ast.Ident); ok && pv.info.Uses[id] == argsParam {
					spreadParam = b.param
					continue
				}
			}
			otherFmt = true
		}
		if spreadParam != nil && !otherFmt && !paramHasOtherEffect(entry, spreadParam.Name()) {
			return fwdSite{
				call:       call,
				formatExpr: fmtExpr,
				hasFormat:  fmtExpr != nil,
				wrapErrs:   false,
				shipped:    entry.file != nil && entry.file.shipped,
			}, true
		}
		return fwdSite{}, false
	}
	if candidates[origin] != nil {
		sig := callee.Type().(*types.Signature)
		bound, ok := bindArgs(pv.info, call, paramsOf(sig), sig.Variadic())
		if !ok || len(bound) == 0 {
			return fwdSite{}, false
		}
		last := bound[len(bound)-1]
		if !last.spread {
			return fwdSite{}, false
		}
		if id, ok := ast.Unparen(last.expr).(*ast.Ident); !ok || pv.info.Uses[id] != argsParam {
			return fwdSite{}, false
		}
		return fwdSite{
			call:      call,
			targetFwd: origin,
		}, true
	}
	return fwdSite{}, false
}

// paramHasOtherEffect reports whether paramName is also listed under runs,
// keeps, calls, encodes, or decodes in entry (in which case suppressing args...
// inside W would lose non-formatting effects).
func paramHasOtherEffect(entry *trustEntry, paramName string) bool {
	hasFormula := func(fs []trustFormula) bool {
		return slices.ContainsFunc(fs, func(f trustFormula) bool { return f.text == paramName })
	}
	if hasFormula(entry.runs) || hasFormula(entry.encodes) || hasFormula(entry.decodes) {
		return true
	}
	if slices.ContainsFunc(entry.keeps, func(k trustKeep) bool { return k.name == paramName }) {
		return true
	}
	return slices.ContainsFunc(entry.calls, func(c trustCall) bool { return c.name == paramName })
}

// isForwardedSpreadCall reports whether call inside caller is one of caller's
// qualified forwarding spread calls whose args... is analyzed at caller's call
// sites instead of inside caller.
func (pv *pkgVerifier) isForwardedSpreadCall(caller *types.Func, call *ast.CallExpr) bool {
	if caller == nil || call == nil {
		return false
	}
	fwd := pv.fmtForwarders()[caller.Origin()]
	return fwd != nil && fwd.fwdCalls[call]
}

// forwardedCallOperands extracts the forwarded formatting operands and verbs
// at a static call site to a qualified fmtForwarder W. It returns ok=false when
// call is not a call to a fmtForwarder or when call is itself an internal
// forwarding hop inside caller's fwdCalls.
func (pv *pkgVerifier) forwardedCallOperands(call *ast.CallExpr, caller *types.Func) (fwd *fmtForwarder, operands []ast.Expr, ovs []operandVerbs, wrapErrs, spread, ok bool) {
	callee := pv.staticCalleeAt(call)
	if callee == nil || callee.Pkg() != pv.pass.Pkg {
		return nil, nil, nil, false, false, false
	}
	fwd = pv.fmtForwarders()[callee.Origin()]
	if fwd == nil {
		return nil, nil, nil, false, false, false
	}
	if pv.isForwardedSpreadCall(caller, call) {
		return nil, nil, nil, false, false, false
	}
	sig := callee.Type().(*types.Signature)
	bound, matched := bindArgs(pv.info, call, paramsOf(sig), sig.Variadic())
	if !matched {
		return fwd, call.Args, make([]operandVerbs, len(call.Args)), fwd.wrapErrs, true, true
	}
	var formatExpr ast.Expr
	for _, b := range bound {
		if fwd.formatParam != nil && b.param == fwd.formatParam {
			formatExpr = b.expr
		}
		if b.param != fwd.argsParam {
			continue
		}
		if b.spread {
			return fwd, []ast.Expr{b.expr}, make([]operandVerbs, 1), fwd.wrapErrs, true, true
		}
		operands = b.pack
	}
	if !fwd.hasFormat {
		ovs = make([]operandVerbs, len(operands))
		for i := range ovs {
			ovs[i] = operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}
		}
		return fwd, operands, ovs, fwd.wrapErrs, false, true
	}
	if fwd.formatClean && formatExpr != nil {
		return fwd, operands, callOperandVerbs(pv.info, formatExpr, len(operands), fwd.wrapErrs, fwd.allShipped), fwd.wrapErrs, false, true
	}
	return fwd, operands, make([]operandVerbs, len(operands)), fwd.wrapErrs, false, true
}
