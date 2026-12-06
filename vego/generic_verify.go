package vego

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"sync"

	"github.com/spachava753/laas/vego/internal/logic"
)

// isTypeParam reports whether t (after unaliasing) is a Go type parameter.
func isTypeParam(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := types.Unalias(t).(*types.TypeParam)
	return ok
}

// methodlessCoreType returns the single underlying type of a type parameter
// whose constraint has no methods and is a single concrete underlying type
// (such as ~[]E, ~map[K]V, *U, ~int, ~string), and nil otherwise. It never
// returns an interface type (D4, Q4).
func methodlessCoreType(t types.Type) types.Type {
	param, ok := types.Unalias(t).(*types.TypeParam)
	if !ok {
		return nil
	}
	iface, ok := param.Constraint().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() > 0 {
		return nil
	}
	if iface.IsMethodSet() {
		// Unconstrained (any) or comparable with no embedded type terms.
		return nil
	}
	var core types.Type
	for embedded := range iface.EmbeddedTypes() {
		var terms []*types.Term
		if union, isUnion := embedded.(*types.Union); isUnion {
			terms = slices.Collect(union.Terms())
		} else {
			terms = []*types.Term{types.NewTerm(false, embedded)}
		}
		for _, term := range terms {
			u := repType(term.Type())
			if u == nil {
				return nil
			}
			if _, isIface := u.(*types.Interface); isIface {
				return nil
			}
			if _, isTP := u.(*types.TypeParam); isTP {
				return nil
			}
			if core != nil && !types.IdenticalIgnoreTags(core, u) {
				return nil
			}
			core = u
		}
	}
	return core
}

// repType returns the structural representation type of t without ever
// falling through to (*types.TypeParam).Underlying() (which is *types.Interface,
// D4). For a type parameter with a methodless single core type (~[]E, ~map[K]V,
// *U, ~int), it returns that core type; for an opaque type parameter (any,
// comparable), it returns the *types.TypeParam itself; for all other types it
// returns t.Underlying().
func repType(t types.Type) types.Type {
	if t == nil {
		return nil
	}
	if tp, ok := types.Unalias(t).(*types.TypeParam); ok {
		if core := methodlessCoreType(tp); core != nil {
			return core
		}
		return tp
	}
	return t.Underlying()
}

// hasTypeParam reports whether t is or mentions any type parameter.
func hasTypeParam(t types.Type) bool {
	return mentionsTypeParam(t, map[types.Type]bool{})
}

// isRealInterface reports whether t is a genuine interface type rather than a
// type parameter. Go's types.IsInterface returns true for every TypeParam
// because a TypeParam's underlying type is its constraint interface (D4).
func isRealInterface(t types.Type) bool {
	return t != nil && !isTypeParam(t) && types.IsInterface(t)
}

// isOpaqueTypeParam reports whether t is a type parameter whose values are
// represented by the opaque logic.Param sort (any, comparable).
func isOpaqueTypeParam(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := repType(t).(*types.TypeParam)
	return ok
}

// isPureComparable reports whether iface is a methodless constraint interface
// equivalent to Go's built-in comparable (no union or type terms).
func isPureComparable(iface *types.Interface) bool {
	if iface == nil || iface.NumMethods() > 0 || !iface.IsComparable() {
		return false
	}
	for i := range iface.NumEmbeddeds() {
		emb, ok := iface.EmbeddedType(i).Underlying().(*types.Interface)
		if !ok || emb.NumMethods() > 0 {
			return false
		}
		if !emb.IsMethodSet() && !isPureComparable(emb) {
			return false
		}
	}
	return true
}

// checkGenericConstraint checks whether a type parameter's constraint is
// supported for parametric verification (Q2, Q4): any, comparable, or a
// methodless single-core-type constraint (~[]E, ~map[K]V, *U, ~int, ...).
// Returns "" if supported, otherwise the refusal message.
func checkGenericConstraint(tp *types.TypeParam) string {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)
	if !ok {
		return fmt.Sprintf("type parameter %s has unsupported constraint %s", tp.Obj().Name(), tp.Constraint())
	}
	if iface.NumMethods() > 0 {
		return fmt.Sprintf("type parameter %s has constraint %s with methods; interface-method constraints are not supported yet", tp.Obj().Name(), tp.Constraint())
	}
	if iface.IsMethodSet() || isPureComparable(iface) {
		return ""
	}
	if core := methodlessCoreType(tp); core != nil {
		if _, ok := layoutOf(core); ok {
			return ""
		}
		return fmt.Sprintf("type parameter %s has constraint %s whose underlying type %s is not supported yet", tp.Obj().Name(), tp.Constraint(), core)
	}
	return fmt.Sprintf("type parameter %s has union constraint %s; multi-term union constraints are not supported yet", tp.Obj().Name(), tp.Constraint())
}

