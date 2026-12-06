package vego

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/spachava753/laas/vego/internal/logic"
	"golang.org/x/tools/go/types/typeutil"
)

// Feature 44: termination across values via a global value-rank measure.
//
// Every callable value v (interface value or function value) has a ghost rank
// rank(v) in N (with rank(nil) = 0). A composite value x in a finite heap H
// has rank_H(x) = max { rank(v) | v callable reachable from x in H } (0 if
// !holdsCode(T)). An indirect call v(a_1, ..., a_k) has call budget
// B(v, a, H) = rank(v) + sum_i rank_H(a_i).
//
// A callable node T (a concrete type's methods unified under one c_T, a named
// function used as a value, or an escaping function literal) is rank-bounded
// when every indirect call reachable from it has a finite demand term
//
//   const_j + sum_U m_{j,U}*c_U + sum_p c_{j,p}*r_p + sum_f d_{j,f}*r_f
//
// with c_{j,p} <= 1 for every parameter p, d_{j,f} <= 1 for every immutable
// field or final captured variable f, and the directed overhead graph
// (edge U -> T whenever m_{j,U} > 0) is acyclic so every node receives a
// finite c_T in N (0 for a true leaf with zero indirect calls, and
// 1 + max_j(const_j + sum_U m_{j,U}*c_U) otherwise).
//
// Exact ReturnRank of a constructed value of node T is:
//   { 0 }                                     if T is a true leaf (empty demand)
//   { c_T + sum_{f in term_j} rank(arg_f) }   over demand terms j of T.
//
// Heap monotonicity (D1): mutable callable containers ([]T, map[K]V, *S with
// non-immutable callable fields, addressed callable vars) are invalidated to
// unbounded on any store or Modifies covering mutable callable memory, and
// every return value of an indirect call is unbounded.


// ptrElem unwraps a Go pointer type (*T) to its element type T, unlike layout.go's
// pointee which boxes non-struct pointers and skips structs holding arrays.
func ptrElem(t types.Type) (types.Type, bool) {
	if t == nil {
		return nil, false
	}
	if p, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
		return p.Elem(), true
	}
	return nil, false
}

const (
	maxRankTerms    = 32
	maxFixpointIter = 24
	maxLoopIter     = 16
)

// --- Section 1: Package-wide immutability & exposure analysis (D4) ---

type pkgImmutability struct {
	allBanned bool
	banReason string

	// exposedTypes holds named types in pv.pass.Pkg reachable from exported
	// declarations (including aliases and unexported embedded fields).
	exposedTypes   map[*types.TypeName]string
	exposedStructs map[string]string // typeKey(untagged(struct)) -> exposure path

	// mutatedWhole marks struct types (by untagged key), mutatedFunc marks
	// defined func types (by *types.TypeName), and mutatedSig marks underlying
	// function signatures (by typeKey) that may be overwritten as a whole.
	mutatedWhole map[string]string
	mutatedFunc  map[*types.TypeName]string
	mutatedSig   map[string]string

	// mutatedField marks individual fields of structs (by untagged key -> field name).
	mutatedField map[string]map[string]string
}

// immutability computes and caches the package-wide Rule 3 immutability and
// exposure analysis (banning unsafe/reflect/foreign code, walking exported
// exposure, scanning in-package mutations, and checking syntax-only files).
func (pv *pkgVerifier) immutability() *pkgImmutability {
	if pv.immut != nil {
		return pv.immut
	}
	im := &pkgImmutability{
		exposedTypes:   map[*types.TypeName]string{},
		exposedStructs: map[string]string{},
		mutatedWhole:   map[string]string{},
		mutatedFunc:    map[*types.TypeName]string{},
		mutatedSig:     map[string]string{},
		mutatedField:   map[string]map[string]string{},
	}
	pv.immut = im

	// Package-level bans: unsafe, reflect, foreign code (asm/C/.syso), unsafe.Pointer.
	for _, imp := range pv.pass.Pkg.Imports() {
		if imp.Path() == "unsafe" || imp.Path() == "reflect" {
			im.allBanned = true
			im.banReason = fmt.Sprintf("package %s imports %q, which can overwrite unexported struct fields", pv.pass.Pkg.Name(), imp.Path())
			return im
		}
	}
	if hasForeignCode(pv.pass) {
		im.allBanned = true
		im.banReason = fmt.Sprintf("package %s contains assembly or C code, which can overwrite unexported struct fields", pv.pass.Pkg.Name())
		return im
	}
	for _, tv := range pv.info.Types {
		if tv.Type != nil && types.Identical(tv.Type, types.Typ[types.UnsafePointer]) {
			im.allBanned = true
			im.banReason = fmt.Sprintf("package %s uses unsafe.Pointer, which can overwrite unexported struct fields", pv.pass.Pkg.Name())
			return im
		}
	}

	// Parse syntax-only files (same-package _test.go and build-excluded files)
	// up front for package-level bans, keeping parsed ASTs for reachability check.
	var syntaxFiles []*ast.File
	for _, path := range syntaxOnlyFiles(pv.pass) {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			im.allBanned = true
			im.banReason = fmt.Sprintf("file %s in package %s could not be parsed", path, pv.pass.Pkg.Name())
			return im
		}
		if file.Name.Name != pv.pass.Pkg.Name() {
			continue
		}
		for _, spec := range file.Imports {
			if spec.Path.Value == `"unsafe"` || spec.Path.Value == `"C"` || spec.Path.Value == `"reflect"` {
				im.allBanned = true
				im.banReason = fmt.Sprintf("file %s in package %s imports %s", path, pv.pass.Pkg.Name(), spec.Path.Value)
				return im
			}
		}
		hasUnsafeIdent := false
		ast.Inspect(file, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && (sel.Sel.Name == "UnsafePointer" || sel.Sel.Name == "NewAt") {
				hasUnsafeIdent = true
				return false
			}
			return true
		})
		if hasUnsafeIdent {
			im.allBanned = true
			im.banReason = fmt.Sprintf("file %s in package %s references UnsafePointer or NewAt", path, pv.pass.Pkg.Name())
			return im
		}
		syntaxFiles = append(syntaxFiles, file)
	}

	// Step 1: Complete transitive exposure walk from all exported declarations.
	pv.computeExposed(im)

	// Step 2: Complete in-package mutation scan across pass.Files.
	pv.scanMutations(im)

	// Step 3: Check same-package syntax-only files against reachIdents of each
	// unexported non-exposed struct / defined func type.
	if len(syntaxFiles) > 0 {
		pv.scanSyntaxOnlyMutations(im, syntaxFiles)
	}
	return im
}

// markWholeMutated marks struct, array, or defined-function type t (and its
// value-held inline struct/array/func fields) as mutated for the given reason.
func (pv *pkgVerifier) markWholeMutated(im *pkgImmutability, t types.Type, reason string, seen map[string]bool) {
	if t == nil {
		return
	}
	t = types.Unalias(t)
	if seen == nil {
		seen = map[string]bool{}
	}
	key := typeKey(t)
	if seen[key] {
		return
	}
	seen[key] = true
	if named, ok := t.(*types.Named); ok && named.Obj().Pkg() == pv.pass.Pkg {
		if sig, isSig := named.Underlying().(*types.Signature); isSig {
			if _, exists := im.mutatedFunc[named.Obj()]; !exists {
				im.mutatedFunc[named.Obj()] = reason
			}
			sk := typeKey(withoutRecv(sig))
			if _, exists := im.mutatedSig[sk]; !exists {
				im.mutatedSig[sk] = reason
			}
			return
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Signature:
		sk := typeKey(withoutRecv(u))
		if _, exists := im.mutatedSig[sk]; !exists {
			im.mutatedSig[sk] = reason
		}
	case *types.Struct:
		sk := typeKey(untagged(u))
		if _, exists := im.mutatedWhole[sk]; !exists {
			im.mutatedWhole[sk] = reason
		}
		// Overwriting a struct overwrites all value-held inline structs/arrays/funcs inside it.
		for field := range u.Fields() {
			pv.markWholeMutated(im, field.Type(), reason, seen)
		}
	case *types.Array:
		pv.markWholeMutated(im, u.Elem(), reason, seen)
	}
}

func (pv *pkgVerifier) markFieldMutated(im *pkgImmutability, structType types.Type, fieldName, reason string) {
	u, ok := types.Unalias(structType).Underlying().(*types.Struct)
	if !ok {
		return
	}
	sk := typeKey(untagged(u))
	if im.mutatedField[sk] == nil {
		im.mutatedField[sk] = map[string]string{}
	}
	if _, exists := im.mutatedField[sk][fieldName]; !exists {
		im.mutatedField[sk][fieldName] = reason
	}
	// If the field itself is an inline struct/array/defined-func, assigning or addressing
	// it mutates that inline value as a whole too.
	for field := range u.Fields() {
		if field.Name() == fieldName {
			pv.markWholeMutated(im, field.Type(), reason, nil)
			break
		}
	}
}

// computeExposed walks transitively from every exported declaration in pv.pass.Pkg
// to find every unexported type reachable outside the package.
func (pv *pkgVerifier) computeExposed(im *pkgImmutability) {
	visited := map[types.Type]bool{}
	var walk func(t types.Type, via string)
	walk = func(t types.Type, via string) {
		if t == nil {
			return
		}
		t = types.Unalias(t)
		if visited[t] {
			return
		}
		visited[t] = true
		if named, ok := t.(*types.Named); ok {
			if named.Obj().Pkg() == pv.pass.Pkg {
				if _, exists := im.exposedTypes[named.Obj()]; !exists {
					im.exposedTypes[named.Obj()] = via
				}
				if u, isStruct := named.Underlying().(*types.Struct); isStruct {
					sk := typeKey(untagged(u))
					if _, exists := im.exposedStructs[sk]; !exists {
						im.exposedStructs[sk] = via
					}
				}
			}
			for i := range named.TypeArgs().Len() {
				walk(named.TypeArgs().At(i), via)
			}
			// Walk all exported methods declared on named (both value and pointer receivers),
			// including methods on unexported types that became reachable from an exported decl.
			for i := range named.NumMethods() {
				m := named.Method(i)
				if m.Exported() {
					walk(m.Type(), via+"."+m.Name())
				}
			}
			if named.TypeParams() == nil || named.TypeArgs() != nil {
				for _, recv := range []types.Type{named, types.NewPointer(named)} {
					for sel := range types.NewMethodSet(recv).Methods() {
						if m, ok := sel.Obj().(*types.Func); ok && m.Exported() {
							walk(m.Type(), via+"."+m.Name())
						}
					}
				}
			}
			walk(named.Underlying(), via)
			return
		}
		switch u := t.(type) {
		case *types.Pointer:
			walk(u.Elem(), via)
		case *types.Slice:
			walk(u.Elem(), via)
		case *types.Array:
			walk(u.Elem(), via)
		case *types.Map:
			walk(u.Key(), via)
			walk(u.Elem(), via)
		case *types.Chan:
			walk(u.Elem(), via)
		case *types.Signature:
			for v := range u.Params().Variables() {
				walk(v.Type(), via)
			}
			for v := range u.Results().Variables() {
				walk(v.Type(), via)
			}
			if tp := u.TypeParams(); tp != nil {
				for i := range tp.Len() {
					walk(tp.At(i).Constraint(), via)
				}
			}
		case *types.Interface:
			for m := range u.Methods() {
				walk(m.Type(), via+"."+m.Name())
			}
			for i := range u.NumEmbeddeds() {
				walk(u.EmbeddedType(i), via)
			}
		case *types.Struct:
			sk := typeKey(untagged(u))
			if _, exists := im.exposedStructs[sk]; !exists {
				im.exposedStructs[sk] = via
			}
			// Walk ALL fields, both exported and unexported (covers embedded unexported
			// structs like `type Pub struct { s }` and inline fields overwritten by `*p1 = *p2`).
			for field := range u.Fields() {
				walk(field.Type(), via+"."+field.Name())
			}
		case *types.Union:
			for i := range u.Len() {
				walk(u.Term(i).Type(), via)
			}
		case *types.TypeParam:
			walk(u.Constraint(), via)
		}
	}

	scope := pv.pass.Pkg.Scope()
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		if !obj.Exported() {
			continue
		}
		switch obj := obj.(type) {
		case *types.Func:
			walk(obj.Type(), obj.Name())
		case *types.Var:
			walk(obj.Type(), obj.Name())
		case *types.TypeName:
			walk(obj.Type(), obj.Name())
		}
	}
}

// scanMutations inspects every file in pv.pass.Files for any in-package mutation
// of struct fields, whole structs, or defined function types.
func (pv *pkgVerifier) scanMutations(im *pkgImmutability) {
	addressedLocal := map[*types.Var]bool{}
	reassignedLocal := map[*types.Var]bool{}
	namedResults := map[*types.Var]bool{}
	pkgVarAssigned := map[*types.Var]bool{}

	isPkgVar := func(v *types.Var) bool {
		return v != nil && !v.IsField() && v.Pkg() == pv.pass.Pkg && v.Parent() == pv.pass.Pkg.Scope()
	}

	markValueAddr := func(e ast.Expr, reason string) {
		cur := ast.Unparen(e)
		for {
			switch x := cur.(type) {
			case *ast.ParenExpr:
				cur = x.X
			case *ast.Ident:
				if v, ok := pv.info.Uses[x].(*types.Var); ok && !v.IsField() {
					addressedLocal[v] = true
				}
				return
			case *ast.SelectorExpr:
				if s := pv.info.Selections[x]; s != nil && s.Kind() == types.FieldVal {
					if f, ok := s.Obj().(*types.Var); ok {
						recv := s.Recv()
						if elem, isPtr := ptrElem(recv); isPtr {
							recv = elem
						}
						if holder := fieldHolderStruct(recv, s.Index()); holder != nil {
							pv.markFieldMutated(im, holder, f.Name(), reason)
						}
					}
					if s.Indirect() {
						return
					}
					if xt := pv.info.TypeOf(x.X); xt != nil {
						if _, isPtr := ptrElem(xt); isPtr {
							return
						}
					}
					cur = x.X
					continue
				}
				if v, ok := pv.info.Uses[x.Sel].(*types.Var); ok && isPkgVar(v) {
					addressedLocal[v] = true
				}
				return
			case *ast.IndexExpr:
				if xt := pv.info.TypeOf(x.X); xt != nil {
					if _, isArr := xt.Underlying().(*types.Array); isArr {
						cur = x.X
						continue
					}
				}
				return
			default:
				return
			}
		}
	}

	var recordFieldOrTypeTarget func(lhs ast.Expr, tok token.Token, reason string)
	recordFieldOrTypeTarget = func(lhs ast.Expr, tok token.Token, reason string) {
		lhs = ast.Unparen(lhs)
		switch lhs := lhs.(type) {
		case *ast.Ident:
			if lhs.Name == "_" {
				return
			}
			if tok == token.DEFINE && pv.info.Defs[lhs] != nil {
				return
			}
			if v, ok := pv.info.Uses[lhs].(*types.Var); ok && !v.IsField() {
				if isPkgVar(v) {
					pkgVarAssigned[v] = true
					pv.markWholeMutated(im, v.Type(), fmt.Sprintf("package-level variable %s is assigned", v.Name()), nil)
				} else {
					reassignedLocal[v] = true
				}
			}
		case *ast.SelectorExpr:
			if sel := pv.info.Selections[lhs]; sel != nil && sel.Kind() == types.FieldVal {
				if f, ok := sel.Obj().(*types.Var); ok {
					// Determine the concrete struct holding this field.
					recv := sel.Recv()
					if elem, isPtr := ptrElem(recv); isPtr {
						recv = elem
					}
					// Walk embedded path to the immediate struct owning field f.
					holder := fieldHolderStruct(recv, sel.Index())
					if holder != nil {
						pv.markFieldMutated(im, holder, f.Name(), reason)
					}
				}
			} else if v, ok := pv.info.Uses[lhs.Sel].(*types.Var); ok && isPkgVar(v) {
				pkgVarAssigned[v] = true
				pv.markWholeMutated(im, v.Type(), fmt.Sprintf("package-level variable %s is assigned", v.Name()), nil)
			}
		case *ast.StarExpr:
			pv.markWholeMutated(im, pv.info.TypeOf(lhs), reason, nil)
		case *ast.IndexExpr:
			pv.markWholeMutated(im, pv.info.TypeOf(lhs), reason, nil)
			if xt := pv.info.TypeOf(lhs.X); xt != nil {
				if _, isArr := xt.Underlying().(*types.Array); isArr {
					recordFieldOrTypeTarget(lhs.X, token.ASSIGN, reason)
				} else if el, isPtr := ptrElem(xt); isPtr {
					if _, isArr := el.Underlying().(*types.Array); isArr {
						recordFieldOrTypeTarget(lhs.X, token.ASSIGN, reason)
					}
				}
			}
		}
	}

	// Mark mutable reachability for arguments passed to another package or indirect calls.
	var markExternalArg func(t types.Type, reason string, behindMut bool, seen map[types.Type]bool)
	markExternalArg = func(t types.Type, reason string, behindMut bool, seen map[types.Type]bool) {
		if t == nil {
			return
		}
		t = types.Unalias(t)
		if seen[t] {
			return
		}
		seen[t] = true
		if behindMut {
			if named, ok := t.(*types.Named); ok && named.Obj().Pkg() == pv.pass.Pkg {
				if _, isSig := named.Underlying().(*types.Signature); isSig {
					pv.markWholeMutated(im, t, reason, nil)
				}
			}
		}
		switch u := t.Underlying().(type) {
		case *types.Interface:
			// Boxing into an interface hides unexported non-escaping types from
			// another package (D4.2 covers unsafe/reflect).
			return
		case *types.Pointer:
			pv.markWholeMutated(im, u.Elem(), reason, nil)
			markExternalArg(u.Elem(), reason, true, seen)
		case *types.Slice:
			pv.markWholeMutated(im, u.Elem(), reason, nil)
			markExternalArg(u.Elem(), reason, true, seen)
		case *types.Map:
			pv.markWholeMutated(im, u.Key(), reason, nil)
			pv.markWholeMutated(im, u.Elem(), reason, nil)
			markExternalArg(u.Key(), reason, true, seen)
			markExternalArg(u.Elem(), reason, true, seen)
		case *types.Chan:
			pv.markWholeMutated(im, u.Elem(), reason, nil)
			markExternalArg(u.Elem(), reason, true, seen)
		case *types.Array:
			if behindMut {
				pv.markWholeMutated(im, u.Elem(), reason, nil)
			}
			markExternalArg(u.Elem(), reason, behindMut, seen)
		case *types.Struct:
			if behindMut {
				pv.markWholeMutated(im, t, reason, nil)
			}
			for field := range u.Fields() {
				markExternalArg(field.Type(), reason, behindMut, seen)
			}
		case *types.Signature:
			for v := range u.Params().Variables() {
				markExternalArg(v.Type(), reason, false, seen)
			}
			for v := range u.Results().Variables() {
				markExternalArg(v.Type(), reason, false, seen)
			}
		}
	}

	recordNamedResults := func(ft *ast.FuncType) {
		if ft == nil || ft.Results == nil {
			return
		}
		for _, field := range ft.Results.List {
			for _, name := range field.Names {
				if v, ok := pv.info.Defs[name].(*types.Var); ok {
					namedResults[v] = true
					reassignedLocal[v] = true
				}
			}
		}
	}

	// Track functions that contain any goto statement; any addressed local in
	// such a function is conservatively treated as potentially reassigned.
	funcHasGoto := map[ast.Node]bool{}
	for _, file := range pv.pass.Files {
		var stack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
				return false
			}
			switch n := n.(type) {
			case *ast.FuncDecl, *ast.FuncLit:
				stack = append(stack, n)
			case *ast.BranchStmt:
				if n.Tok == token.GOTO && len(stack) > 0 {
					funcHasGoto[stack[len(stack)-1]] = true
				}
			}
			return true
		})
	}

	for _, file := range pv.pass.Files {
		var fnStack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				if len(fnStack) > 0 {
					fnStack = fnStack[:len(fnStack)-1]
				}
				return false
			}
			switch n := n.(type) {
			case *ast.FuncDecl:
				fnStack = append(fnStack, n)
				recordNamedResults(n.Type)
			case *ast.FuncLit:
				fnStack = append(fnStack, n)
				recordNamedResults(n.Type)
			case *ast.AssignStmt:
				for _, lhs := range n.Lhs {
					recordFieldOrTypeTarget(lhs, n.Tok, fmt.Sprintf("%s is assigned", types.ExprString(lhs)))
				}
			case *ast.IncDecStmt:
				recordFieldOrTypeTarget(n.X, token.ASSIGN, fmt.Sprintf("%s is modified", types.ExprString(n.X)))
			case *ast.RangeStmt:
				if n.Tok == token.ASSIGN || !pv.freshEachIteration(n.Pos()) {
					if n.Key != nil {
						recordFieldOrTypeTarget(n.Key, token.ASSIGN, fmt.Sprintf("%s is assigned by range", types.ExprString(n.Key)))
					}
					if n.Value != nil {
						recordFieldOrTypeTarget(n.Value, token.ASSIGN, fmt.Sprintf("%s is assigned by range", types.ExprString(n.Value)))
					}
				}
			case *ast.UnaryExpr:
				if n.Op == token.AND {
					inner := ast.Unparen(n.X)
					markValueAddr(inner, fmt.Sprintf("the address of %s is taken", types.ExprString(inner)))
				}
			case *ast.SliceExpr:
				inner := ast.Unparen(n.X)
				if xt := pv.info.TypeOf(inner); xt != nil {
					if _, isArr := xt.Underlying().(*types.Array); isArr {
						markValueAddr(inner, fmt.Sprintf("%s is sliced", types.ExprString(inner)))
					}
				}
			case *ast.SelectorExpr:
				if s := pv.info.Selections[n]; s != nil && s.Kind() == types.MethodVal {
					if sig, ok := s.Obj().Type().(*types.Signature); ok && sig.Recv() != nil && isPointerRecv(sig) {
						inner := ast.Unparen(n.X)
						if xt := pv.info.TypeOf(inner); xt != nil {
							if _, isPtr := ptrElem(xt); !isPtr {
								markValueAddr(inner, fmt.Sprintf("pointer method %s is selected on %s", n.Sel.Name, types.ExprString(inner)))
							}
						}
					}
				}
			case *ast.CallExpr:
				tv := pv.info.Types[n.Fun]
				if tv.IsType() {
					// Pointer-to-func type conversion (*func(...))(e) or (*otherFn)(e)
					// can alias and overwrite a defined function value (F6).
					if elem, isPtr := ptrElem(tv.Type); isPtr {
						if _, isSig := elem.Underlying().(*types.Signature); isSig {
							pv.markWholeMutated(im, elem, fmt.Sprintf("pointer conversion to %s", types.TypeString(tv.Type, types.RelativeTo(pv.pass.Pkg))), nil)
						}
					}
					break
				}
				if tv.IsBuiltin() {
					if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok && len(n.Args) > 0 {
						switch id.Name {
						case "copy", "clear", "append":
							argT := pv.info.TypeOf(n.Args[0])
							if isSlice(argT) {
								pv.markWholeMutated(im, elemType(argT), fmt.Sprintf("modified by %s", id.Name), nil)
							} else if isMap(argT) {
								_, valT := mapParts(argT)
								pv.markWholeMutated(im, valT, fmt.Sprintf("modified by %s", id.Name), nil)
							}
						}
					}
					break
				}
				// Check whether the call may enter code outside pv.pass.Pkg.
				callee := typeutil.StaticCallee(pv.info, n)
				samePkg := callee != nil && callee.Origin().Pkg() == pv.pass.Pkg
				if !samePkg {
					sig, _ := pv.info.TypeOf(n.Fun).Underlying().(*types.Signature)
					reason := fmt.Sprintf("passed to %s outside package %s", types.ExprString(n.Fun), pv.pass.Pkg.Name())
					if sig != nil {
						for i, arg := range n.Args {
							var pt types.Type
							if sig.Variadic() && i >= sig.Params().Len()-1 {
								if n.Ellipsis.IsValid() {
									pt = sig.Params().At(sig.Params().Len() - 1).Type()
								} else if lastT := sig.Params().At(sig.Params().Len() - 1).Type(); isSlice(lastT) {
									pt = elemType(lastT)
								} else {
									pt = lastT
								}
							} else if i < sig.Params().Len() {
								pt = sig.Params().At(i).Type()
							}
							if pt != nil {
								markExternalArg(pt, reason, false, map[types.Type]bool{})
							} else if at := pv.info.TypeOf(arg); at != nil {
								markExternalArg(at, reason, false, map[types.Type]bool{})
							}
						}
						if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && callee != nil && callee.Type().(*types.Signature).Recv() != nil {
							if rt := pv.info.TypeOf(sel.X); rt != nil {
								markExternalArg(rt, reason, false, map[types.Type]bool{})
							}
						}
					}
				}
			}
			// Mark addressed vars inside goto-containing functions as reassigned.
			if len(fnStack) > 0 && funcHasGoto[fnStack[len(fnStack)-1]] {
				if id, ok := n.(*ast.Ident); ok {
					if v, ok := pv.info.Defs[id].(*types.Var); ok && !v.IsField() {
						reassignedLocal[v] = true
					}
				}
			}
			return true
		})
	}

	for v := range addressedLocal {
		if reassignedLocal[v] || pkgVarAssigned[v] || namedResults[v] {
			pv.markWholeMutated(im, v.Type(), fmt.Sprintf("addressed variable %s is reassigned", v.Name()), nil)
		}
	}
}

