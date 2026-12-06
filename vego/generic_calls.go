package vego

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/types/typeutil"
)

// verifiedGenericSource returns the same-package funcInfo or cross-package
// contractFact for a verified (or census-assumed) generic function or method
// origin, or (nil, nil) if origin is not a verified generic declaration.
func (pv *pkgVerifier) verifiedGenericSource(origin *types.Func) (*funcInfo, *contractFact) {
	if origin == nil {
		return nil, nil
	}
	sig := origin.Type().(*types.Signature)
	if sigTypeParams(sig).Len() == 0 {
		return nil, nil
	}
	if checkGenericTypeParams(sig) != "" {
		return nil, nil
	}
	if origin.Pkg() == pv.pass.Pkg {
		own := pv.funcs[origin]
		if own == nil || !own.annotated() {
			return nil, nil
		}
		if own.censusMade && pv.entryFor(origin.FullName()) != nil {
			return nil, nil
		}
		return own, nil
	}
	fact := &contractFact{}
	if !pv.pass.ImportObjectFact(origin, fact) {
		return nil, nil
	}
	if fact.Census && pv.entryFor(origin.FullName()) != nil {
		return nil, nil
	}
	return nil, fact
}

// isVerifiedGeneric reports whether origin is a generic function backed by
// verified annotations (same-package or imported contractFact) rather than a
// trust entry.
func (pv *pkgVerifier) isVerifiedGeneric(origin *types.Func) bool {
	own, fact := pv.verifiedGenericSource(origin)
	return own != nil || fact != nil
}

// instantiatedVerifiedContract builds and caches the instantiated contract of a
// call to a verified generic function (same-package or cross-package), or
// returns nil when made.origin is not a verified generic function.
func (pv *pkgVerifier) instantiatedVerifiedContract(callee *types.Func, made *instance) *funcInfo {
	if cached, done := pv.verifiedInsts[callee]; done {
		return cached
	}
	if pv.verifiedInsts == nil {
		pv.verifiedInsts = map[*types.Func]*funcInfo{}
	}
	own, fact := pv.verifiedGenericSource(made.origin)
	if own == nil && fact == nil {
		pv.verifiedInsts[callee] = nil
		return nil
	}
	var fn *funcInfo
	if own != nil {
		fn = newFuncInfo(callee)
		fn.decl = own.decl
		fn.requires = own.requires
		fn.ensures = own.ensures
		fn.modifies = own.modifies
		fn.measure = own.measure
		fn.exits = own.exits
		fn.exitsClause = own.exitsClause
		fn.callsClauses = own.callsClauses
		fn.vouches = maps.Clone(own.vouches)
		fn.censusMade = own.censusMade
		fn.broken = own.broken
		fn.defects = slices.Clone(own.defects)
		fn.genericTypes = pv.genericTypes(callee)
		pv.readSourceCalls(fn)
		if own.censusMade && pv.census != nil {
			pv.noteAssumedParams(fn)
		}
		if !own.censusMade && pv.entryFor(made.origin.FullName()) != nil {
			fn.defect("it is verified in its own package and also has a trusted contract")
		}
	} else {
		fn = pv.contractFromFact(callee, made.origin.Pkg(), fact)
		fn.genericTypes = pv.genericTypes(callee)
		if fact.Census && pv.census != nil {
			fn.censusMade = true
			pv.noteAssumedParams(fn)
		}
		if !fact.Census && pv.entryFor(made.origin.FullName()) != nil {
			fn.defect("it is verified in its own package and also has a trusted contract")
		}
	}
	pv.verifiedInsts[callee] = fn
	return fn
}

// genericMetaOf returns the per-type-parameter requirements (NoCode, UsesEq,
// UsesMapKey, UsesMultiSize) of a generic function origin, computed via a
// deterministic package-level fixed-point for local declarations and imported
// from contractFact for cross-package declarations (N3, N4).
func (pv *pkgVerifier) genericMetaOf(origin *types.Func) *GenericMeta {
	if origin == nil || !isGeneric(origin) {
		return nil
	}
	if origin.Pkg() != pv.pass.Pkg {
		fact := &contractFact{}
		if pv.pass.ImportObjectFact(origin, fact) {
			return fact.Generic
		}
		return nil
	}
	if pv.genericMetas == nil {
		pv.computeGenericMetas()
	}
	return pv.genericMetas[origin]
}