// checkGenericTypeParams validates all type parameters of a generic function or
// generic receiver declaration. Returns "" when all constraints are supported.
func checkGenericTypeParams(sig *types.Signature) string {
	if rtp := sig.RecvTypeParams(); rtp != nil {
		for i := range rtp.Len() {
			if msg := checkGenericConstraint(rtp.At(i)); msg != "" {
				return msg
			}
		}
	}
	if tp := sig.TypeParams(); tp != nil {
		for i := range tp.Len() {
			if msg := checkGenericConstraint(tp.At(i)); msg != "" {
				return msg
			}
		}
	}
	return ""
}

// paramZero returns the deterministic zero value constant for an opaque type
// parameter t. Every Go type has a unique deterministic zero value (even for
// float64, zero is +0.0, not NaN).
func paramZero(t types.Type) *logic.Term {
	return logic.Const("zero "+typeKey(t), logic.Param)
}

// mayBeZeroSized reports whether a value of type t may occupy zero bytes on the
// target: any concrete zero-sized type (struct{}, [0]T), any opaque type
// parameter (which may instantiate to struct{}), any struct whose fields all
// mayBeZeroSized (e.g. Box[T]), or any array of length 0 or of mayBeZeroSized
// elements. Structs with at least one concrete non-zero field (e.g. Entry[K, V]
// with pointer fields) return false (D1, D2).
func mayBeZeroSized(t types.Type) bool {
	if t == nil {
		return false
	}
	switch u := repType(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Struct:
		for field := range u.Fields() {
			if !mayBeZeroSized(field.Type()) {
				return false
			}
		}
		return true
	case *types.Array:
		return u.Len() == 0 || mayBeZeroSized(u.Elem())
	}
	return false
}

// hasByValueTypeParam reports whether the runtime byte size of t depends on an
// opaque type parameter held by value (directly, in a struct field, or in an
// array element). Pointers (*T), slices ([]T), maps (map[K]V), functions,
// channels, and core-type basic/pointer/slice/map type parameters have fixed
// platform sizes independent of type arguments.
func hasByValueTypeParam(t types.Type) bool {
	return hasByValueTypeParamSeen(t, nil)
}

func hasByValueTypeParamSeen(t types.Type, seen map[types.Type]bool) bool {
	if t == nil {
		return false
	}
	switch u := repType(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Struct:
		if seen[u] {
			return false
		}
		if seen == nil {
			seen = map[types.Type]bool{}
		}
		seen[u] = true
		for field := range u.Fields() {
			if hasByValueTypeParamSeen(field.Type(), seen) {
				return true
			}
		}
		return false
	case *types.Array:
		return u.Len() > 0 && hasByValueTypeParamSeen(u.Elem(), seen)
	}
	return false
}

// wordSize returns the target word size in bytes (8 on 64-bit, 4 on 32-bit).
func (pv *pkgVerifier) wordSize() int64 {
	return pv.pass.TypesSizes.Sizeof(types.Typ[types.Uintptr])
}

// knownSize returns the concrete byte size of t and true when Sizeof(t) does
// not depend on any opaque type parameter. Never calls TypesSizes.Sizeof on a
// type mentioning a TypeParam by value (which panics in go/types.(*gcSizes)).
func (pv *pkgVerifier) knownSize(t types.Type) (int64, bool) {
	if t == nil {
		return 0, true
	}
	if !mentionsTypeParam(t, map[types.Type]bool{}) {
		return pv.pass.TypesSizes.Sizeof(t), true
	}
	if hasByValueTypeParam(t) {
		return 0, false
	}
	switch u := repType(t).(type) {
	case *types.Pointer, *types.Map, *types.Signature, *types.Chan:
		return pv.wordSize(), true
	case *types.Slice:
		return 3 * pv.wordSize(), true
	case *types.Interface:
		return 2 * pv.wordSize(), true
	case *types.Basic:
		return pv.pass.TypesSizes.Sizeof(u), true
	case *types.Array:
		if u.Len() == 0 {
			return 0, true
		}
		es, ok := pv.knownSize(u.Elem())
		if !ok {
			return 0, false
		}
		return u.Len() * es, true
	case *types.Struct:
		// All fields have known concrete sizes (no by-value TypeParams, e.g.
		// only *T, []T, map[K]V fields); compute exact gc layout using proxy
		// fields of matching size/alignment.
		if u.NumFields() == 0 {
			return 0, true
		}
		proxies := make([]*types.Var, u.NumFields())
		for i := range u.NumFields() {
			f := u.Field(i)
			proxies[i] = types.NewField(f.Pos(), f.Pkg(), f.Name(), pv.sizeProxy(f.Type()), f.Embedded())
		}
		return pv.pass.TypesSizes.Sizeof(types.NewStruct(proxies, nil)), true
	}
	return 0, false
}

