package vego

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"math/big"
	"slices"
	"strings"

	"github.com/spachava753/laas/vego/internal/logic"
	"github.com/spachava753/laas/vego/internal/spans"
)

// The places a value can be assigned to.
const (
	placeBlank = iota // the blank identifier
	placeLocal        // a local variable, or a field of one that holds a struct
	placeMem          // a struct a pointer points to, an element of a slice, or fields of one of these
	placeMap          // the value a map has for a key
)

// lvalue is an assignment target.
type lvalue struct {
	kind   int
	typ    types.Type // the type of what is assigned
	leaves []leaf
	pos    token.Pos
	// expr is the expression assigned to.
	expr ast.Expr
	text string
	// owned is set when what is assigned is an owned field (owns.go).
	owned *ownedStore
	// local and lo locate the leaves of a placeLocal inside its variable.
	local *types.Var
	lo    int
	// A placeMem starts from a pointer, from a slice and an index, or from
	// a variable that lives in memory. cells are the cells of what is
	// assigned and offset is where it starts, both counted from the start of
	// the struct pointed to, of the element, or of the variable. declares is
	// set when the assignment creates the variable.
	box          *types.Var
	global       *types.Var
	boxGlobal    *types.Var
	declares     bool
	pointer      ast.Expr
	slice, index ast.Expr
	cells        []cell
	offset       int64
	// mapType is the type of the map of a placeMap, with slice and index
	// holding the map and the key.
	mapType types.Type
	// ref is the allocation or the map, and at the position of the struct
	// or element, or the key, once the target has been evaluated.
	ref, at *logic.Term
	// element is set for an element of an array that a local variable
	// holds or that lies in a variable whose address is taken: the index
	// expression, and once the target has been evaluated its value. The
	// other fields locate the whole array.
	element      ast.Expr
	elementIndex *logic.Term
	arrayType    types.Type
	elemLo       int
	// hops lists intermediate embedded pointers followed to reach the
	// struct where the target lies (F49).
	hops []ptrHop
}

// ptrHop is one intermediate embedded pointer followed while locating a field
// target. For the first hop, either base is the pre-hop lvalue or
// valueExpr/valuePath evaluates a non-addressable base value up to the
// pointer field. Subsequent hops read the pointer field from the previous
// hop's pointee struct.
type ptrHop struct {
	base      *lvalue
	valueExpr ast.Expr
	valuePath []int
	cells     []cell
	offset    int64
	holder    types.Type
	ptrType   types.Type
	pointee   types.Type
}

// place determines what kind of storage an assignment target is, without
// evaluating it.
func (v *fnVerifier) place(e ast.Expr) lvalue {
	e = ast.Unparen(e)
	lv := lvalue{pos: e.Pos(), text: types.ExprString(e)}
	switch e := e.(type) {
	case *ast.Ident:
		if e.Name == "_" {
			return lv
		}
		variable, ok := v.info.ObjectOf(e).(*types.Var)
		if ok && variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope() && reachesArrayPointer(variable.Type(), nil) {
			v.unsupported(e.Pos(), arrayRefusal(rPointerToArray, variable.Type()), arrayPointerRefusal(e.Name, variable.Type()))
		}
		switch {
		case ok && variable.Pkg() == v.pass.Pkg && v.isBoxedGlobal(variable):
			// A struct variable whose address is taken, at its allocation.
			lv.kind, lv.boxGlobal, lv.typ, lv.cells = placeMem, variable, variable.Type(), ownPlace(v.cellsOf(storedAs(variable.Type())))
			lv.leaves = mustLayout(variable.Type())
			return lv
		case ok && v.isAssigned(variable):
			// The storage of an assigned package-level variable.
			lv.kind, lv.global, lv.typ, lv.cells = placeMem, variable, variable.Type(), v.globalCells(variable)
			lv.leaves = mustLayout(variable.Type())
			return lv
		case ok && packageVariableOf(variable, "") != nil:
			v.unsupported(e.Pos(), rGlobalAssign, fmt.Sprintf("%s is a package-level variable, which a verified function cannot assign yet", e.Name))
		case !ok || variable.Pkg() != v.pass.Pkg:
			v.unsupported(e.Pos(), rAssignTarget, fmt.Sprintf("%s is not a local variable", e.Name))
		}
		if v.boxed[variable] {
			// A variable of a single value lives in its box: its cells,
			// under its own type.
			lv.kind, lv.box, lv.typ, lv.cells = placeMem, variable, variable.Type(), v.cellsOf(storedAs(variable.Type()))
			break
		}
		lv.kind, lv.local, lv.typ = placeLocal, variable, variable.Type()
	case *ast.StarExpr:
		if array, ok := arrayPointer(v.info.TypeOf(e.X)); ok {
			// The array a pointer to one points to, written whole: the run
			// of its elements from the pointer's position, which counts
			// elements already, so the run starts there (arrayPointer).
			run := v.cellsOf(array)[0]
			run.unit = 1
			lv.kind, lv.slice, lv.typ, lv.cells = placeMem, e.X, array, []cell{run}
			break
		}
		object, ok := pointee(v.info.TypeOf(e.X))
		if !ok {
			v.unsupported(e.Pos(), typeClass(v.info.TypeOf(e.X)), fmt.Sprintf("pointers of type %s are not supported", v.info.TypeOf(e.X)))
		}
		lv.kind, lv.pointer, lv.typ, lv.cells = placeMem, e.X, object, v.cellsOf(object)
		if isBoxType(object) {
			// What a box holds has the type the pointer points to, which a
			// value assigned to it is converted to (an interface value).
			lv.typ = v.info.TypeOf(e)
		}
	case *ast.IndexExpr:
		t := v.info.TypeOf(e.X)
		if isArray(t) {
			lv = v.place(e.X)
			if lv.element != nil || !(lv.kind == placeLocal || lv.kind == placeMem) {
				v.unsupported(e.Pos(), rAssignTarget, fmt.Sprintf("only elements of arrays that local variables hold or that lie in a struct can be assigned, not those of %s", types.ExprString(e.X)))
			}
			elem := t.Underlying().(*types.Array).Elem()
			if unrolledArray(t) && lv.kind == placeMem && lv.global == nil {
				lv = lvalue{kind: placeMem, pos: e.Pos(), text: types.ExprString(e), box: lv.box, slice: e.X, index: e.Index, typ: elem, cells: v.cellsOf(elem)}
				break
			}
			lv.pos, lv.text, lv.element, lv.arrayType, lv.typ = e.Pos(), types.ExprString(e), e.Index, t, elem
			break
		}
		if isMap(t) && mapModelled(t) {
			_, elem := mapParts(t)
			lv.kind, lv.slice, lv.index, lv.mapType, lv.typ = placeMap, e.X, e.Index, t, elem
			break
		}
		if isMap(t) {
			v.unsupported(e.Pos(), mapClass(t), fmt.Sprintf("assigning into a %s is not supported", t))
		}
		if !sliceLike(t) {
			v.unsupported(e.Pos(), rAssignTarget, fmt.Sprintf("only elements of slices can be assigned, not those of a %s", t))
		}
		if isArray(elemType(t)) {
			v.unsupported(e.Pos(), arrayRefusal(rTypeArrayElem, t), fmt.Sprintf("assigning an element of a %s is not supported: slices of arrays are not supported yet", t))
		}
		lv.kind, lv.slice, lv.index, lv.typ, lv.cells = placeMem, e.X, e.Index, elemType(t), v.cellsOf(elemType(t))
	case *ast.SelectorExpr:
		lv = v.fieldPlace(e)
	default:
		v.unsupported(e.Pos(), rAssignTarget, "only variables, fields, and slice elements can be assigned")
	}
	var ok bool
	if lv.leaves, ok = layoutOf(lv.typ); !ok {
		v.unsupported(lv.pos, typeClass(lv.typ), fmt.Sprintf("%s has unsupported type %s%s", lv.text, lv.typ, unsupportedHint(lv.typ)))
	}
	v.refuseTooLarge(lv.pos, lv.typ)
	return lv
}