// computeGenericMetas runs a monotone boolean fixed-point over all generic
// function declarations in pv.pass.Pkg to compute and transitively propagate
// NoCode, UsesEq, UsesMapKey, and UsesMultiSize across generic-to-generic calls.
func (pv *pkgVerifier) computeGenericMetas() {
	pv.genericMetas = map[*types.Func]*GenericMeta{}
	var local []*funcInfo
	for _, fn := range pv.order {
		if fn.decl == nil || fn.decl.Body == nil || !fn.annotated() {
			continue
		}
		sig := fn.obj.Type().(*types.Signature)
		if sigTypeParams(sig).Len() == 0 {
			continue
		}
		local = append(local, fn)
		pv.genericMetas[fn.obj] = pv.scanGenericMetaDirect(fn)
	}
	for changed := true; changed; {
		changed = false
		for _, fn := range local {
			if pv.propagateGenericMetaCalls(fn, pv.genericMetas[fn.obj]) {
				changed = true
			}
		}
	}
}

// scanGenericMetaDirect scans a generic function's signature and body AST for
// direct per-type-parameter uses of ==/!= (UsesEq), map keys (UsesMapKey), and
// multi-field structs/arrays holding a type parameter by value (UsesMultiSize).
func (pv *pkgVerifier) scanGenericMetaDirect(fn *funcInfo) *GenericMeta {
	sig := fn.obj.Type().(*types.Signature)
	tparams := sigTypeParams(sig)
	n := tparams.Len()
	meta := &GenericMeta{
		NoCode:        make([]bool, n),
		UsesEq:        make([]bool, n),
		UsesMapKey:    make([]bool, n),
		UsesMultiSize: make([]bool, n),
	}
	paramIndex := map[*types.TypeParam]int{}
	for i := range n {
		paramIndex[tparams.At(i)] = i
	}
	markEq := func(t types.Type) {
		for tp, i := range paramIndex {
			if typeHoldsParamByValue(t, tp, map[types.Type]bool{}) {
				meta.UsesEq[i] = true
			}
		}
	}
	seenType := map[types.Type]bool{}
	var walkType func(t types.Type)
	walkType = func(t types.Type) {
		if t == nil || seenType[t] {
			return
		}
		seenType[t] = true
		switch u := repType(t).(type) {
		case *types.Pointer:
			walkType(u.Elem())
		case *types.Slice:
			walkType(u.Elem())
		case *types.Map:
			for tp, i := range paramIndex {
				if mentionsSpecificParam(u.Key(), tp, map[types.Type]bool{}) {
					meta.UsesMapKey[i] = true
				}
			}
			walkType(u.Key())
			walkType(u.Elem())
		case *types.Array:
			if u.Len() > 1 {
				for tp, i := range paramIndex {
					if typeHoldsParamByValue(u.Elem(), tp, map[types.Type]bool{}) {
						meta.UsesMultiSize[i] = true
					}
				}
			}
			walkType(u.Elem())
		case *types.Struct:
			if u.NumFields() > 1 {
				for tp, i := range paramIndex {
					if structContainsTypeParamByValue(t, tp) {
						meta.UsesMultiSize[i] = true
					}
				}
			}
			for field := range u.Fields() {
				walkType(field.Type())
			}
		}
	}
	for _, p := range fn.params {
		walkType(p.Type())
	}
	for _, r := range fn.results {
		walkType(r.Type())
	}
	isNilExpr := func(e ast.Expr) bool {
		id, ok := ast.Unparen(e).(*ast.Ident)
		if !ok {
			return false
		}
		_, isNil := pv.info.Uses[id].(*types.Nil)
		return isNil
	}
	ast.Inspect(fn.decl.Body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.BinaryExpr:
			if (node.Op == token.EQL || node.Op == token.NEQ) && !isNilExpr(node.X) && !isNilExpr(node.Y) {
				markEq(pv.info.TypeOf(node.X))
				markEq(pv.info.TypeOf(node.Y))
			}
		case *ast.SwitchStmt:
			if node.Tag != nil {
				markEq(pv.info.TypeOf(node.Tag))
			}
		}
		if e, ok := node.(ast.Expr); ok {
			walkType(pv.info.TypeOf(e))
		}
		if id, ok := node.(*ast.Ident); ok {
			if obj := pv.info.Defs[id]; obj != nil {
				walkType(obj.Type())
			}
			if obj := pv.info.Uses[id]; obj != nil {
				walkType(obj.Type())
			}
		}
		return true
	})
	return meta
}

