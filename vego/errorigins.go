package vego

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/types/typeutil"
)

// Pure-AST/CFG reaching-definitions error-origin analysis for callgraph.go (D7).
//
// Unlike origins.go (which reads Z3/vcgen state and treats verified typed
// errors as known), this pass runs without Z3 during buildGraph, tracks only
// local variables inside verified functions, reads raw entry.vouches directly
// from trust files, and preserves concrete non-interface error types converted
// to error so callgraph.go unions concreteMethods(T) (catching MyErr.Bump ->
// Loop while avoiding false cycles through unrelated package types).

var errIfaceType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

// errOriginResult describes what dynamic error values an error-typed
// expression may hold on paths reaching a call site.
type errOriginResult struct {
	known    bool
	concrete []types.Type
	relyKeys []string
}

func errOriginUnknown() errOriginResult { return errOriginResult{known: false} }

func errOriginKnown(relyKeys ...string) errOriginResult {
	return errOriginResult{known: true, relyKeys: relyKeys}
}

func errOriginConcrete(t types.Type) errOriginResult {
	return errOriginResult{known: true, concrete: []types.Type{t}}
}

func errOriginJoin(a, b errOriginResult) errOriginResult {
	if !a.known || !b.known {
		return errOriginUnknown()
	}
	conc := slices.Clone(a.concrete)
	for _, t := range b.concrete {
		if !slices.ContainsFunc(conc, func(x types.Type) bool { return types.Identical(x, t) }) {
			conc = append(conc, t)
		}
	}
	keys := slices.Clone(a.relyKeys)
	for _, k := range b.relyKeys {
		if !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	return errOriginResult{known: true, concrete: conc, relyKeys: keys}
}

func errOriginEqual(a, b errOriginResult) bool {
	if a.known != b.known || len(a.concrete) != len(b.concrete) || len(a.relyKeys) != len(b.relyKeys) {
		return false
	}
	for _, t := range a.concrete {
		if !slices.ContainsFunc(b.concrete, func(x types.Type) bool { return types.Identical(x, t) }) {
			return false
		}
	}
	for _, k := range a.relyKeys {
		if !slices.Contains(b.relyKeys, k) {
			return false
		}
	}
	return true
}

// pkgErrOrigins holds the converged error return origins of verified package
// functions and the per-expression error origins recorded at call arguments.
type pkgErrOrigins struct {
	fnReturns   map[*types.Func][]errOriginResult
	exprOrigins map[ast.Expr]errOriginResult
}

// solveErrOrigins computes converged pure-AST/CFG error return origins for all
// verified same-package functions and snapshots error origins at call arguments.
func (pv *pkgVerifier) solveErrOrigins() *pkgErrOrigins {
	if pv.errOrigins != nil {
		return pv.errOrigins
	}
	pe := &pkgErrOrigins{
		fnReturns:   map[*types.Func][]errOriginResult{},
		exprOrigins: map[ast.Expr]errOriginResult{},
	}
	pv.errOrigins = pe

	var verified []*funcInfo
	unsafeByFn := map[*funcInfo]map[*types.Var]bool{}
	reassignedByFn := map[*funcInfo]map[*types.Var]bool{}
	for _, fn := range pv.order {
		if fn.decl == nil || fn.decl.Body == nil || fn.closure != nil {
			continue
		}
		if !fn.annotated() || pv.entryFor(fn.obj.FullName()) != nil || isGeneric(fn.obj) {
			continue
		}
		verified = append(verified, fn)
		sig := fn.obj.Type().(*types.Signature)
		rets := make([]errOriginResult, sig.Results().Len())
		for i := range sig.Results().Len() {
			if isError(sig.Results().At(i).Type()) {
				rets[i] = errOriginKnown()
			}
		}
		pe.fnReturns[fn.obj] = rets
		unsafeByFn[fn], reassignedByFn[fn] = pv.unsafeErrVars(sig, fn.decl.Body)
	}

	// Converge same-package verified helper error return summaries.
	const maxIter = 10
	for iter := range maxIter {
		changed := false
		for _, fn := range verified {
			sig := fn.obj.Type().(*types.Signature)
			w := &errOriginWalker{
				pv:         pv,
				pe:         pe,
				sig:        sig,
				unsafe:     unsafeByFn[fn],
				reassigned: reassignedByFn[fn],
				returns:    make([]errOriginResult, sig.Results().Len()),
			}
			for i := range sig.Results().Len() {
				if isError(sig.Results().At(i).Type()) {
					w.returns[i] = errOriginKnown()
				}
			}
			w.walkBody(fn.decl.Body)
			prev := pe.fnReturns[fn.obj]
			for i := range w.returns {
				if !isError(sig.Results().At(i).Type()) {
					continue
				}
				joined := errOriginJoin(prev[i], w.returns[i])
				if !errOriginEqual(prev[i], joined) {
					prev[i] = joined
					changed = true
				}
			}
		}
		if !changed {
			break
		}
		if iter == maxIter-1 {
			for _, fn := range verified {
				sig := fn.obj.Type().(*types.Signature)
				for i := range sig.Results().Len() {
					if isError(sig.Results().At(i).Type()) {
						pe.fnReturns[fn.obj][i] = errOriginUnknown()
					}
				}
			}
		}
	}

	// Final snapshot pass with converged return summaries to record call-argument
	// error origins without polluting them with pre-convergence optimistic values.
	for _, fn := range verified {
		sig := fn.obj.Type().(*types.Signature)
		w := &errOriginWalker{
			pv:         pv,
			pe:         pe,
			sig:        sig,
			unsafe:     unsafeByFn[fn],
			reassigned: reassignedByFn[fn],
			returns:    make([]errOriginResult, sig.Results().Len()),
			snapshot:   true,
		}
		w.walkBody(fn.decl.Body)
	}
	return pe
}

// unsafeErrVars identifies variables in body whose error origin cannot be
// tracked flow-sensitively (unsafe: parameters, addressed variables, variables
// assigned inside nested function literals including defers, and any variable
// in a function containing goto) and variables reassigned anywhere in body
// (reassigned: clobbered upon entering nested function literals, S2-3).
func (pv *pkgVerifier) unsafeErrVars(sig *types.Signature, body *ast.BlockStmt) (map[*types.Var]bool, map[*types.Var]bool) {
	unsafe := map[*types.Var]bool{}
	reassigned := map[*types.Var]bool{}
	if sig.Recv() != nil {
		unsafe[sig.Recv()] = true
		reassigned[sig.Recv()] = true
	}
	for p := range sig.Params().Variables() {
		unsafe[p] = true
		reassigned[p] = true
	}
	// Named results can be overwritten by explicit return statements before
	// a deferred literal executes, so nested literals cannot trust their value.
	for r := range sig.Results().Variables() {
		reassigned[r] = true
	}
	hasGoto := false
	litDepth := 0
	markVar := func(dst map[*types.Var]bool, e ast.Expr) {
		if id, ok := ast.Unparen(e).(*ast.Ident); ok {
			if v, ok := pv.info.Uses[id].(*types.Var); ok && !v.IsField() {
				dst[v] = true
			}
		}
	}
	var walk func(n ast.Node)
	walk = func(n ast.Node) {
		if n == nil {
			return
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			litDepth++
			ast.Inspect(n.Body, func(inner ast.Node) bool {
				switch inner := inner.(type) {
				case *ast.AssignStmt:
					for _, lhs := range inner.Lhs {
						markVar(unsafe, lhs)
						markVar(reassigned, lhs)
					}
				case *ast.RangeStmt:
					markVar(unsafe, inner.Key)
					markVar(unsafe, inner.Value)
					markVar(reassigned, inner.Key)
					markVar(reassigned, inner.Value)
				case *ast.UnaryExpr:
					if inner.Op == token.AND {
						markVar(unsafe, inner.X)
						markVar(reassigned, inner.X)
					}
				}
				return true
			})
			litDepth--
			return
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				markVar(reassigned, lhs)
			}
		case *ast.RangeStmt:
			markVar(reassigned, n.Key)
			markVar(reassigned, n.Value)
		case *ast.BranchStmt:
			if n.Tok == token.GOTO {
				hasGoto = true
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				markVar(unsafe, n.X)
				markVar(reassigned, n.X)
			}
		}
		ast.Inspect(n, func(child ast.Node) bool {
			if child == n {
				return true
			}
			if _, isLit := child.(*ast.FuncLit); isLit {
				walk(child)
				return false
			}
			switch child := child.(type) {
			case *ast.AssignStmt:
				for _, lhs := range child.Lhs {
					markVar(reassigned, lhs)
				}
			case *ast.RangeStmt:
				markVar(reassigned, child.Key)
				markVar(reassigned, child.Value)
			case *ast.BranchStmt:
				if child.Tok == token.GOTO {
					hasGoto = true
				}
			case *ast.UnaryExpr:
				if child.Op == token.AND {
					markVar(unsafe, child.X)
					markVar(reassigned, child.X)
				}
			}
			return true
		})
	}
	_ = litDepth
	walk(body)
	if hasGoto {
		ast.Inspect(body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := pv.info.Defs[id].(*types.Var); ok && !v.IsField() {
					unsafe[v] = true
					reassigned[v] = true
				}
				if v, ok := pv.info.Uses[id].(*types.Var); ok && !v.IsField() {
					unsafe[v] = true
					reassigned[v] = true
				}
			}
			return true
		})
	}
	return unsafe, reassigned
}