// fieldHolderStruct walks an embedded selection path from base struct type to
// the struct immediately declaring the selected field.
func fieldHolderStruct(base types.Type, index []int) types.Type {
	cur := base
	for i := 0; i < len(index)-1; i++ {
		if elem, isPtr := ptrElem(cur); isPtr {
			cur = elem
		}
		u, ok := cur.Underlying().(*types.Struct)
		if !ok || index[i] >= u.NumFields() {
			return nil
		}
		cur = u.Field(index[i]).Type()
	}
	if elem, isPtr := ptrElem(cur); isPtr {
		cur = elem
	}
	if _, ok := cur.Underlying().(*types.Struct); !ok {
		return nil
	}
	return cur
}

// scanSyntaxOnlyMutations disqualifies any unexported non-exposed struct or
// defined func type in pv.pass.Pkg whose reachable identifiers appear in a
// same-package syntax-only file (such as a same-package _test.go or a file
// excluded by build constraints). It tracks Go's lexical scopes so a local
// variable that shadows a package-level type name (e.g. `dumper := Dumper(&out)`
// in hex_test.go) is not mistaken for a reference to the package-level type.
func (pv *pkgVerifier) scanSyntaxOnlyMutations(im *pkgImmutability, syntaxFiles []*ast.File) {
	// Collect unshadowed package-level identifier references and selector/field
	// names occurring in syntax-only files.
	syntaxPkgIdents := map[string]bool{}
	syntaxSelectors := map[string]bool{}
	for _, file := range syntaxFiles {
		collectSyntaxRefs(file, syntaxPkgIdents, syntaxSelectors)
	}
	if len(syntaxPkgIdents) == 0 && len(syntaxSelectors) == 0 {
		return
	}

	// Collect all unexported non-exposed struct keys and defined func types in pv.pass.Pkg.
	targetStructs := map[string]types.Type{}
	targetFuncs := map[*types.TypeName]bool{}
	scope := pv.pass.Pkg.Scope()
	for _, name := range scope.Names() {
		tn, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || tn.Exported() || tn.IsAlias() {
			continue
		}
		if _, exp := im.exposedTypes[tn]; exp {
			continue
		}
		if u, isStruct := tn.Type().Underlying().(*types.Struct); isStruct {
			sk := typeKey(untagged(u))
			if _, exp := im.exposedStructs[sk]; !exp {
				targetStructs[sk] = tn.Type()
			}
		} else if _, isSig := tn.Type().Underlying().(*types.Signature); isSig {
			targetFuncs[tn] = true
		}
	}
	if len(targetStructs) == 0 && len(targetFuncs) == 0 {
		return
	}

	// typeReaches reports whether type t reaches targetStructKey or targetFunc
	// without crossing an interface (except interface method signatures).
	typeReaches := func(t types.Type, targetSK string, targetFN *types.TypeName) bool {
		seen := map[types.Type]bool{}
		var walk func(types.Type) bool
		walk = func(cur types.Type) bool {
			if cur == nil {
				return false
			}
			cur = types.Unalias(cur)
			if seen[cur] {
				return false
			}
			seen[cur] = true
			if named, ok := cur.(*types.Named); ok {
				if targetFN != nil && named.Obj() == targetFN {
					return true
				}
				for i := range named.TypeArgs().Len() {
					if walk(named.TypeArgs().At(i)) {
						return true
					}
				}
				return walk(named.Underlying())
			}
			switch u := cur.(type) {
			case *types.Struct:
				if targetSK != "" && typeKey(untagged(u)) == targetSK {
					return true
				}
				for field := range u.Fields() {
					if walk(field.Type()) {
						return true
					}
				}
			case *types.Pointer:
				return walk(u.Elem())
			case *types.Slice:
				return walk(u.Elem())
			case *types.Array:
				return walk(u.Elem())
			case *types.Map:
				return walk(u.Key()) || walk(u.Elem())
			case *types.Chan:
				return walk(u.Elem())
			case *types.Signature:
				for v := range u.Params().Variables() {
					if walk(v.Type()) {
						return true
					}
				}
				for v := range u.Results().Variables() {
					if walk(v.Type()) {
						return true
					}
				}
			case *types.Interface:
				for m := range u.Methods() {
					if walk(m.Type()) {
						return true
					}
				}
			}
			return false
		}
		return walk(t)
	}

	// Check whether any identifier reaching (targetSK, targetFN) appears in syntax-only files.
	syntaxReaches := func(targetSK string, targetFN *types.TypeName) string {
		for _, name := range scope.Names() {
			obj := scope.Lookup(name)
			switch obj := obj.(type) {
			case *types.TypeName:
				if typeReaches(obj.Type(), targetSK, targetFN) && syntaxPkgIdents[obj.Name()] {
					return obj.Name()
				}
				if u, ok := obj.Type().Underlying().(*types.Struct); ok {
					for field := range u.Fields() {
						if typeReaches(field.Type(), targetSK, targetFN) && syntaxSelectors[field.Name()] {
							return obj.Name() + "." + field.Name()
						}
					}
				}
				if named, ok := types.Unalias(obj.Type()).(*types.Named); ok {
					for i := range named.NumMethods() {
						m := named.Method(i)
						sig := m.Type().(*types.Signature)
						// Check method params & results (NOT receiver; calling an interface
						// method on an already-boxed value does not hand back *S).
						for v := range sig.Params().Variables() {
							if typeReaches(v.Type(), targetSK, targetFN) && syntaxSelectors[m.Name()] {
								return obj.Name() + "." + m.Name()
							}
						}
						for v := range sig.Results().Variables() {
							if typeReaches(v.Type(), targetSK, targetFN) && syntaxSelectors[m.Name()] {
								return obj.Name() + "." + m.Name()
							}
						}
					}
				}
			case *types.Var:
				if typeReaches(obj.Type(), targetSK, targetFN) && syntaxPkgIdents[obj.Name()] {
					return obj.Name()
				}
			case *types.Func:
				if typeReaches(obj.Type(), targetSK, targetFN) && syntaxPkgIdents[obj.Name()] {
					return obj.Name()
				}
			}
		}
		return ""
	}

	for sk, st := range targetStructs {
		if ident := syntaxReaches(sk, nil); ident != "" {
			pv.markWholeMutated(im, st, fmt.Sprintf("%s is referenced in a test or build-excluded file of package %s", ident, pv.pass.Pkg.Name()), nil)
		}
	}
	for fn := range targetFuncs {
		if ident := syntaxReaches("", fn); ident != "" {
			im.mutatedFunc[fn] = fmt.Sprintf("%s is referenced in a test or build-excluded file of package %s", ident, pv.pass.Pkg.Name())
		}
	}
}

// collectSyntaxRefs walks a syntax-only *ast.File with Go lexical scoping,
// recording unshadowed identifier references in pkgIdents and selector /
// composite-literal key names in selectors.
func collectSyntaxRefs(file *ast.File, pkgIdents, selectors map[string]bool) {
	var scopes []map[string]bool
	shadowed := func(name string) bool {
		for i := len(scopes) - 1; i >= 0; i-- {
			if scopes[i][name] {
				return true
			}
		}
		return false
	}
	push := func() { scopes = append(scopes, map[string]bool{}) }
	pop := func() { scopes = scopes[:len(scopes)-1] }
	bind := func(id *ast.Ident) {
		if id != nil && id.Name != "_" && len(scopes) > 0 {
			scopes[len(scopes)-1][id.Name] = true
		}
	}
	bindFields := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, f := range fl.List {
			for _, name := range f.Names {
				bind(name)
			}
		}
	}

	var walk func(n ast.Node)
	walkFieldTypes := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, f := range fl.List {
			walk(f.Type)
		}
	}
	walk = func(n ast.Node) {
		if n == nil {
			return
		}
		switch n := n.(type) {
		case *ast.File:
			for _, d := range n.Decls {
				walk(d)
			}
		case *ast.FuncDecl:
			push()
			if n.Type.TypeParams != nil {
				walkFieldTypes(n.Type.TypeParams)
				bindFields(n.Type.TypeParams)
			}
			walkFieldTypes(n.Recv)
			walkFieldTypes(n.Type.Params)
			walkFieldTypes(n.Type.Results)
			bindFields(n.Recv)
			bindFields(n.Type.Params)
			bindFields(n.Type.Results)
			walk(n.Body)
			pop()
		case *ast.FuncLit:
			walkFieldTypes(n.Type.Params)
			walkFieldTypes(n.Type.Results)
			push()
			bindFields(n.Type.Params)
			bindFields(n.Type.Results)
			walk(n.Body)
			pop()
		case *ast.BlockStmt:
			push()
			for _, s := range n.List {
				walk(s)
			}
			pop()
		case *ast.IfStmt:
			push()
			walk(n.Init)
			walk(n.Cond)
			walk(n.Body)
			walk(n.Else)
			pop()
		case *ast.ForStmt:
			push()
			walk(n.Init)
			walk(n.Cond)
			walk(n.Post)
			walk(n.Body)
			pop()
		case *ast.RangeStmt:
			push()
			walk(n.X)
			if n.Tok == token.DEFINE {
				if id, ok := n.Key.(*ast.Ident); ok {
					bind(id)
				} else {
					walk(n.Key)
				}
				if id, ok := n.Value.(*ast.Ident); ok {
					bind(id)
				} else {
					walk(n.Value)
				}
			} else {
				walk(n.Key)
				walk(n.Value)
			}
			walk(n.Body)
			pop()
		case *ast.SwitchStmt:
			push()
			walk(n.Init)
			walk(n.Tag)
			if n.Body != nil {
				for _, s := range n.Body.List {
					walk(s)
				}
			}
			pop()
		case *ast.TypeSwitchStmt:
			push()
			walk(n.Init)
			var switchVar *ast.Ident
			if a, ok := n.Assign.(*ast.AssignStmt); ok && a.Tok == token.DEFINE {
				for _, r := range a.Rhs {
					walk(r)
				}
				for _, l := range a.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						switchVar = id
					} else {
						walk(l)
					}
				}
			} else {
				walk(n.Assign)
			}
			if n.Body != nil {
				for _, s := range n.Body.List {
					if cc, ok := s.(*ast.CaseClause); ok {
						// In Go, the type-switch variable is in scope only inside each
						// case body, NOT in the case type list (S3-3).
						for _, e := range cc.List {
							walk(e)
						}
						push()
						bind(switchVar)
						for _, stmt := range cc.Body {
							walk(stmt)
						}
						pop()
					} else {
						walk(s)
					}
				}
			}
			pop()
		case *ast.CaseClause:
			for _, e := range n.List {
				walk(e)
			}
			push()
			for _, s := range n.Body {
				walk(s)
			}
			pop()
		case *ast.SelectStmt:
			if n.Body != nil {
				for _, s := range n.Body.List {
					walk(s)
				}
			}
		case *ast.CommClause:
			push()
			walk(n.Comm)
			for _, s := range n.Body {
				walk(s)
			}
			pop()
		case *ast.AssignStmt:
			for _, r := range n.Rhs {
				walk(r)
			}
			if n.Tok == token.DEFINE {
				for _, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						bind(id)
					} else {
						walk(l)
					}
				}
			} else {
				for _, l := range n.Lhs {
					walk(l)
				}
			}
		case *ast.DeclStmt:
			walk(n.Decl)
		case *ast.GenDecl:
			for _, spec := range n.Specs {
				switch spec := spec.(type) {
				case *ast.ValueSpec:
					walk(spec.Type)
					for _, v := range spec.Values {
						walk(v)
					}
					if len(scopes) > 0 {
						for _, name := range spec.Names {
							bind(name)
						}
					}
				case *ast.TypeSpec:
					if spec.TypeParams != nil {
						push()
						walkFieldTypes(spec.TypeParams)
						bindFields(spec.TypeParams)
						walk(spec.Type)
						pop()
					} else {
						walk(spec.Type)
					}
					if len(scopes) > 0 {
						bind(spec.Name)
					}
				}
			}
		case *ast.SelectorExpr:
			walk(n.X)
			if n.Sel != nil {
				selectors[n.Sel.Name] = true
			}
		case *ast.KeyValueExpr:
			walk(n.Value)
			if id, ok := n.Key.(*ast.Ident); ok {
				selectors[id.Name] = true
				if id.Name != "_" && !shadowed(id.Name) {
					pkgIdents[id.Name] = true
				}
			} else {
				walk(n.Key)
			}
		case *ast.Ident:
			if n.Name != "_" && !shadowed(n.Name) {
				pkgIdents[n.Name] = true
			}
		default:
			ast.Inspect(n, func(child ast.Node) bool {
				if child == n {
					return true
				}
				if child != nil {
					walk(child)
				}
				return false
			})
		}
	}
	walk(file)
}

// immutableStructField reports whether field fieldIdx of struct type t
// (declared in pv.pass.Pkg) satisfies Rule 3 rank-immutability: t is an
// unexported, non-escaping named struct of pv.pass.Pkg, the package has no
// unsafe/reflect/foreign code, and neither t nor field fieldIdx is ever
// overwritten or addressed after construction.
func (pv *pkgVerifier) immutableStructField(t types.Type, fieldIdx int) (bool, string) {
	t = types.Unalias(t)
	if elem, isPtr := ptrElem(t); isPtr {
		t = types.Unalias(elem)
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false, "an anonymous struct type cannot be proved immutable behind a pointer"
	}
	u, isStruct := named.Underlying().(*types.Struct)
	if !isStruct || fieldIdx < 0 || fieldIdx >= u.NumFields() {
		return false, "not a struct field"
	}
	field := u.Field(fieldIdx)
	if named.Obj().Pkg() != pv.pass.Pkg {
		return false, fmt.Sprintf("type %s is declared in another package", named.Obj().Name())
	}
	if named.Obj().Exported() {
		return false, fmt.Sprintf("type %s is exported, so unverified code could overwrite its fields through a pointer; use an unexported wrapper struct", named.Obj().Name())
	}
	if named.TypeParams().Len() > 0 {
		return false, fmt.Sprintf("generic type %s cannot be proved immutable behind a pointer yet", named.Obj().Name())
	}
	im := pv.immutability()
	if im.allBanned {
		return false, im.banReason
	}
	if via, exp := im.exposedTypes[named.Obj()]; exp {
		return false, fmt.Sprintf("unexported type %s escapes the package through %s, so unverified code could overwrite its fields; keep the wrapper type private", named.Obj().Name(), via)
	}
	sk := typeKey(untagged(u))
	if via, exp := im.exposedStructs[sk]; exp {
		return false, fmt.Sprintf("struct layout of %s escapes the package through %s", named.Obj().Name(), via)
	}
	if why, mut := im.mutatedWhole[sk]; mut {
		return false, fmt.Sprintf("struct %s may be overwritten (%s)", named.Obj().Name(), why)
	}
	if why, mut := im.mutatedField[sk][field.Name()]; mut {
		return false, fmt.Sprintf("field %s.%s is not immutable (%s)", named.Obj().Name(), field.Name(), why)
	}
	return true, ""
}

// immutableDefinedFunc reports whether a defined function type F of pv.pass.Pkg
// satisfies Rule 3 rank-immutability (unexported, non-escaping, never overwritten
// through a pointer/slice/map/addressed var).
func (pv *pkgVerifier) immutableDefinedFunc(t types.Type) (bool, string) {
	t = types.Unalias(t)
	if elem, isPtr := ptrElem(t); isPtr {
		t = types.Unalias(elem)
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false, "unnamed function type"
	}
	sig, isSig := named.Underlying().(*types.Signature)
	if !isSig {
		return false, "not a defined function type"
	}
	if named.Obj().Pkg() != pv.pass.Pkg {
		return false, fmt.Sprintf("type %s is declared in another package", named.Obj().Name())
	}
	if named.Obj().Exported() {
		return false, fmt.Sprintf("type %s is exported, so unverified code could overwrite a value of it through a pointer; use an unexported type", named.Obj().Name())
	}
	im := pv.immutability()
	if im.allBanned {
		return false, im.banReason
	}
	if via, exp := im.exposedTypes[named.Obj()]; exp {
		return false, fmt.Sprintf("unexported type %s escapes the package through %s", named.Obj().Name(), via)
	}
	if why, mut := im.mutatedFunc[named.Obj()]; mut {
		return false, fmt.Sprintf("type %s may be overwritten (%s)", named.Obj().Name(), why)
	}
	if why, mut := im.mutatedSig[typeKey(withoutRecv(sig))]; mut {
		return false, fmt.Sprintf("function signature of %s may be overwritten (%s)", named.Obj().Name(), why)
	}
	return true, ""
}

// --- Section 2: Rank algebra (rankNode, rankTerm, rankSet) ---

type rankNodeKind int

const (
	rankNodeType rankNodeKind = iota
	rankNodeFunc
	rankNodeLit
)

// rankNode identifies a callable node in the package's conversion-overhead DAG.
// All methods of a concrete type T (value and pointer receivers alike) share one
// unified rankNodeType so any mutual wrap across methods of T is a cycle.
type rankNode struct {
	kind     rankNodeKind
	typeName *types.TypeName
	typeStr  string
	fn       *types.Func
	lit      *ast.FuncLit
}

func (n rankNode) label(pkg *types.Package) string {
	switch n.kind {
	case rankNodeType:
		if n.typeName != nil {
			if n.typeName.Pkg() == pkg {
				return n.typeName.Name()
			}
			return n.typeName.Pkg().Name() + "." + n.typeName.Name()
		}
		return n.typeStr
	case rankNodeFunc:
		return n.fn.Name()
	case rankNodeLit:
		return "func literal"
	}
	return "?"
}

func rankNodeForType(t types.Type) rankNode {
	t = types.Unalias(t)
	if elem, isPtr := ptrElem(t); isPtr {
		t = types.Unalias(elem)
	}
	if named, ok := t.(*types.Named); ok {
		return rankNode{kind: rankNodeType, typeName: named.Obj()}
	}
	return rankNode{kind: rankNodeType, typeStr: typeKey(t)}
}

type fieldKeyKind int

const (
	fieldKeyRecv    fieldKeyKind = iota // immutable/frozen field of method receiver
	fieldKeyCapture                     // final value-fixed captured local of a literal
	fieldKeyParam                       // field of a parameter (for static helper methods like d.flush())
)

type fieldKey struct {
	kind     fieldKeyKind
	field    string     // struct field name (for fieldKeyRecv and fieldKeyParam)
	capture  *types.Var // captured var (for fieldKeyCapture)
	paramIdx int        // parameter index (for fieldKeyParam)
}

type rankTerm struct {
	unbounded bool
	reason    string
	constPart int
	localC    map[rankNode]int
	params    map[int]int
	fields    map[fieldKey]int
}

func (t rankTerm) clone() rankTerm {
	out := rankTerm{
		unbounded: t.unbounded,
		reason:    t.reason,
		constPart: t.constPart,
	}
	if len(t.localC) > 0 {
		out.localC = maps.Clone(t.localC)
	}
	if len(t.params) > 0 {
		out.params = maps.Clone(t.params)
	}
	if len(t.fields) > 0 {
		out.fields = maps.Clone(t.fields)
	}
	return out
}

func (t rankTerm) equal(o rankTerm) bool {
	if t.unbounded != o.unbounded {
		return false
	}
	if t.unbounded {
		return true
	}
	return t.constPart == o.constPart &&
		maps.Equal(t.localC, o.localC) &&
		maps.Equal(t.params, o.params) &&
		maps.Equal(t.fields, o.fields)
}

// dominatedBy reports whether every coefficient and constPart of t is <= o's
// (so max(t, o) == o).
func (t rankTerm) dominatedBy(o rankTerm) bool {
	if o.unbounded {
		return true
	}
	if t.unbounded || t.constPart > o.constPart {
		return false
	}
	for k, v := range t.localC {
		if v > o.localC[k] {
			return false
		}
	}
	for k, v := range t.params {
		if v > o.params[k] {
			return false
		}
	}
	for k, v := range t.fields {
		if v > o.fields[k] {
			return false
		}
	}
	return true
}

// add sums two linear rankTerms, propagating unboundedness and adding constant,
// local-overhead, parameter, and field coefficients componentwise.
func (t rankTerm) add(o rankTerm) rankTerm {
	if t.unbounded {
		return t
	}
	if o.unbounded {
		return o
	}
	out := rankTerm{constPart: t.constPart + o.constPart}
	if len(t.localC)+len(o.localC) > 0 {
		out.localC = maps.Clone(t.localC)
		if out.localC == nil {
			out.localC = map[rankNode]int{}
		}
		for k, v := range o.localC {
			out.localC[k] += v
		}
	}
	if len(t.params)+len(o.params) > 0 {
		out.params = maps.Clone(t.params)
		if out.params == nil {
			out.params = map[int]int{}
		}
		for k, v := range o.params {
			out.params[k] += v
		}
	}
	if len(t.fields)+len(o.fields) > 0 {
		out.fields = maps.Clone(t.fields)
		if out.fields == nil {
			out.fields = map[fieldKey]int{}
		}
		for k, v := range o.fields {
			out.fields[k] += v
		}
	}
	return out
}

// rankSet is a set of rankTerms representing max over its elements.
// For demands: len == 0 means true leaf (zero indirect calls); len > 0 with
// only {constPart: 0} means at least one indirect call to a 0-rank leaf.
// For value ranks: always non-empty ({0} for 0-rank values).
type rankSet []rankTerm

func zeroRankSet() rankSet { return rankSet{{}} }

func unboundedRankSet(reason string) rankSet {
	return rankSet{{unbounded: true, reason: reason}}
}

func paramRankSet(idx int) rankSet {
	return rankSet{{params: map[int]int{idx: 1}}}
}

func fieldRankSet(fk fieldKey) rankSet {
	return rankSet{{fields: map[fieldKey]int{fk: 1}}}
}

func (s rankSet) isUnbounded() (bool, string) {
	for _, t := range s {
		if t.unbounded {
			return true, t.reason
		}
	}
	return false, ""
}