// fieldPlace determines the storage of a field selection x.f: part of the
// struct x points to, or part of wherever the struct x itself is stored.
func (v *fnVerifier) fieldPlace(e *ast.SelectorExpr) lvalue {
	selection := v.info.Selections[e]
	if variable, ok := v.info.Uses[e.Sel].(*types.Var); ok && selection == nil && variable.Pkg() != v.pass.Pkg && !v.dataType(variable.Type(), map[types.Type]bool{}) {
		v.unsupported(e.Pos(), rGlobalType, fmt.Sprintf("%s is a variable of package %s that holds code, and code of this package stored there would be run by that package "+
			"at times no contract describes; keeping code to run later is not supported yet", types.ExprString(e), variable.Pkg().Path()))
	}
	if variable, ok := v.info.Uses[e.Sel].(*types.Var); ok && selection == nil && v.isAssigned(variable) {
		lv := lvalue{pos: e.Pos(), text: types.ExprString(e), expr: e}
		lv.kind, lv.global, lv.typ, lv.cells = placeMem, variable, variable.Type(), v.globalCells(variable)
		lv.leaves = mustLayout(variable.Type())
		return lv
	}
	if variable, ok := v.info.Uses[e.Sel].(*types.Var); ok && selection == nil && v.isBoxedGlobal(variable) {
		v.unsupported(e.Pos(), rGlobalAssign, v.foreignBoxedWhy(variable))
	}
	if variable, ok := v.info.Uses[e.Sel].(*types.Var); ok && selection == nil && variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope() {
		v.unsupported(e.Pos(), rGlobalAssign, fmt.Sprintf("%s is a package-level variable of package %s, and assigning one is not supported yet",
			types.ExprString(e), variable.Pkg().Path()))
	}
	if selection == nil || selection.Kind() != types.FieldVal {
		v.unsupported(e.Pos(), rAssignTarget, "only variables, fields, and slice elements can be assigned")
	}
	var lv lvalue
	startIdx := 0
	if object, viaPointer := pointee(v.info.TypeOf(e.X)); viaPointer {
		lv = lvalue{kind: placeMem, pointer: e.X, typ: object, cells: v.cellsOf(object)}
	} else if !v.canPlace(e.X) && hopsPointer(v.info.TypeOf(e.X), selection.Index()) {
		// A non-addressable struct value (such as a call result or map
		// lookup) whose promoted field lies behind an embedded pointer:
		// evaluate the base value up to the first pointer hop.
		cur := v.info.TypeOf(e.X)
		for k, idx := range selection.Index()[:len(selection.Index())-1] {
			ft := cur.Underlying().(*types.Struct).Field(idx).Type()
			if obj, ok := pointee(ft); ok {
				hop := ptrHop{valueExpr: e.X, valuePath: selection.Index()[:k+1], ptrType: ft, pointee: obj}
				lv = lvalue{kind: placeMem, typ: obj, cells: v.cellsOf(obj), hops: []ptrHop{hop}}
				startIdx = k + 1
				break
			}
			cur = ft
		}
	} else {
		lv = v.place(e.X)
	}
	lv.pos, lv.text = e.Pos(), types.ExprString(e)
	if lv.kind == placeMap {
		v.unsupported(e.Pos(), rAssignTarget, "a field of a map value cannot be assigned; assign the whole value")
	}
	for _, index := range selection.Index()[startIdx:] {
		if _, isArrPtr := arrayPointer(lv.typ); isArrPtr {
			v.unsupported(e.Pos(), arrayRefusal(rPointerToArray, lv.typ), arrayPointerRefusal(types.ExprString(e), lv.typ))
		}
		if object, viaPointer := pointee(lv.typ); viaPointer {
			var hop ptrHop
			if len(lv.hops) == 0 {
				prev := lv
				prev.leaves = mustLayout(prev.typ)
				hop = ptrHop{base: &prev, ptrType: lv.typ, pointee: object}
			} else {
				hop = ptrHop{cells: lv.cells, offset: lv.offset, holder: lv.hops[len(lv.hops)-1].pointee, ptrType: lv.typ, pointee: object}
			}
			hops := append(slices.Clip(lv.hops), hop)
			lv = lvalue{kind: placeMem, pos: e.Pos(), text: types.ExprString(e), typ: object, cells: v.cellsOf(object), hops: hops}
		}
		u, isStruct := lv.typ.Underlying().(*types.Struct)
		if !isStruct {
			v.unsupported(e.Pos(), typeClass(lv.typ), fmt.Sprintf("field selection through %s is not supported", lv.typ))
		}
		field := u.Field(index)
		lo, hi, ok := fieldLeaves(lv.typ, index)
		if !ok {
			v.unsupported(e.Pos(), fieldClass(field.Type()), fmt.Sprintf("field %s has unsupported type %s", field.Name(), field.Type()))
		}
		lv.owned = nil
		if ownedFieldAt(lv.typ, index) {
			lv.owned = &ownedStore{holder: lv.typ, index: index, off: lv.offset}
		}
		if lv.kind == placeMem && lv.element == nil {
			lv.cells, lv.offset = lv.cells[lo:hi], lv.offset+v.fieldOffset(lv.typ, index)
		}
		if lv.element != nil {
			lv.elemLo += lo
		} else {
			lv.lo += lo
		}
		lv.typ = field.Type()
	}
	return lv
}

// canPlace reports whether e is a syntactic assignment target that place can
// inspect without refusing non-addressable expressions (such as call results,
// composite literals, conversions, or map reads).
func (v *fnVerifier) canPlace(e ast.Expr) bool {
	isAssignableVar := func(variable *types.Var) bool {
		if variable == nil {
			return false
		}
		if variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope() {
			return v.isAssigned(variable) || variable.Pkg() == v.pass.Pkg && v.isBoxedGlobal(variable)
		}
		return true
	}
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		if e.Name == "_" {
			return true
		}
		variable, _ := v.info.ObjectOf(e).(*types.Var)
		return isAssignableVar(variable)
	case *ast.StarExpr:
		return true
	case *ast.IndexExpr:
		t := v.info.TypeOf(e.X)
		return sliceLike(t) || isArray(t) && v.canPlace(e.X)
	case *ast.SelectorExpr:
		if v.info.Selections[e] == nil {
			variable, _ := v.info.Uses[e.Sel].(*types.Var)
			return isAssignableVar(variable)
		}
		sel := v.info.Selections[e]
		if sel.Kind() != types.FieldVal {
			return false
		}
		if _, viaPointer := pointee(v.info.TypeOf(e.X)); viaPointer {
			return true
		}
		return v.canPlace(e.X)
	}
	return false
}

// lvalue resolves an assignment target: the pointer, or the slice and the
// index, it mentions are evaluated, and a nil pointer or an index out of
// range is ruled out. guard holds the conditions under which the target is
// evaluated at all.
func (v *fnVerifier) lvalue(e ast.Expr, st *state, guard []*logic.Term) lvalue {
	lv := v.place(e)
	lv.expr = e
	return v.resolveLvalue(lv, st, guard)
}

// resolveLvalue evaluates the dynamic base of an assignment target (any
// embedded pointer hops, pointer dereference, slice or array index, or map
// key), checking nil pointers and bounds before returning the resolved target.
func (v *fnVerifier) resolveLvalue(lv lvalue, st *state, guard []*logic.Term) lvalue {
	if len(lv.hops) > 0 {
		start := exprStart{events: v.unit.events, unordered: len(v.unit.unordered)}
		h0 := lv.hops[0]
		var ptr value
		if h0.valueExpr != nil {
			baseVal := v.eval(h0.valueExpr, st, guard)
			ptr = v.fields(baseVal, v.info.TypeOf(h0.valueExpr), h0.valuePath, st, guard, lv.pos, start, lv.text)
		} else {
			baseLV := v.resolveLvalue(*h0.base, st, guard)
			ptr = v.loadRecorded(baseLV, st, guard, start)
		}
		v.checkNil(st, guard, ptr[0], lv.pos)
		for _, h := range lv.hops[1:] {
			curPtr := ptr
			cells := resolveCells(h.cells, curPtr)
			holder := structOrNil(h.holder)
			if holder != nil && isBoxType(holder) {
				holder = nil
			}
			ptr = v.readAt(st, guard, start, lv.text, lv.pos, func(sink *state, mem memory) value {
				val := v.fetchIn(sink, mem, cells, curPtr[0], curPtr[1], holder)
				v.noteTyped(sink, val, h.ptrType)
				return val
			})
			v.checkNil(st, guard, ptr[0], lv.pos)
		}
		lv.ref, lv.at = ptr[0], ptr[1]
		lv.cells = resolveCells(lv.cells, ptr)
		if lv.element != nil {
			lv.elementIndex = v.expr(lv.element, st, guard)
			n := arrayLen(lv.arrayType)
			v.checkIndex(st, guard, logic.IntLit(n), lv.elementIndex, lv.pos)
		}
		return lv
	}
	switch {
	case lv.global != nil:
		v.noteGlobal(st, lv.global)
		lv.ref, lv.at = globalRef(lv.global), logic.IntLit(0)
	case lv.boxGlobal != nil:
		pointer := v.boxedPointer(st, lv.boxGlobal, lv.pos)
		lv.ref, lv.at = pointer[0], pointer[1]
		lv.cells = ownPlace(lv.cells)
	case lv.kind == placeMem && lv.slice != nil && isArray(v.info.TypeOf(lv.slice)):
		header := v.arrayHeader(lv.slice, st, guard)
		index := v.expr(lv.index, st, guard)
		v.checkIndex(st, guard, header[2], index, lv.pos)
		slice := types.NewSlice(v.info.TypeOf(lv.slice).Underlying().(*types.Array).Elem())
		lv.ref, lv.at = header[0], v.elementAt(header, slice, index)
	case lv.box != nil:
		// A variable that an assignment creates has no place yet.
		if lv.expr != nil {
			if id, ok := ast.Unparen(lv.expr).(*ast.Ident); ok && v.info.Defs[id] != nil {
				lv.declares = true
				break
			}
		}
		held := st.vals[lv.box]
		if held == nil {
			v.unsupported(lv.pos, rAssignInPlace, fmt.Sprintf("%s is used before it is declared", lv.box.Name()))
		}
		lv.ref, lv.at = held[0], held[1]
		lv.cells = ownPlace(lv.cells)
	case lv.kind == placeMem && lv.pointer != nil:
		pointer := v.eval(lv.pointer, st, guard)
		v.checkNil(st, guard, pointer[0], lv.pos)
		lv.ref, lv.at = pointer[0], pointer[1]
		lv.cells = resolveCells(lv.cells, pointer)
	case lv.kind == placeMem && lv.slice != nil && lv.index == nil:
		// What a pointer to an array points to, whole.
		header := v.eval(lv.slice, st, guard)
		v.checkNil(st, guard, header[0], lv.pos)
		lv.ref, lv.at = header[0], header[1]
	case lv.kind == placeMem:
		header, index := v.eval(lv.slice, st, guard), v.expr(lv.index, st, guard)
		if _, ok := arrayPointer(v.info.TypeOf(lv.slice)); ok {
			// Go dereferences a pointer to an array to index it.
			v.checkNil(st, guard, header[0], lv.pos)
		}
		v.checkIndex(st, guard, header[2], index, lv.pos)
		// A slice that has an element has an array.
		st.assume(logic.Implies(logic.And(guard...), logic.Not(logic.Eq(header[0], logic.RefLit(0)))))
		lv.ref, lv.at = header[0], v.elementAt(header, v.info.TypeOf(lv.slice), index)
	case lv.kind == placeMap:
		keyType, _ := mapParts(lv.mapType)
		lv.ref, lv.at = v.expr(lv.slice, st, guard), v.evalAs(lv.index, keyType, st, guard)[0]
	}
	if lv.element != nil {
		lv.elementIndex = v.expr(lv.element, st, guard)
		n := arrayLen(lv.arrayType)
		v.checkIndex(st, guard, logic.IntLit(n), lv.elementIndex, lv.pos)
	}
	return lv
}

// noteHolder notes the struct an assignment target in memory lies in, for
// the fact between struct values of one type (noteStruct).
func (v *fnVerifier) noteHolder(st *state, lv lvalue) {
	if holder := v.holderOf(lv); holder != nil {
		v.noteStruct(st, v.structAt(holder, lv.ref, lv.at))
	}
}