type errEnv struct {
	vars        map[*types.Var]errOriginResult
	unreachable bool
}

func (e *errEnv) clone() *errEnv {
	out := &errEnv{vars: make(map[*types.Var]errOriginResult, len(e.vars)), unreachable: e.unreachable}
	for k, v := range e.vars {
		out.vars[k] = errOriginResult{
			known:    v.known,
			concrete: slices.Clone(v.concrete),
			relyKeys: slices.Clone(v.relyKeys),
		}
	}
	return out
}

func (e *errEnv) joinFrom(other *errEnv) {
	if other.unreachable {
		return
	}
	if e.unreachable {
		e.vars = other.clone().vars
		e.unreachable = false
		return
	}
	for v, ov := range other.vars {
		if cur, ok := e.vars[v]; ok {
			e.vars[v] = errOriginJoin(cur, ov)
		} else {
			// Missing in e means zero-initialized nil ({known: true}).
			e.vars[v] = errOriginJoin(errOriginKnown(), ov)
		}
	}
	for v, cur := range e.vars {
		if _, ok := other.vars[v]; !ok {
			e.vars[v] = errOriginJoin(cur, errOriginKnown())
		}
	}
}

func (e *errEnv) equal(other *errEnv) bool {
	if e.unreachable != other.unreachable || len(e.vars) != len(other.vars) {
		return false
	}
	for k, v := range e.vars {
		ov, ok := other.vars[k]
		if !ok || !errOriginEqual(v, ov) {
			return false
		}
	}
	return true
}