func (s rankSet) equal(o rankSet) bool {
	if len(s) != len(o) {
		return false
	}
	for _, ts := range s {
		found := false
		for _, to := range o {
			if ts.equal(to) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// rankSetJoin computes the pointwise max of two rankSets, pruning dominated
// terms and widening to unbounded if the term set exceeds maxRankTerms.
func rankSetJoin(a, b rankSet) rankSet {
	if len(a) == 0 {
		return slices.Clone(b)
	}
	if len(b) == 0 {
		return slices.Clone(a)
	}
	if ok, why := a.isUnbounded(); ok {
		return unboundedRankSet(why)
	}
	if ok, why := b.isUnbounded(); ok {
		return unboundedRankSet(why)
	}
	var out rankSet
	addTerm := func(t rankTerm) {
		for _, existing := range out {
			if t.dominatedBy(existing) {
				return
			}
		}
		filtered := out[:0]
		for _, existing := range out {
			if !existing.dominatedBy(t) {
				filtered = append(filtered, existing)
			}
		}
		out = append(filtered, t.clone())
	}
	for _, t := range a {
		addTerm(t)
	}
	for _, t := range b {
		addTerm(t)
	}
	if len(out) > maxRankTerms {
		return unboundedRankSet("rank demand exceeded term bound")
	}
	return out
}

func rankSetAdd(a, b rankSet) rankSet {
	if ok, why := a.isUnbounded(); ok {
		return unboundedRankSet(why)
	}
	if ok, why := b.isUnbounded(); ok {
		return unboundedRankSet(why)
	}
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	var out rankSet
	for _, ta := range a {
		for _, tb := range b {
			out = rankSetJoin(out, rankSet{ta.add(tb)})
			if ok, _ := out.isUnbounded(); ok {
				return out
			}
		}
	}
	return out
}

// rankSetWiden joins prev and next for a loop or static-SCC fixpoint, widening
// to unbounded whenever any constant or coefficient strictly increases across
// iterations (preventing WrapAndRun / loop-amplified wrapping).
func rankSetWiden(prev, next rankSet, reason string) (rankSet, bool) {
	joined := rankSetJoin(prev, next)
	if joined.equal(prev) {
		return prev, false
	}
	if ok, _ := joined.isUnbounded(); ok {
		return joined, true
	}
	if len(prev) == 0 {
		return joined, true
	}
	// Check whether any new term strictly increases a constant, localC, param,
	// or field coefficient over every previous term that shares its support.
	maxConst := 0
	maxLocal := map[rankNode]int{}
	maxParam := map[int]int{}
	maxField := map[fieldKey]int{}
	for _, t := range prev {
		if t.constPart > maxConst {
			maxConst = t.constPart
		}
		for k, v := range t.localC {
			if v > maxLocal[k] {
				maxLocal[k] = v
			}
		}
		for k, v := range t.params {
			if v > maxParam[k] {
				maxParam[k] = v
			}
		}
		for k, v := range t.fields {
			if v > maxField[k] {
				maxField[k] = v
			}
		}
	}
	for _, t := range joined {
		if t.constPart > maxConst {
			return unboundedRankSet(reason), true
		}
		for k, v := range t.localC {
			if prevMax, had := maxLocal[k]; had && v > prevMax {
				return unboundedRankSet(reason), true
			}
		}
		for k, v := range t.params {
			if prevMax, had := maxParam[k]; had && v > prevMax {
				return unboundedRankSet(reason), true
			}
		}
		for k, v := range t.fields {
			if prevMax, had := maxField[k]; had && v > prevMax {
				return unboundedRankSet(reason), true
			}
		}
	}
	return joined, true
}

// --- Section 3: Mutable callable container classification (D1) ---

func (pv *pkgVerifier) isMutableCallableContainer(t types.Type) bool {
	return pv.isMutableCallableContainerSeen(t, map[types.Type]bool{})
}

// isMutableCallableContainerSeen reports whether type t reaches mutable
// memory that can hold a callable value (slices, maps, channels, mutable
// pointer-to-struct fields, or unsafe.Pointer), guarding against type cycles.
func (pv *pkgVerifier) isMutableCallableContainerSeen(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	if held, replaced := heldAs(t); replaced {
		return pv.isMutableCallableContainerSeen(held, seen)
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	case *types.Signature, *types.Interface:
		return false
	case *types.Chan:
		return true
	case *types.Slice:
		return holdsCode(u.Elem(), map[types.Type]bool{})
	case *types.Map:
		return holdsCode(u.Key(), map[types.Type]bool{}) || holdsCode(u.Elem(), map[types.Type]bool{})
	case *types.Array:
		return pv.isMutableCallableContainerSeen(u.Elem(), seen)
	case *types.Struct:
		for field := range u.Fields() {
			if pv.isMutableCallableContainerSeen(field.Type(), seen) {
				return true
			}
		}
		return false
	case *types.Pointer:
		if !holdsCode(u.Elem(), map[types.Type]bool{}) {
			return false
		}
		st, isStruct := u.Elem().Underlying().(*types.Struct)
		if !isStruct {
			return true
		}
		for i := range st.NumFields() {
			ft := st.Field(i).Type()
			if !holdsCode(ft, map[types.Type]bool{}) {
				continue
			}
			if ok, _ := pv.immutableStructField(u.Elem(), i); !ok {
				return true
			}
			if pv.isMutableCallableContainerSeen(ft, seen) {
				return true
			}
		}
		return false
	}
	return false
}

// modifiesMutableCallable reports whether executing a function with contract fn
// may write into mutable callable memory (D1 rule 2).
func (pv *pkgVerifier) modifiesMutableCallable(fn *funcInfo) bool {
	if fn == nil {
		return true
	}
	for _, m := range fn.modifies {
		if m.pkgPath != "" {
			return true
		}
		ct := coveredType(fn, m)
		if ct == nil || isIface(ct) || hasTypeParam(ct) {
			return true
		}
		if pv.isMutableCallableContainer(ct) {
			return true
		}
		if len(m.steps) > 0 && holdsCode(ct, map[types.Type]bool{}) {
			return true
		}
	}
	return false
}

// --- Section 4: Package rank analysis & overhead DAG solver ---

type funcRankSummary struct {
	demand      rankSet
	valRecvOnly bool
	valRecvWhy  string
	returnRanks []rankSet
}

type nodeRankResult struct {
	bounded     bool
	reason      string
	overhead    int // c_T: 0 for true leaf, >= 1 otherwise
	valRecvOnly bool
	valRecvWhy  string
	demand      rankSet
}

type escapingLitEntry struct {
	lit       *ast.FuncLit
	enclosing ast.Node
	assigned  map[*types.Var]bool
	addressed map[*types.Var]bool
}

type pkgRanks struct {
	funcs  map[*types.Func]*funcRankSummary
	lits   map[*ast.FuncLit]*funcRankSummary
	nodes  map[rankNode]*nodeRankResult
	shapes map[rankNode]rankSet // symbolic returnShape during fixpoint
}

// solveRanks computes flow-sensitive rank demands, exact ReturnRanks, and solves
// the package's conversion-overhead DAG once per pkgVerifier.
func (pv *pkgVerifier) solveRanks() *pkgRanks {
	if pv.ranks != nil {
		return pv.ranks
	}
	r := &pkgRanks{
		funcs:  map[*types.Func]*funcRankSummary{},
		lits:   map[*ast.FuncLit]*funcRankSummary{},
		nodes:  map[rankNode]*nodeRankResult{},
		shapes: map[rankNode]rankSet{},
	}
	pv.ranks = r

	// Collect all local functions with bodies, in-place literals, and escaping literals.
	localBodies := map[*types.Func]*ast.FuncDecl{}
	var funcOrder []*types.Func
	for _, fn := range pv.order {
		if fn.decl == nil || fn.decl.Body == nil || fn.closure != nil {
			continue
		}
		localBodies[fn.obj] = fn.decl
		funcOrder = append(funcOrder, fn.obj)
		r.funcs[fn.obj] = &funcRankSummary{}
	}

	// Find all escaping function literals (not solely in-place or recursive closure).
	inPlaceLits := map[*ast.FuncLit]bool{}
	closureLits := map[*ast.FuncLit]*recClosure{}
	for _, rc := range pv.closures {
		if rc.lit != nil {
			closureLits[rc.lit] = rc
		}
	}
	for _, file := range pv.pass.Files {
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			bound, _ := literalUses(pv.info, fd.Body)
			for _, lit := range bound {
				inPlaceLits[lit] = true
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
				inPlaceLits[lit] = true
			}
			for _, arg := range pv.rankHandedArgs(call) {
				if lit, ok := ast.Unparen(arg).(*ast.FuncLit); ok {
					inPlaceLits[lit] = true
				}
			}
			return true
		})
	}

	var escapingLits []escapingLitEntry
	for _, file := range pv.pass.Files {
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Body == nil {
					continue
				}
				assigned, addressed := pv.bodyVarMutations(decl.Type, decl.Body)
				ast.Inspect(decl.Body, func(n ast.Node) bool {
					lit, ok := n.(*ast.FuncLit)
					if !ok || inPlaceLits[lit] || closureLits[lit] != nil {
						return true
					}
					escapingLits = append(escapingLits, escapingLitEntry{
						lit:       lit,
						enclosing: decl.Body,
						assigned:  assigned,
						addressed: addressed,
					})
					r.lits[lit] = &funcRankSummary{}
					return true
				})
			case *ast.GenDecl:
				if decl.Tok != token.VAR {
					continue
				}
				for _, spec := range decl.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for _, val := range vs.Values {
						assigned, addressed := pv.bodyVarMutations(nil, val)
						ast.Inspect(val, func(n ast.Node) bool {
							lit, ok := n.(*ast.FuncLit)
							if !ok || inPlaceLits[lit] || closureLits[lit] != nil {
								return true
							}
							escapingLits = append(escapingLits, escapingLitEntry{
								lit:       lit,
								enclosing: val,
								assigned:  assigned,
								addressed: addressed,
							})
							r.lits[lit] = &funcRankSummary{}
							return true
						})
					}
				}
			}
		}
	}

	// Collect which methods belong to each concrete type's unified rankNode:
	// methods converted to an interface, used as method values, or exported & annotated.
	typeMethods := map[rankNode][]*types.Func{}
	addTypeMethod := func(n rankNode, m *types.Func) {
		if !slices.Contains(typeMethods[n], m) {
			typeMethods[n] = append(typeMethods[n], m)
		}
	}
	for _, obj := range funcOrder {
		sig := obj.Type().(*types.Signature)
		if sig.Recv() == nil {
			continue
		}
		if fn := pv.funcs[obj]; fn != nil && (fn.annotated() || obj.Exported()) {
			addTypeMethod(rankNodeForType(sig.Recv().Type()), obj)
		}
	}
	// Also include any concrete type methods used in interface conversions or method values.
	for expr, targets := range pv.findConversions().converted {
		from := pv.info.TypeOf(expr)
		if from == nil || types.IsInterface(from) {
			continue
		}
		n := rankNodeForType(from)
		for _, want := range targets {
			iface, ok := want.Underlying().(*types.Interface)
			if !ok || iface.NumMethods() == 0 {
				continue
			}
			for m := range iface.Methods() {
				if sel := types.NewMethodSet(from).Lookup(m.Pkg(), m.Name()); sel != nil {
					if impl, ok := sel.Obj().(*types.Func); ok && impl.Pkg() == pv.pass.Pkg {
						addTypeMethod(n, impl.Origin())
					}
				}
			}
		}
	}
	for _, file := range pv.pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if s := pv.info.Selections[sel]; s != nil && s.Kind() == types.MethodVal {
				if m, ok := s.Obj().(*types.Func); ok && m.Pkg() == pv.pass.Pkg {
					addTypeMethod(rankNodeForType(s.Recv()), m.Origin())
				}
			}
			return true
		})
	}

	// Initialize return shapes to leaf ({0}) for all local nodes.
	for node := range typeMethods {
		r.shapes[node] = zeroRankSet()
	}
	for _, obj := range funcOrder {
		if obj.Type().(*types.Signature).Recv() == nil {
			r.shapes[rankNode{kind: rankNodeFunc, fn: obj}] = zeroRankSet()
		}
	}
	for _, le := range escapingLits {
		r.shapes[rankNode{kind: rankNodeLit, lit: le.lit}] = zeroRankSet()
	}

	// Helper: build symbolic returnShape for a node from its current member demands.
	buildShape := func(node rankNode, members []*funcRankSummary) rankSet {
		var combined rankSet
		for _, s := range members {
			if s == nil {
				continue
			}
			combined = rankSetJoin(combined, s.demand)
		}
		if len(combined) == 0 {
			return zeroRankSet() // true leaf: zero indirect calls
		}
		if ok, why := combined.isUnbounded(); ok {
			return unboundedRankSet(why)
		}
		// Exact ReturnRank shape: { 1*c_node + sum_{f in term_j} 1*f } over demand terms j.
		var shape rankSet
		for _, t := range combined {
			for p, c := range t.params {
				if c > 1 {
					return unboundedRankSet(fmt.Sprintf("parameter %d is duplicated in one indirect call (%d copies)", p, c))
				}
			}
			for fk, c := range t.fields {
				if c > 1 {
					return unboundedRankSet(fmt.Sprintf("%s is duplicated in one indirect call (%d copies)", describeFieldKey(fk), c))
				}
			}
			st := rankTerm{
				localC: map[rankNode]int{node: 1},
			}
			if len(t.fields) > 0 {
				st.fields = map[fieldKey]int{}
				for fk := range t.fields {
					if fk.kind == fieldKeyRecv || fk.kind == fieldKeyCapture {
						st.fields[fk] = 1
					}
				}
			}
			shape = rankSetJoin(shape, rankSet{st})
		}
		return shape
	}

	// Step C: Fixpoint over all bodies and shapes until convergence.
	for iter := 0; iter < maxFixpointIter; iter++ {
		changed := false

		for _, obj := range funcOrder {
			decl := localBodies[obj]
			next := pv.analyzeFuncBody(r, obj, decl.Type, decl.Body, nil, nil, nil)
			prev := r.funcs[obj]
			widenedDemand, dChanged := rankSetWiden(prev.demand, next.demand, fmt.Sprintf("recursive call chain through %s amplifies callable rank", obj.Name()))
			prev.demand = widenedDemand
			if next.valRecvOnly && !prev.valRecvOnly {
				prev.valRecvOnly, prev.valRecvWhy, changed = true, next.valRecvWhy, true
			}
			if dChanged {
				changed = true
			}
			if len(prev.returnRanks) != len(next.returnRanks) {
				prev.returnRanks = make([]rankSet, len(next.returnRanks))
				changed = true
			}
			for i := range next.returnRanks {
				w, rc := rankSetWiden(prev.returnRanks[i], next.returnRanks[i], fmt.Sprintf("recursive return value of %s amplifies callable rank", obj.Name()))
				prev.returnRanks[i] = w
				if rc {
					changed = true
				}
			}
		}

		for _, le := range escapingLits {
			next := pv.analyzeFuncBody(r, nil, le.lit.Type, le.lit.Body, le.enclosing, le.assigned, le.addressed)
			prev := r.lits[le.lit]
			widenedDemand, dChanged := rankSetWiden(prev.demand, next.demand, "recursive call inside function literal amplifies callable rank")
			prev.demand = widenedDemand
			if dChanged {
				changed = true
			}
			if len(prev.returnRanks) != len(next.returnRanks) {
				prev.returnRanks = make([]rankSet, len(next.returnRanks))
				changed = true
			}
			for i := range next.returnRanks {
				w, rc := rankSetWiden(prev.returnRanks[i], next.returnRanks[i], "recursive return value of function literal amplifies callable rank")
				prev.returnRanks[i] = w
				if rc {
					changed = true
				}
			}
		}

		// Update symbolic returnShapes for all nodes.
		for node, methods := range typeMethods {
			var members []*funcRankSummary
			for _, m := range methods {
				members = append(members, r.funcs[m])
			}
			nextShape := buildShape(node, members)
			if !nextShape.equal(r.shapes[node]) {
				r.shapes[node] = nextShape
				changed = true
			}
		}
		for _, obj := range funcOrder {
			if obj.Type().(*types.Signature).Recv() != nil {
				continue
			}
			node := rankNode{kind: rankNodeFunc, fn: obj}
			nextShape := buildShape(node, []*funcRankSummary{r.funcs[obj]})
			if !nextShape.equal(r.shapes[node]) {
				r.shapes[node] = nextShape
				changed = true
			}
		}
		for _, le := range escapingLits {
			node := rankNode{kind: rankNodeLit, lit: le.lit}
			nextShape := buildShape(node, []*funcRankSummary{r.lits[le.lit]})
			if !nextShape.equal(r.shapes[node]) {
				r.shapes[node] = nextShape
				changed = true
			}
		}

		if !changed {
			break
		}
		if iter == maxFixpointIter-1 {
			// Safety bound: any still-changing node becomes unbounded.
			for node := range r.shapes {
				r.shapes[node] = unboundedRankSet("rank analysis did not converge")
			}
		}
	}

	// Step D: Solve the conversion-overhead DAG across all rankNodes.
	pv.solveOverheadDAG(r, typeMethods, funcOrder, escapingLits)
	return r
}

// solveOverheadDAG checks coefficient bounds (<= 1 per param/field), detects
// conversion-overhead cycles via 3-color DFS, and solves topological overheads
// c_T (0 for true leaves, 1 + max inner overhead otherwise) for all rankNodes.
func (pv *pkgVerifier) solveOverheadDAG(r *pkgRanks, typeMethods map[rankNode][]*types.Func, funcOrder []*types.Func, escapingLits []escapingLitEntry) {
	// Gather final demand for every rankNode.
	allNodes := map[rankNode]bool{}
	nodeDemand := map[rankNode]rankSet{}
	nodeValRecv := map[rankNode]string{}

	for node, methods := range typeMethods {
		allNodes[node] = true
		var combined rankSet
		for _, m := range methods {
			if s := r.funcs[m]; s != nil {
				combined = rankSetJoin(combined, s.demand)
				if s.valRecvOnly && nodeValRecv[node] == "" {
					nodeValRecv[node] = s.valRecvWhy
				}
			}
		}
		nodeDemand[node] = combined
	}
	for _, obj := range funcOrder {
		if obj.Type().(*types.Signature).Recv() != nil {
			continue
		}
		node := rankNode{kind: rankNodeFunc, fn: obj}
		allNodes[node] = true
		if s := r.funcs[obj]; s != nil {
			nodeDemand[node] = s.demand
		}
	}
	for _, le := range escapingLits {
		node := rankNode{kind: rankNodeLit, lit: le.lit}
		allNodes[node] = true
		if s := r.lits[le.lit]; s != nil {
			nodeDemand[node] = s.demand
		}
	}

	// Validate coefficient bounds (c_{j,p} <= 1 and d_{j,f} <= 1) and build deps U -> T.
	deps := map[rankNode][]rankNode{}
	bad := map[rankNode]string{}
	for node := range allNodes {
		dem := nodeDemand[node]
		if ok, why := dem.isUnbounded(); ok {
			bad[node] = why
			continue
		}
		for _, t := range dem {
			for p, c := range t.params {
				if c > 1 {
					bad[node] = fmt.Sprintf("parameter #%d is used %d times in one indirect call, which can double the call budget", p, c)
					break
				}
			}
			if bad[node] != "" {
				break
			}
			for fk, c := range t.fields {
				if c > 1 {
					bad[node] = fmt.Sprintf("%s is used %d times in one indirect call, which can double the call budget", describeFieldKey(fk), c)
					break
				}
			}
			if bad[node] != "" {
				break
			}
			for dep, coeff := range t.localC {
				if coeff > 0 && !slices.Contains(deps[node], dep) {
					deps[node] = append(deps[node], dep)
				}
			}
		}
	}

	// Detect cycles and solve topological overheads c_T via DFS with 3-color marking.
	const (
		unvisited = 0
		visiting  = 1
		done      = 2
	)
	state := map[rankNode]int{}
	var stack []rankNode
	var visit func(node rankNode) *nodeRankResult
	visit = func(node rankNode) *nodeRankResult {
		if res, ok := r.nodes[node]; ok {
			return res
		}
		if why, isBad := bad[node]; isBad {
			res := &nodeRankResult{bounded: false, reason: why, demand: nodeDemand[node]}
			r.nodes[node] = res
			return res
		}
		if state[node] == visiting {
			// Cycle found! Build readable cycle path.
			idx := slices.Index(stack, node)
			var names []string
			for _, n := range stack[idx:] {
				names = append(names, n.label(pv.pass.Pkg))
			}
			names = append(names, node.label(pv.pass.Pkg))
			why := fmt.Sprintf("conversion overhead cycle %s", strings.Join(names, " -> "))
			return &nodeRankResult{bounded: false, reason: why, demand: nodeDemand[node]}
		}
		state[node] = visiting
		stack = append(stack, node)

		dem := nodeDemand[node]
		var cycleWhy string
		for _, dep := range deps[node] {
			if dep == node {
				cycleWhy = fmt.Sprintf("conversion overhead cycle %s -> %s", node.label(pv.pass.Pkg), node.label(pv.pass.Pkg))
				break
			}
			depRes := visit(dep)
			if !depRes.bounded {
				if strings.HasPrefix(depRes.reason, "conversion overhead cycle") {
					cycleWhy = depRes.reason
				} else {
					cycleWhy = fmt.Sprintf("depends on %s, which is not rank-bounded (%s)", dep.label(pv.pass.Pkg), depRes.reason)
				}
				break
			}
		}

		stack = stack[:len(stack)-1]
		state[node] = done

		if cycleWhy != "" {
			res := &nodeRankResult{bounded: false, reason: cycleWhy, demand: dem}
			r.nodes[node] = res
			return res
		}

		// Acyclic! Compute c_T:
		//   0 if dem is empty (true leaf — zero indirect calls)
		//   1 + max_j (const_j + sum_U m_{j,U}*c_U) otherwise.
		overhead := 0
		if len(dem) > 0 {
			maxInner := 0
			for _, t := range dem {
				val := t.constPart
				for dep, coeff := range t.localC {
					val += coeff * r.nodes[dep].overhead
				}
				if val > maxInner {
					maxInner = val
				}
			}
			overhead = 1 + maxInner
		}
		valWhy := nodeValRecv[node]
		res := &nodeRankResult{
			bounded:     true,
			overhead:    overhead,
			valRecvOnly: valWhy != "",
			valRecvWhy:  valWhy,
			demand:      dem,
		}
		r.nodes[node] = res
		return res
	}

	// Deterministic traversal order for both allNodes and deps.
	nodeSortKey := func(n rankNode) string {
		switch n.kind {
		case rankNodeType:
			if n.typeName != nil {
				return fmt.Sprintf("0:%012d:%s", n.typeName.Pos(), n.typeName.Name())
			}
			return "0:anon:" + n.typeStr
		case rankNodeFunc:
			return fmt.Sprintf("1:%012d:%s", n.fn.Pos(), n.fn.Name())
		case rankNodeLit:
			return fmt.Sprintf("2:%012d", n.lit.Pos())
		}
		return "9"
	}
	sortedNodes := make([]rankNode, 0, len(allNodes))
	for node := range allNodes {
		sortedNodes = append(sortedNodes, node)
		sort.Slice(deps[node], func(i, j int) bool {
			return nodeSortKey(deps[node][i]) < nodeSortKey(deps[node][j])
		})
	}
	sort.Slice(sortedNodes, func(i, j int) bool {
		return nodeSortKey(sortedNodes[i]) < nodeSortKey(sortedNodes[j])
	})
	for _, node := range sortedNodes {
		visit(node)
	}
}

func describeFieldKey(fk fieldKey) string {
	switch fk.kind {
	case fieldKeyRecv:
		return "field " + fk.field
	case fieldKeyCapture:
		if fk.capture != nil {
			return "captured variable " + fk.capture.Name()
		}
		return "captured variable"
	case fieldKeyParam:
		return fmt.Sprintf("field %s of parameter #%d", fk.field, fk.paramIdx)
	}
	return "field"
}

// --- Section 5: Flow-sensitive body walker ---

type deferredRankCall struct {
	call      *ast.CallExpr
	funRank   rankSet
	argRanks  []rankSet
	argTypes  []types.Type
	inPlace   *ast.FuncLit
	staticFn  *types.Func
	boundArgs []rankSet // for static call
}

type rankEnv struct {
	vars     map[*types.Var]rankSet
	fields   map[*types.Var]map[string]rankSet
	deferred []deferredRankCall
}

func (e *rankEnv) clone() *rankEnv {
	out := &rankEnv{
		vars:     maps.Clone(e.vars),
		fields:   map[*types.Var]map[string]rankSet{},
		deferred: slices.Clone(e.deferred),
	}
	for k, m := range e.fields {
		out.fields[k] = maps.Clone(m)
	}
	return out
}

// joinFrom merges another rankEnv into e at control-flow join points, joining
// variable ranks, per-field struct maps, and deferred call operands.
func (e *rankEnv) joinFrom(o *rankEnv) {
	if o == nil {
		return
	}
	for k, rs := range o.vars {
		if cur, ok := e.vars[k]; ok {
			e.vars[k] = rankSetJoin(cur, rs)
		} else {
			e.vars[k] = slices.Clone(rs)
		}
	}
	for k, cm := range e.fields {
		om, ok := o.fields[k]
		if !ok || om == nil {
			delete(e.fields, k)
			continue
		}
		for fn, cur := range cm {
			if ors, has := om[fn]; has {
				cm[fn] = rankSetJoin(cur, ors)
			} else {
				delete(cm, fn)
			}
		}
	}
	for _, od := range o.deferred {
		merged := false
		for i := range e.deferred {
			if e.deferred[i].call == od.call {
				e.deferred[i].funRank = rankSetJoin(e.deferred[i].funRank, od.funRank)
				for j := range od.argRanks {
					if j < len(e.deferred[i].argRanks) {
						e.deferred[i].argRanks[j] = rankSetJoin(e.deferred[i].argRanks[j], od.argRanks[j])
					} else {
						e.deferred[i].argRanks = append(e.deferred[i].argRanks, slices.Clone(od.argRanks[j]))
					}
				}
				merged = true
				break
			}
		}
		if !merged {
			dc := od
			dc.funRank = slices.Clone(od.funRank)
			dc.argRanks = make([]rankSet, len(od.argRanks))
			for j, ar := range od.argRanks {
				dc.argRanks[j] = slices.Clone(ar)
			}
			e.deferred = append(e.deferred, dc)
		}
	}
}

func (e *rankEnv) equalVars(o *rankEnv) bool {
	if len(e.vars) != len(o.vars) {
		return false
	}
	for k, rs := range e.vars {
		ors, ok := o.vars[k]
		if !ok || !rs.equal(ors) {
			return false
		}
	}
	return true
}

// widenFrom merges a loop back-edge rankEnv o into e using rankSetWiden on
// variables, per-field maps, and deferred calls, reporting whether e changed.
func (e *rankEnv) widenFrom(o *rankEnv, reason string) bool {
	changed := false
	for k, rs := range o.vars {
		if cur, ok := e.vars[k]; ok {
			w, c := rankSetWiden(cur, rs, reason)
			e.vars[k] = w
			if c {
				changed = true
			}
		} else {
			e.vars[k] = slices.Clone(rs)
			changed = true
		}
	}
	// On loop back-edges, widen shared per-field entries and drop any field
	// map or field missing on the back-edge so reads fall back to e.vars[k] (F2).
	for k, cm := range e.fields {
		om, ok := o.fields[k]
		if !ok || om == nil {
			delete(e.fields, k)
			changed = true
			continue
		}
		for fn, cur := range cm {
			if ors, has := om[fn]; has {
				w, c := rankSetWiden(cur, ors, reason)
				cm[fn] = w
				if c {
					changed = true
				}
			} else {
				delete(cm, fn)
				changed = true
			}
		}
	}
	for _, od := range o.deferred {
		merged := false
		for i := range e.deferred {
			if e.deferred[i].call == od.call {
				wf, cf := rankSetWiden(e.deferred[i].funRank, od.funRank, reason)
				e.deferred[i].funRank = wf
				if cf {
					changed = true
				}
				for j := range od.argRanks {
					if j < len(e.deferred[i].argRanks) {
						wa, ca := rankSetWiden(e.deferred[i].argRanks[j], od.argRanks[j], reason)
						e.deferred[i].argRanks[j] = wa
						if ca {
							changed = true
						}
					} else {
						e.deferred[i].argRanks = append(e.deferred[i].argRanks, slices.Clone(od.argRanks[j]))
						changed = true
					}
				}
				merged = true
				break
			}
		}
		if !merged {
			dc := od
			dc.funRank = slices.Clone(od.funRank)
			dc.argRanks = make([]rankSet, len(od.argRanks))
			for j, ar := range od.argRanks {
				dc.argRanks[j] = slices.Clone(ar)
			}
			e.deferred = append(e.deferred, dc)
			changed = true
		}
	}
	return changed
}