// holderOf returns the struct type of the value an assignment target in
// memory lies in, whose start lv.at is and from which lv.cells count, or
// nil: the struct a pointer points to, an element of a slice of structs,
// or a struct variable that lives in memory. A box is none of these.
func (v *fnVerifier) holderOf(lv lvalue) types.Type {
	var holder types.Type
	switch {
	case len(lv.hops) > 0:
		holder = lv.hops[len(lv.hops)-1].pointee
	case lv.global != nil:
		// The storage of an assigned package-level variable lies in
		// regions of its own.
		return nil
	case lv.slice != nil && isArray(v.info.TypeOf(lv.slice)):
		holder = v.info.TypeOf(lv.slice).Underlying().(*types.Array).Elem()
	case lv.box != nil:
		holder = storedAs(lv.box.Type())
	case lv.boxGlobal != nil:
		holder = lv.boxGlobal.Type()
	case lv.pointer != nil:
		holder, _ = pointee(v.info.TypeOf(lv.pointer))
	case lv.slice != nil:
		holder = elemType(v.info.TypeOf(lv.slice))
	}
	if holder == nil || !isStructType(holder) || isBoxType(holder) {
		// A box is no struct value of its byte size (F13 of the review of
		// step 1 of F42): a write through it records no base.
		return nil
	}
	return holder
}

// structOrNil returns a type when it is a struct type, and nil otherwise.
func structOrNil(t types.Type) types.Type {
	if isStructType(t) {
		return t
	}
	return nil
}

// bounds returns the positions the cells of a place cover, counted like the
// cells themselves.
func bounds(cells []cell) (lo, hi int64) {
	for i, c := range cells {
		if i == 0 || c.off < lo {
			lo = c.off
		}
		// The run of an array, or a floored element of an unrolled reference
		// array inside a struct, covers its bytes.
		width := max(c.run*c.unit, 1)
		if c.floored {
			width = max(c.size, 1)
		}
		hi = max(hi, c.off+width)
	}
	return lo, hi
}

// loadRecorded returns the current value of an assignment target without
// evaluating its operands a second time. Reading memory is recorded in the
// unit; start is the number of events before the operands of the target
// were evaluated.
func (v *fnVerifier) loadRecorded(lv lvalue, st *state, guard []*logic.Term, start exprStart) value {
	switch lv.kind {
	case placeLocal:
		whole := st.vals[lv.local]
		if whole == nil {
			v.unsupported(lv.pos, rAssignInPlace, "this operand cannot be read and updated in place")
		}
		if lv.element != nil {
			if unrolledArray(lv.arrayType) {
				arrLen := len(mustLayout(lv.arrayType))
				arrVal := whole[lv.lo : lv.lo+arrLen]
				if _, captured := v.captured[lv.local]; captured {
					arrVal = v.readCapturedPart(st, guard, start, lv.local, lv.lo, arrLen, lv.text, lv.pos)
				}
				return v.unrolledAtSlice(st, arrVal, lv.arrayType, lv.elementIndex, lv.elemLo, len(lv.leaves))
			}
			array := whole[lv.lo]
			if _, captured := v.captured[lv.local]; captured {
				array = v.readCapturedPart(st, guard, start, lv.local, lv.lo, 1, lv.text, lv.pos)[0]
			}
			element := logic.Select(array, lv.elementIndex)
			st.assume(logic.Implies(logic.And(guard...), v.typeFact(element, lv.typ)))
			return value{element}
		}
		if _, captured := v.captured[lv.local]; captured {
			return v.readCapturedPart(st, guard, start, lv.local, lv.lo, len(lv.leaves), lv.text, lv.pos)
		}
		return whole[lv.lo : lv.lo+len(lv.leaves)]
	case placeMem, placeMap:
		return v.readAt(st, guard, start, lv.text, lv.pos, func(sink *state, mem memory) value {
			return v.loadIn(lv, sink, mem)
		})
	}
	v.unsupported(lv.pos, rAssignInPlace, "this operand cannot be read and updated in place")
	return nil
}

// loadIn reads what an assignment target in memory holds in some memory.
func (v *fnVerifier) loadIn(lv lvalue, sink *state, mem memory) value {
	if lv.kind == placeMap {
		return v.mapValue(sink, mem, lv.mapType, lv.ref, lv.at)
	}
	if lv.element != nil {
		if unrolledArray(lv.arrayType) {
			arrVal := v.fetch(sink, mem, lv.cells, lv.ref, lv.at)
			v.noteTyped(sink, arrVal, lv.arrayType)
			return v.unrolledAtSlice(sink, arrVal, lv.arrayType, lv.elementIndex, lv.elemLo, len(lv.leaves))
		}
		c := lv.cells[0]
		at := logic.Add(c.start(lv.at), lv.elementIndex)
		region := v.tableAt(sink, mem, c.key, logic.SeqOf(logic.SeqOf(c.sort)), lv.ref, at)
		element := logic.Select(logic.Select(region, lv.ref), at)
		sink.assume(v.typeFact(element, lv.typ))
		return value{element}
	}
	val := v.fetch(sink, mem, lv.cells, lv.ref, lv.at)
	v.noteTyped(sink, val, lv.typ)
	v.noteReached(sink, lv.cells, lv.ref, lv.at, lv.typ, lv.typ)
	return val
}

// store performs an assignment in the symbolic state. A write to memory must
// be one the function is allowed to make.
func (v *fnVerifier) store(lv lvalue, val value, st *state) {
	checkGrowth(val)
	if lv.kind != placeBlank && len(val) != len(lv.leaves) {
		v.unsupported(lv.pos, rAssignInPlace, fmt.Sprintf("a value of this type cannot be assigned to %s", lv.text))
	}
	if lv.kind == placeMem && lv.element != nil {
		if unrolledArray(lv.arrayType) {
			// An element (or a field of one) of a kind-2 assigned unrolled
			// array, whose elements live in private var regions (F11 of F45).
			n := int(arrayLen(lv.arrayType))
			stride := len(mustLayout(lv.arrayType)) / n
			if lv.elementIndex.Op == logic.OpIntLit && lv.elementIndex.Big == nil && 0 <= lv.elementIndex.Val && lv.elementIndex.Val < int64(n) {
				lo := int(lv.elementIndex.Val)*stride + lv.elemLo
				targetCells := lv.cells[lo : lo+len(val)]
				w := written{ref: lv.ref, parts: stretchesOf(targetCells, lv.at)}
				v.checkWriteOr(st, nil, w, lv.pos, lv.text+" is assigned", "", v.notListable(lv.expr, lv.pos))
				v.put(st, targetCells, lv.ref, lv.at, val)
				return
			}
			touched := make([]cell, 0, n*len(val))
			for k := range n {
				lo := k*stride + lv.elemLo
				touched = append(touched, lv.cells[lo:lo+len(val)]...)
			}
			w := written{ref: lv.ref, parts: stretchesOf(touched, lv.at)}
			v.checkWriteOr(st, nil, w, lv.pos, lv.text+" is assigned", "", v.notListable(lv.expr, lv.pos))
			cur := v.fetch(st, st.mem, lv.cells, lv.ref, lv.at)
			updated := v.unrolledSetSlice(st, cur, lv.arrayType, lv.elementIndex, lv.elemLo, val)
			for k := range n {
				lo := k*stride + lv.elemLo
				v.put(st, lv.cells[lo:lo+len(val)], lv.ref, lv.at, updated[lo:lo+len(val)])
			}
			return
		}
		// An element of an array in memory: in a variable whose address
		// is taken, which the function made, in a struct, or in an assigned
		// package-level variable.
		c := lv.cells[0]
		at := logic.Add(c.start(lv.at), lv.elementIndex)
		w := written{ref: lv.ref, parts: []stretch{{key: c.key, lo: at, hi: logic.Add(at, logic.IntLit(1)), one: true}}}
		if lv.box == nil {
			v.checkWriteOr(st, nil, w, lv.pos, lv.text+" is assigned", "", v.notListable(lv.expr, lv.pos))
		} else {
			v.checkNotForbidden(st, nil, w, lv.pos, lv.text+" is assigned")
		}
		v.noteHolder(st, lv)
		v.writeAt(st, c.key, c.sort, lv.ref, at, val[0])
		v.havocOverlapping(st, []string{c.key}, lv.ref)
		return
	}
	switch lv.kind {
	case placeLocal:
		// Values are shared between states, so the variable gets a new one.
		whole := slices.Clone(st.vals[lv.local])
		if whole == nil {
			whole = zeroValue(lv.local.Type())
		}
		if lv.element != nil {
			if unrolledArray(lv.arrayType) {
				arrLen := len(mustLayout(lv.arrayType))
				arrVal := whole[lv.lo : lv.lo+arrLen]
				updated := v.unrolledSetSlice(st, arrVal, lv.arrayType, lv.elementIndex, lv.elemLo, val)
				copy(whole[lv.lo:], updated)
			} else {
				// What is written, and where, may have been read from the
				// array, as in a[i] = a[i-1] + 1; see apart.
				array := whole[lv.lo]
				whole[lv.lo] = logic.Store(array, v.apart(st, lv.elementIndex, array.Sort), v.apart(st, val[0], array.Sort))
			}
		} else {
			copy(whole[lv.lo:], val)
		}
		st.vals[lv.local] = whole
	case placeMem:
		if lv.declares {
			v.bind(st, lv.box, val)
			break
		}
		// A variable that lives in memory was created by this function,
		// which may therefore write it, unless a trusted function that runs
		// this code may write it too.
		w := written{ref: lv.ref, parts: stretchesOf(lv.cells, lv.at)}
		if lv.box == nil {
			v.writeBase = v.holderOf(lv)
			v.checkWriteOr(st, nil, w, lv.pos, lv.text+" is assigned", "", v.notListable(lv.expr, lv.pos))
			v.writeBase = nil
		} else {
			v.checkNotForbidden(st, nil, w, lv.pos, lv.text+" is assigned")
		}
		v.noteHolder(st, lv)
		v.putIn(st, v.holderOf(lv), lv.cells, lv.ref, lv.at, val)
	case placeMap:
		v.mapStore(st, lv.mapType, lv.ref, lv.at, val, true, lv.pos, lv.text+" is assigned")
	}
}