// sizeProxy replaces type-param-mentioning pointer/slice/map/func/struct types
// that have no by-value TypeParam with concrete types of identical gc size and
// alignment so TypesSizes can compute exact concrete sizes and offsets without
// panicking.
func (pv *pkgVerifier) sizeProxy(t types.Type) types.Type {
	if !mentionsTypeParam(t, map[types.Type]bool{}) {
		return t
	}
	switch u := repType(t).(type) {
	case *types.Pointer:
		return types.NewPointer(types.Typ[types.Int])
	case *types.Slice:
		return types.NewSlice(types.Typ[types.Int])
	case *types.Map:
		return types.NewMap(types.Typ[types.Int], types.Typ[types.Int])
	case *types.Signature:
		return types.NewSignatureType(nil, nil, nil, nil, nil, false)
	case *types.Chan:
		return types.NewChan(u.Dir(), types.Typ[types.Int])
	case *types.Interface:
		return types.Universe.Lookup("any").Type()
	case *types.Basic:
		return u
	case *types.Array:
		return types.NewArray(pv.sizeProxy(u.Elem()), u.Len())
	case *types.Struct:
		fields := make([]*types.Var, u.NumFields())
		for i := range u.NumFields() {
			f := u.Field(i)
			fields[i] = types.NewField(f.Pos(), f.Pkg(), f.Name(), pv.sizeProxy(f.Type()), f.Embedded())
		}
		return types.NewStruct(fields, nil)
	}
	return types.Typ[types.Uintptr]
}

// sizeTerm returns the logical byte size of t: an integer literal when t has a
// concrete known size, or a symbolic constant "$sizeof <typeKey>" for an opaque
// type parameter or a struct/array holding one by value.
func (pv *pkgVerifier) sizeTerm(t types.Type) *logic.Term {
	if elem, ok := isBox(t); ok {
		return pv.sizeTerm(elem)
	}
	if sz, ok := pv.knownSize(t); ok {
		return logic.IntLit(sz)
	}
	return logic.Const("$sizeof "+typeKey(t), logic.Int)
}

// noteSizeTerm records that the verifier uses the symbolic size constant of t
// and assumes its sound bounds: 0 <= $sizeof(t) <= MaxAlloc (never unmarked
// declared-memory bounds, D6), plus a concrete lower bound from any concrete
// non-zero fields of a parameterized struct.
func (v *fnVerifier) noteSizeTerm(st *state, t types.Type) *logic.Term {
	term := v.pkgVerifier.sizeTerm(t)
	if term.Op != logic.OpConst || st == nil {
		return term
	}
	note := "sizeof|" + term.Name
	if st.noted[note] {
		return term
	}
	st.noted[note] = true
	lo := v.minConcreteSize(t)
	facts := []*logic.Term{logic.Le(logic.IntLit(lo), term), logic.Le(term, logic.BigLit(v.maxAlloc()))}
	// Every field of a struct has size at most the struct's size, so
	// $sizeof(Box[T]) = 0 implies $sizeof(T) = 0 (D2).
	if u, ok := repType(t).(*types.Struct); ok {
		for field := range u.Fields() {
			if hasByValueTypeParam(field.Type()) {
				ft := v.noteSizeTerm(st, field.Type())
				facts = append(facts, logic.Le(ft, term))
			}
		}
	}
	st.assume(logic.And(facts...))
	return term
}