// propagateGenericMetaCalls propagates GenericMeta flags from generic callees
// (calls, method values, and interface conversions) inside fn.decl.Body into
// meta, returning true if any bit changed.
func (pv *pkgVerifier) propagateGenericMetaCalls(fn *funcInfo, meta *GenericMeta) bool {
	sig := fn.obj.Type().(*types.Signature)
	tparams := sigTypeParams(sig)
	changed := false
	propagateFrom := func(origin *types.Func, targs []types.Type) {
		if origin == nil || len(targs) == 0 {
			return
		}
		var calleeMeta *GenericMeta
		if origin.Pkg() == pv.pass.Pkg {
			calleeMeta = pv.genericMetas[origin]
		} else {
			fact := &contractFact{}
			if pv.pass.ImportObjectFact(origin, fact) {
				calleeMeta = fact.Generic
			}
		}
		if calleeMeta != nil {
			for j, targ := range targs {
				for i := range tparams.Len() {
					tp := tparams.At(i)
					if mentionsSpecificParam(targ, tp, map[types.Type]bool{}) {
						if j < len(calleeMeta.NoCode) && calleeMeta.NoCode[j] && !meta.NoCode[i] {
							meta.NoCode[i], changed = true, true
						}
						if j < len(calleeMeta.UsesMapKey) && calleeMeta.UsesMapKey[j] && !meta.UsesMapKey[i] {
							meta.UsesMapKey[i], changed = true, true
						}
					}
					if typeHoldsParamByValue(targ, tp, map[types.Type]bool{}) {
						if j < len(calleeMeta.UsesEq) && calleeMeta.UsesEq[j] && !meta.UsesEq[i] {
							meta.UsesEq[i], changed = true, true
						}
						if j < len(calleeMeta.UsesMultiSize) && calleeMeta.UsesMultiSize[j] && !meta.UsesMultiSize[i] {
							meta.UsesMultiSize[i], changed = true, true
						}
					}
				}
			}
		} else if pv.entryFor(origin.FullName()) != nil {
			for _, targ := range targs {
				for i := range tparams.Len() {
					if mentionsSpecificParam(targ, tparams.At(i), map[types.Type]bool{}) && !meta.NoCode[i] {
						meta.NoCode[i], changed = true, true
					}
				}
			}
		}
	}
	converted := pv.findConversions().converted
	ast.Inspect(fn.decl.Body, func(node ast.Node) bool {
		if expr, ok := node.(ast.Expr); ok {
			if targets := converted[expr]; len(targets) > 0 {
				if from := pv.info.TypeOf(expr); from != nil && !types.IsInterface(from) {
					for _, want := range targets {
						if isError(want) {
							for sel := range types.NewMethodSet(from).Methods() {
								if impl, ok := sel.Obj().(*types.Func); ok {
									if origin, targs := methodTypeArgs(impl); origin != nil {
										propagateFrom(origin, targs)
									}
								}
							}
							continue
						}
						iface, ok := want.Underlying().(*types.Interface)
						if !ok {
							continue
						}
						for m := range iface.Methods() {
							if sel := types.NewMethodSet(from).Lookup(m.Pkg(), m.Name()); sel != nil {
								if impl, ok := sel.Obj().(*types.Func); ok {
									if origin, targs := methodTypeArgs(impl); origin != nil {
										propagateFrom(origin, targs)
									}
								}
							}
						}
					}
				}
			}
		}
		switch node := node.(type) {
		case *ast.SelectorExpr:
			if selection := pv.info.Selections[node]; selection != nil && (selection.Kind() == types.MethodVal || selection.Kind() == types.MethodExpr) {
				if rawM, ok := selection.Obj().(*types.Func); ok {
					if origin, targs := methodTypeArgs(rawM); origin != nil {
						propagateFrom(origin, targs)
					}
				}
			}
		case *ast.CallExpr:
			var origin *types.Func
			var targs []types.Type
			if sel, ok := ast.Unparen(node.Fun).(*ast.SelectorExpr); ok {
				if selection := pv.info.Selections[sel]; selection != nil && (selection.Kind() == types.MethodVal || selection.Kind() == types.MethodExpr) {
					if rawM, ok := selection.Obj().(*types.Func); ok {
						origin, targs = methodTypeArgs(rawM)
					}
				}
			}
			if origin == nil {
				raw, _ := typeutil.Callee(pv.info, node).(*types.Func)
				if raw == nil {
					return true
				}
				if o, ta := methodTypeArgs(raw); o != nil {
					origin, targs = o, ta
				} else if inst, ok := instanceAt(pv.info, node.Fun); ok {
					origin, targs = pv.originOf(raw), slices.Collect(inst.TypeArgs.Types())
				}
			}
			propagateFrom(origin, targs)
		}
		return true
	})
	return changed
}