// assign executes an assignment. The operands of the targets and the
// right-hand sides are evaluated first, as one unit, and only then are the
// targets updated, in order. An append as the right-hand side continues
// once for each way it can turn out, and ends the unit itself.
func (v *fnVerifier) assign(s *ast.AssignStmt, st *state, k func(*state)) {
	before := st.brk
	v.openUnit(st)
	targets := make([]lvalue, len(s.Lhs))
	for i, lhs := range s.Lhs {
		// A variable bound to a literal has no value; its calls run the
		// literal.
		if v.isBoundLiteral(lhs) {
			targets[i] = lvalue{kind: placeBlank}
			continue
		}
		v.refuseWriteThrough(lhs)
		targets[i] = v.lvalue(lhs, st, nil)
	}
	simple := s.Tok == token.ASSIGN || s.Tok == token.DEFINE
	var values []value
	switch {
	case !simple:
		op := map[token.Token]token.Token{
			token.ADD_ASSIGN: token.ADD, token.SUB_ASSIGN: token.SUB, token.MUL_ASSIGN: token.MUL,
			token.QUO_ASSIGN: token.QUO, token.REM_ASSIGN: token.REM,
			token.SHL_ASSIGN: token.SHL, token.SHR_ASSIGN: token.SHR, token.AND_ASSIGN: token.AND,
			token.OR_ASSIGN: token.OR, token.XOR_ASSIGN: token.XOR, token.AND_NOT_ASSIGN: token.AND_NOT,
		}[s.Tok]
		// x op= y reads x once, as one of the operands.
		current := v.loadRecorded(targets[0], st, nil, exprStart{})
		operand := v.expr(s.Rhs[0], st, nil)
		if _, single := sortOf(targets[0].typ); !single {
			v.unsupported(s.Pos(), withDetail(rAssignMulti, s.Tok.String()), fmt.Sprintf("operator %s is not supported here", s.Tok))
		}
		values = []value{{v.binary(op, current[0], operand, v.info.TypeOf(s.Lhs[0]), s.TokPos, st, nil)}}
	case len(s.Rhs) == 1 && len(s.Lhs) == 1 && v.useAppendTo(s.Rhs[0], v.targetType(targets[0], s.Rhs[0])):
		v.appendTo(ast.Unparen(s.Rhs[0]).(*ast.CallExpr), st, func(next *state, result value) {
			v.checkOwnedTarget(next, targets[0], result, s.Rhs[0], before)
			v.followStore(next, targets[0], result)
			v.store(targets[0], result, next)
			k(next)
		})
		return
	case len(s.Rhs) == 1 && len(s.Lhs) == 2 && v.isMapRead(s.Rhs[0]):
		values = v.evalMapRead(s.Rhs[0], targets, st, s.Pos())
	case len(s.Rhs) == 1 && len(s.Lhs) > 1:
		values = v.callResults(s.Rhs[0], st, wanted(targets))
	default:
		for i, rhs := range s.Rhs {
			if v.isBoundLiteral(s.Lhs[i]) {
				values = append(values, nil)
				continue
			}
			values = append(values, v.evalAs(rhs, v.targetType(targets[i], rhs), st, nil))
		}
	}
	v.closeUnit(st)
	for i, target := range targets {
		var rhs ast.Expr
		if len(s.Rhs) == len(s.Lhs) {
			rhs = s.Rhs[i]
		} else if len(s.Rhs) == 1 && !v.isMapRead(s.Rhs[0]) {
			rhs = s.Rhs[0]
		}
		v.checkOwnedTarget(st, target, values[i], rhs, before)
		v.followStore(st, target, values[i])
		v.store(target, values[i], st)
	}
	k(st)
}

// targetType returns the type a right-hand side is converted to on
// assignment, which matters for nil.
func (v *fnVerifier) targetType(target lvalue, rhs ast.Expr) types.Type {
	if target.kind == placeBlank {
		return v.info.TypeOf(rhs)
	}
	return target.typ
}

// evalMapRead evaluates v, ok := m[k] for a modelled map.
func (v *fnVerifier) evalMapRead(e ast.Expr, targets []lvalue, st *state, pos token.Pos) []value {
	read := ast.Unparen(e).(*ast.IndexExpr)
	t := v.info.TypeOf(read.X)
	keyType, elem := mapParts(t)
	// As for the results of a call, the value must have the type of
	// what it is assigned to.
	if want := wanted(targets)[0]; want != nil && !types.Identical(want, elem) {
		v.unsupported(pos, rConvMultiValue, fmt.Sprintf("converting a %s to a %s is not supported here; assign the value to a variable of its own type first", elem, want))
	}
	start := exprStart{events: v.unit.events, unordered: len(v.unit.unordered)}
	ref, key := v.expr(read.X, st, nil), v.evalAs(read.Index, keyType, st, nil)[0]
	v.unit.starts = append(v.unit.starts, start)
	both := v.readAt(st, nil, start, types.ExprString(read), read.Pos(), func(sink *state, mem memory) value {
		return append(slices.Clone(v.mapValue(sink, mem, t, ref, key)), v.mapHas(sink, mem, t, ref, key))
	})
	v.unit.starts = v.unit.starts[:len(v.unit.starts)-1]
	return []value{both[:len(both)-1], both[len(both)-1:]}
}

// isMapRead reports whether an expression reads a map of a modelled type.
func (v *fnVerifier) isMapRead(e ast.Expr) bool {
	read, ok := ast.Unparen(e).(*ast.IndexExpr)
	if !ok {
		return false
	}
	t := v.info.TypeOf(read.X)
	return isMap(t) && mapModelled(t)
}

func (v *fnVerifier) isAppend(e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	return ok && isBuiltin(v.info, call, "append")
}

// useAppendTo reports whether a whole-RHS or single-return append should take
// the branching appendTo fast path rather than non-branching evalAppend.
// Conversions (such as []T -> any) and structs with floored/run elem regions
// go through evalAs -> evalAppend, which handles conversions and exact cell
// offsets on both 64-bit and 32-bit targets.
func (v *fnVerifier) useAppendTo(rhs ast.Expr, target types.Type) bool {
	if !v.isAppend(rhs) || !isSlice(target) {
		return false
	}
	t := v.info.TypeOf(rhs)
	if !isSlice(t) {
		return false
	}
	elem := elemType(t)
	if _, ok := elemLayout(elem); ok && isStructType(elem) {
		for _, c := range v.cellsOf(elem) {
			if reg := v.regionOfKey(c.key); reg.Elem && reg.Size > 1 {
				return false
			}
		}
	}
	return true
}

// callResults evaluates a call whose results are assigned one by one to
// things of the given types, nil for the blank identifier. Each result must
// have the type it is assigned to: Go would convert it otherwise, and a
// pointer or struct that becomes an error is a value the verifier does not
// follow.
func (v *fnVerifier) callResults(e ast.Expr, st *state, wants []types.Type) []value {
	if len(wants) > 1 && wants[0] == nil {
		if v.discarded == nil {
			v.discarded = map[ast.Expr]bool{}
		}
		v.discarded[ast.Unparen(e)] = true
	}
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if assert, asserted := ast.Unparen(e).(*ast.TypeAssertExpr); asserted {
		// v, ok := x.(T): each result must have the type it is assigned
		// to, as for a call.
		values := v.assertion(assert, st, nil, true)
		for i, want := range wants[:min(len(wants), 2)] {
			if have := []types.Type{v.info.TypeOf(assert.Type), types.Typ[types.Bool]}[i]; want != nil && !types.Identical(have, want) {
				v.unsupported(e.Pos(), rConvMultiValue, fmt.Sprintf("converting a %s to a %s is not supported here; assign the value to a variable of its own type first", have, want))
			}
		}
		return values
	}
	if !ok {
		if read, isIdx := ast.Unparen(e).(*ast.IndexExpr); isIdx && isMap(v.info.TypeOf(read.X)) {
			t := v.info.TypeOf(read.X)
			v.unsupported(e.Pos(), mapClass(t), fmt.Sprintf("reading from a %s is not supported", t))
		}
		if un, isUnary := ast.Unparen(e).(*ast.UnaryExpr); isUnary && un.Op == token.ARROW {
			v.unsupported(e.Pos(), rChannel, "receiving from a channel is not supported")
		}
		v.unsupported(e.Pos(), rAssignMulti, "multi-value expressions other than function calls are not supported")
	}
	if tuple, isTuple := v.info.TypeOf(call).(*types.Tuple); isTuple {
		for i := range min(tuple.Len(), len(wants)) {
			if have := tuple.At(i).Type(); wants[i] != nil && !types.Identical(have, wants[i]) {
				v.unsupported(e.Pos(), rConvMultiValue, fmt.Sprintf("converting a %s to a %s is not supported here; assign the result to a variable of its own type first", have, wants[i]))
			}
		}
	}
	defer v.begin()()
	return v.call(call, st, nil)
}

// wanted lists the types of assignment targets, nil for the blank identifier.
func wanted(targets []lvalue) []types.Type {
	wants := make([]types.Type, len(targets))
	for i, target := range targets {
		if target.kind != placeBlank {
			wants[i] = target.typ
		}
	}
	return wants
}