// minConcreteSize returns a sound lower bound on Sizeof(t) from its concrete
// non-zero fields (0 for an opaque TypeParam or Box[T]; > 0 for Entry[K, V]).
func (pv *pkgVerifier) minConcreteSize(t types.Type) int64 {
	if sz, ok := pv.knownSize(t); ok {
		return sz
	}
	switch u := repType(t).(type) {
	case *types.Struct:
		var total int64
		for field := range u.Fields() {
			total += pv.minConcreteSize(field.Type())
		}
		return total
	case *types.Array:
		if u.Len() > 0 {
			return u.Len() * pv.minConcreteSize(u.Elem())
		}
	}
	return 0
}

// slotSpan returns the abstract layout span of t used for coordinate
// calculations (struct field offsets, spans.Elements/Box units, slice element
// spacing). For concrete types it equals TypesSizes.Sizeof(t). For opaque type
// parameters it is wordSize (> 1 so spans.Box keeps place vs elem distinct).
// Allocation/memory bounds MUST use sizeTerm, never slotSpan.
func (pv *pkgVerifier) slotSpan(t types.Type) int64 {
	if sz, ok := pv.knownSize(t); ok {
		return sz
	}
	switch u := repType(t).(type) {
	case *types.TypeParam:
		return pv.wordSize()
	case *types.Struct:
		if u.NumFields() == 0 {
			return 0
		}
		offs := pv.structOffsets(u)
		last := u.NumFields() - 1
		end := offs[last] + pv.slotSpan(u.Field(last).Type())
		if end == 0 && !zeroSized(t) {
			return pv.wordSize()
		}
		return end
	case *types.Array:
		if u.Len() == 0 {
			return 0
		}
		return u.Len() * pv.slotSpan(u.Elem())
	}
	return pv.wordSize()
}

// structOffsets returns field offsets for a struct: exact TypesSizes.Offsetsof
// when the struct has no by-value TypeParam, and deterministic word-aligned
// abstract slot offsets when it does (preserving distinct non-zero field
// offsets and nested struct offset composition).
func (pv *pkgVerifier) structOffsets(t types.Type) []int64 {
	u, ok := repType(t).(*types.Struct)
	if !ok {
		return nil
	}
	fields := slices.Collect(u.Fields())
	if len(fields) == 0 {
		return nil
	}
	if !mentionsTypeParam(u, map[types.Type]bool{}) {
		return pv.pass.TypesSizes.Offsetsof(fields)
	}
	if !hasByValueTypeParam(u) {
		proxies := make([]*types.Var, len(fields))
		for i, f := range fields {
			proxies[i] = types.NewField(f.Pos(), f.Pkg(), f.Name(), pv.sizeProxy(f.Type()), f.Embedded())
		}
		return pv.pass.TypesSizes.Offsetsof(proxies)
	}
	ws := pv.wordSize()
	offs := make([]int64, len(fields))
	var cur int64
	for i, f := range fields {
		sp := pv.slotSpan(f.Type())
		if sp > 0 && cur%ws != 0 {
			cur += ws - (cur % ws)
		}
		offs[i] = cur
		cur += sp
	}
	return offs
}

// holdsArrayAfterTypeParam reports whether a struct holding a by-value
// TypeParam also holds a numberArray or unrolledArray field, whose byte-floor
// alignment cannot be computed with abstract slot offsets.
func holdsArrayAfterTypeParam(t types.Type) bool {
	u, ok := repType(t).(*types.Struct)
	if !ok || !hasByValueTypeParam(t) {
		return false
	}
	for field := range u.Fields() {
		if field.Name() == "_" {
			continue
		}
		if isArray(field.Type()) && arrayLen(field.Type()) > 0 {
			return true
		}
		if holdsArrayAfterTypeParam(field.Type()) {
			return true
		}
	}
	return false
}

// --- D1: True By-Value Non-Containment & Cross-Region Overlap Analysis ---

// regionMeta describes the Go memory provenance of a region key so that inside
// a generic function, writes to one region can soundly havoc any other region
// whose concrete instantiation could overlap it (D1).
type regionMeta struct {
	key          string
	sort         logic.Sort
	isMap        bool
	mapKey       types.Type
	mapElem      types.Type
	isState      bool
	holder       types.Type // enclosing struct type for struct-field regions; nil for elem/place
	fieldName    string
	cellType     types.Type // Go type of the value stored in the region
	addressable  bool       // true for "place ..." or "elem ..."
	hasTypeParam bool
}