type errLabelTarget struct {
	label string
	env   *errEnv
}

type errOriginWalker struct {
	pv           *pkgVerifier
	pe           *pkgErrOrigins
	sig          *types.Signature
	unsafe       map[*types.Var]bool
	reassigned   map[*types.Var]bool
	returns      []errOriginResult
	snapshot     bool
	breaks       []errLabelTarget
	continues    []errLabelTarget
	pendingLabel string
}

func (w *errOriginWalker) walkBody(body *ast.BlockStmt) {
	env := &errEnv{vars: map[*types.Var]errOriginResult{}}
	for res := range w.sig.Results().Variables() {
		if isError(res.Type()) && !w.unsafe[res] {
			env.vars[res] = errOriginKnown()
		}
	}
	w.walkStmts(body.List, env)
}

func (w *errOriginWalker) walkStmts(stmts []ast.Stmt, env *errEnv) {
	for _, s := range stmts {
		if env.unreachable {
			return
		}
		w.walkStmt(s, env)
	}
}

// walkStmt updates env flow-sensitively for statement s, handling branches,
// switch fallthrough, loops with fixpoint convergence, and labeled breaks.
func (w *errOriginWalker) walkStmt(s ast.Stmt, env *errEnv) {
	if s == nil || env.unreachable {
		return
	}
	label := w.pendingLabel
	w.pendingLabel = ""
	switch s := s.(type) {
	case *ast.BlockStmt:
		w.walkStmts(s.List, env)
	case *ast.LabeledStmt:
		w.pendingLabel = s.Label.Name
		w.walkStmt(s.Stmt, env)
	case *ast.DeclStmt:
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			return
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			if len(vs.Values) == 1 && len(vs.Names) > 1 {
				vals := w.evalMulti(vs.Values[0], len(vs.Names), env)
				for i, name := range vs.Names {
					w.assignIdent(name, token.DEFINE, vals[i], env)
				}
				continue
			}
			for i, name := range vs.Names {
				res := errOriginKnown()
				if i < len(vs.Values) {
					res = w.evalExpr(vs.Values[i], env)
				}
				w.assignIdent(name, token.DEFINE, res, env)
			}
		}
	case *ast.AssignStmt:
		if len(s.Rhs) == 1 && len(s.Lhs) > 1 {
			vals := w.evalMulti(s.Rhs[0], len(s.Lhs), env)
			for i, lhs := range s.Lhs {
				w.assignExpr(lhs, s.Tok, vals[i], env)
			}
			return
		}
		rhsVals := make([]errOriginResult, len(s.Rhs))
		for i, rhs := range s.Rhs {
			rhsVals[i] = w.evalExpr(rhs, env)
		}
		for i, lhs := range s.Lhs {
			res := errOriginUnknown()
			if i < len(rhsVals) {
				res = rhsVals[i]
			}
			w.assignExpr(lhs, s.Tok, res, env)
		}
	case *ast.ExprStmt:
		w.evalExpr(s.X, env)
	case *ast.DeferStmt:
		w.evalExpr(s.Call, env)
	case *ast.GoStmt:
		w.evalExpr(s.Call, env)
	case *ast.SendStmt:
		w.evalExpr(s.Chan, env)
		w.evalExpr(s.Value, env)
	case *ast.IncDecStmt:
		w.evalExpr(s.X, env)
	case *ast.IfStmt:
		if s.Init != nil {
			w.walkStmt(s.Init, env)
		}
		w.evalExpr(s.Cond, env)
		thenEnv := env.clone()
		w.walkStmt(s.Body, thenEnv)
		elseEnv := env.clone()
		if s.Else != nil {
			w.walkStmt(s.Else, elseEnv)
		}
		*env = *thenEnv
		env.joinFrom(elseEnv)
	case *ast.SwitchStmt:
		if s.Init != nil {
			w.walkStmt(s.Init, env)
		}
		if s.Tag != nil {
			w.evalExpr(s.Tag, env)
		}
		w.walkSwitchBody(s.Body, label, env)
	case *ast.TypeSwitchStmt:
		if s.Init != nil {
			w.walkStmt(s.Init, env)
		}
		var rhs ast.Expr
		switch a := s.Assign.(type) {
		case *ast.ExprStmt:
			rhs = a.X
		case *ast.AssignStmt:
			if len(a.Rhs) > 0 {
				rhs = a.Rhs[0]
			}
		}
		if rhs != nil {
			w.evalExpr(rhs, env)
		}
		w.walkSwitchBody(s.Body, label, env)
	case *ast.SelectStmt:
		brk := &errEnv{vars: map[*types.Var]errOriginResult{}, unreachable: true}
		w.breaks = append(w.breaks, errLabelTarget{label: label, env: brk})
		joined := &errEnv{vars: map[*types.Var]errOriginResult{}, unreachable: true}
		for _, stmt := range s.Body.List {
			cc, ok := stmt.(*ast.CommClause)
			if !ok {
				continue
			}
			cEnv := env.clone()
			if cc.Comm != nil {
				w.walkStmt(cc.Comm, cEnv)
			}
			w.walkStmts(cc.Body, cEnv)
			joined.joinFrom(cEnv)
		}
		w.breaks = w.breaks[:len(w.breaks)-1]
		joined.joinFrom(brk)
		*env = *joined
	case *ast.ForStmt:
		if s.Init != nil {
			w.walkStmt(s.Init, env)
		}
		w.walkLoop(label, s.Cond, s.Post, s.Body, nil, nil, token.ILLEGAL, env)
	case *ast.RangeStmt:
		w.evalExpr(s.X, env)
		w.walkLoop(label, nil, nil, s.Body, s.Key, s.Value, s.Tok, env)
	case *ast.ReturnStmt:
		w.recordReturn(s, env)
		env.unreachable = true
	case *ast.BranchStmt:
		switch s.Tok {
		case token.BREAK:
			lbl := ""
			if s.Label != nil {
				lbl = s.Label.Name
			}
			for i := len(w.breaks) - 1; i >= 0; i-- {
				if lbl == "" || w.breaks[i].label == lbl {
					w.breaks[i].env.joinFrom(env)
					break
				}
			}
			env.unreachable = true
		case token.CONTINUE:
			lbl := ""
			if s.Label != nil {
				lbl = s.Label.Name
			}
			for i := len(w.continues) - 1; i >= 0; i-- {
				if lbl == "" || w.continues[i].label == lbl {
					w.continues[i].env.joinFrom(env)
					break
				}
			}
			env.unreachable = true
		case token.FALLTHROUGH:
			// Handled in walkSwitchBody.
		}
	}
}