// appendTo evaluates append(s, values...) and append(s, t...). Go writes
// the new elements into the array of s when its capacity allows, where
// every other slice of that array sees them, and otherwise copies
// everything to a new array. Which of the two happens is often unknown, so
// execution continues once for each. Writing in place is a write like any
// other: the function must be allowed to modify the capacity of s.
//
// With ..., the elements added are those of the slice t, or the bytes of
// the string t when s is a []byte. Go copies them as memmove does, so when t
// shares the array of s what is added is what t held before the write.
func (v *fnVerifier) appendTo(call *ast.CallExpr, st *state, k func(*state, value)) {
	if _, _, multi := multiArgCall(v.info, call); multi {
		v.unsupported(call.Pos(), rCallMultiArgs, "a call with several results as the arguments of append is not supported yet; bind the results to variables first")
	}
	v.refuseWriteThroughAs(&ast.IndexExpr{X: call.Args[0]}, types.ExprString(call))
	t := v.info.TypeOf(call)
	elem := elemType(t)
	if _, ok := elemLayout(elem); !ok {
		v.unsupported(call.Pos(), elemClass(elem), fmt.Sprintf("slices of %s are not supported", elem))
	}
	spread := call.Ellipsis.IsValid()
	// The append runs after its operands. Since it is not ordered like a
	// call, it is ordered after the calls of the targets only by an event
	// among its operands.
	u := v.unit
	operands := u.pushInternalCeiling()
	start, readsBefore, uWritesBefore := exprStart{events: u.events, unordered: len(u.unordered)}, len(u.reads), len(u.unordered)
	base := v.evalAs(call.Args[0], t, st, nil)
	var added []value
	var source value
	if spread {
		source = v.eval(call.Args[1], st, nil)
	} else {
		for _, arg := range call.Args[1:] {
			added = append(added, v.evalAs(arg, elem, st, nil))
		}
	}
	u.reachInternal(operands)
	// Each way the append can turn out closes a copy of the unit, and a
	// path that is not taken closes none; the unit is open no longer.
	v.unit = nil
	if !spread && len(added) == 0 {
		v.unit = u
		v.closeUnit(st)
		k(st, base)
		return
	}
	ref, length, capacity := base[0], base[2], base[3]
	cells, step := v.cellsOf(elem), v.span(elem)
	var keys []string
	sorts := map[string]logic.Sort{}
	for _, c := range cells {
		if _, seen := sorts[c.key]; !seen {
			keys = append(keys, c.key)
			sorts[c.key] = c.sort
		}
	}
	// count is how many elements are added, and extent how many positions
	// they take.
	count := logic.IntLit(int64(len(added)))
	fromString := spread && isString(v.info.TypeOf(call.Args[1]))
	switch {
	case fromString:
		count = v.named(st, "len", logic.Len(source[0]))
	case spread:
		count = source[2]
	}
	extent := logic.Mul(count, logic.IntLit(step))
	grown := logic.Add(length, count)
	tName := ""
	if spread {
		tName = types.ExprString(call.Args[1])
	}
	// readSource records the read of what t holds that the append makes,
	// which Go may make before or after the calls of the targets. When
	// before is set, the read comes before the write of this append, which
	// does not move.
	readSource := func(next *state, before bool) {
		if !spread || fromString {
			return
		}
		var c *ceiling
		if before {
			c = v.unit.pushInternalCeiling()
		}
		v.readAt(next, nil, start, "the elements of "+tName+" that append copies", call.Pos(), func(sink *state, mem memory) value {
			copied := make(value, len(keys))
			for i, key := range keys {
				copied[i] = logic.Subseq(v.row(sink, mem, key, sorts[key], source[0]), source[1], logic.Add(source[1], extent))
			}
			return copied
		})
		if before {
			v.unit.reachInternal(c)
		}
	}
	// copyFrom states that row holds, at the positions from at on, the
	// elements of t as they are in the memory of state next, for the region
	// key.
	copyFrom := func(next *state, key string, row, at *logic.Term) {
		index := v.bound("k")
		within := logic.And(logic.Le(logic.IntLit(0), index), logic.Lt(index, extent))
		var from *logic.Term
		if fromString {
			from = logic.Select(source[0], index)
		} else {
			old := logic.Select(next.mem.region(key, logic.SeqOf(logic.SeqOf(sorts[key]))), source[0])
			from = logic.Select(old, logic.Add(source[1], index))
		}
		next.assume(logic.Forall(index, logic.Implies(within, v.same(logic.Select(row, logic.Add(at, index)), from))))
	}
	inPlace := logic.Le(grown, capacity)
	if !v.quickly(st, nil, logic.Not(inPlace)) {
		v.branch(call.Pos())
		next := st.clone()
		next.assume(inPlace)
		at := v.elementAt(base, t, length)
		into := written{ref: ref}
		if spread {
			for _, key := range keys {
				into.parts = append(into.parts, stretch{key: key, lo: at, hi: logic.Add(at, extent)})
			}
		}
		for j := range added {
			into.parts = append(into.parts, stretchesOf(cells, logic.Add(at, logic.IntLit(int64(j)*step)))...)
		}
		v.checkWriteOr(next, nil, into, call.Pos(),
			fmt.Sprintf("append may write into the capacity of %s", types.ExprString(call.Args[0])), "", "")
		v.unit = u.fork()
		readSource(next, true)
		if spread {
			// Every region of the element type gets a new row: the old one
			// outside the positions written, and the elements of t, read
			// before the write, inside them.
			for _, key := range keys {
				before := logic.Select(next.mem.region(key, logic.SeqOf(logic.SeqOf(sorts[key]))), ref)
				row := v.fresh("appended", logic.SeqOf(sorts[key]))
				index := v.bound("k")
				outside := logic.Or(logic.Lt(index, at), logic.Le(logic.Add(at, extent), index))
				next.assume(logic.Forall(index, logic.Implies(outside, v.same(logic.Select(row, index), logic.Select(before, index)))))
				copyFrom(next, key, row, at)
				next.storeRow(key, sorts[key], ref, row)
			}
			v.havocOverlapping(next, keys, ref)
		}
		for j, element := range added {
			v.putIn(next, structOrNil(elem), cells, ref, logic.Add(at, logic.IntLit(int64(j)*step)), element)
		}
		minEvent := v.unit.floorEvents
		if v.unit.events > start.events {
			minEvent = max(minEvent, v.unit.events)
		}
		for _, prev := range v.unit.unordered[:uWritesBefore] {
			if !prev.orderedBeforeEvent() || prev.ceiling.eventIdx >= minEvent {
				v.unsupported(call.Pos(), rUnorderedWrite, fmt.Sprintf("%s and the write of append into the array of %s are not ordered by Go; "+
					"split the statement so that the order is the one you mean", prev.what, types.ExprString(call.Args[0])))
			}
		}
		if v.unit.events == start.events {
			// Nothing orders the write after the targets. A call there may
			// run before or after it, which is the same only for a call
			// whose contract changes nothing and reads no memory; and
			// every read there, including those for such a call, may see
			// the write.
			for _, made := range v.unit.calls {
				if !made.pure {
					v.unsupported(made.pos, rAppendCallTarget, fmt.Sprintf("%s is called in the target of this assignment, and Go may call it before or after "+
						"append writes into the array of %s; assign the result of %s to a variable in a statement of its own first",
						made.name, types.ExprString(call.Args[0]), made.name))
				}
			}
			for _, r := range v.unit.reads[:readsBefore] {
				r.end = true
			}
		}
		v.unit.wrote(next, "the write of append into the array of "+types.ExprString(call.Args[0]))
		v.closeUnit(next)
		k(next, value{ref, base[1], grown, capacity})
	}
	if !v.quickly(st, nil, inPlace) {
		v.branch(call.Pos())
		next := st.clone()
		next.assume(logic.Lt(capacity, grown))
		v.checkAppendMove(next, nil, call, elem, spread, count, grown)
		// Copying the old elements reads them, which may happen before or
		// after the calls of the targets.
		v.unit = u.fork()
		v.unit.starts = append(v.unit.starts, start)
		old := logic.Mul(length, logic.IntLit(step))
		v.readAt(next, nil, start, "the elements of "+types.ExprString(call.Args[0])+" that append copies", call.Pos(),
			func(sink *state, mem memory) value {
				copied := make(value, len(keys))
				for i, key := range keys {
					copied[i] = logic.Subseq(v.row(sink, mem, key, sorts[key], ref), base[1], logic.Add(base[1], old))
				}
				return copied
			})
		readSource(next, false)
		v.closeUnit(next)
		// The new array holds the old elements and the added ones. What
		// lies in its capacity beyond them is not said: it is certainly not
		// what followed the old elements in their array.
		moved := v.allocForType(next, elem, false)
		for _, key := range keys {
			prev := logic.Select(next.mem.region(key, logic.SeqOf(logic.SeqOf(sorts[key]))), ref)
			row := v.fresh("moved", logic.SeqOf(sorts[key]))
			index := v.bound("k")
			copied := logic.And(logic.Le(logic.IntLit(0), index), logic.Lt(index, old))
			next.assume(logic.Forall(index, logic.Implies(copied, v.same(logic.Select(row, index), logic.Select(prev, logic.Add(base[1], index))))))
			if spread {
				copyFrom(next, key, row, old)
			}
			next.storeRow(key, sorts[key], moved, row)
		}
		for j, element := range added {
			v.putIn(next, structOrNil(elem), cells, moved, logic.Mul(logic.Add(length, logic.IntLit(int64(j))), logic.IntLit(step)), element)
		}
		result := value{moved, logic.IntLit(0), grown, v.fresh("cap", logic.Int)}
		next.assume(v.wellFormed(result, t, next.brk))
		k(next, result)
	}
}

// checkAppendMove checks that the new array allocated when append moves fits
// in memory and in an int capacity, including the append(s, make(...)...) rule.
func (v *fnVerifier) checkAppendMove(st *state, guard []*logic.Term, call *ast.CallExpr, elem types.Type, spread bool, count, grown *logic.Term) {
	// The array to move to must be one that can be allocated. That is proved
	// and not assumed: assuming it would contradict a slice already at the
	// limit and make everything after the append provable. The form
	// append(s, make([]T, n)...), through parentheses, with or without a
	// capacity, may be one growslice of the two lengths, whose make never
	// exists, whatever flags the build has (F3 of the design review of F38).
	made, isCall := ast.Unparen(call.Args[len(call.Args)-1]).(*ast.CallExpr)
	if spread && isCall && isBuiltin(v.info, made, "make") {
		if decl := v.sizesOf(); decl != nil {
			added := logic.Mul(count, v.noteSizeTerm(st, elem))
			v.checkDeclared(st, guard, logic.Le(added, logic.BigLit(decl.memory)), call.Pos(),
				"what append adds from make may reserve more than the declared memory allows: %s, the memory declared; a size that a number gives "+
					"is not bounded by what the machines hold, so bound it", decl.written)
			v.checkSized(st, guard, v.appendFits(grown, elem), call.Pos(), "the slice that append grows may be more than can be allocated, or have a capacity an int cannot hold")
		} else {
			v.check(st, guard, v.appendFits(grown, elem), call.Pos(), "the slice that append grows may be more than can be allocated, or have a capacity an int cannot hold")
		}
		return
	}
	v.checkSized(st, guard, v.appendFits(grown, elem), call.Pos(), "the slice that append grows may be more than can be allocated, or have a capacity an int cannot hold")
}

// snapshotSlice reads n elements of type elem from slice ref at offset off in
// every region of keys via readAt, returning per-key subsequences and source
// lower bounds.
func (v *fnVerifier) snapshotSlice(st *state, guard []*logic.Term, start exprStart, what string, pos token.Pos, elem types.Type, ref, off, n *logic.Term,
	keys []string, sorts map[string]logic.Sort, beforeWrite bool) (map[string]*logic.Term, map[string]*logic.Term) {
	srcSpan := v.sliceSpan(elem, off, n)
	var c *ceiling
	if beforeWrite {
		c = v.unit.pushInternalCeiling()
	}
	copied := v.readAt(st, guard, start, what, pos, func(sink *state, mem memory) value {
		rows := make(value, len(keys))
		for i, key := range keys {
			srcLo, srcHi, _ := srcSpan.In(v.regionOfKey(key))
			rows[i] = logic.Subseq(v.row(sink, mem, key, sorts[key], ref), srcLo, srcHi)
		}
		return rows
	})
	if beforeWrite {
		v.unit.reachInternal(c)
	}
	copiedByKey := make(map[string]*logic.Term, len(keys))
	srcLoByKey := make(map[string]*logic.Term, len(keys))
	for i, key := range keys {
		srcLo, _, _ := srcSpan.In(v.regionOfKey(key))
		copiedByKey[key] = copied[i]
		srcLoByKey[key] = srcLo
	}
	return copiedByKey, srcLoByKey
}