var regionRegistry = struct {
	sync.RWMutex
	meta map[string]regionMeta
}{meta: map[string]regionMeta{}}

func registerRegion(m regionMeta) {
	regionRegistry.Lock()
	if _, exists := regionRegistry.meta[m.key]; !exists {
		regionRegistry.meta[m.key] = m
	}
	regionRegistry.Unlock()
}

func lookupRegion(key string) (regionMeta, bool) {
	regionRegistry.RLock()
	m, ok := regionRegistry.meta[key]
	regionRegistry.RUnlock()
	return m, ok
}

// structContainsTypeParamByValue reports whether struct/array type t contains
// tp strictly by value (only through struct fields and non-zero arrays — NEVER
// through *, [], map, func, interface, or chan). By Go's ban on infinite
// recursive types, if structContainsTypeParamByValue(S, T) is true, then no
// concrete instantiation of T can equal or contain S by value (D1).
func structContainsTypeParamByValue(t types.Type, tp *types.TypeParam) bool {
	return containsTPByValueSeen(t, tp, nil)
}

func containsTPByValueSeen(t types.Type, tp *types.TypeParam, seen map[types.Type]bool) bool {
	if t == nil {
		return false
	}
	u := repType(t)
	if p, ok := u.(*types.TypeParam); ok {
		return p == tp
	}
	switch u := u.(type) {
	case *types.Struct:
		if seen[u] {
			return false
		}
		if seen == nil {
			seen = map[types.Type]bool{}
		}
		seen[u] = true
		for field := range u.Fields() {
			if containsTPByValueSeen(field.Type(), tp, seen) {
				return true
			}
		}
	case *types.Array:
		return u.Len() > 0 && containsTPByValueSeen(u.Elem(), tp, seen)
	}
	return false
}

// typesCanUnify reports whether there may exist an instantiation of type
// parameters making a and b identical (ignoring struct tags). Conservative
// (returns true when unsure).
func typesCanUnify(a, b types.Type) bool {
	return unifyTypes(a, b, map[*types.TypeParam]types.Type{}, 0)
}