// rootValueVar peels parentheses, value-struct field selections (not through a
// pointer or indirect embedded pointer), and fixed-size array indexing to find
// the local (non-field) variable whose storage is modified or addressed in
// place, or nil.
func rootValueVar(info *types.Info, e ast.Expr) *types.Var {
	cur := ast.Unparen(e)
	for {
		switch x := cur.(type) {
		case *ast.ParenExpr:
			cur = x.X
		case *ast.Ident:
			if v, ok := info.Uses[x].(*types.Var); ok && !v.IsField() {
				return v
			}
			return nil
		case *ast.SelectorExpr:
			if s := info.Selections[x]; s != nil && s.Kind() == types.FieldVal {
				if s.Indirect() {
					return nil
				}
				if xt := info.TypeOf(x.X); xt != nil {
					if _, isPtr := ptrElem(xt); isPtr {
						return nil
					}
					cur = x.X
					continue
				}
			}
			return nil
		case *ast.IndexExpr:
			if xt := info.TypeOf(x.X); xt != nil {
				if _, isArr := xt.Underlying().(*types.Array); isArr {
					cur = x.X
					continue
				}
			}
			return nil
		default:
			return nil
		}
	}
}

// bodyVarMutations collects locals reassigned or addressed (directly or via
// value-struct fields, array elements, array slices, or pointer-receiver
// method selections) within root.
func (pv *pkgVerifier) bodyVarMutations(ft *ast.FuncType, root ast.Node) (assigned, addressed map[*types.Var]bool) {
	assigned = map[*types.Var]bool{}
	addressed = map[*types.Var]bool{}
	if ft != nil && ft.Results != nil {
		for _, field := range ft.Results.List {
			for _, name := range field.Names {
				if v, ok := pv.info.Defs[name].(*types.Var); ok {
					assigned[v] = true
				}
			}
		}
	}
	hasGoto := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BranchStmt:
			if n.Tok == token.GOTO {
				hasGoto = true
			}
		case *ast.FuncLit:
			if n.Type.Results != nil {
				for _, field := range n.Type.Results.List {
					for _, name := range field.Names {
						if v, ok := pv.info.Defs[name].(*types.Var); ok {
							assigned[v] = true
						}
					}
				}
			}
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				inner := ast.Unparen(lhs)
				if id, ok := inner.(*ast.Ident); ok && n.Tok == token.DEFINE && pv.info.Defs[id] != nil {
					continue
				}
				if v := rootValueVar(pv.info, inner); v != nil {
					assigned[v] = true
				}
			}
		case *ast.IncDecStmt:
			if v := rootValueVar(pv.info, n.X); v != nil {
				assigned[v] = true
			}
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN || !pv.freshEachIteration(n.Pos()) {
				for _, target := range []ast.Expr{n.Key, n.Value} {
					if target != nil {
						if v := rootValueVar(pv.info, target); v != nil {
							assigned[v] = true
						}
					}
				}
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				if v := rootValueVar(pv.info, n.X); v != nil {
					addressed[v] = true
				}
			}
		case *ast.SliceExpr:
			inner := ast.Unparen(n.X)
			if xt := pv.info.TypeOf(inner); xt != nil {
				if _, isArr := xt.Underlying().(*types.Array); isArr {
					if v := rootValueVar(pv.info, inner); v != nil {
						addressed[v] = true
					}
				}
			}
		case *ast.SelectorExpr:
			if s := pv.info.Selections[n]; s != nil && s.Kind() == types.MethodVal {
				if sig, ok := s.Obj().Type().(*types.Signature); ok && sig.Recv() != nil && isPointerRecv(sig) {
					inner := ast.Unparen(n.X)
					if xt := pv.info.TypeOf(inner); xt != nil {
						if _, isPtr := ptrElem(xt); !isPtr {
							if v := rootValueVar(pv.info, inner); v != nil {
								addressed[v] = true
							}
						}
					}
				}
			}
		}
		return true
	})
	if hasGoto {
		ast.Inspect(root, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := pv.info.Defs[id].(*types.Var); ok && !v.IsField() {
					assigned[v] = true
				}
			}
			return true
		})
	}
	return assigned, addressed
}

type rankWalker struct {
	pv           *pkgVerifier
	r            *pkgRanks
	obj          *types.Func // nil for escaping literal
	recvVar      *types.Var
	recvType     types.Type
	recvIsPtr    bool
	params       []*types.Var
	paramIndex   map[*types.Var]int
	results      []*types.Var
	boundLits    map[*types.Var]*ast.FuncLit
	assigned     map[*types.Var]bool
	addressed    map[*types.Var]bool
	outerBody    ast.Node // non-nil when walking an escaping literal
	outerAssign  map[*types.Var]bool
	outerAddr    map[*types.Var]bool
	hasGoto      bool
	demand       rankSet
	returnRanks  []rankSet
	valRecvOnly   bool
	valRecvWhy    string
	litStart      token.Pos
	litEnd        token.Pos
	loopContinues []*rankEnv
	breakTargets  []*rankEnv
}

// analyzeFuncBody runs flow-sensitive rank propagation over a function or
// literal body, collecting its rank demand, value-receiver flag, and exact
// symbolic return ranks.
func (pv *pkgVerifier) analyzeFuncBody(r *pkgRanks, obj *types.Func, ft *ast.FuncType, body *ast.BlockStmt, outerBody ast.Node, outerAssign, outerAddr map[*types.Var]bool) *funcRankSummary {
	assigned, addressed := pv.bodyVarMutations(ft, body)
	bound, _ := literalUses(pv.info, body)
	w := &rankWalker{
		pv:          pv,
		r:           r,
		obj:         obj,
		paramIndex:  map[*types.Var]int{},
		boundLits:   bound,
		assigned:    assigned,
		addressed:   addressed,
		outerBody:   outerBody,
		outerAssign: outerAssign,
		outerAddr:   outerAddr,
	}
	if outerBody != nil {
		w.litStart, w.litEnd = ft.Pos(), body.End()
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
			w.hasGoto = true
			return false
		}
		return true
	})

	env := &rankEnv{
		vars:   map[*types.Var]rankSet{},
		fields: map[*types.Var]map[string]rankSet{},
	}

	// Bind receiver (index 0) and parameters.
	idx := 0
	if obj != nil {
		sig := obj.Type().(*types.Signature)
		if recv := sig.Recv(); recv != nil {
			w.recvVar = recv
			w.recvType = recv.Type()
			_, w.recvIsPtr = ptrElem(recv.Type())
			w.params = append(w.params, recv)
			w.paramIndex[recv] = idx
			// Receiver as a whole gets 1*c_T (so passing receiver whole to an
			// indirect call forms a self-loop T -> T and is rejected), plus
			// 1*r_0 when it can hold code so static calls returning a copy of
			// the receiver preserve the receiver argument's rank.
			node := rankNodeForType(recv.Type())
			if holdsCode(recv.Type(), map[types.Type]bool{}) {
				env.vars[recv] = rankSet{{params: map[int]int{0: 1}, localC: map[rankNode]int{node: 1}}}
			} else {
				env.vars[recv] = rankSet{{localC: map[rankNode]int{node: 1}}}
			}
			idx++
		}
		for p := range sig.Params().Variables() {
			w.params = append(w.params, p)
			w.paramIndex[p] = idx
			if holdsCode(p.Type(), map[types.Type]bool{}) {
				env.vars[p] = paramRankSet(idx)
			} else {
				env.vars[p] = zeroRankSet()
			}
			idx++
		}
		for res := range sig.Results().Variables() {
			w.results = append(w.results, res)
			env.vars[res] = zeroRankSet()
		}
	} else {
		// Escaping literal: read params and results from AST ft.
		if ft.Params != nil {
			for _, field := range ft.Params.List {
				if len(field.Names) == 0 {
					idx++
					continue
				}
				for _, name := range field.Names {
					if v, ok := pv.info.Defs[name].(*types.Var); ok {
						w.params = append(w.params, v)
						w.paramIndex[v] = idx
						if holdsCode(v.Type(), map[types.Type]bool{}) {
							env.vars[v] = paramRankSet(idx)
						} else {
							env.vars[v] = zeroRankSet()
						}
					}
					idx++
				}
			}
		}
		if ft.Results != nil {
			for _, field := range ft.Results.List {
				if len(field.Names) == 0 {
					w.results = append(w.results, nil)
					continue
				}
				for _, name := range field.Names {
					v, _ := pv.info.Defs[name].(*types.Var)
					w.results = append(w.results, v)
					if v != nil {
						env.vars[v] = zeroRankSet()
					}
				}
			}
		}
	}
	w.returnRanks = make([]rankSet, len(w.results))

	// Walk body.
	w.walkStmts(body.List, env)
	w.runDeferred(env)

	// Fill any empty returnRanks with zeroRankSet.
	for i := range w.returnRanks {
		if len(w.returnRanks[i]) == 0 {
			w.returnRanks[i] = zeroRankSet()
		}
	}

	return &funcRankSummary{
		demand:      w.demand,
		valRecvOnly: w.valRecvOnly,
		valRecvWhy:  w.valRecvWhy,
		returnRanks: w.returnRanks,
	}
}

func (w *rankWalker) addDemand(rs rankSet) {
	w.demand = rankSetJoin(w.demand, rs)
}

// invalidateMutableContainers implements D1 rules 1 & 2: any store or Modifies
// covering mutable callable memory invalidates every mutable callable container
// in scope (and in deferred call arguments) to unbounded.
func (w *rankWalker) invalidateMutableContainers(env *rankEnv, reason string) {
	for v := range env.vars {
		if v == w.recvVar {
			// Receiver's own immutable fields stay intact; if receiver is a mutable
			// container, reading a mutable field already returns unbounded.
			continue
		}
		if w.pv.isMutableCallableContainer(v.Type()) || (w.addressed[v] && holdsCode(v.Type(), map[types.Type]bool{})) {
			env.vars[v] = unboundedRankSet(reason)
			delete(env.fields, v)
		}
	}
	for i := range env.deferred {
		for j, at := range env.deferred[i].argTypes {
			if w.pv.isMutableCallableContainer(at) {
				env.deferred[i].argRanks[j] = unboundedRankSet(reason)
			}
		}
	}
}

func (w *rankWalker) walkStmts(stmts []ast.Stmt, env *rankEnv) {
	for _, s := range stmts {
		w.walkStmt(s, env)
	}
}

// walkStmt propagates symbolic ranks through statement s in env, handling
// assignments, branches, bounded loop widening, defers, and return statements.
func (w *rankWalker) walkStmt(s ast.Stmt, env *rankEnv) {
	if s == nil {
		return
	}
	switch s := s.(type) {
	case *ast.BlockStmt:
		w.walkStmts(s.List, env)
	case *ast.ExprStmt:
		w.evalExpr(s.X, env)
	case *ast.DeclStmt:
		if gd, ok := s.Decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				if len(vs.Values) == 1 && len(vs.Names) > 1 {
					vals := w.evalMulti(vs.Values[0], len(vs.Names), env)
					for i, name := range vs.Names {
						if v, ok := w.pv.info.Defs[name].(*types.Var); ok {
							env.vars[v] = vals[i]
						}
					}
				} else {
					for i, name := range vs.Names {
						var rs rankSet = zeroRankSet()
						var fm map[string]rankSet
						if i < len(vs.Values) {
							rs, fm = w.evalExprWithFields(vs.Values[i], env)
						}
						if v, ok := w.pv.info.Defs[name].(*types.Var); ok {
							env.vars[v] = rs
							if fm != nil && !w.addressed[v] {
								env.fields[v] = fm
							}
						}
					}
				}
			}
		}
	case *ast.AssignStmt:
		// Evaluate RHS first, then assign LHS.
		var rhsRanks []rankSet
		var rhsFields []map[string]rankSet
		if len(s.Rhs) == 1 && len(s.Lhs) > 1 {
			rhsRanks = w.evalMulti(s.Rhs[0], len(s.Lhs), env)
			rhsFields = make([]map[string]rankSet, len(s.Lhs))
		} else {
			rhsRanks = make([]rankSet, len(s.Rhs))
			rhsFields = make([]map[string]rankSet, len(s.Rhs))
			for i, rhs := range s.Rhs {
				rhsRanks[i], rhsFields[i] = w.evalExprWithFields(rhs, env)
			}
		}
		for i, lhs := range s.Lhs {
			rs := zeroRankSet()
			var fm map[string]rankSet
			if i < len(rhsRanks) {
				rs, fm = rhsRanks[i], rhsFields[i]
			}
			w.assignTarget(lhs, s.Tok, rs, fm, env)
		}
	case *ast.IncDecStmt:
		w.evalExpr(s.X, env)
	case *ast.IfStmt:
		if s.Init != nil {
			w.walkStmt(s.Init, env)
		}
		w.evalExpr(s.Cond, env)
		thenEnv := env.clone()
		w.walkStmt(s.Body, thenEnv)
		if s.Else != nil {
			elseEnv := env.clone()
			w.walkStmt(s.Else, elseEnv)
			thenEnv.joinFrom(elseEnv)
			*env = *thenEnv
		} else {
			env.joinFrom(thenEnv)
		}
	case *ast.SwitchStmt:
		if s.Init != nil {
			w.walkStmt(s.Init, env)
		}
		if s.Tag != nil {
			w.evalExpr(s.Tag, env)
		}
		brk := &rankEnv{vars: map[*types.Var]rankSet{}, fields: map[*types.Var]map[string]rankSet{}}
		brkHit := false
		w.breakTargets = append(w.breakTargets, brk)
		var merged *rankEnv
		var fallEnv *rankEnv
		hasDefault := false
		for _, stmt := range s.Body.List {
			cc := stmt.(*ast.CaseClause)
			if len(cc.List) == 0 {
				hasDefault = true
			}
			branch := env.clone()
			for _, e := range cc.List {
				w.evalExpr(e, branch)
			}
			if fallEnv != nil {
				branch.joinFrom(fallEnv)
				fallEnv = nil
			}
			w.walkStmts(cc.Body, branch)
			if len(cc.Body) > 0 {
				if br, ok := cc.Body[len(cc.Body)-1].(*ast.BranchStmt); ok && br.Tok == token.FALLTHROUGH {
					fallEnv = branch
					continue
				}
			}
			if merged == nil {
				merged = branch
			} else {
				merged.joinFrom(branch)
			}
		}
		w.breakTargets = w.breakTargets[:len(w.breakTargets)-1]
		if len(brk.vars) > 0 || len(brk.deferred) > 0 {
			brkHit = true
		}
		if fallEnv != nil {
			if merged == nil {
				merged = fallEnv
			} else {
				merged.joinFrom(fallEnv)
			}
		}
		if !hasDefault {
			if merged == nil {
				merged = env.clone()
			} else {
				merged.joinFrom(env)
			}
		}
		if brkHit {
			if merged == nil {
				merged = brk
			} else {
				merged.joinFrom(brk)
			}
		}
		if merged != nil {
			*env = *merged
		}
	case *ast.TypeSwitchStmt:
		if s.Init != nil {
			w.walkStmt(s.Init, env)
		}
		var srcRank rankSet = zeroRankSet()
		var assignName *ast.Ident
		switch a := s.Assign.(type) {
		case *ast.ExprStmt:
			if ta, ok := a.X.(*ast.TypeAssertExpr); ok {
				srcRank = w.evalExpr(ta.X, env)
			}
		case *ast.AssignStmt:
			if len(a.Rhs) == 1 {
				if ta, ok := a.Rhs[0].(*ast.TypeAssertExpr); ok {
					srcRank = w.evalExpr(ta.X, env)
				}
			}
			if len(a.Lhs) == 1 {
				assignName, _ = a.Lhs[0].(*ast.Ident)
			}
		}
		brk := &rankEnv{vars: map[*types.Var]rankSet{}, fields: map[*types.Var]map[string]rankSet{}}
		w.breakTargets = append(w.breakTargets, brk)
		var merged *rankEnv
		hasDefault := false
		for _, stmt := range s.Body.List {
			cc := stmt.(*ast.CaseClause)
			if len(cc.List) == 0 {
				hasDefault = true
			}
			branch := env.clone()
			if assignName != nil {
				if v, ok := w.pv.info.Implicits[cc].(*types.Var); ok {
					if holdsCode(v.Type(), map[types.Type]bool{}) {
						branch.vars[v] = srcRank
					} else {
						branch.vars[v] = zeroRankSet()
					}
				}
			}
			w.walkStmts(cc.Body, branch)
			if merged == nil {
				merged = branch
			} else {
				merged.joinFrom(branch)
			}
		}
		w.breakTargets = w.breakTargets[:len(w.breakTargets)-1]
		if !hasDefault {
			if merged == nil {
				merged = env.clone()
			} else {
				merged.joinFrom(env)
			}
		}
		if len(brk.vars) > 0 || len(brk.deferred) > 0 {
			if merged == nil {
				merged = brk
			} else {
				merged.joinFrom(brk)
			}
		}
		if merged != nil {
			*env = *merged
		}
	case *ast.ForStmt:
		if s.Init != nil {
			w.walkStmt(s.Init, env)
		}
		head := env.clone()
		brk := &rankEnv{vars: map[*types.Var]rankSet{}, fields: map[*types.Var]map[string]rankSet{}}
		w.breakTargets = append(w.breakTargets, brk)
		for iter := 0; iter < maxLoopIter; iter++ {
			if s.Cond != nil {
				w.evalExpr(s.Cond, head)
			}
			cont := &rankEnv{vars: map[*types.Var]rankSet{}, fields: map[*types.Var]map[string]rankSet{}}
			w.loopContinues = append(w.loopContinues, cont)
			bodyEnv := head.clone()
			w.walkStmt(s.Body, bodyEnv)
			w.loopContinues = w.loopContinues[:len(w.loopContinues)-1]
			if len(cont.vars) > 0 || len(cont.deferred) > 0 {
				bodyEnv.joinFrom(cont)
			}
			if s.Post != nil {
				w.walkStmt(s.Post, bodyEnv)
			}
			if !head.widenFrom(bodyEnv, "loop may repeatedly wrap a callable value") {
				break
			}
			if iter == maxLoopIter-1 {
				for v := range head.vars {
					if holdsCode(v.Type(), map[types.Type]bool{}) {
						head.vars[v] = unboundedRankSet("loop did not stabilize")
					}
				}
			}
		}
		w.breakTargets = w.breakTargets[:len(w.breakTargets)-1]
		if len(brk.vars) > 0 || len(brk.deferred) > 0 {
			head.joinFrom(brk)
		}
		*env = *head
	case *ast.RangeStmt:
		xRank := w.evalExpr(s.X, env)
		xt := w.pv.info.TypeOf(s.X)
		if rangesByCalling(xt) {
			// Range over function: seq(yield), where seq is an indirect call
			// that may run yield 0..N times and mutate callable containers
			// between iterations (F3). Values yielded by seq are unbounded (D1).
			savedDemand := w.demand
			w.demand = nil
			head := env.clone()
			w.invalidateMutableContainers(head, "range over function may mutate callable containers")
			brk := &rankEnv{vars: map[*types.Var]rankSet{}, fields: map[*types.Var]map[string]rankSet{}}
			w.breakTargets = append(w.breakTargets, brk)
			for iter := 0; iter < maxLoopIter; iter++ {
				cont := &rankEnv{vars: map[*types.Var]rankSet{}, fields: map[*types.Var]map[string]rankSet{}}
				w.loopContinues = append(w.loopContinues, cont)
				bodyEnv := head.clone()
				for _, target := range []ast.Expr{s.Key, s.Value} {
					if target == nil {
						continue
					}
					tt := w.pv.info.TypeOf(target)
					rs := zeroRankSet()
					if holdsCode(tt, map[types.Type]bool{}) {
						rs = unboundedRankSet("value yielded by ranging over a function")
					}
					w.assignTarget(target, s.Tok, rs, nil, bodyEnv)
				}
				w.walkStmt(s.Body, bodyEnv)
				w.loopContinues = w.loopContinues[:len(w.loopContinues)-1]
				if len(cont.vars) > 0 || len(cont.deferred) > 0 {
					bodyEnv.joinFrom(cont)
				}
				w.invalidateMutableContainers(bodyEnv, "range over function may mutate callable containers")
				if !head.widenFrom(bodyEnv, "range over function may repeatedly wrap a callable value") {
					break
				}
				if iter == maxLoopIter-1 {
					for v := range head.vars {
						if holdsCode(v.Type(), map[types.Type]bool{}) {
							head.vars[v] = unboundedRankSet("range loop did not stabilize")
						}
					}
				}
			}
			w.breakTargets = w.breakTargets[:len(w.breakTargets)-1]
			if len(brk.vars) > 0 || len(brk.deferred) > 0 {
				head.joinFrom(brk)
			}
			bodyDemand := w.demand
			w.demand = savedDemand
			if len(bodyDemand) == 0 {
				w.addDemand(xRank)
			} else {
				// yield closure has overhead 1 above bodyDemand.
				yieldRank := rankSetAdd(rankSet{{constPart: 1}}, bodyDemand)
				w.addDemand(rankSetAdd(xRank, yieldRank))
			}
			*env = *head
			return
		}
		// Standard range over slice/array/map/string/int. Store the ranged
		// container's rank in head.vars under a synthetic var of type xt so
		// D1 invalidation on slice/map/pointer-to-array mutations invalidates
		// subsequent iterations' yielded elements too (F3).
		head := env.clone()
		var rangeVar *types.Var
		if xt != nil {
			rangeVar = types.NewVar(s.X.Pos(), w.pv.pass.Pkg, "<range>", xt)
			head.vars[rangeVar] = xRank
		}
		brk := &rankEnv{vars: map[*types.Var]rankSet{}, fields: map[*types.Var]map[string]rankSet{}}
		w.breakTargets = append(w.breakTargets, brk)
		for iter := 0; iter < maxLoopIter; iter++ {
			curXRank := xRank
			if rangeVar != nil {
				curXRank = head.vars[rangeVar]
			}
			cont := &rankEnv{vars: map[*types.Var]rankSet{}, fields: map[*types.Var]map[string]rankSet{}}
			w.loopContinues = append(w.loopContinues, cont)
			bodyEnv := head.clone()
			if s.Key != nil {
				kt := w.pv.info.TypeOf(s.Key)
				kr := zeroRankSet()
				if holdsCode(kt, map[types.Type]bool{}) {
					kr = curXRank
				}
				w.assignTarget(s.Key, s.Tok, kr, nil, bodyEnv)
			}
			if s.Value != nil {
				vt := w.pv.info.TypeOf(s.Value)
				vr := zeroRankSet()
				if holdsCode(vt, map[types.Type]bool{}) {
					vr = curXRank
				}
				w.assignTarget(s.Value, s.Tok, vr, nil, bodyEnv)
			}
			w.walkStmt(s.Body, bodyEnv)
			w.loopContinues = w.loopContinues[:len(w.loopContinues)-1]
			if len(cont.vars) > 0 || len(cont.deferred) > 0 {
				bodyEnv.joinFrom(cont)
			}
			if !head.widenFrom(bodyEnv, "range loop may repeatedly wrap a callable value") {
				break
			}
			if iter == maxLoopIter-1 {
				for v := range head.vars {
					if holdsCode(v.Type(), map[types.Type]bool{}) {
						head.vars[v] = unboundedRankSet("range loop did not stabilize")
					}
				}
			}
		}
		w.breakTargets = w.breakTargets[:len(w.breakTargets)-1]
		if len(brk.vars) > 0 || len(brk.deferred) > 0 {
			head.joinFrom(brk)
		}
		if rangeVar != nil {
			delete(head.vars, rangeVar)
		}
		*env = *head
	case *ast.BranchStmt:
		switch s.Tok {
		case token.CONTINUE:
			if len(w.loopContinues) > 0 {
				if s.Label != nil {
					for _, target := range w.loopContinues {
						target.joinFrom(env)
					}
				} else {
					w.loopContinues[len(w.loopContinues)-1].joinFrom(env)
				}
			}
		case token.BREAK:
			if len(w.breakTargets) > 0 {
				if s.Label != nil {
					for _, target := range w.breakTargets {
						target.joinFrom(env)
					}
				} else {
					w.breakTargets[len(w.breakTargets)-1].joinFrom(env)
				}
			}
		}
	case *ast.DeferStmt:
		w.recordDefer(s.Call, env)
	case *ast.ReturnStmt:
		retEnv := env.clone()
		var vals []rankSet
		if len(s.Results) == 1 && len(w.results) > 1 {
			vals = w.evalMulti(s.Results[0], len(w.results), retEnv)
		} else if len(s.Results) > 0 {
			for _, res := range s.Results {
				vals = append(vals, w.evalExpr(res, retEnv))
			}
		} else {
			// Naked return uses named result vars.
			for _, v := range w.results {
				if v != nil {
					vals = append(vals, retEnv.vars[v])
				} else {
					vals = append(vals, zeroRankSet())
				}
			}
		}
		// Assign return values into named result vars BEFORE running deferred
		// calls so a deferred closure reading or modifying a named result sees
		// the assigned value and its overwrite is reflected in w.returnRanks.
		for i, v := range w.results {
			if v != nil && i < len(vals) {
				retEnv.vars[v] = vals[i]
				delete(retEnv.fields, v)
			}
		}
		w.runDeferred(retEnv)
		for i := range w.returnRanks {
			var final rankSet
			if i < len(w.results) && w.results[i] != nil {
				final = retEnv.vars[w.results[i]]
			} else if i < len(vals) {
				final = vals[i]
			}
			if len(final) > 0 {
				w.returnRanks[i] = rankSetJoin(w.returnRanks[i], final)
			}
		}
	case *ast.LabeledStmt:
		w.walkStmt(s.Stmt, env)
	case *ast.SendStmt:
		w.evalExpr(s.Chan, env)
		w.evalExpr(s.Value, env)
	case *ast.GoStmt:
		w.addDemand(unboundedRankSet("go statement"))
	case *ast.SelectStmt:
		brk := &rankEnv{vars: map[*types.Var]rankSet{}, fields: map[*types.Var]map[string]rankSet{}}
		w.breakTargets = append(w.breakTargets, brk)
		var merged *rankEnv
		for _, stmt := range s.Body.List {
			cc := stmt.(*ast.CommClause)
			branch := env.clone()
			if cc.Comm != nil {
				w.walkStmt(cc.Comm, branch)
			}
			w.walkStmts(cc.Body, branch)
			if merged == nil {
				merged = branch
			} else {
				merged.joinFrom(branch)
			}
		}
		w.breakTargets = w.breakTargets[:len(w.breakTargets)-1]
		if len(brk.vars) > 0 || len(brk.deferred) > 0 {
			if merged == nil {
				merged = brk
			} else {
				merged.joinFrom(brk)
			}
		}
		if merged != nil {
			*env = *merged
		}
	}
}