// copySliceRows assumes that every region row in rowByKey holds, at
// [dstOff, dstOff + n*step), the elements snapshotted in copiedByKey from
// offset srcOff (or from string bytes when srcLoByKey is nil), guarded by guard.
func (v *fnVerifier) copySliceRows(st *state, guard []*logic.Term, elem types.Type, dstOff, srcOff, n *logic.Term,
	keys []string, byKey map[string][]cell, copiedByKey, srcLoByKey, rowByKey map[string]*logic.Term) {
	dstSpan := v.sliceSpan(elem, dstOff, n)
	step := v.span(elem)
	isStruct := isStructType(elem)
	assume := func(fact *logic.Term) {
		if len(guard) > 0 {
			fact = logic.Implies(logic.And(guard...), fact)
		}
		st.assume(fact)
	}
	for _, key := range keys {
		nowRow := rowByKey[key]
		copiedRow := copiedByKey[key]
		reg := v.regionOfKey(key)
		unit := int64(1)
		if reg.Elem {
			unit = max(reg.Size, 1)
		}
		// When every element advances the region by a whole number of units
		// AND the element's alignment guarantees every slice offset is also
		// aligned to unit (so dstOff % unit == srcOff % unit == 0), the whole
		// stretch [dstLo, dstLo + spanLen) copies verbatim in a single flat
		// quantifier with no division inside (S3-1 of F49).
		alignOK := !hasByValueTypeParam(elem) && v.pass.TypesSizes.Alignof(v.sizeProxy(elem))%unit == 0
		if !isStruct || !reg.Elem || (step%unit == 0 && alignOK) {
			dstLo, _, _ := dstSpan.In(reg)
			stride := int64(1)
			if isStruct {
				stride = step / unit
				if reg.Elem {
					dstLo = v.named(st, "dstLo", dstLo)
				}
			}
			spanLen := n
			if stride != 1 {
				spanLen = logic.Mul(n, logic.IntLit(stride))
			}
			i := v.bound("k")
			inside := logic.And(logic.Le(logic.IntLit(0), i), logic.Lt(i, spanLen))
			assume(logic.Forall(i, logic.Implies(inside, v.same(logic.Select(nowRow, logic.Add(dstLo, i)), logic.Select(copiedRow, i)))))
			continue
		}
		// Non-aligned floored/run elem region: map each cell of element i
		// explicitly to its floored destination and source positions.
		srcLo := srcLoByKey[key]
		for _, c := range byKey[key] {
			i := v.bound("k")
			inside := logic.And(logic.Le(logic.IntLit(0), i), logic.Lt(i, n))
			dstBase := logic.Add(dstOff, logic.Mul(i, logic.IntLit(step)))
			srcBase := logic.Add(srcOff, logic.Mul(i, logic.IntLit(step)))
			if !c.isRun() {
				dstPos := c.start(dstBase)
				srcIdx := logic.Sub(c.start(srcBase), srcLo)
				assume(logic.Forall(i, logic.Implies(inside, v.same(logic.Select(nowRow, dstPos), logic.Select(copiedRow, srcIdx)))))
			} else {
				j := v.bound("j")
				inRun := logic.And(logic.Le(logic.IntLit(0), j), logic.Lt(j, logic.IntLit(c.run)))
				dstPos := logic.Add(c.start(dstBase), j)
				srcIdx := logic.Sub(logic.Add(c.start(srcBase), j), srcLo)
				assume(logic.Forall(i, logic.Implies(inside, logic.Forall(j, logic.Implies(inRun, v.same(logic.Select(nowRow, dstPos), logic.Select(copiedRow, srcIdx)))))))
			}
		}
	}
}

// writeAddedRows assumes that every region row in rowByKey holds each element
// of added at dstOff + j*step, guarded by guard.
func (v *fnVerifier) writeAddedRows(st *state, guard []*logic.Term, elem types.Type, dstOff *logic.Term, added []value, cells []cell, rowByKey map[string]*logic.Term) {
	step := v.span(elem)
	assume := func(fact *logic.Term) {
		if len(guard) > 0 {
			fact = logic.Implies(logic.And(guard...), fact)
		}
		st.assume(fact)
	}
	for j, element := range added {
		elemBase := dstOff
		if j > 0 {
			elemBase = logic.Add(dstOff, logic.IntLit(int64(j)*step))
		}
		for ci, c := range cells {
			nowRow := rowByKey[c.key]
			if !c.isRun() {
				assume(v.same(logic.Select(nowRow, c.start(elemBase)), element[ci]))
			} else {
				k := v.bound("j")
				inRun := logic.And(logic.Le(logic.IntLit(0), k), logic.Lt(k, logic.IntLit(c.run)))
				assume(logic.Forall(k, logic.Implies(inRun, v.same(logic.Select(nowRow, logic.Add(c.start(elemBase), k)), logic.Select(element[ci], k)))))
			}
		}
	}
}

// evalAppend evaluates append(s, values...) or append(s, t...) inside an
// arbitrary expression without branching the control-flow state (D2 of F49).
// When both in-place growth and reallocation are feasible, it updates memory
// conditionally under inPlace, allocates the moved array, and returns an Ite
// slice header while registering the potential in-place write as unordered.
func (v *fnVerifier) evalAppend(call *ast.CallExpr, st *state, guard []*logic.Term) value {
	if _, _, multi := multiArgCall(v.info, call); multi {
		v.unsupported(call.Pos(), rCallMultiArgs, "a call with several results as the arguments of append is not supported yet; bind the results to variables first")
	}
	v.refuseWriteThroughAs(&ast.IndexExpr{X: call.Args[0]}, types.ExprString(call))
	t := v.info.TypeOf(call)
	elem := elemType(t)
	v.checkSliceElemWrite(call.Pos(), elem, "append")
	defer v.begin()()
	u := v.unit
	start, readsBefore, uWritesBefore := u.start(), len(u.reads), len(u.unordered)
	operands := u.pushInternalCeiling()
	base := v.evalAs(call.Args[0], t, st, guard)
	spread := call.Ellipsis.IsValid()
	var added []value
	var source value
	if spread {
		source = v.eval(call.Args[1], st, guard)
	} else {
		for _, arg := range call.Args[1:] {
			added = append(added, v.settled(st, guard, v.evalAs(arg, elem, st, guard), elem))
		}
	}
	u.reachInternal(operands)
	if !spread && len(added) == 0 {
		return base
	}
	ref, length, capacity := base[0], base[2], base[3]
	count := logic.IntLit(int64(len(added)))
	fromString := spread && isString(v.info.TypeOf(call.Args[1]))
	switch {
	case fromString:
		count = v.named(st, "len", logic.Len(source[0]))
	case spread:
		count = source[2]
	}
	grown := logic.Add(length, count)
	inPlace := logic.Le(grown, capacity)
	canInPlace := !v.quickly(st, guard, logic.Not(inPlace))
	canMove := !v.quickly(st, guard, inPlace)
	inPlaceGuard := slices.Clip(guard)
	moveGuard := slices.Clip(guard)
	if canInPlace && canMove {
		inPlaceGuard = append(inPlaceGuard, inPlace)
		moveGuard = append(moveGuard, logic.Not(inPlace))
	}
	cells := v.cellsOf(elem)
	keys, sorts, byKey := sliceCellKeys(cells)
	var baseCopied, baseLo, srcCopied, srcLo map[string]*logic.Term
	if len(cells) > 0 {
		if canMove {
			baseCopied, baseLo = v.snapshotSlice(st, moveGuard, start, "the elements of "+types.ExprString(call.Args[0])+" that append copies", call.Pos(), elem, ref, base[1], length, keys, sorts, canInPlace)
		}
		if spread {
			if fromString {
				srcCopied = map[string]*logic.Term{keys[0]: source[0]}
			} else {
				srcCopied, srcLo = v.snapshotSlice(st, guard, start, "the elements of "+types.ExprString(call.Args[1])+" that append copies", call.Pos(), elem, source[0], source[1], count, keys, sorts, canInPlace)
			}
		}
	}
	if canInPlace && len(cells) > 0 {
		at := v.elementAt(base, t, length)
		dstSpan := v.sliceSpan(elem, at, count)
		v.checkWriteOr(st, inPlaceGuard, written{ref: ref, parts: v.sliceStretches(dstSpan, keys)}, call.Pos(),
			fmt.Sprintf("append may write into the capacity of %s", types.ExprString(call.Args[0])), "", "")
		nowByKey := v.makeSliceLayers(st, "appended", elem, ref, dstSpan, keys, sorts, byKey, inPlaceGuard)
		rowByKey := make(map[string]*logic.Term, len(keys))
		for _, key := range keys {
			rowByKey[key] = logic.Select(nowByKey[key], ref)
		}
		if spread {
			var srcOff *logic.Term
			if !fromString {
				srcOff = source[1]
			}
			v.copySliceRows(st, inPlaceGuard, elem, at, srcOff, count, keys, byKey, srcCopied, srcLo, rowByKey)
		} else {
			v.writeAddedRows(st, inPlaceGuard, elem, at, added, cells, rowByKey)
		}
		for _, key := range keys {
			st.mem[key] = nowByKey[key]
		}
		v.havocOverlapping(st, keys, ref)
		v.recordUnorderedWrite(st, "the write of append into the array of "+types.ExprString(call.Args[0]), call.Pos(), start.events, readsBefore, uWritesBefore)
	}
	if !canMove {
		return value{ref, base[1], grown, capacity}
	}
	v.checkAppendMove(st, moveGuard, call, elem, spread, count, grown)
	moved := v.allocForType(st, elem, false)
	if len(cells) > 0 {
		movedRows := make(map[string]*logic.Term, len(keys))
		for _, key := range keys {
			movedRows[key] = v.fresh("moved", logic.SeqOf(sorts[key]))
		}
		v.copySliceRows(st, moveGuard, elem, logic.IntLit(0), base[1], length, keys, byKey, baseCopied, baseLo, movedRows)
		dstAddOff := length
		if step := v.span(elem); step != 1 {
			dstAddOff = logic.Mul(length, logic.IntLit(step))
		}
		if spread {
			var srcOff *logic.Term
			if !fromString {
				srcOff = source[1]
			}
			v.copySliceRows(st, moveGuard, elem, dstAddOff, srcOff, count, keys, byKey, srcCopied, srcLo, movedRows)
		} else {
			v.writeAddedRows(st, moveGuard, elem, dstAddOff, added, cells, movedRows)
		}
		for _, key := range keys {
			st.storeRow(key, sorts[key], moved, movedRows[key])
		}
		v.noteBorn(st, moved, rowKeys(cells))
	}
	movedCap := v.fresh("cap", logic.Int)
	movedSlice := value{moved, logic.IntLit(0), grown, movedCap}
	wf := v.wellFormed(movedSlice, t, st.brk)
	if len(moveGuard) > 0 {
		wf = logic.Implies(logic.And(moveGuard...), wf)
	}
	st.assume(wf)
	if !canInPlace {
		return movedSlice
	}
	return value{
		v.named(st, "appRef", logic.Ite(inPlace, ref, moved)),
		v.named(st, "appOff", logic.Ite(inPlace, base[1], logic.IntLit(0))),
		grown,
		v.named(st, "appCap", logic.Ite(inPlace, capacity, movedCap)),
	}
}