// unifyTypes performs structural unification between a and b under substitution
// subst, respecting core-type constraints and rejecting impossible by-value
// self-containment cycles (D1). It returns true conservatively past depth 12.
func unifyTypes(a, b types.Type, subst map[*types.TypeParam]types.Type, depth int) bool {
	if depth > 12 {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	a, b = types.Unalias(a), types.Unalias(b)
	if tp, ok := a.(*types.TypeParam); ok {
		if prev, bound := subst[tp]; bound {
			return unifyTypes(prev, b, subst, depth+1)
		}
		if structContainsTypeParamByValue(b, tp) {
			return false
		}
		// If tp has a core type, b must unify with that core type too.
		if core := methodlessCoreType(tp); core != nil {
			if !unifyTypes(core, repType(b), subst, depth+1) {
				return false
			}
		}
		subst[tp] = b
		return true
	}
	if _, ok := b.(*types.TypeParam); ok {
		return unifyTypes(b, a, subst, depth+1)
	}
	if types.IdenticalIgnoreTags(a, b) {
		return true
	}
	// Named types must share the same Origin() (unless one is unnamed).
	na, aNamed := a.(*types.Named)
	nb, bNamed := b.(*types.Named)
	if aNamed && bNamed {
		if na.Origin() != nb.Origin() {
			return false
		}
		ta, tb := na.TypeArgs(), nb.TypeArgs()
		if ta.Len() != tb.Len() {
			return false
		}
		for i := range ta.Len() {
			if !unifyTypes(ta.At(i), tb.At(i), subst, depth+1) {
				return false
			}
		}
		return true
	}
	if aNamed || bNamed {
		return false
	}
	switch ua := a.Underlying().(type) {
	case *types.Basic:
		ub, ok := b.Underlying().(*types.Basic)
		return ok && ua.Kind() == ub.Kind()
	case *types.Pointer:
		ub, ok := b.Underlying().(*types.Pointer)
		return ok && unifyTypes(ua.Elem(), ub.Elem(), subst, depth+1)
	case *types.Slice:
		ub, ok := b.Underlying().(*types.Slice)
		return ok && unifyTypes(ua.Elem(), ub.Elem(), subst, depth+1)
	case *types.Array:
		ub, ok := b.Underlying().(*types.Array)
		return ok && ua.Len() == ub.Len() && unifyTypes(ua.Elem(), ub.Elem(), subst, depth+1)
	case *types.Map:
		ub, ok := b.Underlying().(*types.Map)
		return ok && unifyTypes(ua.Key(), ub.Key(), subst, depth+1) && unifyTypes(ua.Elem(), ub.Elem(), subst, depth+1)
	case *types.Struct:
		ub, ok := b.Underlying().(*types.Struct)
		if !ok || ua.NumFields() != ub.NumFields() {
			return false
		}
		for i := range ua.NumFields() {
			if ua.Field(i).Name() != ub.Field(i).Name() || !unifyTypes(ua.Field(i).Type(), ub.Field(i).Type(), subst, depth+1) {
				return false
			}
		}
		return true
	}
	return true
}

// typeMayContainByValue reports whether some concrete instantiation of outer
// could equal or contain inner by value.
func typeMayContainByValue(outer, inner types.Type) bool {
	return typeMayContainSeen(outer, inner, nil, 0)
}

// typeMayContainSeen recursively checks whether outer (or any by-value field or
// non-empty array element of outer) can unify with or contain inner by value,
// respecting by-value non-containment (D1) and guarding cycles with seen.
func typeMayContainSeen(outer, inner types.Type, seen map[types.Type]bool, depth int) bool {
	if depth > 12 || outer == nil || inner == nil {
		return true
	}
	if typesCanUnify(outer, inner) {
		return true
	}
	u := repType(outer)
	if tp, ok := u.(*types.TypeParam); ok {
		// True By-Value Non-Containment (D1): tp cannot equal or contain inner
		// by value if inner strictly contains tp by value.
		return !structContainsTypeParamByValue(inner, tp)
	}
	switch u := u.(type) {
	case *types.Struct:
		if seen[u] {
			return false
		}
		if seen == nil {
			seen = map[types.Type]bool{}
		}
		seen[u] = true
		for field := range u.Fields() {
			if typeMayContainSeen(field.Type(), inner, seen, depth+1) {
				return true
			}
		}
		return false
	case *types.Array:
		return u.Len() > 0 && typeMayContainSeen(u.Elem(), inner, seen, depth+1)
	}
	return false
}

// regionsMayOverlap reports whether a write to region w can alias a read of a
// different region r under some valid instantiation of the enclosing function's
// type parameters (D1).
func regionsMayOverlap(w, r regionMeta) bool {
	if w.key == r.key {
		return false // same region is handled directly
	}
	if w.isState || r.isState {
		return false
	}
	if !w.hasTypeParam && !r.hasTypeParam {
		return false
	}
	if w.isMap != r.isMap {
		return false
	}
	if w.isMap && r.isMap {
		return typesCanUnify(w.mapKey, r.mapKey) && typesCanUnify(w.mapElem, r.mapElem)
	}
	// Non-map regions.
	// Case 1: Both are non-addressable struct fields (holder != nil).
	if !w.addressable && !r.addressable && w.holder != nil && r.holder != nil {
		// Same exact struct type, different fields: overlap only if one field's
		// type can contain the struct itself by value (impossible when the
		// struct contains that type param by value, D1).
		if types.IdenticalIgnoreTags(w.holder, r.holder) && w.fieldName != r.fieldName {
			return typeMayContainByValue(w.cellType, r.holder) || typeMayContainByValue(r.cellType, w.holder)
		}
		// Distinct structs: overlap if holders can unify (same field name) OR
		// one field's cellType can contain the other holder by value.
		if w.fieldName == r.fieldName && typesCanUnify(w.holder, r.holder) {
			return true
		}
		return typeMayContainByValue(w.cellType, r.holder) || typeMayContainByValue(r.cellType, w.holder)
	}
	// Case 2: At least one is an addressable "place ..." or "elem ..." region.
	// An addressable region of type T overlaps another region iff either can
	// unify with or contain the other's cell or holder type by value.
	wt := w.cellType
	if w.holder != nil && !w.addressable {
		// A non-addressable field of a struct can still be overwritten when a
		// pointer/slice of type T instantiates to w.holder (or a struct holding w.holder).
		if typeMayContainByValue(r.cellType, w.holder) {
			return true
		}
	}
	if r.holder != nil && !r.addressable {
		if typeMayContainByValue(w.cellType, r.holder) {
			return true
		}
	}
	return typeMayContainByValue(wt, r.cellType) || typeMayContainByValue(r.cellType, wt)
}

// havocOverlapping forgets every live region in st.mem (at allocations below
// v.entryBrk) that may overlap the written region key under some instantiation
// of the enclosing generic function's type parameters (D1). When writtenKeys is
// empty or the enclosing function is not generic, it does nothing.
func (v *fnVerifier) havocOverlapping(st *state, writtenKeys []string, ref *logic.Term) {
	if !v.inGeneric() || st == nil || len(writtenKeys) == 0 {
		return
	}
	// A write to an allocation provably created since function entry cannot
	// alias entry memory (inside a generic body, distinct type parameters
	// cannot be aliased to a fresh allocation without unsafe or type assertions,
	// which are refused on type parameters).
	if ref != nil && v.entryBrk != nil && v.freshAllocRefs != nil && v.freshAllocRefs[ref] {
		return
	}
	// Collect candidate regions: all regions currently known in st.mem plus any
	// regions recorded as accessed on this function's verification so far.
	if v.accessedRegions == nil {
		return
	}
	var toHavoc []regionMeta
	seen := map[string]bool{}
	for _, wk := range writtenKeys {
		wm, ok := lookupRegion(wk)
		if !ok {
			continue
		}
		for rk, rm := range v.accessedRegions {
			if seen[rk] || slices.Contains(writtenKeys, rk) {
				continue
			}
			if regionsMayOverlap(wm, rm) {
				seen[rk] = true
				toHavoc = append(toHavoc, rm)
			}
		}
	}
	if len(toHavoc) == 0 {
		return
	}
	// Deterministic order so Z3 problems are reproducible across runs.
	slices.SortFunc(toHavoc, func(a, b regionMeta) int { return strings.Compare(a.key, b.key) })
	for _, rm := range toHavoc {
		v.havocRegionEntry(st, rm)
	}
}

// havocRegionEntry replaces region rm with a fresh layer that keeps only
// fresh allocations ([v.entryBrk, st.brk)), forgetting every entry allocation
// (< v.entryBrk). Using a layer avoids OpSplice lambdas and integrates cleanly
// with v.table, v.joins, and frames.go.
func (v *fnVerifier) havocRegionEntry(st *state, rm regionMeta) {
	flat := rm.isMap && strings.HasSuffix(rm.key, countLeaf.path)
	var regSort logic.Sort
	if flat {
		regSort = logic.IntSeq
	} else {
		regSort = logic.SeqOf(logic.SeqOf(rm.sort))
	}
	prev := st.mem.region(rm.key, regSort)
	next := v.fresh("ov "+rm.key, regSort)
	if v.layers == nil {
		v.layers = map[string]*layer{}
	}
	v.layers[next.Name] = &layer{
		prev:          prev,
		bound:         st.brk,
		key:           rm.key,
		flat:          flat,
		keepFreshOnly: true,
	}
	st.mem[rm.key] = next
}

// preRegisterGenericRegions walks all types reachable from a generic
// function's parameters, receiver, results, and body AST so that every region
// the function may later read (including in Ensures) is known to
// havocOverlapping before any earlier write executes.
func (v *fnVerifier) preRegisterGenericRegions(fn *funcInfo) {
	if !v.inGeneric() {
		return
	}
	seen := map[types.Type]bool{}
	var walk func(t types.Type)
	walk = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		if _, ok := layoutOf(t); ok {
			switch u := repType(t).(type) {
			case *types.Pointer:
				if obj, ok := pointee(t); ok {
					for _, c := range v.cellsOf(obj) {
						v.noteAccessedRegion(c.key)
						if c.either != nil {
							v.noteAccessedRegion(c.either.key)
						}
					}
				}
				walk(u.Elem())
			case *types.Slice:
				if _, ok := elemLayout(u.Elem()); ok {
					for _, c := range v.cellsOf(u.Elem()) {
						v.noteAccessedRegion(c.key)
						if c.either != nil {
							v.noteAccessedRegion(c.either.key)
						}
					}
				}
				walk(u.Elem())
			case *types.Map:
				if mapKeyed(t) {
					v.registerMapRegions(t)
					v.noteAccessedRegion(mapOwner(t) + hasLeaf.path)
					v.noteAccessedRegion(mapOwner(t) + countLeaf.path)
					if leaves, ok := elemLayout(u.Elem()); ok {
						for _, lf := range leaves {
							v.noteAccessedRegion(mapOwner(t) + "#val" + lf.path)
						}
					}
				}
				walk(u.Key())
				walk(u.Elem())
			case *types.Struct:
				for _, c := range v.cellsOf(t) {
					v.noteAccessedRegion(c.key)
					if c.either != nil {
						v.noteAccessedRegion(c.either.key)
					}
				}
				for field := range u.Fields() {
					if field.Name() != "_" {
						walk(field.Type())
					}
				}
			case *types.Array:
				walk(u.Elem())
			}
		}
	}
	for _, p := range fn.params {
		walk(p.Type())
	}
	for _, r := range fn.results {
		walk(r.Type())
	}
	if fn.decl != nil && fn.decl.Body != nil {
		// Also walk expression and identifier types referenced in the body
		// (e.g. package-level variables, local structs, conversions).
		walkBodyTypes(fn.decl.Body, v.info, walk)
	}
}