// walkSwitchBody walks switch and type-switch cases in order, threading
// fallthrough environments, case-bound variables, and break targets.
func (w *errOriginWalker) walkSwitchBody(body *ast.BlockStmt, label string, env *errEnv) {
	brk := &errEnv{vars: map[*types.Var]errOriginResult{}, unreachable: true}
	w.breaks = append(w.breaks, errLabelTarget{label: label, env: brk})
	joined := &errEnv{vars: map[*types.Var]errOriginResult{}, unreachable: true}
	hasDefault := false
	var fallEnv *errEnv
	for _, stmt := range body.List {
		cc, ok := stmt.(*ast.CaseClause)
		if !ok {
			continue
		}
		if cc.List == nil {
			hasDefault = true
		} else {
			for _, ce := range cc.List {
				w.evalExpr(ce, env)
			}
		}
		cEnv := env.clone()
		if fallEnv != nil {
			cEnv.joinFrom(fallEnv)
			fallEnv = nil
		}
		// If this is a type switch with a bound variable (switch v := x.(type)),
		// mark the case-local variable unknown if error-typed.
		if obj := w.pv.info.Implicits[cc]; obj != nil {
			if v, ok := obj.(*types.Var); ok && isError(v.Type()) && !w.unsafe[v] {
				cEnv.vars[v] = errOriginUnknown()
			}
		}
		w.walkStmts(cc.Body, cEnv)
		fall := false
		if len(cc.Body) > 0 {
			if b, ok := cc.Body[len(cc.Body)-1].(*ast.BranchStmt); ok && b.Tok == token.FALLTHROUGH {
				fall = true
			}
		}
		if fall {
			fallEnv = cEnv
		} else {
			joined.joinFrom(cEnv)
		}
	}
	w.breaks = w.breaks[:len(w.breaks)-1]
	if !hasDefault {
		joined.joinFrom(env)
	}
	joined.joinFrom(brk)
	*env = *joined
}