// typeHoldsParamByValue reports whether t is tp or contains tp by value through
// struct fields or non-empty arrays.
func typeHoldsParamByValue(t types.Type, tp *types.TypeParam, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	if p, ok := types.Unalias(t).(*types.TypeParam); ok {
		return p == tp
	}
	switch u := repType(t).(type) {
	case *types.Struct:
		for field := range u.Fields() {
			if typeHoldsParamByValue(field.Type(), tp, seen) {
				return true
			}
		}
	case *types.Array:
		return u.Len() > 0 && typeHoldsParamByValue(u.Elem(), tp, seen)
	}
	return false
}

// mentionsSpecificParam reports whether t references the exact type parameter tp
// anywhere (by value, behind pointers, slices, maps, structs, arrays, or funcs).
func mentionsSpecificParam(t types.Type, tp *types.TypeParam, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := types.Unalias(t).(type) {
	case *types.TypeParam:
		return u == tp
	case *types.Named:
		for arg := range u.TypeArgs().Types() {
			if mentionsSpecificParam(arg, tp, seen) {
				return true
			}
		}
		return false
	case *types.Pointer:
		return mentionsSpecificParam(u.Elem(), tp, seen)
	case *types.Slice:
		return mentionsSpecificParam(u.Elem(), tp, seen)
	case *types.Array:
		return mentionsSpecificParam(u.Elem(), tp, seen)
	case *types.Map:
		return mentionsSpecificParam(u.Key(), tp, seen) || mentionsSpecificParam(u.Elem(), tp, seen)
	case *types.Chan:
		return mentionsSpecificParam(u.Elem(), tp, seen)
	case *types.Struct:
		for field := range u.Fields() {
			if mentionsSpecificParam(field.Type(), tp, seen) {
				return true
			}
		}
	case *types.Signature:
		for _, tuple := range []*types.Tuple{u.Params(), u.Results()} {
			for v := range tuple.Variables() {
				if mentionsSpecificParam(v.Type(), tp, seen) {
					return true
				}
			}
		}
	}
	return false
}

// checkVerifiedTypeArgs enforces all type-argument soundness boundaries at a
// verified call site of a verified generic function (Q1, D6, N3/N4).
func (v *fnVerifier) checkVerifiedTypeArgs(at ast.Node, callee *types.Func, made *instance) {
	if problem := v.pkgVerifier.verifiedTypeArgProblem(made); problem != "" {
		v.unsupported(at.Pos(), rGenericTypeArgs, problem)
	}
	// Check concrete type arguments and instantiated parameter/result types
	// against MaxAlloc and declared memory bounds (D6).
	for _, t := range made.targs {
		if !hasTypeParam(t) {
			v.refuseTooLarge(at.Pos(), t)
		}
	}
	sig := callee.Type().(*types.Signature)
	if sig.Recv() != nil && !hasTypeParam(sig.Recv().Type()) {
		v.refuseTooLarge(at.Pos(), sig.Recv().Type())
	}
	for p := range sig.Params().Variables() {
		if !hasTypeParam(p.Type()) {
			v.refuseTooLarge(at.Pos(), p.Type())
		}
	}
	for r := range sig.Results().Variables() {
		if !hasTypeParam(r.Type()) {
			v.refuseTooLarge(at.Pos(), r.Type())
		}
	}
}