// assignTarget updates env for an assignment to lhs, invalidating mutable
// callable containers on heap/slice/map/deref writes (D1).
func (w *rankWalker) assignTarget(lhs ast.Expr, tok token.Token, rs rankSet, fm map[string]rankSet, env *rankEnv) {
	lhs = ast.Unparen(lhs)
	switch lhs := lhs.(type) {
	case *ast.Ident:
		if lhs.Name == "_" {
			return
		}
		var v *types.Var
		if tok == token.DEFINE {
			if def, ok := w.pv.info.Defs[lhs].(*types.Var); ok {
				v = def
			}
		}
		if v == nil {
			v, _ = w.pv.info.Uses[lhs].(*types.Var)
		}
		if v == nil || v.IsField() {
			return
		}
		if v.Parent() == w.pv.pass.Pkg.Scope() {
			if holdsCode(v.Type(), map[types.Type]bool{}) {
				w.invalidateMutableContainers(env, fmt.Sprintf("assignment to package-level variable %s", v.Name()))
			}
			return
		}
		if !w.isOwnLocalVar(v) {
			if holdsCode(v.Type(), map[types.Type]bool{}) {
				w.invalidateMutableContainers(env, fmt.Sprintf("assignment to captured variable %s", v.Name()))
			}
			return
		}
		if w.hasGoto && holdsCode(v.Type(), map[types.Type]bool{}) && w.assigned[v] {
			env.vars[v] = unboundedRankSet("reassigned variable in function with goto")
			delete(env.fields, v)
			return
		}
		if w.addressed[v] && holdsCode(v.Type(), map[types.Type]bool{}) {
			w.invalidateMutableContainers(env, fmt.Sprintf("assignment to addressed variable %s", v.Name()))
			env.vars[v] = unboundedRankSet(fmt.Sprintf("addressed variable %s is assigned", v.Name()))
			delete(env.fields, v)
			return
		}
		if !holdsCode(v.Type(), map[types.Type]bool{}) {
			env.vars[v] = zeroRankSet()
			return
		}
		env.vars[v] = rs
		if fm != nil {
			env.fields[v] = fm
		} else {
			delete(env.fields, v)
		}
	case *ast.SelectorExpr:
		w.evalExpr(lhs.X, env)
		// Direct assignment to field of a non-addressed local value struct:
		// populate all sibling fields from env.vars[v] before allocating
		// env.fields[v] so unwritten fields keep their prior rank (F2).
		if id, ok := ast.Unparen(lhs.X).(*ast.Ident); ok {
			if v, ok := w.pv.info.Uses[id].(*types.Var); ok && w.isOwnLocalVar(v) && !w.addressed[v] && isStructType(v.Type()) {
				if env.fields[v] == nil {
					base := env.vars[v]
					if len(base) == 0 {
						base = zeroRankSet()
					}
					fm := map[string]rankSet{}
					if st, ok := v.Type().Underlying().(*types.Struct); ok {
						for field := range st.Fields() {
							fm[field.Name()] = slices.Clone(base)
						}
					}
					env.fields[v] = fm
				}
				env.fields[v][lhs.Sel.Name] = rs
				env.vars[v] = rankSetJoin(env.vars[v], rs)
				return
			}
		}
		// Nested value-struct or local-array field mutation (e.g. s.inner.f = rs,
		// a[0].f = rs): fold rs into the root local variable's rank too.
		if rv := rootValueVar(w.pv.info, lhs); rv != nil {
			if w.isOwnLocalVar(rv) && holdsCode(rv.Type(), map[types.Type]bool{}) {
				delete(env.fields, rv)
				if w.addressed[rv] {
					w.invalidateMutableContainers(env, fmt.Sprintf("store into addressed %s", types.ExprString(lhs)))
					env.vars[rv] = unboundedRankSet(fmt.Sprintf("addressed variable %s is mutated", rv.Name()))
					return
				}
				env.vars[rv] = rankSetJoin(env.vars[rv], rs)
				return
			}
		}
		if lt := w.pv.info.TypeOf(lhs); holdsCode(lt, map[types.Type]bool{}) {
			w.invalidateMutableContainers(env, fmt.Sprintf("store into %s", types.ExprString(lhs)))
		}
	case *ast.IndexExpr:
		w.evalExpr(lhs.X, env)
		w.evalExpr(lhs.Index, env)
		if rv := rootValueVar(w.pv.info, lhs); rv != nil {
			if w.isOwnLocalVar(rv) && holdsCode(rv.Type(), map[types.Type]bool{}) {
				delete(env.fields, rv)
				if w.addressed[rv] {
					w.invalidateMutableContainers(env, fmt.Sprintf("store into addressed %s", types.ExprString(lhs)))
					env.vars[rv] = unboundedRankSet(fmt.Sprintf("addressed variable %s is mutated", rv.Name()))
					return
				}
				env.vars[rv] = rankSetJoin(env.vars[rv], rs)
				return
			}
		}
		if lt := w.pv.info.TypeOf(lhs); holdsCode(lt, map[types.Type]bool{}) {
			w.invalidateMutableContainers(env, fmt.Sprintf("store into %s", types.ExprString(lhs)))
		}
	case *ast.StarExpr:
		w.evalExpr(lhs.X, env)
		if lt := w.pv.info.TypeOf(lhs); holdsCode(lt, map[types.Type]bool{}) {
			w.invalidateMutableContainers(env, fmt.Sprintf("store through %s", types.ExprString(lhs)))
		}
	}
}

// isOwnLocalVar reports whether v is a local variable declared in the function
// or escaping literal currently being walked (not a package global or outer capture).
func (w *rankWalker) isOwnLocalVar(v *types.Var) bool {
	if v == nil || v.IsField() || v.Parent() == w.pv.pass.Pkg.Scope() {
		return false
	}
	if w.outerBody != nil && (v.Pos() < w.litStart || v.Pos() >= w.litEnd) {
		return false
	}
	return true
}

// recordDefer evaluates a defer statement's callee and arguments now and
// schedules the deferred call to execute (with D1 invalidation) at exit.
func (w *rankWalker) recordDefer(call *ast.CallExpr, env *rankEnv) {
	// Evaluate operands now; record call to fire at function exit.
	tv := w.pv.info.Types[call.Fun]
	if tv.IsType() || tv.IsBuiltin() {
		w.evalCallArgs(call, nil, env)
		return
	}
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
		argRanks, _, argTypes := w.evalCallArgs(call, nil, env)
		env.deferred = append(env.deferred, deferredRankCall{call: call, inPlace: lit, argRanks: argRanks, argTypes: argTypes})
		return
	}
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		if v, ok := w.pv.info.Uses[id].(*types.Var); ok && w.boundLits[v] != nil {
			argRanks, _, argTypes := w.evalCallArgs(call, nil, env)
			env.deferred = append(env.deferred, deferredRankCall{call: call, inPlace: w.boundLits[v], argRanks: argRanks, argTypes: argTypes})
			return
		}
	}
	if callee := w.pv.staticCalleeAt(call); callee != nil {
		var argRanks []rankSet
		var argTypes []types.Type
		if callee.Type().(*types.Signature).Recv() != nil {
			if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
				argRanks = append(argRanks, w.evalExpr(sel.X, env))
				argTypes = append(argTypes, w.pv.info.TypeOf(sel.X))
			}
		}
		callRanks, _, callTypes := w.evalCallArgs(call, nil, env)
		argRanks = append(argRanks, callRanks...)
		argTypes = append(argTypes, callTypes...)
		env.deferred = append(env.deferred, deferredRankCall{call: call, staticFn: callee, argRanks: argRanks, argTypes: argTypes})
		return
	}
	// Indirect deferred call (interface method or function value).
	var funRank rankSet
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && isIfaceSelector(w.pv.info, sel) {
		funRank = w.evalExpr(sel.X, env)
	} else if w.recvVar != nil && w.isCallingFuncReceiver(call.Fun) {
		if w.recvIsPtr {
			elem, _ := ptrElem(w.recvType)
			if ok, why := w.pv.immutableDefinedFunc(elem); !ok {
				funRank = unboundedRankSet(why)
			} else {
				funRank = fieldRankSet(fieldKey{kind: fieldKeyRecv, field: "<func>"})
			}
		} else {
			if ok, why := w.pv.immutableDefinedFunc(w.recvType); !ok {
				w.valRecvOnly = true
				if w.valRecvWhy == "" {
					w.valRecvWhy = why
				}
			}
			funRank = fieldRankSet(fieldKey{kind: fieldKeyRecv, field: "<func>"})
		}
	} else {
		funRank = w.evalExpr(call.Fun, env)
	}
	argRanks, _, argTypes := w.evalCallArgs(call, nil, env)
	env.deferred = append(env.deferred, deferredRankCall{call: call, funRank: funRank, argRanks: argRanks, argTypes: argTypes})
}

func (w *rankWalker) runDeferred(env *rankEnv) {
	list := env.deferred
	env.deferred = nil
	defer func() { env.deferred = list }()
	for i := len(list) - 1; i >= 0; i-- {
		d := list[i]
		switch {
		case d.inPlace != nil:
			w.evalInPlaceLit(d.inPlace, d.argRanks, env)
		case d.staticFn != nil:
			w.applyStaticCall(d.call, d.staticFn, d.argRanks, nil, env)
		default:
			total := d.funRank
			for _, ar := range d.argRanks {
				if !ar.equal(zeroRankSet()) {
					total = rankSetAdd(total, ar)
				}
			}
			w.addDemand(total)
			// Deferred indirect call may also mutate containers before earlier defers run.
			w.invalidateIfIndirectModifies(d.call, env)
		}
	}
}

func (w *rankWalker) isCallingFuncReceiver(fun ast.Expr) bool {
	if w.recvVar == nil || w.assigned[w.recvVar] || w.addressed[w.recvVar] {
		return false
	}
	fun = ast.Unparen(fun)
	if !w.recvIsPtr {
		if _, isSig := w.recvType.Underlying().(*types.Signature); !isSig {
			return false
		}
		return isVarRoot(w.pv.info, fun, w.recvVar)
	}
	elem, _ := ptrElem(w.recvType)
	if _, isSig := elem.Underlying().(*types.Signature); !isSig {
		return false
	}
	if star, ok := fun.(*ast.StarExpr); ok {
		return isVarRoot(w.pv.info, star.X, w.recvVar)
	}
	return false
}

func sliceElemHoldsCode(t types.Type) bool {
	if t == nil {
		return true
	}
	if isSlice(t) {
		return holdsCode(elemType(t), map[types.Type]bool{})
	}
	// Type parameter (e.g. S ~[]E) or string: strings hold bytes only; anything else conservative.
	if isString(t) {
		return false
	}
	return holdsCode(t, map[types.Type]bool{})
}

func isIfaceSelector(info *types.Info, sel *ast.SelectorExpr) bool {
	if s := info.Selections[sel]; s != nil {
		if f, ok := s.Obj().(*types.Func); ok && isIfaceMethod(f) {
			return true
		}
	}
	return false
}

func (w *rankWalker) invalidateIfIndirectModifies(call *ast.CallExpr, env *rankEnv) {
	var T *funcInfo
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && isIfaceSelector(w.pv.info, sel) {
		if m, ok := w.pv.info.Selections[sel].Obj().(*types.Func); ok {
			T = w.pv.methodContract(m)
		}
	} else {
		T = w.pv.valueContract(w.pv.info.TypeOf(call.Fun))
	}
	if w.pv.modifiesMutableCallable(T) {
		w.invalidateMutableContainers(env, fmt.Sprintf("call %s may modify mutable callable memory", types.ExprString(call.Fun)))
	}
}

func (w *rankWalker) evalMulti(e ast.Expr, count int, env *rankEnv) []rankSet {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		out := make([]rankSet, count)
		r := w.evalExpr(e, env)
		for i := range out {
			out[i] = r
		}
		return out
	}
	vals := w.evalCall(call, env)
	for len(vals) < count {
		vals = append(vals, zeroRankSet())
	}
	return vals[:count]
}

func (w *rankWalker) evalExpr(e ast.Expr, env *rankEnv) rankSet {
	rs, _ := w.evalExprWithFields(e, env)
	return rs
}

func (w *rankWalker) evalExprWithFields(e ast.Expr, env *rankEnv) (rankSet, map[string]rankSet) {
	if e == nil {
		return zeroRankSet(), nil
	}
	inner := ast.Unparen(e)
	rs, fm := w.evalRawExpr(inner, env)

	// If Go implicitly converts inner to an interface with methods here, apply
	// ReturnRank of the concrete type (D2).
	if targets := w.pv.findConversions().converted[inner]; len(targets) > 0 {
		from := w.pv.info.TypeOf(inner)
		if from != nil && !types.IsInterface(from) {
			var targetIfaces []*types.Interface
			for _, want := range targets {
				if iface, ok := want.Underlying().(*types.Interface); ok && iface.NumMethods() > 0 {
					targetIfaces = append(targetIfaces, iface)
				}
			}
			if len(targetIfaces) > 0 {
				return w.applyConcreteConversionRank(from, targetIfaces, rs, fm), nil
			}
		}
	}
	return rs, fm
}

// applyConcreteConversionRank computes ReturnRank when a concrete value of type
// from (with overall rank rs and optional per-field ranks fm) is boxed into one
// or more interfaces with methods.
func (w *rankWalker) applyConcreteConversionRank(from types.Type, targetIfaces []*types.Interface, rs rankSet, fm map[string]rankSet) rankSet {
	if isError(from) {
		return rs
	}
	base := types.Unalias(from)
	if elem, isPtr := ptrElem(base); isPtr {
		base = types.Unalias(elem)
	}
	// Local package type: substitute field ranks into symbolic returnShape.
	if named, ok := base.(*types.Named); ok && named.Obj().Pkg() == w.pv.pass.Pkg {
		node := rankNodeForType(from)
		if shape, ok := w.r.shapes[node]; ok {
			return substituteNodeShape(shape, rs, fm, nil)
		}
	}
	// Imported concrete type: read imported contracts or trust entries of its methods.
	if named, ok := base.(*types.Named); ok && named.Obj().Pkg() != nil && named.Obj().Pkg() != w.pv.pass.Pkg {
		return w.importedTypeConversionRank(from, targetIfaces, rs, fm)
	}
	return rs
}

// importedTypeConversionRank computes the symbolic rank of converting an
// imported concrete type from to targetIfaces using published RankSummaries or
// trust entries, refusing uncontracted target-interface methods as unbounded (F8).
func (w *rankWalker) importedTypeConversionRank(from types.Type, targetIfaces []*types.Interface, rs rankSet, fm map[string]rankSet) rankSet {
	_, fromPtr := ptrElem(from)
	var out rankSet
	anyNonLeaf := false
	seenMethods := map[*types.Func]bool{}
	foldMethod := func(m *types.Func, required bool) (rankSet, bool) {
		if m == nil {
			if required {
				return unboundedRankSet("unresolved imported method"), true
			}
			return nil, false
		}
		origin := w.pv.originOf(m)
		if seenMethods[origin] {
			return nil, false
		}
		seenMethods[origin] = true
		fn := w.pv.importedContract(origin)
		if fn != nil && fn.imported != nil && fn.imported.Rank.Known {
			rf := fn.imported.Rank
			if rf.Unbounded {
				return unboundedRankSet(rf.Reason), true
			}
			if fromPtr && rf.ValRecvOnly {
				return unboundedRankSet(fmt.Sprintf("converting pointer %s to an interface invokes value-receiver method %s on mutable memory", from, origin.Name())), true
			}
			if len(rf.Demand) == 0 {
				return nil, false
			}
			anyNonLeaf = true
			for _, dt := range rf.Demand {
				term := rankSet{{constPart: rf.Overhead}}
				for fieldName, coeff := range dt.Fields {
					fr := rs
					if fm != nil {
						if exact, has := fm[fieldName]; has {
							fr = exact
						}
					}
					for range coeff {
						term = rankSetAdd(term, fr)
					}
				}
				out = rankSetJoin(out, term)
			}
			return nil, false
		}
		if !required {
			return nil, false
		}
		if entry := w.pv.entryFor(origin.FullName()); entry != nil {
			dem := w.pv.trustedEntryCallDemand(entry, origin, []rankSet{rs})
			if len(dem) == 0 {
				return nil, false
			}
			if ok, why := dem.isUnbounded(); ok {
				return unboundedRankSet(why), true
			}
			anyNonLeaf = true
			out = rankSetJoin(out, rankSetAdd(rankSet{{constPart: 1}}, dem))
			return nil, false
		}
		return unboundedRankSet(fmt.Sprintf("%s has no contract", origin.FullName())), true
	}
	for _, iface := range targetIfaces {
		for im := range iface.Methods() {
			obj, _, _ := types.LookupFieldOrMethod(from, true, w.pv.pass.Pkg, im.Name())
			m, _ := obj.(*types.Func)
			if ub, stop := foldMethod(m, true); stop {
				return ub
			}
		}
	}
	for sel := range types.NewMethodSet(from).Methods() {
		m, _ := sel.Obj().(*types.Func)
		if ub, stop := foldMethod(m, false); stop {
			return ub
		}
	}
	if !anyNonLeaf {
		return zeroRankSet()
	}
	return out
}

// substituteNodeShape instantiates a callable node's symbolic returnShape with
// concrete field or captured-variable ranks at a conversion or literal site.
func substituteNodeShape(shape rankSet, fallback rankSet, fieldMap map[string]rankSet, captureMap map[*types.Var]rankSet) rankSet {
	if ok, why := shape.isUnbounded(); ok {
		return unboundedRankSet(why)
	}
	var out rankSet
	for _, t := range shape {
		cur := rankSet{{constPart: t.constPart, localC: maps.Clone(t.localC)}}
		for fk, coeff := range t.fields {
			var sub rankSet
			switch fk.kind {
			case fieldKeyRecv:
				if fieldMap != nil {
					if fr, ok := fieldMap[fk.field]; ok {
						sub = fr
					}
				}
				if sub == nil {
					sub = fallback
				}
			case fieldKeyCapture:
				if captureMap != nil {
					if cr, ok := captureMap[fk.capture]; ok {
						sub = cr
					}
				}
				if sub == nil {
					sub = unboundedRankSet("unknown captured variable rank")
				}
			default:
				sub = fallback
			}
			for range coeff {
				cur = rankSetAdd(cur, sub)
			}
		}
		out = rankSetJoin(out, cur)
	}
	return out
}

// evalRawExpr evaluates expression e in env without implicit interface-boxing
// overhead, returning its rankSet and any tracked per-field rank map.
func (w *rankWalker) evalRawExpr(e ast.Expr, env *rankEnv) (rankSet, map[string]rankSet) {
	if e == nil {
		return zeroRankSet(), nil
	}
	if w.pv.info.Types[e].IsNil() {
		return zeroRankSet(), nil
	}
	switch e := e.(type) {
	case *ast.BasicLit:
		return zeroRankSet(), nil
	case *ast.Ident:
		obj := w.pv.info.Uses[e]
		switch obj := obj.(type) {
		case *types.Func:
			// Named function used as a function value!
			return w.namedFuncValueRank(obj), nil
		case *types.Var:
			if obj.Parent() == w.pv.pass.Pkg.Scope() {
				if !holdsCode(obj.Type(), map[types.Type]bool{}) {
					return zeroRankSet(), nil
				}
				return unboundedRankSet(fmt.Sprintf("package-level variable %s holds a callable value", obj.Name())), nil
			}
			// Check if this is a captured variable from the enclosing function of an escaping literal.
			if w.outerBody != nil && (obj.Pos() < w.litStart || obj.Pos() >= w.litEnd) {
				if !holdsCode(obj.Type(), map[types.Type]bool{}) {
					return zeroRankSet(), nil
				}
				if w.outerAssign[obj] || w.outerAddr[obj] {
					return unboundedRankSet(fmt.Sprintf("captured variable %s is reassigned or addressed", obj.Name())), nil
				}
				if w.pv.isMutableCallableContainer(obj.Type()) {
					return unboundedRankSet(fmt.Sprintf("captured variable %s reaches mutable callable memory", obj.Name())), nil
				}
				return fieldRankSet(fieldKey{kind: fieldKeyCapture, capture: obj}), nil
			}
			if rs, ok := env.vars[obj]; ok {
				return rs, env.fields[obj]
			}
			if !holdsCode(obj.Type(), map[types.Type]bool{}) {
				return zeroRankSet(), nil
			}
			return unboundedRankSet(fmt.Sprintf("variable %s has unknown callable rank", obj.Name())), nil
		default:
			return zeroRankSet(), nil
		}
	case *ast.SelectorExpr:
		if s := w.pv.info.Selections[e]; s != nil {
			switch s.Kind() {
			case types.MethodVal:
				// Method value x.M used as a function value!
				m, _ := s.Obj().(*types.Func)
				xRank, xFields := w.evalExprWithFields(e.X, env)
				return w.methodValueRank(m, s.Recv(), xRank, xFields), nil
			case types.MethodExpr:
				return unboundedRankSet("method expression"), nil
			case types.FieldVal:
				return w.evalFieldSelect(e, s, env), nil
			}
		}
		// Package-qualified identifier (pkg.Func or pkg.Var).
		if obj := w.pv.info.Uses[e.Sel]; obj != nil {
			switch obj := obj.(type) {
			case *types.Func:
				return w.namedFuncValueRank(obj), nil
			case *types.Var:
				if !holdsCode(obj.Type(), map[types.Type]bool{}) {
					return zeroRankSet(), nil
				}
				return unboundedRankSet(fmt.Sprintf("package-level variable %s.%s holds a callable value", e.X, obj.Name())), nil
			}
		}
		return zeroRankSet(), nil
	case *ast.FuncLit:
		// Escaping function literal (in-place calls are intercepted in evalCall).
		node := rankNode{kind: rankNodeLit, lit: e}
		shape, ok := w.r.shapes[node]
		if !ok {
			return zeroRankSet(), nil
		}
		// Substitute captured variables using current env!
		capMap := map[*types.Var]rankSet{}
		for _, t := range shape {
			for fk := range t.fields {
				if fk.kind == fieldKeyCapture && fk.capture != nil {
					if rs, has := env.vars[fk.capture]; has {
						capMap[fk.capture] = rs
					} else if w.outerBody != nil && (fk.capture.Pos() < w.litStart || fk.capture.Pos() >= w.litEnd) {
						capMap[fk.capture] = fieldRankSet(fk)
					} else {
						capMap[fk.capture] = unboundedRankSet(fmt.Sprintf("captured variable %s has unknown rank", fk.capture.Name()))
					}
				}
			}
		}
		return substituteNodeShape(shape, zeroRankSet(), nil, capMap), nil
	case *ast.CompositeLit:
		ct := w.pv.info.TypeOf(e)
		if ct == nil {
			return zeroRankSet(), nil
		}
		if u, isStruct := ct.Underlying().(*types.Struct); isStruct {
			fm := map[string]rankSet{}
			overall := zeroRankSet()
			for i, elt := range e.Elts {
				var fieldName string
				var valExpr ast.Expr
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					if id, ok := kv.Key.(*ast.Ident); ok {
						fieldName = id.Name
					}
					valExpr = kv.Value
				} else if i < u.NumFields() {
					fieldName = u.Field(i).Name()
					valExpr = elt
				}
				er := w.evalExpr(valExpr, env)
				if fieldName != "" {
					fm[fieldName] = er
				}
				if !er.equal(zeroRankSet()) || holdsCode(w.pv.info.TypeOf(valExpr), map[types.Type]bool{}) {
					overall = rankSetJoin(overall, er)
				}
			}
			// Any omitted callable fields are nil (rank 0).
			for i := range u.NumFields() {
				fn := u.Field(i).Name()
				if _, set := fm[fn]; !set {
					fm[fn] = zeroRankSet()
				}
			}
			return overall, fm
		}
		// Slice/array/map literal.
		overall := zeroRankSet()
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				kr := w.evalExpr(kv.Key, env)
				vr := w.evalExpr(kv.Value, env)
				if !kr.equal(zeroRankSet()) || holdsCode(w.pv.info.TypeOf(kv.Key), map[types.Type]bool{}) {
					overall = rankSetJoin(overall, kr)
				}
				if !vr.equal(zeroRankSet()) || holdsCode(w.pv.info.TypeOf(kv.Value), map[types.Type]bool{}) {
					overall = rankSetJoin(overall, vr)
				}
			} else {
				er := w.evalExpr(elt, env)
				if !er.equal(zeroRankSet()) || holdsCode(w.pv.info.TypeOf(elt), map[types.Type]bool{}) {
					overall = rankSetJoin(overall, er)
				}
			}
		}
		return overall, nil
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return w.evalExprWithFields(e.X, env)
		}
		if e.Op == token.ARROW {
			w.evalExpr(e.X, env)
			if holdsCode(w.pv.info.TypeOf(e), map[types.Type]bool{}) {
				return unboundedRankSet("callable value received from a channel"), nil
			}
			return zeroRankSet(), nil
		}
		return w.evalExpr(e.X, env), nil
	case *ast.StarExpr:
		rs, fm := w.evalExprWithFields(e.X, env)
		if !holdsCode(w.pv.info.TypeOf(e), map[types.Type]bool{}) {
			return zeroRankSet(), nil
		}
		return rs, fm
	case *ast.IndexExpr:
		xRank := w.evalExpr(e.X, env)
		w.evalExpr(e.Index, env)
		if !holdsCode(w.pv.info.TypeOf(e), map[types.Type]bool{}) {
			return zeroRankSet(), nil
		}
		return xRank, nil
	case *ast.SliceExpr:
		xRank := w.evalExpr(e.X, env)
		w.evalExpr(e.Low, env)
		w.evalExpr(e.High, env)
		w.evalExpr(e.Max, env)
		if !holdsCode(w.pv.info.TypeOf(e), map[types.Type]bool{}) {
			return zeroRankSet(), nil
		}
		return xRank, nil
	case *ast.BinaryExpr:
		w.evalExpr(e.X, env)
		w.evalExpr(e.Y, env)
		return zeroRankSet(), nil
	case *ast.TypeAssertExpr:
		xr := w.evalExpr(e.X, env)
		if !holdsCode(w.pv.info.TypeOf(e), map[types.Type]bool{}) {
			return zeroRankSet(), nil
		}
		return xr, nil
	case *ast.CallExpr:
		vals := w.evalCall(e, env)
		if len(vals) > 0 {
			return vals[0], nil
		}
		return zeroRankSet(), nil
	case *ast.IndexListExpr:
		if inst := explicitInstance(w.pv.info, e); inst != nil {
			return w.namedFuncValueRank(inst), nil
		}
		return zeroRankSet(), nil
	}
	return zeroRankSet(), nil
}