// walkLoop converges env over a for or range loop with bounded widening,
// propagating continue and break targets cleanly.
func (w *errOriginWalker) walkLoop(label string, cond ast.Expr, post ast.Stmt, body *ast.BlockStmt, rangeKey, rangeVal ast.Expr, rangeTok token.Token, env *errEnv) {
	head := env.clone()
	brk := &errEnv{vars: map[*types.Var]errOriginResult{}, unreachable: true}
	w.breaks = append(w.breaks, errLabelTarget{label: label, env: brk})
	const maxLoop = 6
	for iter := range maxLoop {
		prev := head.clone()
		if cond != nil {
			w.evalExpr(cond, head)
		}
		cont := &errEnv{vars: map[*types.Var]errOriginResult{}, unreachable: true}
		w.continues = append(w.continues, errLabelTarget{label: label, env: cont})
		bodyEnv := head.clone()
		if rangeKey != nil {
			w.assignExpr(rangeKey, rangeTok, errOriginUnknown(), bodyEnv)
		}
		if rangeVal != nil {
			w.assignExpr(rangeVal, rangeTok, errOriginUnknown(), bodyEnv)
		}
		w.walkStmt(body, bodyEnv)
		w.continues = w.continues[:len(w.continues)-1]
		bodyEnv.joinFrom(cont)
		if post != nil && !bodyEnv.unreachable {
			w.walkStmt(post, bodyEnv)
		}
		head.joinFrom(bodyEnv)
		if head.equal(prev) {
			break
		}
		if iter == maxLoop-1 {
			for v, ov := range head.vars {
				if pv, ok := prev.vars[v]; !ok || !errOriginEqual(pv, ov) {
					head.vars[v] = errOriginUnknown()
				}
			}
		}
	}
	w.breaks = w.breaks[:len(w.breaks)-1]
	// On loop exit (cond false or range exhausted), head holds all possible
	// states at the loop header; join with any break states.
	if cond != nil {
		w.evalExpr(cond, head)
	}
	head.joinFrom(brk)
	*env = *head
}

// recordReturn joins error-typed return values from ret into w.returns.
func (w *errOriginWalker) recordReturn(ret *ast.ReturnStmt, env *errEnv) {
	if w.sig == nil {
		for _, expr := range ret.Results {
			w.evalExpr(expr, env)
		}
		return
	}
	resTuple := w.sig.Results()
	if resTuple.Len() == 0 {
		return
	}
	if len(ret.Results) == 0 {
		for i := range resTuple.Len() {
			v := resTuple.At(i)
			if !isError(v.Type()) {
				continue
			}
			var r errOriginResult
			if w.unsafe[v] {
				r = errOriginUnknown()
			} else if cur, ok := env.vars[v]; ok {
				r = cur
			} else {
				r = errOriginKnown()
			}
			w.returns[i] = errOriginJoin(w.returns[i], r)
		}
		return
	}
	if len(ret.Results) == 1 && resTuple.Len() > 1 {
		vals := w.evalMulti(ret.Results[0], resTuple.Len(), env)
		for i := range resTuple.Len() {
			v := resTuple.At(i)
			if isError(v.Type()) {
				r := vals[i]
				if w.unsafe[v] {
					r = errOriginUnknown()
				}
				w.returns[i] = errOriginJoin(w.returns[i], r)
			}
		}
		return
	}
	for i, expr := range ret.Results {
		val := w.evalExpr(expr, env)
		if i < resTuple.Len() && isError(resTuple.At(i).Type()) {
			if w.unsafe[resTuple.At(i)] {
				val = errOriginUnknown()
			}
			w.returns[i] = errOriginJoin(w.returns[i], val)
		}
	}
}