// verifiedTypeArgProblem checks every type argument of an instantiation of a
// verified generic function and returns the refusal reason, or "" if sound.
func (pv *pkgVerifier) verifiedTypeArgProblem(made *instance) string {
	params := sigTypeParams(made.origin.Type().(*types.Signature))
	meta := pv.genericMetaOf(made.origin)
	q := types.RelativeTo(pv.pass.Pkg)
	name := made.origin.Name()
	if made.origin.Pkg() != pv.pass.Pkg {
		name = made.origin.FullName()
	}
	for i, t := range made.targs {
		param := params.At(i)
		arg := fmt.Sprintf("%s = %s", param.Obj().Name(), types.TypeString(t, q))
		switch _, modelled := layoutOf(t); {
		case isArray(t):
			return fmt.Sprintf("%s is called with %s, an array type; generic type arguments cannot be array types yet", name, arg)
		case reachesArrayPointer(t, nil):
			return fmt.Sprintf("%s is called with %s, which reaches a pointer to an array; generic type arguments cannot hold pointers to arrays yet", name, arg)
		case !modelled:
			return fmt.Sprintf("%s is called with %s, a type that vego does not model", name, arg)
		case holdsScoped(t) != nil:
			return fmt.Sprintf("%s is called with %s, which holds a scoped type that cannot be passed as a generic type argument", name, arg)
		}
		if _, holds := holdsState(t); holds {
			return fmt.Sprintf("%s is called with %s = %s; a generic function copies and overwrites values of its type arguments, "+
				"and a value that holds a state is never copied or overwritten", name, param.Obj().Name(), holding(t, q))
		}
		if pv.holdsOwnsByValue(t, map[types.Type]bool{}) {
			return fmt.Sprintf("%s is called with %s, which owns memory by value; a generic function copies values of its type arguments, "+
				"so an owning struct cannot be passed by value as a type argument", name, arg)
		}
		if pv.holdsInvariantByValue(t, map[types.Type]bool{}) {
			return fmt.Sprintf("%s is called with %s, which has a type invariant by value; a generic function may construct zero values of %s without checking the invariant", name, arg, param.Obj().Name())
		}
		if pv.holdsPointerStateByValue(t, map[types.Type]bool{}) {
			return fmt.Sprintf("%s is called with %s, a stateful struct by value; a generic function copies and overwrites values of its type arguments", name, arg)
		}
		if holdsHiddenByValue(t, map[types.Type]bool{}) {
			return fmt.Sprintf("%s is called with %s, which has restricted fields by value and cannot be copied as a generic type argument", name, arg)
		}
		if meta != nil {
			if i < len(meta.UsesEq) && meta.UsesEq[i] && !strictlyComparableOrParam(t) {
				return fmt.Sprintf("%s is called with %s, whose values == may compare with a panic; "+
					"only a type in which no interface lies can be passed where %s uses == or !=", name, arg, name)
			}
			if i < len(meta.UsesMapKey) && meta.UsesMapKey[i] && !mapKeyed(types.NewMap(t, types.Typ[types.Int])) {
				return fmt.Sprintf("%s is called with %s, which is not a supported map key type; "+
					"%s uses %s as a map key, where only integers (other than uintptr), strings, and booleans are supported", name, arg, name, param.Obj().Name())
			}
			if i < len(meta.NoCode) && meta.NoCode[i] && holdsConcreteCode(t, map[types.Type]bool{}) {
				return fmt.Sprintf("%s is called with %s, which is or holds %s; %s requires a type argument that holds no code", name, arg, heldCode(t, map[types.Type]bool{}), name)
			}
			if i < len(meta.UsesMultiSize) && meta.UsesMultiSize[i] && holdsArrayValue(t) {
				return fmt.Sprintf("%s is called with %s, which holds an array by value; %s places %s inside a multi-field struct or array whose size cannot be bounded parametrically", name, arg, name, param.Obj().Name())
			}
		}
	}
	return ""
}

// strictlyComparableOrParam reports whether Go == on t can never panic: for
// concrete types it matches strictlyComparable, and for types containing outer
// type parameters every concrete part is strictly comparable and every outer
// type parameter is constrained by comparable.
func strictlyComparableOrParam(t types.Type) bool {
	if tp, ok := types.Unalias(t).(*types.TypeParam); ok {
		if core := methodlessCoreType(tp); core != nil {
			return strictlyComparableOrParam(core)
		}
		iface, ok := tp.Constraint().Underlying().(*types.Interface)
		return ok && iface.IsComparable()
	}
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return false
	case *types.Struct:
		for field := range u.Fields() {
			if !strictlyComparableOrParam(field.Type()) {
				return false
			}
		}
		return true
	case *types.Array:
		return strictlyComparableOrParam(u.Elem())
	case *types.Pointer:
		return true
	}
	return types.Comparable(t)
}