// evalFieldSelect computes the symbolic rank of selecting struct field e,
// enforcing Rule 3 immutability for pointer receivers and D3 valRecvOnly for
// value receivers.
func (w *rankWalker) evalFieldSelect(e *ast.SelectorExpr, sel *types.Selection, env *rankEnv) rankSet {
	ft := w.pv.info.TypeOf(e)
	if !holdsCode(ft, map[types.Type]bool{}) {
		w.evalExpr(e.X, env)
		return zeroRankSet()
	}

	// Case 1: Selecting a field (direct or nested inline) of the method's own receiver `r.a.f`.
	if w.recvVar != nil && !w.assigned[w.recvVar] && !w.addressed[w.recvVar] {
		if chain, ok := recvFieldChain(w.pv.info, e, w.recvVar); ok {
			return w.evalReceiverFieldChain(e, chain)
		}
	}

	// Case 2: Selecting a field of a parameter `p.f` (for static helper methods like `d.flush()`).
	if id, ok := ast.Unparen(e.X).(*ast.Ident); ok {
		if v, ok := w.pv.info.Uses[id].(*types.Var); ok {
			if pIdx, isParam := w.paramIndex[v]; isParam && v != w.recvVar && !w.assigned[v] && !w.addressed[v] {
				// If p is a *S with immutable non-container field f, preserve paramField so a static
				// caller passing its own receiver `flush(e)` avoids a false self-loop (S2-1).
				if elem, isPtr := ptrElem(v.Type()); isPtr && len(sel.Index()) == 1 && !w.pv.isMutableCallableContainer(ft) {
					if ok, _ := w.pv.immutableStructField(elem, sel.Index()[0]); ok {
						return fieldRankSet(fieldKey{kind: fieldKeyParam, paramIdx: pIdx, field: e.Sel.Name})
					}
				}
				// Otherwise, by S-check 1, field extracted from param p gets 1*r_p
				// (or unbounded if p was invalidated by D1).
				return env.vars[v]
			}
			// Non-param local struct with tracked per-field ranks.
			if fm := env.fields[v]; fm != nil {
				if fr, has := fm[e.Sel.Name]; has {
					return fr
				}
			}
		}
	}

	// General case: evaluate base expression. If base is a pointer to a non-immutable
	// struct field (e.g., mutable *Box), env.vars[base] is already invalidated on mutation,
	// and before mutation its rank bounds its reachable callables.
	xr, fm := w.evalExprWithFields(e.X, env)
	if fm != nil {
		if fr, has := fm[e.Sel.Name]; has {
			return fr
		}
	}
	return xr
}

type fieldStep struct {
	sel   *types.Selection
	name  string
	index []int
}

// recvFieldChain extracts the chain of field selections from recvVar to e (e.g. r.a.w).
func recvFieldChain(info *types.Info, e *ast.SelectorExpr, recvVar *types.Var) ([]fieldStep, bool) {
	var rev []fieldStep
	cur := ast.Expr(e)
	for {
		cur = ast.Unparen(cur)
		selExpr, ok := cur.(*ast.SelectorExpr)
		if !ok {
			if id, ok := cur.(*ast.Ident); ok && info.Uses[id] == recvVar && len(rev) > 0 {
				slices.Reverse(rev)
				return rev, true
			}
			return nil, false
		}
		s := info.Selections[selExpr]
		if s == nil || s.Kind() != types.FieldVal {
			return nil, false
		}
		rev = append(rev, fieldStep{sel: s, name: selExpr.Sel.Name, index: s.Index()})
		cur = selExpr.X
	}
}

// evalReceiverFieldChain handles `r.f` (and inline `r.a.f`) on the method's own receiver.
func (w *rankWalker) evalReceiverFieldChain(e *ast.SelectorExpr, chain []fieldStep) rankSet {
	// S2-1: A field whose type reaches mutable callable memory (e.g. []Fn,
	// map[K]Fn, *Fn, [1]*Fn, *mutableStruct) shares backing storage even if the
	// field header is never reassigned or copied by value.
	if w.pv.isMutableCallableContainer(w.pv.info.TypeOf(e)) {
		return unboundedRankSet(fmt.Sprintf("field %s reaches mutable callable memory", types.ExprString(e)))
	}
	var allIdx []int
	var names []string
	for _, step := range chain {
		allIdx = append(allIdx, step.index...)
		names = append(names, step.name)
	}
	fieldPath := strings.Join(names, ".")

	if w.recvIsPtr {
		// Pointer receiver: requires full Rule 3 immutability at every step,
		// and must not cross a pointer field along the path.
		elem, _ := ptrElem(w.recvType)
		if ok, why := w.checkPathImmutableWhy(elem, allIdx); !ok {
			return unboundedRankSet(why)
		}
		return fieldRankSet(fieldKey{kind: fieldKeyRecv, field: fieldPath})
	}
	// Value receiver `(s S) M()`: direct & inline-struct fields are frozen in a
	// value conversion `S{...}` (D3), while pointer conversion `*S` needs Rule 3
	// on every step. Once a chain crosses a pointer field, every step behind
	// that pointer (both intermediate and final) lives on the heap and must
	// satisfy Rule 3 immutability unconditionally (R4).
	cur := w.recvType
	crossedPtr := false
	for _, idx := range allIdx {
		if el, isPtr := ptrElem(cur); isPtr {
			crossedPtr = true
			cur = el
		}
		if ok, why := w.pv.immutableStructField(cur, idx); !ok {
			if crossedPtr {
				return unboundedRankSet(why)
			}
			w.valRecvOnly = true
			if w.valRecvWhy == "" {
				w.valRecvWhy = why
			}
		}
		u, ok := cur.Underlying().(*types.Struct)
		if !ok || idx >= u.NumFields() {
			return unboundedRankSet(fmt.Sprintf("field %s is behind mutable pointer", types.ExprString(e)))
		}
		cur = u.Field(idx).Type()
	}
	return fieldRankSet(fieldKey{kind: fieldKeyRecv, field: fieldPath})
}

func (w *rankWalker) checkPathImmutableWhy(base types.Type, index []int) (bool, string) {
	cur := base
	for _, idx := range index {
		if _, isPtr := ptrElem(cur); isPtr {
			return false, "field is reached through a pointer field"
		}
		if ok, why := w.pv.immutableStructField(cur, idx); !ok {
			return false, why
		}
		u, ok := cur.Underlying().(*types.Struct)
		if !ok || idx >= u.NumFields() {
			return false, "not a struct field"
		}
		cur = u.Field(idx).Type()
	}
	return true, ""
}

func derefUnalias(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	t = types.Unalias(t)
	if elem, isPtr := ptrElem(t); isPtr {
		return types.Unalias(elem)
	}
	return t
}

func isVarRoot(info *types.Info, e ast.Expr, target *types.Var) bool {
	e = ast.Unparen(e)
	if id, ok := e.(*ast.Ident); ok {
		return info.Uses[id] == target
	}
	return false
}

func (w *rankWalker) namedFuncValueRank(fn *types.Func) rankSet {
	origin := w.pv.originOf(fn)
	if origin.Pkg() == w.pv.pass.Pkg {
		node := rankNode{kind: rankNodeFunc, fn: origin}
		if shape, ok := w.r.shapes[node]; ok {
			return shape
		}
		return zeroRankSet()
	}
	// Imported or trusted function used as a function value (pure Go, no Z3 checks).
	if fi := w.pv.importedContract(origin); fi != nil && fi.imported != nil && fi.imported.Rank.Known {
		if fi.imported.Rank.Unbounded {
			return unboundedRankSet(fi.imported.Rank.Reason)
		}
		return rankSet{{constPart: fi.imported.Rank.Overhead}}
	}
	if entry := w.pv.entryFor(origin.FullName()); entry != nil {
		dem := w.pv.trustedEntryCallDemand(entry, origin, nil)
		if len(dem) == 0 {
			return zeroRankSet()
		}
		if ok, why := dem.isUnbounded(); ok {
			return unboundedRankSet(why)
		}
		return rankSet{{constPart: 1}}
	}
	return unboundedRankSet(fmt.Sprintf("%s has no contract", origin.Name()))
}

// methodValueRank computes the symbolic rank of a method value x.M, combining
// the receiver's fields with the method's local or imported conversion overhead.
func (w *rankWalker) methodValueRank(m *types.Func, recvType types.Type, xRank rankSet, xFields map[string]rankSet) rankSet {
	if isIfaceMethod(m) {
		return xRank
	}
	origin := w.pv.originOf(m)
	sig := origin.Type().(*types.Signature)
	_, recvIsPtr := ptrElem(sig.Recv().Type())
	if origin.Pkg() == w.pv.pass.Pkg {
		node := rankNodeForType(sig.Recv().Type())
		shape, ok := w.r.shapes[node]
		if !ok {
			return zeroRankSet()
		}
		return substituteNodeShape(shape, xRank, xFields, nil)
	}
	if fi := w.pv.importedContract(origin); fi != nil && fi.imported != nil && fi.imported.Rank.Known {
		rf := fi.imported.Rank
		if rf.Unbounded {
			return unboundedRankSet(rf.Reason)
		}
		if recvIsPtr && rf.ValRecvOnly {
			return unboundedRankSet(rf.Reason)
		}
		if len(rf.Demand) == 0 {
			return zeroRankSet()
		}
		var out rankSet
		for _, dt := range rf.Demand {
			term := rankSet{{constPart: rf.Overhead}}
			for fieldName, coeff := range dt.Fields {
				fr := xRank
				if xFields != nil {
					if exact, has := xFields[fieldName]; has {
						fr = exact
					}
				}
				for range coeff {
					term = rankSetAdd(term, fr)
				}
			}
			out = rankSetJoin(out, term)
		}
		return out
	}
	if entry := w.pv.entryFor(origin.FullName()); entry != nil {
		dem := w.pv.trustedEntryCallDemand(entry, origin, nil)
		if len(dem) == 0 {
			return zeroRankSet()
		}
		if ok, why := dem.isUnbounded(); ok {
			return unboundedRankSet(why)
		}
		return rankSet{{constPart: 1}}
	}
	return unboundedRankSet(fmt.Sprintf("%s has no contract", origin.Name()))
}

// bindFuncLitParams extracts parameter variables from lit in positional order
// (using nil for unnamed parameters) and reports whether lit is variadic.
func bindFuncLitParams(info *types.Info, lit *ast.FuncLit) ([]*types.Var, bool) {
	var params []*types.Var
	if lit.Type.Params != nil {
		for _, field := range lit.Type.Params.List {
			if len(field.Names) == 0 {
				params = append(params, nil)
				continue
			}
			for _, name := range field.Names {
				v, _ := info.Defs[name].(*types.Var)
				params = append(params, v)
			}
		}
	}
	sig, _ := info.TypeOf(lit).(*types.Signature)
	return params, sig != nil && sig.Variadic()
}

// argRankForParam returns the rank bound to parameter i, joining all packed
// variadic arguments when variadic is true and i is the final parameter (R1).
func argRankForParam(i int, params []*types.Var, variadic bool, argRanks []rankSet) rankSet {
	p := params[i]
	if p == nil || !holdsCode(p.Type(), map[types.Type]bool{}) {
		return zeroRankSet()
	}
	if variadic && i == len(params)-1 {
		rs := zeroRankSet()
		for k := i; k < len(argRanks); k++ {
			rs = rankSetJoin(rs, argRanks[k])
		}
		return rs
	}
	if i < len(argRanks) {
		return argRanks[i]
	}
	return zeroRankSet()
}

// evalInPlaceLit evaluates a direct or callback-handed in-place function
// literal inline with its argument ranks, isolating its own defer stack.
func (w *rankWalker) evalInPlaceLit(lit *ast.FuncLit, argRanks []rankSet, env *rankEnv) []rankSet {
	// Bind literal parameters to argument ranks in env (restoring after).
	params, variadic := bindFuncLitParams(w.pv.info, lit)
	saved := map[*types.Var]rankSet{}
	savedFields := map[*types.Var]map[string]rankSet{}
	for i, p := range params {
		if p == nil {
			continue
		}
		if prev, ok := env.vars[p]; ok {
			saved[p] = prev
		}
		if prevF, ok := env.fields[p]; ok {
			savedFields[p] = prevF
		}
		delete(env.fields, p)
		env.vars[p] = argRankForParam(i, params, variadic, argRanks)
	}
	var results []*types.Var
	if lit.Type.Results != nil {
		for _, field := range lit.Type.Results.List {
			if len(field.Names) == 0 {
				results = append(results, nil)
			} else {
				for _, name := range field.Names {
					v, _ := w.pv.info.Defs[name].(*types.Var)
					results = append(results, v)
					if v != nil {
						if prev, ok := env.vars[v]; ok {
							saved[v] = prev
						}
						if prevF, ok := env.fields[v]; ok {
							savedFields[v] = prevF
						}
						delete(env.fields, v)
						env.vars[v] = zeroRankSet()
					}
				}
			}
		}
	}
	savedRet := w.returnRanks
	savedResults := w.results
	savedDeferred := env.deferred
	savedConts := w.loopContinues
	savedBrks := w.breakTargets
	env.deferred = nil
	w.loopContinues = nil
	w.breakTargets = nil
	w.results = results
	w.returnRanks = make([]rankSet, len(results))
	w.walkStmts(lit.Body.List, env)
	w.runDeferred(env)
	res := w.returnRanks
	w.returnRanks = savedRet
	w.results = savedResults
	env.deferred = savedDeferred
	w.loopContinues = savedConts
	w.breakTargets = savedBrks
	for _, p := range params {
		if p == nil {
			continue
		}
		if prev, ok := saved[p]; ok {
			env.vars[p] = prev
		} else {
			delete(env.vars, p)
		}
		if prevF, ok := savedFields[p]; ok {
			env.fields[p] = prevF
		} else {
			delete(env.fields, p)
		}
	}
	for _, v := range results {
		if v == nil {
			continue
		}
		if prev, ok := saved[v]; ok {
			env.vars[v] = prev
		} else {
			delete(env.vars, v)
		}
		if prevF, ok := savedFields[v]; ok {
			env.fields[v] = prevF
		} else {
			delete(env.fields, v)
		}
	}
	for i := range res {
		if len(res[i]) == 0 {
			res[i] = zeroRankSet()
		}
	}
	return res
}

// evalCallArgs evaluates call.Args, expanding a single multi-return call
// argument (f(pair())) into its tuple elements (R5).
func (w *rankWalker) evalCallArgs(call *ast.CallExpr, handedSet map[ast.Expr]bool, env *rankEnv) ([]rankSet, []map[string]rankSet, []types.Type) {
	if len(call.Args) == 1 {
		if tup, ok := w.pv.info.TypeOf(call.Args[0]).(*types.Tuple); ok && tup.Len() > 1 {
			vals := w.evalMulti(call.Args[0], tup.Len(), env)
			argRanks := make([]rankSet, tup.Len())
			argFields := make([]map[string]rankSet, tup.Len())
			argTypes := make([]types.Type, tup.Len())
			for i := range tup.Len() {
				argRanks[i] = vals[i]
				argTypes[i] = tup.At(i).Type()
			}
			return argRanks, argFields, argTypes
		}
	}
	argRanks := make([]rankSet, 0, len(call.Args))
	argFields := make([]map[string]rankSet, 0, len(call.Args))
	argTypes := make([]types.Type, 0, len(call.Args))
	for _, arg := range call.Args {
		if handedSet != nil && handedSet[arg] {
			if _, ok := ast.Unparen(arg).(*ast.FuncLit); ok {
				argRanks = append(argRanks, zeroRankSet())
				argFields = append(argFields, nil)
				argTypes = append(argTypes, w.pv.info.TypeOf(arg))
				continue
			}
		}
		ar, af := w.evalExprWithFields(arg, env)
		argRanks = append(argRanks, ar)
		argFields = append(argFields, af)
		argTypes = append(argTypes, w.pv.info.TypeOf(arg))
	}
	return argRanks, argFields, argTypes
}

// evalCall evaluates a call expression (type conversions, builtins with D1
// invalidation, static calls, in-place literals, recursive closures, and
// indirect calls) and returns the rankSets of its results.
func (w *rankWalker) evalCall(call *ast.CallExpr, env *rankEnv) []rankSet {
	tv := w.pv.info.Types[call.Fun]
	// Type conversion T(x).
	if tv.IsType() {
		if len(call.Args) == 1 {
			rs, fm := w.evalExprWithFields(call.Args[0], env)
			target := tv.Type
			from := w.pv.info.TypeOf(call.Args[0])
			if target != nil && from != nil && !types.IsInterface(from) {
				if iface, ok := target.Underlying().(*types.Interface); ok && iface.NumMethods() > 0 {
					return []rankSet{w.applyConcreteConversionRank(from, []*types.Interface{iface}, rs, fm)}
				}
			}
			return []rankSet{rs}
		}
		return []rankSet{zeroRankSet()}
	}
	// Builtin call.
	if tv.IsBuiltin() {
		id, _ := ast.Unparen(call.Fun).(*ast.Ident)
		w.evalCallArgs(call, nil, env)
		if id != nil {
			switch id.Name {
			case "append":
				// Reviewer reminder #1: EVERY append to a callable-reaching slice
				// invalidates mutable callable containers (no unaliased exemption).
				if len(call.Args) > 0 && sliceElemHoldsCode(w.pv.info.TypeOf(call.Args[0])) {
					w.invalidateMutableContainers(env, "append into callable-reaching slice")
					return []rankSet{unboundedRankSet("append into callable-reaching slice")}
				}
				return []rankSet{zeroRankSet()}
			case "copy":
				if len(call.Args) > 0 && sliceElemHoldsCode(w.pv.info.TypeOf(call.Args[0])) {
					w.invalidateMutableContainers(env, "copy into callable-reaching slice")
				}
				return []rankSet{zeroRankSet()}
			case "clear":
				if len(call.Args) > 0 && holdsCode(w.pv.info.TypeOf(call.Args[0]), map[types.Type]bool{}) {
					w.invalidateMutableContainers(env, "clear on callable-reaching container")
				}
				return nil
			case "make", "new":
				return []rankSet{zeroRankSet()}
			default:
				return []rankSet{zeroRankSet()}
			}
		}
		return []rankSet{zeroRankSet()}
	}

	// Direct in-place function literal call: func(...){...}(args...)
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
		argRanks, _, _ := w.evalCallArgs(call, nil, env)
		return w.evalInPlaceLit(lit, argRanks, env)
	}
	// Local variable bound to an in-place literal or recursive closure.
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		if v, ok := w.pv.info.Uses[id].(*types.Var); ok {
			if lit := w.boundLits[v]; lit != nil {
				argRanks, _, _ := w.evalCallArgs(call, nil, env)
				return w.evalInPlaceLit(lit, argRanks, env)
			}
			if rc := w.pv.closureVars[v]; rc != nil && rc.lit != nil {
				argRanks, _, _ := w.evalCallArgs(call, nil, env)
				return w.evalRecClosureCall(rc, argRanks, env)
			}
		}
	}

	// Static call to a named function or concrete method.
	if callee := w.pv.staticCalleeAt(call); callee != nil {
		return w.evalStaticCall(call, callee, env)
	}

	// Indirect call: interface method or function value!
	var funRank rankSet
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && isIfaceSelector(w.pv.info, sel) {
		funRank = w.evalExpr(sel.X, env)
	} else if w.recvVar != nil && w.isCallingFuncReceiver(call.Fun) {
		// Defined function type method `(f F) M(...)` calling `f(...)` or `(*f)(...)`:
		// invokes the underlying function value stored in the receiver, strictly below c_F.
		if w.recvIsPtr {
			elem, _ := ptrElem(w.recvType)
			if ok, why := w.pv.immutableDefinedFunc(elem); !ok {
				funRank = unboundedRankSet(why)
			} else {
				funRank = fieldRankSet(fieldKey{kind: fieldKeyRecv, field: "<func>"})
			}
		} else {
			if ok, why := w.pv.immutableDefinedFunc(w.recvType); !ok {
				w.valRecvOnly = true
				if w.valRecvWhy == "" {
					w.valRecvWhy = why
				}
			}
			funRank = fieldRankSet(fieldKey{kind: fieldKeyRecv, field: "<func>"})
		}
	} else {
		funRank = w.evalExpr(call.Fun, env)
	}
	total := funRank
	argRanks, _, _ := w.evalCallArgs(call, nil, env)
	for _, ar := range argRanks {
		if !ar.equal(zeroRankSet()) {
			total = rankSetAdd(total, ar)
		}
	}
	w.addDemand(total)
	w.invalidateIfIndirectModifies(call, env)

	// D1 rule 3: Return values of an indirect call ALWAYS get unbounded if they hold code!
	sig, _ := w.pv.info.TypeOf(call.Fun).Underlying().(*types.Signature)
	if sig == nil {
		return nil
	}
	out := make([]rankSet, sig.Results().Len())
	for i := range sig.Results().Len() {
		rt := sig.Results().At(i).Type()
		if holdsCode(rt, map[types.Type]bool{}) {
			out[i] = unboundedRankSet(fmt.Sprintf("callable value returned by indirect call %s", types.ExprString(call.Fun)))
		} else {
			out[i] = zeroRankSet()
		}
	}
	return out
}