func (w *errOriginWalker) assignIdent(id *ast.Ident, tok token.Token, val errOriginResult, env *errEnv) {
	if id == nil || id.Name == "_" {
		return
	}
	var v *types.Var
	if tok == token.DEFINE {
		v, _ = w.pv.info.Defs[id].(*types.Var)
	}
	if v == nil {
		v, _ = w.pv.info.Uses[id].(*types.Var)
	}
	if v == nil || v.IsField() || v.Parent() == w.pv.pass.Pkg.Scope() || w.unsafe[v] || !isError(v.Type()) {
		return
	}
	env.vars[v] = val
}

func (w *errOriginWalker) assignExpr(lhs ast.Expr, tok token.Token, val errOriginResult, env *errEnv) {
	if lhs == nil {
		return
	}
	lhs = ast.Unparen(lhs)
	if id, ok := lhs.(*ast.Ident); ok {
		w.assignIdent(id, tok, val, env)
		return
	}
	w.evalExpr(lhs, env)
}

func (w *errOriginWalker) evalMulti(e ast.Expr, count int, env *errEnv) []errOriginResult {
	out := make([]errOriginResult, count)
	for i := range out {
		out[i] = errOriginUnknown()
	}
	e = ast.Unparen(e)
	if call, ok := e.(*ast.CallExpr); ok {
		vals := w.evalCall(call, env)
		for i := 0; i < count && i < len(vals); i++ {
			out[i] = vals[i]
		}
		return out
	}
	// Comma-ok type assertion, map lookup, or channel receive: evaluate subexprs,
	// result error origin is unknown.
	w.evalExpr(e, env)
	return out
}

func (w *errOriginWalker) snapshotArg(arg ast.Expr, res errOriginResult) {
	if !w.snapshot {
		return
	}
	if prev, ok := w.pe.exprOrigins[arg]; ok {
		w.pe.exprOrigins[arg] = errOriginJoin(prev, res)
	} else {
		w.pe.exprOrigins[arg] = res
	}
}