// holdsConcreteCode reports whether t holds a concrete interface, function,
// channel, or unsafe.Pointer value. Unlike holdsCode, an unconstrained type
// parameter alone returns false (its restriction is propagated via NoCode in
// GenericMeta), while a composite type containing both a type parameter and a
// concrete code type (such as struct{ f func(); u U }) returns true.
func holdsConcreteCode(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	if tp, ok := types.Unalias(t).(*types.TypeParam); ok {
		if core := methodlessCoreType(tp); core != nil {
			return holdsConcreteCode(core, seen)
		}
		return false
	}
	if held, replaced := heldAs(t); replaced {
		return holdsConcreteCode(held, seen)
	}
	switch u := t.Underlying().(type) {
	case *types.Interface, *types.Signature, *types.Chan:
		return true
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	case *types.Pointer:
		return holdsConcreteCode(u.Elem(), seen)
	case *types.Slice:
		return holdsConcreteCode(u.Elem(), seen)
	case *types.Array:
		return u.Len() > 0 && holdsConcreteCode(u.Elem(), seen)
	case *types.Map:
		return holdsConcreteCode(u.Key(), seen) || holdsConcreteCode(u.Elem(), seen)
	case *types.Struct:
		for field := range u.Fields() {
			if holdsConcreteCode(field.Type(), seen) {
				return true
			}
		}
	}
	return false
}

// holdsOwnsByValue reports whether t owns memory by value (directly or inside
// struct fields or non-empty arrays), stopping at pointers, slices, and maps.
func (pv *pkgVerifier) holdsOwnsByValue(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := repType(t).(type) {
	case *types.Struct:
		if pv.ownsMemory(t) || len(sourceOwnedFields(t)) > 0 || len(ownedFieldsOf(t)) > 0 || isBufioWriter(types.NewPointer(t)) {
			return true
		}
		for field := range u.Fields() {
			if pv.holdsOwnsByValue(field.Type(), seen) {
				return true
			}
		}
	case *types.Array:
		return u.Len() > 0 && pv.holdsOwnsByValue(u.Elem(), seen)
	}
	return false
}

// holdsInvariantByValue reports whether t is or contains by value a named
// struct type with type invariants (stopping at pointers, slices, and maps).
func (pv *pkgVerifier) holdsInvariantByValue(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	if set, viaPtr := pv.invariantsOf(t); set != nil && !viaPtr {
		return true
	}
	switch u := repType(t).(type) {
	case *types.Struct:
		for field := range u.Fields() {
			if pv.holdsInvariantByValue(field.Type(), seen) {
				return true
			}
		}
	case *types.Array:
		return u.Len() > 0 && pv.holdsInvariantByValue(u.Elem(), seen)
	}
	return false
}

// holdsPointerStateByValue reports whether t is or contains by value a struct
// type whose pointer has declared pointer-keyed states (such as os.File or
// bufio.Writer).
func (pv *pkgVerifier) holdsPointerStateByValue(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := repType(t).(type) {
	case *types.Struct:
		if pv.pointerKeyed(types.NewPointer(t)) {
			return true
		}
		for field := range u.Fields() {
			if pv.holdsPointerStateByValue(field.Type(), seen) {
				return true
			}
		}
	case *types.Array:
		return u.Len() > 0 && pv.holdsPointerStateByValue(u.Elem(), seen)
	}
	return false
}

// holdsHiddenByValue reports whether t is or contains by value a struct with
// hidden or notWrittenBy fields (such as http.Response).
func holdsHiddenByValue(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := repType(t).(type) {
	case *types.Struct:
		for i := range u.NumFields() {
			if hiddenOf(t, i) != nil || notWrittenOf(t, i) != nil {
				return true
			}
			if holdsHiddenByValue(u.Field(i).Type(), seen) {
				return true
			}
		}
	case *types.Array:
		return u.Len() > 0 && holdsHiddenByValue(u.Elem(), seen)
	}
	return false
}