// sliceSpan returns the allocation span of n elements of type elem starting at
// offset off (in bytes for structs, in elements otherwise).
func (pv *pkgVerifier) sliceSpan(elem types.Type, off, n *logic.Term) spans.Span {
	step := pv.span(elem)
	dist := n
	if step != 1 {
		dist = logic.Mul(n, logic.IntLit(step))
	}
	hi := logic.Add(off, dist)
	if isStructType(elem) {
		return spans.Bytes(off, hi)
	}
	return spans.Elements(off, hi, pv.slotSpan(elem))
}

// sliceCellKeys groups cells by their distinct region keys in deterministic order.
func sliceCellKeys(cells []cell) (keys []string, sorts map[string]logic.Sort, byKey map[string][]cell) {
	sorts = map[string]logic.Sort{}
	byKey = map[string][]cell{}
	for _, c := range cells {
		if _, seen := sorts[c.key]; !seen {
			keys = append(keys, c.key)
			sorts[c.key] = c.sort
		}
		byKey[c.key] = append(byKey[c.key], c)
	}
	return keys, sorts, byKey
}

// sliceStretches projects span sp onto every region in keys for frame checks.
func (v *fnVerifier) sliceStretches(sp spans.Span, keys []string) []stretch {
	var parts []stretch
	for _, key := range keys {
		if lo, hi, ok := sp.In(v.regionOfKey(key)); ok {
			parts = append(parts, stretch{key: key, lo: lo, hi: hi})
		}
	}
	return parts
}

// makeSliceLayers creates one fresh layer per distinct region key covering
// allocation ref over span sp, preserving everything outside sp (and everything
// when guard does not hold).
func (v *fnVerifier) makeSliceLayers(st *state, prefix string, elem types.Type, ref *logic.Term, sp spans.Span, keys []string, sorts map[string]logic.Sort, byKey map[string][]cell, guard []*logic.Term) map[string]*logic.Term {
	var skipped *logic.Term
	if len(guard) > 0 {
		skipped = logic.Not(logic.And(guard...))
	}
	nowByKey := make(map[string]*logic.Term, len(keys))
	for _, key := range keys {
		table := logic.SeqOf(logic.SeqOf(sorts[key]))
		now := v.fresh(prefix+" "+key, table)
		v.layers[now.Name] = &layer{
			prev:    st.mem.region(key, table),
			bound:   st.brk,
			key:     key,
			targets: []target{{cells: byKey[key], ref: ref, span: sp, elem: elem, skipped: skipped}},
		}
		nowByKey[key] = now
	}
	return nowByKey
}

// checkSliceElemWrite enforces that elem is a modelled slice element type that
// bulk slice operations (copy, clear) may safely copy or overwrite (D4 of F49).
func (v *fnVerifier) checkSliceElemWrite(pos token.Pos, elem types.Type, op string) {
	if _, ok := elemLayout(elem); !ok {
		v.unsupported(pos, elemClass(elem), fmt.Sprintf("%s of a slice of %s is not supported", op, elem))
	}
	if _, holds := holdsState(elem); holds {
		v.unsupported(pos, rCopyValue, fmt.Sprintf("%s on a slice of %s copies or overwrites values; %s; hold the elements by pointer",
			op, holding(elem, types.RelativeTo(v.pass.Pkg)), copyReasonFor(elem)))
	}
	if inner, shared := v.sharesStates(elem); shared {
		v.unsupported(pos, rCopyValue, fmt.Sprintf("%s on a slice of %s copies or overwrites values of %s, whose states are changed by trusted methods; hold the elements by pointer", op, elem, inner))
	}
	if d := holdsNotWritten(elem); d != nil {
		v.unsupported(pos, rScopedWritten, fmt.Sprintf("%s on a slice of %s writes a %s.%s into memory, and %s", op, elem, d.pkg, d.typ, notWrittenReason(d)))
	}
	if d := holdsProgress(elem); d != nil {
		v.unsupported(pos, rScopedWritten, fmt.Sprintf("%s on a slice of %s overwrites a %s.%s, and the progresses declaration of %s.%s in the shipped files says that what it holds is "+
			"a reader that the server made, whose Read makes progress", op, elem, d.pkg, d.typ, d.pkg, d.typ))
	}
	if d := holdsHidden(elem); d != nil {
		v.unsupported(pos, rScopedHidden, hiddenReason(d, d.fields[0]))
	}
}

// copyInto evaluates copy(dst, src) for slices of any modelled element type
// (or from a string into a []byte), as a statement or inside any expression.
// It copies min(len(dst), len(src)) elements to the start of dst, as memmove
// does: what it writes is what src held before the write, also when the two
// share an array.
func (v *fnVerifier) copyInto(call *ast.CallExpr, st *state, guard []*logic.Term) value {
	if _, _, multi := multiArgCall(v.info, call); multi || len(call.Args) < 2 {
		v.unsupported(call.Pos(), rCallMultiArgs, "a call with several results as the arguments of copy is not supported yet; bind the results to variables first")
	}
	v.refuseWriteThroughAs(&ast.IndexExpr{X: call.Args[0]}, types.ExprString(call))
	dstType, srcType := v.info.TypeOf(call.Args[0]), v.info.TypeOf(call.Args[1])
	elem := elemType(dstType)
	v.checkSliceElemWrite(call.Pos(), elem, "copy")
	defer v.begin()()
	u := v.unit
	start, readsBefore, uWritesBefore := u.start(), len(u.reads), len(u.unordered)
	operands := u.pushInternalCeiling()
	dst := v.eval(call.Args[0], st, guard)
	src := v.eval(call.Args[1], st, guard)
	u.reachInternal(operands)
	fromString := isString(srcType)
	srcLen := logic.Len(src[0])
	if !fromString {
		srcLen = src[2]
	}
	n := v.named(st, "copied", logic.Ite(logic.Le(dst[2], srcLen), dst[2], srcLen))
	cells := v.cellsOf(elem)
	if len(cells) == 0 {
		return value{n}
	}
	keys, sorts, byKey := sliceCellKeys(cells)
	dstSpan := v.sliceSpan(elem, dst[1], n)
	what := types.ExprString(call.Args[0])
	v.checkWriteOr(st, guard, written{ref: dst[0], parts: v.sliceStretches(dstSpan, keys)}, call.Pos(),
		"copy writes the elements of "+what, "", "")
	// What is copied is read before anything is written.
	var copiedByKey, srcLoByKey map[string]*logic.Term
	var srcOff *logic.Term
	if fromString {
		copiedByKey = map[string]*logic.Term{keys[0]: src[0]}
	} else {
		srcOff = src[1]
		copiedByKey, srcLoByKey = v.snapshotSlice(st, guard, start, "the elements of "+types.ExprString(call.Args[1])+" that copy reads", call.Pos(), elem, src[0], src[1], n, keys, sorts, true)
	}
	nowByKey := v.makeSliceLayers(st, "copied", elem, dst[0], dstSpan, keys, sorts, byKey, guard)
	rowByKey := make(map[string]*logic.Term, len(keys))
	for _, key := range keys {
		rowByKey[key] = logic.Select(nowByKey[key], dst[0])
	}
	v.copySliceRows(st, guard, elem, dst[1], srcOff, n, keys, byKey, copiedByKey, srcLoByKey, rowByKey)
	for _, key := range keys {
		st.mem[key] = nowByKey[key]
	}
	v.havocOverlapping(st, keys, dst[0])
	v.recordUnorderedWrite(st, "the write of copy into the array of "+what, call.Pos(), start.events, readsBefore, uWritesBefore)
	return value{n}
}

// clearSlice executes clear(s) for a slice s, zeroing its len(s) elements in
// place while leaving elements outside [0, len(s)) untouched.
func (v *fnVerifier) clearSlice(call *ast.CallExpr, st *state) {
	t := v.info.TypeOf(call.Args[0])
	elem := elemType(t)
	v.checkSliceElemWrite(call.Pos(), elem, "clear")
	defer v.begin()()
	u := v.unit
	s := v.eval(call.Args[0], st, nil)
	cells, leaves := v.cellsOf(elem), mustLayout(elem)
	if len(cells) == 0 {
		return
	}
	zeroByKey := make(map[string]*logic.Term, len(cells))
	for i, c := range cells {
		if _, seen := zeroByKey[c.key]; seen {
			continue
		}
		zero := zeroLeaf(leaves[i])
		if c.isRun() {
			zero = zeroLeaf(leaf{sort: c.sort})
		}
		zeroByKey[c.key] = zero
	}
	n := s[2]
	sp := v.sliceSpan(elem, s[1], n)
	keys, sorts, byKey := sliceCellKeys(cells)
	what := types.ExprString(call.Args[0])
	v.checkWriteOr(st, nil, written{ref: s[0], parts: v.sliceStretches(sp, keys)}, call.Pos(),
		"clear writes the elements of "+what, "", "")
	nowByKey := v.makeSliceLayers(st, "cleared", elem, s[0], sp, keys, sorts, byKey, nil)
	for _, key := range keys {
		lo, hi, ok := sp.In(v.regionOfKey(key))
		if !ok {
			continue
		}
		zero := zeroByKey[key]
		nowRow := logic.Select(nowByKey[key], s[0])
		k := v.bound("k")
		inside := logic.And(logic.Le(lo, k), logic.Lt(k, hi))
		st.assume(logic.Forall(k, logic.Implies(inside, v.same(logic.Select(nowRow, k), zero))))
	}
	for _, key := range keys {
		st.mem[key] = nowByKey[key]
	}
	v.havocOverlapping(st, keys, s[0])
	u.wrote(st, "the write of clear into the array of "+what)
}