// registerMapRegions registers the #has, #len, and #val* regions of map type t
// in regionRegistry so regionsMayOverlap can compare map regions accurately.
func (pv *pkgVerifier) registerMapRegions(t types.Type) {
	if !isMap(t) {
		return
	}
	k, e := mapParts(t)
	owner := mapOwner(t)
	hasTP := mentionsTypeParam(k, map[types.Type]bool{}) || mentionsTypeParam(e, map[types.Type]bool{})
	registerRegion(regionMeta{key: owner + hasLeaf.path, sort: hasLeaf.sort, isMap: true, mapKey: k, mapElem: e, hasTypeParam: hasTP})
	registerRegion(regionMeta{key: owner + countLeaf.path, sort: countLeaf.sort, isMap: true, mapKey: k, mapElem: e, hasTypeParam: hasTP})
	if leaves, ok := elemLayout(e); ok {
		for _, lf := range leaves {
			registerRegion(regionMeta{key: owner + "#val" + lf.path, sort: lf.sort, isMap: true, mapKey: k, mapElem: e, hasTypeParam: hasTP})
		}
	}
}

// inGeneric reports whether v is currently verifying a generic function or
// method declaration (as opposed to an instantiation). Checking Origin() == f
// works identically on Go 1.26.6 and Go 1.27.3.
func (v *fnVerifier) inGeneric() bool {
	if v == nil || v.fn == nil || v.fn.obj == nil || v.fn.obj.Origin() != v.fn.obj {
		return false
	}
	sig := v.fn.obj.Type().(*types.Signature)
	return sig.TypeParams().Len() > 0 || sig.RecvTypeParams().Len() > 0
}