// evalExpr computes the error origin of e in env and snapshots error-typed
// call arguments during the final pass.
func (w *errOriginWalker) evalExpr(e ast.Expr, env *errEnv) errOriginResult {
	if e == nil {
		return errOriginUnknown()
	}
	inner := ast.Unparen(e)
	t := w.pv.info.TypeOf(inner)

	// Walk sub-expressions so nested calls have their arguments snapshotted,
	// while computing e's own error origin.
	switch n := inner.(type) {
	case *ast.CallExpr:
		vals := w.evalCall(n, env)
		if len(vals) > 0 {
			return vals[0]
		}
		return errOriginUnknown()
	case *ast.FuncLit:
		// Walk nested literal body with an isolated walker so its returns and
		// breaks never affect the enclosing function. Outer variables reassigned
		// anywhere in the enclosing function (or named results) are clobbered to
		// unknown because the literal may run after a later assignment (S2-3).
		litEnv := env.clone()
		for v := range w.reassigned {
			if isError(v.Type()) && (v.Pos() < n.Pos() || v.Pos() >= n.End()) {
				litEnv.vars[v] = errOriginUnknown()
			}
		}
		if n.Type.Params != nil {
			for _, f := range n.Type.Params.List {
				for _, name := range f.Names {
					if v, ok := w.pv.info.Defs[name].(*types.Var); ok && isError(v.Type()) {
						litEnv.vars[v] = errOriginUnknown()
					}
				}
			}
		}
		if n.Type.Results != nil {
			for _, f := range n.Type.Results.List {
				for _, name := range f.Names {
					if v, ok := w.pv.info.Defs[name].(*types.Var); ok && isError(v.Type()) {
						litEnv.vars[v] = errOriginKnown()
					}
				}
			}
		}
		litSig, _ := w.pv.info.TypeOf(n).(*types.Signature)
		var litRet []errOriginResult
		var litUnsafe, litReassigned map[*types.Var]bool
		if litSig != nil {
			litRet = make([]errOriginResult, litSig.Results().Len())
			litUnsafe, litReassigned = w.pv.unsafeErrVars(litSig, n.Body)
		} else {
			litUnsafe, litReassigned = map[*types.Var]bool{}, map[*types.Var]bool{}
		}
		for v := range w.unsafe {
			if v.Pos() < n.Pos() || v.Pos() >= n.End() {
				litUnsafe[v] = true
			}
		}
		for v := range w.reassigned {
			if v.Pos() < n.Pos() || v.Pos() >= n.End() {
				litReassigned[v] = true
			}
		}
		child := &errOriginWalker{
			pv:         w.pv,
			pe:         w.pe,
			sig:        litSig,
			unsafe:     litUnsafe,
			reassigned: litReassigned,
			returns:    litRet,
			snapshot:   w.snapshot,
		}
		child.walkStmts(n.Body.List, litEnv)
		return errOriginUnknown()
	case *ast.CompositeLit:
		for _, elt := range n.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				w.evalExpr(kv.Key, env)
				w.evalExpr(kv.Value, env)
			} else {
				w.evalExpr(elt, env)
			}
		}
	case *ast.UnaryExpr:
		w.evalExpr(n.X, env)
	case *ast.BinaryExpr:
		w.evalExpr(n.X, env)
		w.evalExpr(n.Y, env)
	case *ast.StarExpr:
		w.evalExpr(n.X, env)
	case *ast.IndexExpr:
		w.evalExpr(n.X, env)
		w.evalExpr(n.Index, env)
	case *ast.IndexListExpr:
		w.evalExpr(n.X, env)
		for _, idx := range n.Indices {
			w.evalExpr(idx, env)
		}
	case *ast.SliceExpr:
		w.evalExpr(n.X, env)
		w.evalExpr(n.Low, env)
		w.evalExpr(n.High, env)
		w.evalExpr(n.Max, env)
	case *ast.TypeAssertExpr:
		w.evalExpr(n.X, env)
	case *ast.SelectorExpr:
		if v := w.pv.namedVariable(n); v != nil && isError(v.Type()) {
			if r, ok := w.pv.homemadeValue(v); ok {
				return errOriginKnown(r.keys...)
			}
			return errOriginUnknown()
		}
		w.evalExpr(n.X, env)
	case *ast.Ident:
		if w.pv.info.Types[n].IsNil() {
			return errOriginKnown()
		}
		if v, ok := w.pv.info.Uses[n].(*types.Var); ok && !v.IsField() {
			if isError(v.Type()) {
				if v.Parent() == w.pv.pass.Pkg.Scope() {
					if r, ok := w.pv.homemadeValue(v); ok {
						return errOriginKnown(r.keys...)
					}
					return errOriginUnknown()
				}
				if w.unsafe[v] {
					return errOriginUnknown()
				}
				if cur, ok := env.vars[v]; ok {
					return cur
				}
				return errOriginKnown()
			}
		}
	}

	if w.pv.info.Types[inner].IsNil() {
		return errOriginKnown()
	}
	// Non-interface concrete type (e.g. MyErr{} or &MyErr{} converted to error):
	// preserve the concrete type so callgraph.go unions concreteMethods(T).
	if t != nil && !types.IsInterface(t) {
		if types.Implements(t, errIfaceType) {
			return errOriginConcrete(t)
		}
	}
	return errOriginUnknown()
}