// evalRecClosureCall walks a recursive local closure with bounded widening on
// self-call arguments, isolating its own defer stack.
func (w *rankWalker) evalRecClosureCall(rc *recClosure, argRanks []rankSet, env *rankEnv) []rankSet {
	// Walk recursive closure with bounded widening on self-calls.
	params, variadic := bindFuncLitParams(w.pv.info, rc.lit)
	savedBound := w.pv.closureVars[rc.variable]
	// Temporarily prevent infinite recursion by breaking direct self-calls with widening.
	// Walk closure body once with current argRanks; if it calls itself again, any rank
	// increase widens to unbounded.
	subEnv := env.clone()
	for i, p := range params {
		if p == nil {
			continue
		}
		subEnv.vars[p] = argRankForParam(i, params, variadic, argRanks)
	}
	_ = savedBound
	// Temporarily swap closureVars entry to nil so self-call doesn't infinitely recurse;
	// instead inspect self-call arguments in a small fixpoint.
	for iter := 0; iter < 4; iter++ {
		prevVars := maps.Clone(subEnv.vars)
		ast.Inspect(rc.lit.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok && w.pv.info.Uses[id] == rc.variable {
				callArgRanks, _, _ := w.evalCallArgs(c, nil, subEnv)
				for i, p := range params {
					if p != nil && holdsCode(p.Type(), map[types.Type]bool{}) {
						ar := argRankForParam(i, params, variadic, callArgRanks)
						subEnv.vars[p], _ = rankSetWiden(subEnv.vars[p], ar, fmt.Sprintf("recursive closure %s amplifies rank", rc.variable.Name()))
					}
				}
			}
			return true
		})
		same := true
		for _, p := range params {
			if p != nil && !subEnv.vars[p].equal(prevVars[p]) {
				same = false
				break
			}
		}
		if same {
			break
		}
	}
	// Now walk body once with converged parameter ranks (self-calls become no-ops since
	// their arg ranks are already folded into subEnv.vars).
	savedRC := w.pv.closureVars[rc.variable]
	w.pv.closureVars[rc.variable] = nil
	defer func() { w.pv.closureVars[rc.variable] = savedRC }()

	savedRet := w.returnRanks
	savedResults := w.results
	savedConts := w.loopContinues
	savedBrks := w.breakTargets
	subEnv.deferred = nil
	w.loopContinues = nil
	w.breakTargets = nil
	var results []*types.Var
	if rc.lit.Type.Results != nil {
		for _, field := range rc.lit.Type.Results.List {
			if len(field.Names) == 0 {
				results = append(results, nil)
			} else {
				for _, name := range field.Names {
					v, _ := w.pv.info.Defs[name].(*types.Var)
					results = append(results, v)
					if v != nil {
						subEnv.vars[v] = zeroRankSet()
					}
				}
			}
		}
	}
	w.results = results
	w.returnRanks = make([]rankSet, len(results))
	w.walkStmts(rc.lit.Body.List, subEnv)
	w.runDeferred(subEnv)
	res := w.returnRanks
	w.returnRanks = savedRet
	w.results = savedResults
	w.loopContinues = savedConts
	w.breakTargets = savedBrks
	env.joinFrom(subEnv)
	for i := range res {
		if len(res[i]) == 0 {
			res[i] = zeroRankSet()
		}
	}
	return res
}

func (w *rankWalker) evalStaticCall(call *ast.CallExpr, callee *types.Func, env *rankEnv) []rankSet {
	sig := callee.Type().(*types.Signature)
	var argRanks []rankSet
	var argFields []map[string]rankSet

	// Evaluate receiver first if method.
	if sig.Recv() != nil {
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
			rr, rf := w.evalExprWithFields(sel.X, env)
			argRanks = append(argRanks, rr)
			argFields = append(argFields, rf)
		}
	}
	// Identify handed callback args (in-place literals under calls / Calls,
	// including generic trusted functions like slices.SortFunc) so we don't
	// evaluate them as escaping literals.
	handedSet := map[ast.Expr]bool{}
	for _, h := range w.pv.rankHandedArgs(call) {
		handedSet[h] = true
	}
	callRanks, callFields, _ := w.evalCallArgs(call, handedSet, env)
	argRanks = append(argRanks, callRanks...)
	argFields = append(argFields, callFields...)

	return w.applyStaticCall(call, callee, argRanks, argFields, env)
}

// applyStaticCall folds formatted methods, handed callbacks, callee rank
// demand, D1 mutable-callable invalidation, and return ranks for a static call.
func (w *rankWalker) applyStaticCall(call *ast.CallExpr, callee *types.Func, argRanks []rankSet, argFields []map[string]rankSet, env *rankEnv) []rankSet {
	origin := w.pv.originOf(callee)
	sig := callee.Type().(*types.Signature)

	// 1. Fold formatted operands (fmt.Fprintf / Sprintf / Errorf String()/Error()
	// methods and D7 unbounded demand for unfolded/unknown formatted operands).
	argOff := 0
	if sig.Recv() != nil {
		argOff = 1
	}
	w.foldFormatDemand(call, argRanks, argFields, argOff, env)

	// 2. Fold handed callback arguments (calls / Calls, e.g. slices.SortFunc, each).
	handed := w.pv.rankHandedArgs(call)
	if len(handed) > 0 {
		w.foldHandedCallbacks(call, callee, handed, argRanks, env)
	}

	// 3. Apply the callee's own demand and compute its return ranks (pure Go, no Z3).
	var retRanks []rankSet
	var imported *funcInfo
	if origin.Pkg() != w.pv.pass.Pkg {
		if !isGeneric(origin) {
			imported = w.pv.importedContract(origin)
		} else if made := w.pv.instanceOf[callee]; made != nil {
			imported = w.pv.instantiatedVerifiedContract(callee, made)
		}
	}
	entry := w.pv.entryFor(origin.FullName())

	switch {
	case errorConstructor(origin):
		// errors.New / fmt.Errorf: returns concrete stdlib error (rank 0).
		retRanks = make([]rankSet, sig.Results().Len())
		for i := range retRanks {
			retRanks[i] = zeroRankSet()
		}
	case origin.Pkg() == w.pv.pass.Pkg && w.r.funcs[origin] != nil:
		// Same-package function/method! If it also has a trust entry (such as
		// a stub body with a trust entry in tests), join BOTH its body demand
		// and its trusted entry demand (matching findValueCallers).
		sum := w.r.funcs[origin]
		recvIsOurRecv := false
		if sig.Recv() != nil && w.recvVar != nil && !w.assigned[w.recvVar] && !w.addressed[w.recvVar] {
			if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && isVarRoot(w.pv.info, sel.X, w.recvVar) {
				if s := w.pv.info.Selections[sel]; s != nil && len(s.Index()) == 1 &&
					types.Identical(derefUnalias(sig.Recv().Type()), derefUnalias(w.recvType)) {
					_, calleeRecvPtr := ptrElem(sig.Recv().Type())
					if !w.recvIsPtr || calleeRecvPtr || !sum.valRecvOnly {
						recvIsOurRecv = true
					}
				}
			}
		}
		if recvIsOurRecv && sum.valRecvOnly && !w.recvIsPtr {
			w.valRecvOnly = true
			if w.valRecvWhy == "" {
				w.valRecvWhy = sum.valRecvWhy
			}
		}
		subDemand := w.substituteLocalRankSet(sum.demand, argRanks, argFields, recvIsOurRecv, sig)
		w.addDemand(subDemand)
		if entry != nil {
			if tDem := w.pv.trustedEntryCallDemand(entry, origin, argRanks); len(tDem) > 0 {
				w.addDemand(tDem)
			}
		}
		retRanks = make([]rankSet, sig.Results().Len())
		var tRet []rankSet
		if entry != nil {
			tRet = w.pv.trustedEntryReturnRanks(entry, origin, sig, argRanks)
		}
		for i := range retRanks {
			if !holdsCode(sig.Results().At(i).Type(), map[types.Type]bool{}) {
				retRanks[i] = zeroRankSet()
			} else {
				var rr rankSet
				if i < len(sum.returnRanks) {
					rr = sum.returnRanks[i]
				}
				rr = w.substituteLocalRankSet(rr, argRanks, argFields, recvIsOurRecv, sig)
				if i < len(tRet) {
					rr = rankSetJoin(rr, tRet[i])
				}
				if len(rr) == 0 {
					rr = zeroRankSet()
				}
				retRanks[i] = rr
			}
		}
		ownFn := w.pv.funcs[origin]
		if ownFn == nil || !ownFn.annotated() || w.pv.modifiesMutableCallable(ownFn) || (entry != nil && w.pv.entryModifiesMutableCallable(entry, origin)) {
			w.invalidateMutableContainers(env, fmt.Sprintf("call %s may modify mutable callable memory", origin.Name()))
		}
	case imported != nil && imported.imported != nil && imported.imported.Rank.Known:
		// Imported verified function/method!
		rf := imported.imported.Rank
		if rf.Unbounded {
			w.addDemand(unboundedRankSet(rf.Reason))
		} else {
			w.addDemand(w.substituteFactRankSet(rf.Demand, argRanks, argFields, sig))
		}
		retRanks = make([]rankSet, sig.Results().Len())
		for i := range retRanks {
			if !holdsCode(sig.Results().At(i).Type(), map[types.Type]bool{}) {
				retRanks[i] = zeroRankSet()
			} else if i < len(rf.ReturnUnbounded) && rf.ReturnUnbounded[i] {
				retRanks[i] = unboundedRankSet(rf.ReturnReasons[i])
			} else if i < len(rf.ReturnRanks) {
				retRanks[i] = w.substituteFactRankSet(rf.ReturnRanks[i], argRanks, argFields, sig)
			} else {
				retRanks[i] = unboundedRankSet(fmt.Sprintf("callable result of %s", origin.Name()))
			}
		}
		if w.pv.modifiesMutableCallable(imported) {
			w.invalidateMutableContainers(env, fmt.Sprintf("call %s may modify mutable callable memory", origin.Name()))
		}
	case entry != nil && !isGeneric(origin):
		// Trusted function or method (read directly from trustEntry, no Z3 checks)!
		dem := w.pv.trustedEntryCallDemand(entry, origin, argRanks)
		if len(dem) > 0 {
			w.addDemand(dem)
		}
		retRanks = w.pv.trustedEntryReturnRanks(entry, origin, sig, argRanks)
		if w.pv.entryModifiesMutableCallable(entry, origin) {
			w.invalidateMutableContainers(env, fmt.Sprintf("trusted call %s may modify mutable callable memory", origin.Name()))
		}
	case isGeneric(origin):
		if entry != nil {
			if genericRunsValues(entry) {
				w.addDemand(unboundedRankSet(fmt.Sprintf("%s is trusted and runs a callable parameter", origin.Name())))
			}
			retRanks = make([]rankSet, sig.Results().Len())
			for i := range retRanks {
				if holdsCode(sig.Results().At(i).Type(), map[types.Type]bool{}) {
					retRanks[i] = unboundedRankSet(fmt.Sprintf("callable result of generic %s", origin.Name()))
				} else {
					retRanks[i] = zeroRankSet()
				}
			}
			if w.pv.entryModifiesMutableCallable(entry, origin) {
				w.invalidateMutableContainers(env, fmt.Sprintf("generic call %s may modify mutable callable memory", origin.Name()))
			}
		} else {
			w.addDemand(unboundedRankSet(fmt.Sprintf("%s has no contract", origin.Name())))
			w.invalidateMutableContainers(env, fmt.Sprintf("call %s has no contract", origin.Name()))
		}
	default:
		// Uncontracted or unknown function.
		w.addDemand(unboundedRankSet(fmt.Sprintf("calls %s, which has no contract", origin.Name())))
		retRanks = make([]rankSet, sig.Results().Len())
		for i := range retRanks {
			if holdsCode(sig.Results().At(i).Type(), map[types.Type]bool{}) {
				retRanks[i] = unboundedRankSet(fmt.Sprintf("callable result of %s", origin.Name()))
			} else {
				retRanks[i] = zeroRankSet()
			}
		}
		w.invalidateMutableContainers(env, fmt.Sprintf("call %s has no contract", origin.Name()))
	}

	return retRanks
}

// rankHandedArgs returns callback argument expressions handed under calls or
// Calls clauses, including generic trusted functions like slices.SortFunc,
// without calling trustedContract (which triggers Z3 checks on uncalled entries).
func (pv *pkgVerifier) rankHandedArgs(call *ast.CallExpr) []ast.Expr {
	callee := pv.staticCalleeAt(call)
	if callee == nil {
		return nil
	}
	origin := pv.originOf(callee)
	origSig := origin.Type().(*types.Signature)
	// Check source-level Calls clauses on same-package or imported verified functions.
	if own := pv.sourceCallsOf(callee); own != nil && own.calls.len() > 0 {
		sig := callee.Type().(*types.Signature)
		bound, _ := bindArgs(pv.info, call, paramsOf(sig), sig.Variadic())
		var handed []ast.Expr
		for _, b := range bound {
			if !b.packed && own.calls.get(b.param) != nil {
				handed = append(handed, b.expr)
			}
		}
		return handed
	}
	entry := pv.entryFor(origin.FullName())
	if entry == nil || len(entry.calls) == 0 {
		return nil
	}
	var handed []ast.Expr
	for i := range origSig.Params().Len() {
		if i >= len(call.Args) {
			break
		}
		pname := origSig.Params().At(i).Name()
		if slices.ContainsFunc(entry.calls, func(c trustCall) bool { return c.name == pname }) {
			handed = append(handed, call.Args[i])
		}
	}
	return handed
}

type formattedMethodArg struct {
	method *types.Func
	argIdx int
}

// formattedMethodArgs returns each String or Error method that call may run by
// formatting its arguments, paired with the index of the formatted argument in
// call.Args (matching formattedMethods in formatting.go).
func (pv *pkgVerifier) formattedMethodArgs(call *ast.CallExpr) []formattedMethodArg {
	_, operands, ovs, wrapErrs, spread, ok := pv.callFormatOperands(call)
	if !ok || spread {
		return nil
	}
	var out []formattedMethodArg
	for i, e := range operands {
		t := pv.info.TypeOf(e)
		if t == nil || isError(t) {
			continue
		}
		plan := classifyFormatArg(t, ovs[i], wrapErrs)
		if plan.call != nil {
			out = append(out, formattedMethodArg{method: plan.call.method, argIdx: slices.Index(call.Args, e)})
		}
	}
	return out
}

// foldFormatDemand folds the rank demand of every formatted operand of call
// into w.demand (F8 + F47 D7/D8): concrete folded String/Error methods fold
// their callee demand; plain/%T/%p/* and stdlib-only errors add 0 demand;
// spread slices and any unfolded/unknown formatted operand (interfaces,
// Formatter, GoStringer, reflect.Value, promoted or nested methods, non-stdlib
// errors) emit unboundedRankSet. For unexported non-escaping variadic
// formatting forwarders W, args... demand is suppressed inside W and folded at
// W's call sites instead.
func (w *rankWalker) foldFormatDemand(call *ast.CallExpr, argRanks []rankSet, argFields []map[string]rankSet, argOff int, env *rankEnv) {
	_, operands, ovs, wrapErrs, spread, ok := w.pv.callFormatOperands(call)
	if ok {
		if spread && w.pv.isForwardedSpreadCall(w.obj, call) {
			return
		}
	} else {
		_, operands, ovs, wrapErrs, spread, ok = w.pv.forwardedCallOperands(call, w.obj)
		if !ok {
			return
		}
	}
	if spread {
		w.addDemand(unboundedRankSet("formats a variadic slice spread"))
		return
	}
	verified := false
	if w.obj != nil {
		fn := w.pv.funcs[w.obj]
		verified = fn != nil && fn.annotated() && w.pv.entryFor(fn.obj.FullName()) == nil
	} else {
		for _, fn := range w.pv.order {
			if fn.decl != nil && fn.decl.Body != nil && fn.decl.Pos() <= w.litStart && w.litEnd <= fn.decl.End() {
				verified = fn.annotated() && w.pv.entryFor(fn.obj.FullName()) == nil
				break
			}
		}
	}
	for i, e := range operands {
		t := w.pv.info.TypeOf(e)
		if t == nil {
			continue
		}
		plan := classifyFormatArg(t, ovs[i], wrapErrs)
		switch plan.kind {
		case opStar, opType, opPtrAddr:
			continue
		case opError:
			eo := w.pv.errorOriginAtCall(e, verified)
			if eo.known && len(eo.concrete) == 0 {
				continue
			}
			w.addDemand(unboundedRankSet(fmt.Sprintf("formats error %s", types.ExprString(e))))
			continue
		}
		if plan.why == "" && plan.call == nil {
			continue
		}
		if plan.why != "" {
			w.addDemand(unboundedRankSet(fmt.Sprintf("formats %s: %s", types.ExprString(e), plan.why)))
			continue
		}
		if plan.call != nil {
			argIdx := slices.Index(call.Args, e)
			var fmRanks []rankSet
			var fmFields []map[string]rankSet
			idx := argOff + argIdx
			if argIdx >= 0 && idx < len(argRanks) {
				fmRanks = []rankSet{argRanks[idx]}
				if idx < len(argFields) {
					fmFields = []map[string]rankSet{argFields[idx]}
				}
			} else {
				fmRanks = []rankSet{unboundedRankSet(fmt.Sprintf("formatted operand for %s", plan.call.method.Name()))}
			}
			w.foldCalleeDemand(plan.call.method, fmRanks, fmFields, env)
		}
	}
}

// foldCalleeDemand folds the rank demand of a formatted String/Error method fm
// invoked on argRanks[0] (and argFields[0]) into w.demand (F8).
func (w *rankWalker) foldCalleeDemand(fm *types.Func, argRanks []rankSet, argFields []map[string]rankSet, env *rankEnv) {
	origin := w.pv.originOf(fm)
	if origin.Pkg() == w.pv.pass.Pkg && w.r.funcs[origin] != nil {
		sum := w.r.funcs[origin]
		if len(sum.demand) > 0 {
			w.addDemand(w.substituteLocalRankSet(sum.demand, argRanks, argFields, false, origin.Type().(*types.Signature)))
		}
		return
	}
	if origin.Pkg() != w.pv.pass.Pkg && !isGeneric(origin) {
		if imp := w.pv.importedContract(origin); imp != nil && imp.imported != nil && imp.imported.Rank.Known {
			rf := imp.imported.Rank
			if rf.Unbounded {
				w.addDemand(unboundedRankSet(rf.Reason))
			} else if len(rf.Demand) > 0 {
				w.addDemand(w.substituteFactRankSet(rf.Demand, argRanks, argFields, origin.Type().(*types.Signature)))
			}
			return
		}
	}
	if entry := w.pv.entryFor(origin.FullName()); entry != nil {
		if recv := origin.Type().(*types.Signature).Recv(); recv != nil && holdsCode(recv.Type(), map[types.Type]bool{}) {
			if !slices.ContainsFunc(entry.runs, func(r trustFormula) bool { return r.text == recv.Name() }) {
				w.addDemand(unboundedRankSet(fmt.Sprintf("formatted method %s is trusted and its receiver %s holds code not listed under runs", origin.FullName(), recv.Name())))
				return
			}
		}
		if dem := w.pv.trustedEntryCallDemand(entry, origin, argRanks); len(dem) > 0 {
			w.addDemand(dem)
		}
		return
	}
	w.addDemand(unboundedRankSet(fmt.Sprintf("formatted method %s has no contract", origin.Name())))
}

// foldHandedCallbacks folds calls made through callback parameters (calls / Calls,
// e.g., slices.SortFunc(xs, func(a, b Fn) int { a(b) })).
func (w *rankWalker) foldHandedCallbacks(call *ast.CallExpr, callee *types.Func, handed []ast.Expr, argRanks []rankSet, env *rankEnv) {
	handedSet := map[ast.Expr]bool{}
	for _, h := range handed {
		handedSet[h] = true
	}
	// Compute the join of ranks of all non-callback arguments that hold code
	// (e.g. `xs` in `slices.SortFunc(xs, cmp)` -> 1*r_xs).
	sig := callee.Type().(*types.Signature)
	recvOff := 0
	if sig.Recv() != nil {
		recvOff = 1
	}
	elemRank := zeroRankSet()
	hasCodeArg := false
	for i, arg := range call.Args {
		if handedSet[arg] {
			continue
		}
		if holdsCode(w.pv.info.TypeOf(arg), map[types.Type]bool{}) || (recvOff+i < len(argRanks) && !argRanks[recvOff+i].equal(zeroRankSet())) {
			hasCodeArg = true
			if recvOff+i < len(argRanks) {
				elemRank = rankSetJoin(elemRank, argRanks[recvOff+i])
			}
		}
	}
	if sig.Recv() != nil && len(argRanks) > 0 && holdsCode(sig.Recv().Type(), map[types.Type]bool{}) {
		hasCodeArg = true
		elemRank = rankSetJoin(elemRank, argRanks[0])
	}

	for _, h := range handed {
		cbSig, _ := w.pv.info.TypeOf(h).Underlying().(*types.Signature)
		var cbArgRanks []rankSet
		if cbSig != nil {
			for p := range cbSig.Params().Variables() {
				if holdsCode(p.Type(), map[types.Type]bool{}) {
					if hasCodeArg {
						cbArgRanks = append(cbArgRanks, elemRank)
					} else {
						cbArgRanks = append(cbArgRanks, unboundedRankSet("callback parameter holds unknown code"))
					}
				} else {
					cbArgRanks = append(cbArgRanks, zeroRankSet())
				}
			}
		}
		switch handedFn, isLit := w.pv.handedFunc(h); {
		case isLit:
			lit := ast.Unparen(h).(*ast.FuncLit)
			w.evalInPlaceLit(lit, cbArgRanks, env)
		case handedFn != nil:
			// Named function or method value handed as callback.
			if handedFn.Origin().Pkg() == w.pv.pass.Pkg && w.r.funcs[handedFn.Origin()] != nil {
				sum := w.r.funcs[handedFn.Origin()]
				callArgs := cbArgRanks
				if handedFn.Type().(*types.Signature).Recv() != nil {
					var recvRank rankSet = zeroRankSet()
					if sel, ok := ast.Unparen(h).(*ast.SelectorExpr); ok {
						recvRank = w.evalExpr(sel.X, env)
					}
					callArgs = append([]rankSet{recvRank}, cbArgRanks...)
				}
				w.addDemand(w.substituteLocalRankSet(sum.demand, callArgs, nil, false, handedFn.Type().(*types.Signature)))
			} else if fn := w.pv.importedContract(handedFn.Origin()); fn != nil && fn.imported != nil && fn.imported.Rank.Known {
				if fn.imported.Rank.Unbounded {
					w.addDemand(unboundedRankSet(fn.imported.Rank.Reason))
				} else {
					w.addDemand(w.substituteFactRankSet(fn.imported.Rank.Demand, cbArgRanks, nil, handedFn.Type().(*types.Signature)))
				}
			} else if entry := w.pv.entryFor(handedFn.Origin().FullName()); entry != nil {
				if dem := w.pv.trustedEntryCallDemand(entry, handedFn.Origin(), cbArgRanks); len(dem) > 0 {
					w.addDemand(dem)
				}
			} else {
				w.addDemand(unboundedRankSet(fmt.Sprintf("hands %s to %s, which calls it", handedFn.Name(), callee.Name())))
			}
		default:
			// Arbitrary function value expression passed as callback (e.g. `each(xs, s)`).
			cbRank := w.evalExpr(h, env)
			total := cbRank
			for _, ar := range cbArgRanks {
				if !ar.equal(zeroRankSet()) {
					total = rankSetAdd(total, ar)
				}
			}
			w.addDemand(total)
		}
	}
}

// substituteLocalRankSet instantiates a same-package callee's symbolic rankSet
// with actual argument ranks and per-field maps at a static call site.
func (w *rankWalker) substituteLocalRankSet(rs rankSet, argRanks []rankSet, argFields []map[string]rankSet, recvIsOurRecv bool, calleeSig *types.Signature) rankSet {
	if len(rs) == 0 {
		return nil
	}
	if ok, why := rs.isUnbounded(); ok {
		return unboundedRankSet(why)
	}
	var out rankSet
	for _, t := range rs {
		cur := rankSet{{constPart: t.constPart, localC: maps.Clone(t.localC)}}
		// Substitute parameter coefficients (check variadic slot FIRST so
		// multiple packed arguments after the first are never dropped, F5).
		varStart := -1
		if calleeSig != nil && calleeSig.Variadic() {
			varStart = calleeSig.Params().Len() - 1
			if calleeSig.Recv() != nil {
				varStart++
			}
		}
		for pIdx, coeff := range t.params {
			var ar rankSet
			if varStart >= 0 && pIdx == varStart {
				ar = zeroRankSet()
				for k := varStart; k < len(argRanks); k++ {
					ar = rankSetJoin(ar, argRanks[k])
				}
			} else if pIdx < len(argRanks) {
				ar = argRanks[pIdx]
			} else {
				ar = zeroRankSet()
			}
			for range coeff {
				cur = rankSetAdd(cur, ar)
			}
		}
		// Substitute field references (receiver fields or paramField).
		for fk, coeff := range t.fields {
			var fr rankSet
			switch fk.kind {
			case fieldKeyRecv:
				if recvIsOurRecv {
					fr = fieldRankSet(fk)
				} else if len(argFields) > 0 && argFields[0] != nil {
					if exact, ok := argFields[0][fk.field]; ok {
						fr = exact
					}
				}
				if fr == nil {
					if len(argRanks) > 0 {
						fr = argRanks[0]
					} else {
						fr = zeroRankSet()
					}
				}
			case fieldKeyParam:
				if fk.paramIdx == 0 && recvIsOurRecv {
					fr = fieldRankSet(fieldKey{kind: fieldKeyRecv, field: fk.field})
				} else if varStart >= 0 && fk.paramIdx == varStart {
					fr = zeroRankSet()
					for k := varStart; k < len(argRanks); k++ {
						fr = rankSetJoin(fr, argRanks[k])
					}
				} else if fk.paramIdx < len(argFields) && argFields[fk.paramIdx] != nil {
					if exact, ok := argFields[fk.paramIdx][fk.field]; ok {
						fr = exact
					}
				}
				if fr == nil {
					if fk.paramIdx < len(argRanks) {
						fr = argRanks[fk.paramIdx]
					} else {
						fr = zeroRankSet()
					}
				}
			default:
				fr = unboundedRankSet("unresolved field rank")
			}
			for range coeff {
				cur = rankSetAdd(cur, fr)
			}
		}
		out = rankSetJoin(out, cur)
	}
	return out
}