// noteAccessedRegion records that the current generic function read or wrote
// region key so later overlapping writes know to havoc it.
func (v *fnVerifier) noteAccessedRegion(key string) {
	if !v.inGeneric() {
		return
	}
	rm, ok := lookupRegion(key)
	if !ok {
		return
	}
	if v.accessedRegions == nil {
		v.accessedRegions = map[string]regionMeta{}
	}
	v.accessedRegions[key] = rm
}

// walkBodyTypes invokes visit on the Go type of every expression and used
// identifier inside body.
func walkBodyTypes(body ast.Node, info *types.Info, visit func(types.Type)) {
	ast.Inspect(body, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			if t := info.TypeOf(e); t != nil {
				visit(t)
			}
		}
		if id, ok := n.(*ast.Ident); ok {
			if obj := info.Uses[id]; obj != nil && obj.Type() != nil {
				visit(obj.Type())
			}
		}
		return true
	})
}

// GenericMeta records per-type-parameter requirements discovered while
// verifying a generic function or method body (N3, N4).
type GenericMeta struct {
	// NoCode lists type-parameter indices whose concrete type arguments cannot
	// hold code (e.g. because the body called a trusted generic function).
	NoCode []bool
	// UsesEq lists type-parameter indices on which the body executes == or !=
	// (requiring strictlyComparable at verified call sites, Q1).
	UsesEq []bool
	// UsesMapKey lists type-parameter indices used as a map key type
	// (requiring mapKeyed at verified call sites, Q1).
	UsesMapKey []bool
	// UsesMultiSize lists type-parameter indices placed into a multi-field
	// struct or array in the body (requiring !holdsArrayValue to prevent
	// MaxAlloc multiplication bypass, D6).
	UsesMultiSize []bool
}