// evalCall evaluates call operands, snapshots error-typed arguments, and
// returns per-result error origins.
func (w *errOriginWalker) evalCall(call *ast.CallExpr, env *errEnv) []errOriginResult {
	tv := w.pv.info.Types[call.Fun]
	if tv.IsType() {
		if len(call.Args) == 1 {
			res := w.evalExpr(call.Args[0], env)
			if isError(w.pv.info.TypeOf(call.Args[0])) {
				w.snapshotArg(call.Args[0], res)
			}
			if tv.Type != nil && !types.IsInterface(tv.Type) && types.Implements(tv.Type, errIfaceType) {
				return []errOriginResult{errOriginConcrete(tv.Type)}
			}
			return []errOriginResult{res}
		}
		return []errOriginResult{errOriginUnknown()}
	}
	if tv.IsBuiltin() {
		for _, arg := range call.Args {
			res := w.evalExpr(arg, env)
			if isError(w.pv.info.TypeOf(arg)) {
				w.snapshotArg(arg, res)
			}
		}
		return []errOriginResult{errOriginUnknown()}
	}

	// Evaluate receiver / callee expression and arguments.
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && w.pv.info.Selections[sel] != nil {
		rRes := w.evalExpr(sel.X, env)
		if isError(w.pv.info.TypeOf(sel.X)) {
			w.snapshotArg(sel.X, rRes)
		}
	} else {
		w.evalExpr(call.Fun, env)
	}

	argVals := make([]errOriginResult, len(call.Args))
	for i, arg := range call.Args {
		argVals[i] = w.evalExpr(arg, env)
		if isError(w.pv.info.TypeOf(arg)) {
			w.snapshotArg(arg, argVals[i])
		}
	}

	callee := typeutil.StaticCallee(w.pv.info, call)
	if callee == nil {
		// Indirect call (interface method or function value): unknown error origin
		// even if the interface/function type carries a source Vouches clause.
		return nil
	}
	origin := w.pv.originOf(callee)
	sig := callee.Type().(*types.Signature)
	out := make([]errOriginResult, sig.Results().Len())
	for i := range out {
		out[i] = errOriginUnknown()
	}

	// errors.New returns a fresh stdlib error with no package code.
	if errorConstructor(callee) && callee.Name() == "New" {
		if len(out) > 0 {
			out[0] = errOriginKnown()
		}
		return out
	}
	// fmt.Errorf wraps any %w operand (any error-typed or interface-typed arg).
	if errorConstructor(callee) && callee.Name() == "Errorf" {
		if call.Ellipsis.IsValid() {
			return out
		}
		if len(call.Args) == 1 {
			if tup, ok := w.pv.info.TypeOf(call.Args[0]).(*types.Tuple); ok && tup.Len() > 1 {
				return out
			}
		}
		res := errOriginKnown()
		for i := 1; i < len(call.Args); i++ {
			at := w.pv.info.TypeOf(call.Args[i])
			switch {
			case at == nil:
				res = errOriginUnknown()
			case isError(at):
				res = errOriginJoin(res, argVals[i])
			case types.IsInterface(at):
				res = errOriginUnknown()
			case types.Implements(at, errIfaceType):
				res = errOriginJoin(res, errOriginConcrete(at))
			}
		}
		if len(out) > 0 {
			out[0] = res
		}
		return out
	}
	// Same-package verified helper: read converged return origin summary.
	if origin.Pkg() == w.pv.pass.Pkg {
		if rets, ok := w.pe.fnReturns[origin]; ok {
			for i := 0; i < len(out) && i < len(rets); i++ {
				out[i] = rets[i]
			}
			return out
		}
	}
	// Trusted function (same-package or another package): read raw entry.vouches (no Z3).
	if entry := w.pv.entryFor(origin.FullName()); entry != nil && len(entry.vouches) > 0 {
		origSig := origin.Type().(*types.Signature)
		for i := range sig.Results().Len() {
			if i < origSig.Results().Len() && isError(sig.Results().At(i).Type()) {
				v := origSig.Results().At(i)
				if slices.ContainsFunc(entry.vouches, func(f trustFormula) bool {
					return f.text == v.Name() || (origSig.Results().Len() == 1 && f.text == "result") || f.text == fmt.Sprintf("result%d", i+1)
				}) {
					out[i] = errOriginKnown()
				}
			}
		}
	}
	return out
}

// errorOriginAtCall returns the pure-AST/CFG error origin of arg at a call
// inside node (D7). For unverified nodes, only direct syntactic nil,
// errors.New, fmt.Errorf with safe args, and homemade sentinels are known.
func (pv *pkgVerifier) errorOriginAtCall(arg ast.Expr, verifiedNode bool) errOriginResult {
	inner := ast.Unparen(arg)
	if !isError(pv.info.TypeOf(inner)) {
		return errOriginUnknown()
	}
	if pv.info.Types[inner].IsNil() {
		return errOriginKnown()
	}
	if verifiedNode {
		pe := pv.solveErrOrigins()
		if res, ok := pe.exprOrigins[arg]; ok {
			return res
		}
		if res, ok := pe.exprOrigins[inner]; ok {
			return res
		}
	}
	switch e := inner.(type) {
	case *ast.CallExpr:
		callee := typeutil.StaticCallee(pv.info, e)
		if errorConstructor(callee) {
			if callee.Name() == "New" {
				return errOriginKnown()
			}
			if e.Ellipsis.IsValid() {
				return errOriginUnknown()
			}
			// fmt.Errorf: only known if every non-format arg cannot wrap unknown code.
			res := errOriginKnown()
			for i := 1; i < len(e.Args); i++ {
				at := pv.info.TypeOf(e.Args[i])
				switch {
				case at == nil:
					return errOriginUnknown()
				case isError(at):
					res = errOriginJoin(res, pv.errorOriginAtCall(e.Args[i], verifiedNode))
				case types.IsInterface(at):
					return errOriginUnknown()
				case types.Implements(at, errIfaceType):
					res = errOriginJoin(res, errOriginConcrete(at))
				}
			}
			return res
		}
	case *ast.Ident, *ast.SelectorExpr:
		if v := pv.namedVariable(e); v != nil && isError(v.Type()) {
			if r, ok := pv.homemadeValue(v); ok {
				return errOriginKnown(r.keys...)
			}
		}
	}
	return errOriginUnknown()
}