// substituteFactRankSet instantiates an imported callee's published RankTermFact
// slice with actual argument ranks and per-field maps at a static call site.
func (w *rankWalker) substituteFactRankSet(terms []RankTermFact, argRanks []rankSet, argFields []map[string]rankSet, calleeSig *types.Signature) rankSet {
	if len(terms) == 0 {
		return nil
	}
	varStart := -1
	if calleeSig != nil && calleeSig.Variadic() {
		varStart = calleeSig.Params().Len() - 1
		if calleeSig.Recv() != nil {
			varStart++
		}
	}
	var out rankSet
	for _, t := range terms {
		cur := rankSet{{constPart: t.Const}}
		for pIdx, coeff := range t.Params {
			var ar rankSet
			if varStart >= 0 && pIdx == varStart {
				ar = zeroRankSet()
				for k := varStart; k < len(argRanks); k++ {
					ar = rankSetJoin(ar, argRanks[k])
				}
			} else if pIdx < len(argRanks) {
				ar = argRanks[pIdx]
			} else {
				ar = zeroRankSet()
			}
			for range coeff {
				cur = rankSetAdd(cur, ar)
			}
		}
		for fieldName, coeff := range t.Fields {
			var fr rankSet
			if len(argFields) > 0 && argFields[0] != nil {
				if exact, ok := argFields[0][fieldName]; ok {
					fr = exact
				}
			}
			if fr == nil {
				if len(argRanks) > 0 {
					fr = argRanks[0]
				} else {
					fr = zeroRankSet()
				}
			}
			for range coeff {
				cur = rankSetAdd(cur, fr)
			}
		}
		out = rankSetJoin(out, cur)
	}
	return out
}

// trustedEntryCallDemand implements D2's rule for trusted entries with runs + asserts
// directly from trustEntry (without calling trustedContract / triggering Z3 checks).
func (pv *pkgVerifier) trustedEntryCallDemand(entry *trustEntry, origin *types.Func, argRanks []rankSet) rankSet {
	if entry == nil || len(entry.runs) == 0 {
		return nil
	}
	sig := origin.Type().(*types.Signature)
	var params []*types.Var
	if sig.Recv() != nil {
		params = append(params, sig.Recv())
	}
	for p := range sig.Params().Variables() {
		params = append(params, p)
	}
	runsNames := map[string]bool{}
	for _, r := range entry.runs {
		runsNames[r.text] = true
	}
	callsNames := map[string]bool{}
	for _, c := range entry.calls {
		callsNames[c.name] = true
	}
	asserts, _ := pv.assertsClaim(entry, sig, origin.Pkg())

	var out rankSet
	for i, param := range params {
		if !runsNames[param.Name()] || callsNames[param.Name()] {
			continue
		}
		callable := holdsCallable(pv, param.Type(), map[types.Type]bool{})
		emptyIface := reachesEmptyInterface(param.Type(), map[types.Type]bool{})
		if !callable && !emptyIface {
			continue
		}
		reasonForParam := func() string {
			if what := pv.callableIn(param.Type(), map[types.Type]bool{}); what != "" {
				return fmt.Sprintf("is trusted and runs what %s holds, which can be %s", param.Name(), what)
			}
			return fmt.Sprintf("is trusted and runs what %s holds", param.Name())
		}
		// Trusted method receiver under runs: receiver is a foreign struct, not Rule-3-immutable.
		if sig.Recv() != nil && i == 0 {
			return unboundedRankSet(reasonForParam())
		}
		// If param reaches an interface (including any), asserts MUST explicitly list param.
		if reachesInterface(param.Type(), map[types.Type]bool{}) {
			dests, ok := asserts[param]
			if !ok {
				return unboundedRankSet(reasonForParam())
			}
			// An empty interface (`any`) with `asserts: {p: []}` runs no methods at all.
			if !callable && len(dests) == 0 {
				continue
			}
		}
		// Check that no method of any reached interface / asserted interface (or
		// reachable func type) takes a callable parameter.
		if badMethod := reachedMethodTakesCode(param.Type(), asserts[param]); badMethod != "" {
			return unboundedRankSet(fmt.Sprintf("%s may invoke %s with a callable argument", origin.Name(), badMethod))
		}
		if argRanks == nil {
			out = rankSetJoin(out, paramRankSet(i))
		} else if i < len(argRanks) {
			out = rankSetJoin(out, argRanks[i])
		} else if sig.Variadic() {
			for k := i; k < len(argRanks); k++ {
				out = rankSetJoin(out, argRanks[k])
			}
		}
	}
	return out
}

// entryModifiesMutableCallable checks whether a trustEntry's modifies list may
// write mutable callable memory without parsing formulas or running Z3.
func (pv *pkgVerifier) entryModifiesMutableCallable(entry *trustEntry, origin *types.Func) bool {
	if entry == nil {
		return true
	}
	if len(entry.modifies) == 0 {
		return false
	}
	sig := origin.Type().(*types.Signature)
	paramByName := map[string]*types.Var{}
	if sig.Recv() != nil {
		paramByName[sig.Recv().Name()] = sig.Recv()
	}
	for p := range sig.Params().Variables() {
		paramByName[p.Name()] = p
	}
	for _, m := range entry.modifies {
		root := m.text
		if i := strings.IndexAny(root, ".["); i >= 0 {
			root = root[:i]
		}
		p := paramByName[root]
		if p == nil {
			return true
		}
		if isIface(p.Type()) || pv.isMutableCallableContainer(p.Type()) || holdsCode(p.Type(), map[types.Type]bool{}) {
			return true
		}
	}
	return false
}

// reachesEmptyInterface reports whether type t is or contains an empty
// interface (any), guarding against recursive types via seen.
func reachesEmptyInterface(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return u.NumMethods() == 0
	case *types.Pointer:
		return reachesEmptyInterface(u.Elem(), seen)
	case *types.Slice:
		return reachesEmptyInterface(u.Elem(), seen)
	case *types.Array:
		return reachesEmptyInterface(u.Elem(), seen)
	case *types.Map:
		return reachesEmptyInterface(u.Key(), seen) || reachesEmptyInterface(u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			if reachesEmptyInterface(f.Type(), seen) {
				return true
			}
		}
	}
	return false
}

// reachesInterface reports whether type t is or contains any interface type,
// guarding against recursive types via seen.
func reachesInterface(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return true
	case *types.Pointer:
		return reachesInterface(u.Elem(), seen)
	case *types.Slice:
		return reachesInterface(u.Elem(), seen)
	case *types.Array:
		return reachesInterface(u.Elem(), seen)
	case *types.Map:
		return reachesInterface(u.Key(), seen) || reachesInterface(u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			if reachesInterface(f.Type(), seen) {
				return true
			}
		}
	}
	return false
}

// reachedMethodTakesCode reports the name of any method on any interface reached
// from t or assertedDests (or any reachable func type) that takes a callable
// parameter (holdsCode).
func reachedMethodTakesCode(t types.Type, assertedDests []types.Type) string {
	seen := map[types.Type]bool{}
	var walk func(cur types.Type) string
	walk = func(cur types.Type) string {
		if cur == nil || seen[cur] {
			return ""
		}
		seen[cur] = true
		switch u := cur.Underlying().(type) {
		case *types.Interface:
			for m := range u.Methods() {
				msig := m.Type().(*types.Signature)
				for p := range msig.Params().Variables() {
					if holdsCode(p.Type(), map[types.Type]bool{}) {
						return m.Name()
					}
				}
			}
		case *types.Signature:
			for p := range u.Params().Variables() {
				if holdsCode(p.Type(), map[types.Type]bool{}) {
					return "function parameter"
				}
			}
		case *types.Pointer:
			return walk(u.Elem())
		case *types.Slice:
			return walk(u.Elem())
		case *types.Array:
			return walk(u.Elem())
		case *types.Map:
			if m := walk(u.Key()); m != "" {
				return m
			}
			return walk(u.Elem())
		case *types.Struct:
			for f := range u.Fields() {
				if m := walk(f.Type()); m != "" {
					return m
				}
			}
		}
		return ""
	}
	if m := walk(t); m != "" {
		return m
	}
	for _, d := range assertedDests {
		if m := walk(d); m != "" {
			return m
		}
	}
	return ""
}

// trustedEntryReturnRanks implements D2's shipped-wrapper allowlist for ReturnRank.
// Arbitrary project keeps entries stay unbounded.
func (pv *pkgVerifier) trustedEntryReturnRanks(entry *trustEntry, origin *types.Func, sig *types.Signature, argRanks []rankSet) []rankSet {
	out := make([]rankSet, sig.Results().Len())
	fullName := origin.FullName()
	if entry != nil && entry.file != nil && entry.file.shipped {
		switch fullName {
		case "io.NopCloser", "io.LimitReader", "bufio.NewWriter", "bufio.NewWriterSize",
			"bufio.NewReader", "bufio.NewReaderSize", "bufio.NewScanner":
			if len(argRanks) > 0 && len(out) > 0 {
				out[0] = rankSetAdd(rankSet{{constPart: 1}}, argRanks[0])
				for i := 1; i < len(out); i++ {
					out[i] = zeroRankSet()
				}
				return out
			}
		case "io.TeeReader":
			if len(argRanks) >= 2 && len(out) > 0 {
				out[0] = rankSetJoin(
					rankSetAdd(rankSet{{constPart: 1}}, argRanks[0]),
					rankSetAdd(rankSet{{constPart: 1}}, argRanks[1]),
				)
				return out
			}
		case "io.MultiReader", "io.MultiWriter":
			if len(out) > 0 {
				joined := zeroRankSet()
				for _, ar := range argRanks {
					joined = rankSetJoin(joined, ar)
				}
				out[0] = rankSetAdd(rankSet{{constPart: 1}}, joined)
				return out
			}
		}
	}
	for i := range sig.Results().Len() {
		rt := sig.Results().At(i).Type()
		if !holdsCode(rt, map[types.Type]bool{}) {
			out[i] = zeroRankSet()
		} else {
			out[i] = unboundedRankSet(fmt.Sprintf("callable result of trusted function %s", origin.Name()))
		}
	}
	return out
}

// --- Section 6: Public queries for madeAs, madeLiteral, facts.go ---

// rankRefusalForFuncOrMethod reports why callee (a function or method being made
// into a function value or an interface method on converted type from) is not
// rank-bounded, or "" if it is proved rank-bounded.
func (pv *pkgVerifier) rankRefusalForFuncOrMethod(callee *types.Func, from types.Type) string {
	origin := pv.originOf(callee)
	sig := origin.Type().(*types.Signature)
	fromPtr := false
	if from != nil {
		_, fromPtr = ptrElem(from)
	}
	recvIsPtr := false
	if sig.Recv() != nil {
		_, recvIsPtr = ptrElem(sig.Recv().Type())
	}

	if origin.Pkg() == pv.pass.Pkg {
		// If a same-package function/method also has a trust entry, check its
		// trust entry demand too (stub body in tests + trust entry).
		if entry := pv.entryFor(origin.FullName()); entry != nil {
			if dem := pv.trustedEntryCallDemand(entry, origin, nil); len(dem) > 0 {
				if ok, why := dem.isUnbounded(); ok {
					return why
				}
			}
		}
		r := pv.solveRanks()
		var node rankNode
		if sig.Recv() != nil {
			node = rankNodeForType(sig.Recv().Type())
		} else {
			node = rankNode{kind: rankNodeFunc, fn: origin}
		}
		res := r.nodes[node]
		if res == nil {
			// Function with no body (or external): fall back to mayCallValues.
			if pv.mayCallValues(origin) {
				return pv.whyValues(origin)
			}
			return ""
		}
		if !res.bounded {
			return res.reason
		}
		// D3: Value-receiver method invoked via pointer-to-struct conversion `*S`
		// requires full Rule 3 immutability (cannot rely on value copy).
		if from != nil && fromPtr && sig.Recv() != nil && !recvIsPtr && res.valRecvOnly {
			return fmt.Sprintf("converting pointer %s to an interface invokes value-receiver method %s on heap memory (%s)",
				types.TypeString(from, types.RelativeTo(pv.pass.Pkg)), origin.Name(), res.valRecvWhy)
		}
		return ""
	}

	// Imported or trusted callee (pure Go, no extra Z3 checks).
	if fn := pv.importedContract(origin); fn != nil && fn.imported != nil && fn.imported.Rank.Known {
		rf := fn.imported.Rank
		if rf.Unbounded {
			return rf.Reason
		}
		if from != nil && fromPtr && sig.Recv() != nil && !recvIsPtr && rf.ValRecvOnly {
			return fmt.Sprintf("converting pointer %s to an interface invokes value-receiver method %s on heap memory (%s)",
				types.TypeString(from, types.RelativeTo(pv.pass.Pkg)), origin.Name(), rf.Reason)
		}
		return ""
	}
	if entry := pv.entryFor(origin.FullName()); entry != nil {
		dem := pv.trustedEntryCallDemand(entry, origin, nil)
		if ok, why := dem.isUnbounded(); ok {
			return why
		}
		return ""
	}
	if pv.mayCallValues(origin) {
		return pv.whyValues(origin)
	}
	return ""
}

// rankRefusalForLiteral reports why an escaping function literal is not
// rank-bounded, or "" if it is proved rank-bounded.
func (pv *pkgVerifier) rankRefusalForLiteral(lit *ast.FuncLit) string {
	r := pv.solveRanks()
	node := rankNode{kind: rankNodeLit, lit: lit}
	res := r.nodes[node]
	if res == nil {
		return "function literal was not rank-analyzed"
	}
	if !res.bounded {
		return res.reason
	}
	return ""
}

// callNodeRankBounded reports whether node is strictly rank-bounded for the
// call graph (Step 2): it is verified (annotated, not trusted-with-body), its
// rankNode is bounded, and (D3) it does not rely on value-receiver copy
// semantics (valRecvOnly) that a pointer wrapper *S/*F could bypass.
func (pv *pkgVerifier) callNodeRankBounded(node *callNode) bool {
	if !pv.nodeVerified(node) {
		return false
	}
	r := pv.solveRanks()
	if node.lit != nil {
		res := r.nodes[rankNode{kind: rankNodeLit, lit: node.lit}]
		return res != nil && res.bounded && !res.valRecvOnly
	}
	if node.fn == nil || node.fn.closure != nil {
		return false
	}
	origin := pv.originOf(node.fn.obj)
	if isGeneric(origin) {
		return false
	}
	sig := origin.Type().(*types.Signature)
	var rn rankNode
	if sig.Recv() != nil {
		rn = rankNodeForType(sig.Recv().Type())
	} else {
		rn = rankNode{kind: rankNodeFunc, fn: origin}
	}
	res := r.nodes[rn]
	if res == nil || !res.bounded || res.valRecvOnly {
		return false
	}
	if sum := r.funcs[origin]; sum != nil && sum.valRecvOnly {
		return false
	}
	return true
}

// exportRankSummary builds the RankSummaryFact published in contractFact for an
// exported function or method of pv.pass.Pkg.
func (pv *pkgVerifier) exportRankSummary(fn *funcInfo) RankSummaryFact {
	r := pv.solveRanks()
	origin := pv.originOf(fn.obj)
	sig := origin.Type().(*types.Signature)
	sum := r.funcs[origin]
	if sum == nil {
		return RankSummaryFact{Known: false}
	}
	var node rankNode
	if sig.Recv() != nil {
		node = rankNodeForType(sig.Recv().Type())
	} else {
		node = rankNode{kind: rankNodeFunc, fn: origin}
	}
	res := r.nodes[node]
	fact := RankSummaryFact{Known: true}
	if res == nil || !res.bounded {
		fact.Unbounded = true
		if res != nil {
			fact.Reason = res.reason
		} else {
			fact.Reason = "rank could not be bounded"
		}
	} else {
		fact.Overhead = res.overhead
		fact.ValRecvOnly = sum.valRecvOnly
		if sum.valRecvOnly {
			fact.Reason = sum.valRecvWhy
		}
		fact.Demand = serializeRankSet(sum.demand, r)
	}
	// Serialize ReturnRank for each result.
	fact.ReturnUnbounded = make([]bool, len(sum.returnRanks))
	fact.ReturnReasons = make([]string, len(sum.returnRanks))
	fact.ReturnRanks = make([][]RankTermFact, len(sum.returnRanks))
	for i, rr := range sum.returnRanks {
		if i < sig.Results().Len() && hasTypeParam(sig.Results().At(i).Type()) {
			fact.ReturnUnbounded[i] = true
			fact.ReturnReasons[i] = fmt.Sprintf("result %d mentions a type parameter", i)
			continue
		}
		if ok, why := rr.isUnbounded(); ok {
			fact.ReturnUnbounded[i] = true
			fact.ReturnReasons[i] = why
			continue
		}
		terms, ok, why := serializeReturnRankSet(rr, r)
		if !ok {
			fact.ReturnUnbounded[i] = true
			fact.ReturnReasons[i] = why
			continue
		}
		fact.ReturnRanks[i] = terms
	}
	return fact
}

// serializeRankSet converts a solved rankSet into deterministic RankTermFacts
// by substituting solved local node overheads into integer constants.
func serializeRankSet(rs rankSet, r *pkgRanks) []RankTermFact {
	var out []RankTermFact
	for _, t := range rs {
		c := t.constPart
		for dep, coeff := range t.localC {
			if res := r.nodes[dep]; res != nil && res.bounded {
				c += coeff * res.overhead
			}
		}
		tf := RankTermFact{Const: c}
		if len(t.params) > 0 {
			tf.Params = maps.Clone(t.params)
		}
		for fk, coeff := range t.fields {
			if fk.kind == fieldKeyRecv {
				if tf.Fields == nil {
					tf.Fields = map[string]int{}
				}
				tf.Fields[fk.field] += coeff
			} else if fk.kind == fieldKeyParam {
				if tf.Params == nil {
					tf.Params = map[int]int{}
				}
				tf.Params[fk.paramIdx] += coeff
			}
		}
		out = append(out, tf)
	}
	sortRankTermFacts(out)
	return out
}

// serializeReturnRankSet converts a function's return rankSet into
// RankTermFacts, reporting false if any referenced local node is unbounded.
func serializeReturnRankSet(rs rankSet, r *pkgRanks) ([]RankTermFact, bool, string) {
	var out []RankTermFact
	for _, t := range rs {
		c := t.constPart
		for dep, coeff := range t.localC {
			res := r.nodes[dep]
			if res == nil || !res.bounded {
				why := "depends on unranked callable"
				if res != nil && res.reason != "" {
					why = res.reason
				}
				return nil, false, why
			}
			c += coeff * res.overhead
		}
		tf := RankTermFact{Const: c}
		if len(t.params) > 0 {
			tf.Params = maps.Clone(t.params)
		}
		for fk, coeff := range t.fields {
			if fk.kind == fieldKeyRecv {
				if tf.Fields == nil {
					tf.Fields = map[string]int{}
				}
				tf.Fields[fk.field] += coeff
			} else if fk.kind == fieldKeyParam {
				if tf.Params == nil {
					tf.Params = map[int]int{}
				}
				tf.Params[fk.paramIdx] += coeff
			}
		}
		out = append(out, tf)
	}
	sortRankTermFacts(out)
	return out, true, ""
}

func sortRankTermFacts(terms []RankTermFact) {
	sort.Slice(terms, func(i, j int) bool {
		if terms[i].Const != terms[j].Const {
			return terms[i].Const < terms[j].Const
		}
		if len(terms[i].Params) != len(terms[j].Params) {
			return len(terms[i].Params) < len(terms[j].Params)
		}
		return len(terms[i].Fields) < len(terms[j].Fields)
	})
}

// --- Section 7: D5 helpers for footprints and subVerifier transport ---

// immutableIfaceFields returns the indices of fields of struct type object that
// are Rule-3-immutable interface fields (for pointer conversions of non-owned
// wrappers like hex.encoder, hex.decoder, hex.dumper, solver.lockedWriter),
// excluding fields already listed as ownedFieldsOf(object).
func (pv *pkgVerifier) immutableIfaceFields(object types.Type) []int {
	u, ok := types.Unalias(object).Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	owned := ownedFieldsOf(object)
	var out []int
	for i := range u.NumFields() {
		if slices.Contains(owned, i) {
			continue
		}
		ft := u.Field(i).Type()
		if !isIface(ft) {
			continue
		}
		if ok, _ := pv.immutableStructField(object, i); ok {
			out = append(out, i)
		}
	}
	return out
}

// immutableInlineStructs returns inline struct fields of object whose nested
// fields are Rule-3-immutable and contain interface fields.
func (pv *pkgVerifier) immutableInlineStructs(object types.Type) []inlineField {
	if hasTypeParam(object) {
		return nil
	}
	u, ok := types.Unalias(object).Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	fields := slices.Collect(u.Fields())
	offsets := pv.structOffsets(object)
	var out []inlineField
	for i, f := range fields {
		if _, isStruct := f.Type().Underlying().(*types.Struct); !isStruct {
			continue
		}
		if ok, _ := pv.immutableStructField(object, i); !ok {
			continue
		}
		if len(pv.immutableIfaceFields(f.Type())) > 0 || len(pv.immutableInlineStructs(f.Type())) > 0 {
			out = append(out, inlineField{off: offsets[i], ptr: types.NewPointer(f.Type())})
		}
	}
	return out
}

// structValueHasIfaceFields reports whether struct value t has direct or inline
// interface fields (which are frozen in an interface box when converted by value).
func structValueHasIfaceFields(t types.Type) bool {
	u, ok := types.Unalias(t).Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for i := range u.NumFields() {
		ft := u.Field(i).Type()
		if isIface(ft) {
			return true
		}
		if _, isStruct := ft.Underlying().(*types.Struct); isStruct && structValueHasIfaceFields(ft) {
			return true
		}
	}
	return false
}

// immutableFieldSnapshot records the value of a Rule-3-immutable field of a
// converted pointer-to-struct at the conversion site, with memory layers
// already unfolded into the conversion state.
type immutableFieldSnapshot struct {
	off   int64
	ptrT  types.Type
	index int
	val   value
}

// snapshotImmutableFields reads every Rule-3-immutable field of the struct
// pointer held points to in st.mem (unfolding memory layers into st.hyps) so
// subVerifier can transport those field values guarded by kept != nil (D5).
func (v *fnVerifier) snapshotImmutableFields(st *state, held value, from types.Type) []immutableFieldSnapshot {
	if held == nil || len(held) < 2 {
		return nil
	}
	var out []immutableFieldSnapshot
	var walk func(ptr value, off int64, ptrT types.Type)
	walk = func(ptr value, off int64, ptrT types.Type) {
		object, isPtr := pointee(ptrT)
		if !isPtr || hasTypeParam(object) {
			return
		}
		u, isStruct := types.Unalias(object).Underlying().(*types.Struct)
		if !isStruct {
			return
		}
		fields := slices.Collect(u.Fields())
		offsets := v.structOffsets(object)
		for i, f := range fields {
			if ok, _ := v.pkgVerifier.immutableStructField(object, i); !ok {
				continue
			}
			if _, isInnerStruct := f.Type().Underlying().(*types.Struct); isInnerStruct {
				innerPtr := value{ptr[0], logic.Add(ptr[1], logic.IntLit(offsets[i]))}
				walk(innerPtr, off+offsets[i], types.NewPointer(f.Type()))
				continue
			}
			// Transport only immutable callable fields (interfaces and func values)
			// so non-callable structs like ghost.memTx keep their exact proof shape.
			if !isIface(f.Type()) && !isFunc(f.Type()) {
				continue
			}
			lo, hi, has := fieldLeaves(object, i)
			if !has || lo == hi {
				continue
			}
			cells := resolveCells(v.cellsOf(object)[lo:hi], ptr)
			val := v.fetchIn(st, st.mem, cells, ptr[0], ptr[1], object)
			out = append(out, immutableFieldSnapshot{off: off, ptrT: ptrT, index: i, val: val})
		}
	}
	v.quietly(func() {
		walk(held, 0, from)
	})
	return out
}

// assumeImmutableFields asserts in entry that when kept != nil, every
// Rule-3-immutable field of *kept equals its carried value at conversion (D5).
func (v *fnVerifier) assumeImmutableFields(entry *state, kept value, from types.Type, snaps []immutableFieldSnapshot, carry *transport) {
	if len(snaps) == 0 || kept == nil || len(kept) < 2 {
		return
	}
	var eqs []*logic.Term
	for _, snap := range snaps {
		ptr := kept
		if snap.off != 0 {
			ptr = value{kept[0], logic.Add(kept[1], logic.IntLit(snap.off))}
		}
		entryVal, _, ok := v.rawMember(entry.mem, ptr, snap.ptrT, snap.index)
		if !ok || len(entryVal) != len(snap.val) {
			continue
		}
		for k := range entryVal {
			eqs = append(eqs, logic.Eq(entryVal[k], carry.term(snap.val[k])))
		}
	}
	if len(eqs) == 0 {
		return
	}
	entry.assume(logic.Implies(logic.Ne(kept[0], logic.RefLit(0)), logic.And(eqs...)))
}