// declare executes a local var declaration: variables without an initial
// value get the zero value of their type, the others are assigned like an
// ordinary assignment. Local constants need no state.
func (v *fnVerifier) declare(s *ast.DeclStmt, st *state) {
	decl := s.Decl.(*ast.GenDecl)
	if decl.Tok == token.CONST || decl.Tok == token.TYPE {
		// A type declaration runs nothing. Its type is a type of its own,
		// kept apart from every other by Go's identity of types, which the
		// keys of memory follow; see typeKey.
		return
	}
	for _, spec := range decl.Specs {
		spec := spec.(*ast.ValueSpec)
		v.openUnit(st)
		targets := make([]lvalue, len(spec.Names))
		for i, name := range spec.Names {
			if v.isBoundLiteral(name) {
				targets[i] = lvalue{kind: placeBlank}
				continue
			}
			targets[i] = v.lvalue(name, st, nil)
		}
		var values []value
		switch {
		case len(spec.Values) == 0:
			for _, target := range targets {
				values = append(values, zeroValue(v.targetType(target, nil)))
			}
		case len(spec.Values) == 1 && len(spec.Names) == 2 && v.isMapRead(spec.Values[0]):
			values = v.evalMapRead(spec.Values[0], targets, st, spec.Pos())
		case len(spec.Values) == 1 && len(spec.Names) > 1:
			values = v.callResults(spec.Values[0], st, wanted(targets))
		default:
			for i, initial := range spec.Values {
				if v.isBoundLiteral(spec.Names[i]) {
					values = append(values, nil)
					continue
				}
				values = append(values, v.evalAs(initial, v.targetType(targets[i], initial), st, nil))
			}
		}
		v.closeUnit(st)
		for i, target := range targets {
			v.store(target, values[i], st)
		}
	}
}

// returnStmt evaluates the returned values and ends the frame being
// executed, the function or a literal; see returned.
func (v *fnVerifier) returnStmt(s *ast.ReturnStmt, st *state) {
	vars := v.fn.results
	if v.lit != nil {
		vars = slices.Collect(v.lit.sig.Results().Variables())
	}
	if len(s.Results) == 0 {
		v.returned(st, nil, s.Pos())
		return
	}
	results := make([]value, len(vars))
	v.openUnit(st)
	switch {
	case len(s.Results) == 1 && len(results) > 1:
		wants := make([]types.Type, len(vars))
		for i, result := range vars {
			wants[i] = result.Type()
		}
		results = v.callResults(s.Results[0], st, wants)
	case len(s.Results) == 1 && v.useAppendTo(s.Results[0], vars[0].Type()):
		v.appendTo(ast.Unparen(s.Results[0]).(*ast.CallExpr), st, func(next *state, result value) {
			v.returned(next, []value{result}, s.Pos())
		})
		return
	default:
		for i, e := range s.Results {
			results[i] = v.evalAs(e, vars[i].Type(), st, nil)
		}
	}
	v.closeUnit(st)
	v.returned(st, results, s.Pos())
}

// atReturn checks the postcondition in a final state, once the results
// have been assigned and the deferred calls have run.
func (v *fnVerifier) atReturn(st *state, results []value, pos token.Pos) {
	// A function that may have changed a group restores its invariants
	// (V3).
	boundary := v.lockBoundary(v.fn)
	v.proveGroups(st, nil, v.groupsCovered(v.frame, v.varGroups), pos, "on return", func(*varGroup) bool { return boundary })
	// The return is recorded with the branches taken to get here, as a
	// possible failure, a possible success, or both; see tieFailures.
	// A return fails if any of its errors is one and succeeds if none is.
	outcome := failure{path: slices.Clip(st.chosen), facts: slices.Clip(st.hyps)}
	var none []*logic.Term
	for _, index := range errorResults(v.fn) {
		if results[index] != nil {
			outcome.errs = append(outcome.errs, results[index][0])
			none = append(none, logic.IsNil(results[index][0]))
		}
	}
	if len(none) > 0 && !v.quickly(st, nil, logic.And(none...)) {
		v.failures = append(v.failures, outcome)
	}
	if len(none) > 0 && !v.quickly(st, nil, logic.Not(logic.And(none...))) {
		v.successes = append(v.successes, outcome)
	}
	env := &specEnv{v: v, sink: st, fn: v.fn, args: v.entry, outs: v.closureOutputs(st), results: results, now: memory{}, post: st.mem, before: v.entryBrk}
	if v.chooseStates != nil {
		v.chosenEnsures(st, results, pos)
	} else {
		for _, c := range v.fn.ensures {
			// What an entry ensures under the declaration that inputs end
			// is the declaration's claim, and is not proved of a value
			// verified code makes (inputs.go).
			if c.inputs {
				continue
			}
			v.checkClause(c, env, st, nil, pos, "postcondition may not hold")
		}
	}
	// The caller gets back what it passed by pointer, and the results,
	// with their invariants intact.
	// A struct passed by value is the caller's own again too: what it
	// refers to is shared, so its invariant is checked for the value it had
	// on entry against memory as it is now.
	for _, param := range v.fn.params {
		if v.entry[param] != nil {
			v.checkInvariants(st, nil, st.mem, v.entry[param], param.Type(), pos, describe(param)+" on return")
		}
	}
	for i, result := range v.fn.results {
		if results[i] == nil {
			continue
		}
		// A result is described by the name annotations use for it.
		what := "the result"
		for name, index := range v.fn.resultNames {
			if index == i && name != "result" {
				what = "the result " + name
			}
		}
		v.checkInvariants(st, nil, st.mem, results[i], result.Type(), pos, what)
	}
}

// bodyEnv gives meaning to the names in an annotation inside the function
// body, at the given position.
func (v *fnVerifier) bodyEnv(st *state, pos token.Pos) *specEnv {
	return &specEnv{v: v, sink: st, st: st, pos: pos, now: st.mem}
}

// appendFits is what an append that moves its slice to a new array must
// prove of grown, the new length: the capacity the runtime picks, less than
// twice grown, rounded up in bytes, is something that can be allocated, and
// is a capacity an int can hold. growslice turns the rounded size back into
// a capacity with int(capmem / size) and checks only maxAlloc, which is
// more than MaxInt on a 32-bit target: there, appending 838374793 bytes of
// a full []byte of 879605573 to itself gives a slice whose cap is
// -2147483648, and no panic (TestBuffers386). So the rounded size must also
// be at most size * MaxInt.
func (v *fnVerifier) appendFits(grown *logic.Term, elem types.Type) *logic.Term {
	if size, ok := v.knownSize(elem); ok {
		room := logic.Add(logic.Mul(grown, logic.IntLit(2*size)), logic.IntLit(1<<16))
		fits := []*logic.Term{logic.Le(room, logic.BigLit(v.maxAlloc())), v.typeFact(grown, types.Typ[types.Int])}
		if size > 0 {
			_, maxInt, _ := v.intRange(types.Typ[types.Int])
			fits = append(fits, logic.Le(room, logic.BigLit(new(big.Int).Mul(maxInt, big.NewInt(size)))))
		}
		return logic.And(fits...)
	}
	sz := v.sizeTerm(elem)
	room := logic.Add(logic.Mul(logic.Mul(grown, logic.IntLit(2)), sz), logic.IntLit(1<<16))
	_, maxInt, _ := v.intRange(types.Typ[types.Int])
	fits := []*logic.Term{
		logic.Le(logic.IntLit(0), sz),
		logic.Le(sz, logic.BigLit(v.maxAlloc())),
		logic.Le(room, logic.BigLit(v.maxAlloc())),
		v.typeFact(grown, types.Typ[types.Int]),
		logic.Implies(logic.Lt(logic.IntLit(0), sz), logic.Le(room, logic.Mul(logic.BigLit(maxInt), sz))),
	}
	return logic.And(fits...)
}

// chosenEnsures proves the Ensures of the contract of an interface method
// for a value verified code made, whose states are ghost: the method check
// chooses the states of the receiver after the call, so the Ensures is
// proved with the states of the receiver in the memory on return given each
// of their values, joined by Or. The choice is made for each outcome, after
// the results; the states before the call are what the caller's state says,
// of which the implementation knows nothing (F28).
func (v *fnVerifier) chosenEnsures(st *state, results []value, pos token.Pos) {
	states := v.ifaceStatesOf(v.chooseStates.Type())
	at := skey(v.entry[v.chooseStates][0])
	before := v.row(nil, st.mem, stateRegion, logic.Bool, at)
	var cases []*logic.Term
	for choice := range 1 << len(states) {
		row := before
		for i, s := range states {
			row = logic.Store(row, s.position(), logic.BoolLit(choice&(1<<i) != 0))
		}
		mem := maps.Clone(st.mem)
		mem[stateRegion] = logic.Store(st.mem.region(stateRegion, logic.SeqOf(logic.BoolSeq)), at, row)
		env := &specEnv{v: v, sink: st, fn: v.fn, args: v.entry, outs: v.closureOutputs(st), results: results, now: memory{}, post: mem, before: v.entryBrk}
		var all []*logic.Term
		for _, c := range v.fn.ensures {
			if c.inputs {
				continue
			}
			all = append(all, v.formula(c, c.node, env))
		}
		cases = append(cases, logic.And(all...))
	}
	var texts []string
	for _, c := range v.fn.ensures {
		texts = append(texts, strings.Join(strings.Fields(c.text), " "))
	}
	phrase, _ := stateNames(states)
	v.check(st, nil, logic.Or(cases...), pos, "postcondition may not hold for any value of %s of %s after the call: %s; the states of a value that verified code made "+
		"are ghost, so its method can only choose them after the call, and cannot know them before it", phrase, v.chooseStates.Name(), strings.Join(texts, " And "))
}
