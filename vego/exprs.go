package vego

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/spachava753/laas/vego/internal/logic"
)

// variable returns the current value of a variable. One that lives in
// memory is read from there.
func (v *fnVerifier) variable(id *ast.Ident, st *state, guard []*logic.Term) value {
	variable, _ := v.info.ObjectOf(id).(*types.Var)
	if held := st.vals[variable]; held != nil && v.boxed[variable] {
		return v.readAt(st, guard, v.unit.start(), id.Name, id.Pos(), func(sink *state, mem memory) value {
			return v.pointedIn(sink, mem, storedAs(variable.Type()), held)
		})
	}
	if val := v.current(st, variable); val != nil {
		if _, captured := v.captured[variable]; captured {
			return v.readCapturedPart(st, guard, v.unit.start(), variable, 0, len(val), id.Name, id.Pos())
		}
		return val
	}
	if variable != nil && variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope() {
		if reachesArrayPointer(variable.Type(), nil) {
			v.unsupported(id.Pos(), arrayRefusal(rPointerToArray, variable.Type()), arrayPointerRefusal(id.Name, variable.Type()))
		}
		if variable.Pkg() == v.pass.Pkg && v.isBoxedGlobal(variable) {
			// A struct variable whose address is taken, at its allocation.
			pointer := v.boxedPointer(st, variable, id.Pos())
			return v.readAt(st, guard, v.unit.start(), id.Name, id.Pos(), func(sink *state, mem memory) value {
				return v.pointedIn(sink, mem, storedAs(variable.Type()), pointer)
			})
		}
		if v.isAssigned(variable) {
			return v.readGlobal(variable, id.Pos(), st, guard)
		}
		return v.packageVariable(variable, id.Pos(), st)
	}
	v.unsupported(id.Pos(), v.varClass(variable), id.Name+" is not a local variable of a supported type")
	return nil
}

// readCapturedPart reads the leaves from lo, n of them, of a variable that
// a function literal assigns, as a read that the unit records: a call of
// the literal in the same unit may change it. A field of the variable is
// read alone, as Go reads it. start is the number of events before the read
// began.
func (v *fnVerifier) readCapturedPart(st *state, guard []*logic.Term, start exprStart, variable *types.Var, lo, n int, what string, pos token.Pos) value {
	index := v.captured[variable]
	return v.readAt(st, guard, start, what, pos, func(_ *state, mem memory) value {
		val := make(value, n)
		for i := range val {
			leaf, ok := mem[localKey(index, lo+i)]
			if !ok {
				panic("vego: internal error: a version of a unit does not hold a variable that a function literal assigns")
			}
			val[i] = leaf
		}
		return val
	})
}

func (v *fnVerifier) checkIndex(st *state, guard []*logic.Term, length, index *logic.Term, pos token.Pos) {
	v.check(st, guard, logic.Le(logic.IntLit(0), index), pos, "index may be negative")
	v.check(st, guard, logic.Lt(index, length), pos, "index may be out of range")
}

// checkNil requires a pointer that is about to be followed not to be nil.
func (v *fnVerifier) checkNil(st *state, guard []*logic.Term, ref *logic.Term, pos token.Pos) {
	v.check(st, guard, logic.Lt(logic.IntLit(0), ref), pos, "pointer may be nil")
}

// expr evaluates an expression whose value is a single leaf.
func (v *fnVerifier) expr(e ast.Expr, st *state, guard []*logic.Term) *logic.Term {
	val := v.eval(e, st, guard)
	if _, single := sortOf(v.info.TypeOf(e)); !single {
		v.unsupported(e.Pos(), rExprValueShape, fmt.Sprintf("a value of type %s cannot be used here", v.info.TypeOf(e)))
	}
	return val[0]
}

// eval evaluates an expression, checking on the way that it cannot panic.
// guard holds the conditions under which the expression is evaluated at all,
// which matters on the right of && and ||.
func (v *fnVerifier) eval(e ast.Expr, st *state, guard []*logic.Term) value {
	if v.census != nil {
		stub, done := v.censusEval(e, st)
		if done == nil {
			return stub
		}
		defer done()
	}
	defer v.begin()()
	// A conversion to an interface type is checked where it is made; an
	// expression that Go converts and that is evaluated anywhere else
	// would make an interface value nobody checked.
	if inner := ast.Unparen(e); len(v.findConversions().converted[inner]) > 0 && v.converting[inner] == 0 {
		panic(fmt.Sprintf("internal error: %s at %s is converted to an interface type there, and is evaluated without the conversion",
			types.ExprString(e), v.pass.Fset.Position(e.Pos())))
	}
	t := v.info.TypeOf(e)
	if call, ok := ast.Unparen(e).(*ast.CallExpr); ok && isBuiltin(v.info, call, "recover") {
		v.unsupported(e.Pos(), rRecover, recoverRefused)
	}
	if _, ok := layoutOf(t); !ok {
		v.unsupported(e.Pos(), typeClass(t), fmt.Sprintf("expressions of type %s are not supported", t))
	}
	v.refuseTooLarge(e.Pos(), t)
	if tv := v.info.Types[e]; tv.Value != nil {
		sort, _ := sortOf(t)
		return value{v.constant(tv.Value, sort, e, st)}
	}
	switch e := e.(type) {
	case *ast.ParenExpr:
		return v.eval(e.X, st, guard)
	case *ast.Ident:
		return v.variable(e, st, guard)
	case *ast.StarExpr:
		if array, ok := arrayPointer(v.info.TypeOf(e.X)); ok {
			// The array a pointer to one points to, read whole.
			start := v.unit.start()
			header := v.eval(e.X, st, guard)
			v.checkNil(st, guard, header[0], e.Pos())
			slice := types.NewSlice(array.Elem())
			return v.readAt(st, guard, start, types.ExprString(e), e.Pos(), func(sink *state, mem memory) value {
				elements, _ := v.view(sink, mem, header, slice)
				return value{logic.Subseq(elements, logic.IntLit(0), logic.IntLit(array.Len()))}
			})
		}
		object, ok := pointee(v.info.TypeOf(e.X))
		if !ok {
			break
		}
		start := v.unit.start()
		pointer := v.eval(e.X, st, guard)
		v.checkNil(st, guard, pointer[0], e.Pos())
		return v.readAt(st, guard, start, types.ExprString(e), e.Pos(), func(sink *state, mem memory) value {
			return v.pointedIn(sink, mem, object, pointer)
		})
	case *ast.UnaryExpr:
		return v.unary(e, st, guard)
	case *ast.BinaryExpr:
		return value{v.binaryExpr(e, st, guard)}
	case *ast.IndexExpr:
		return v.indexExpr(e, st, guard)
	case *ast.SliceExpr:
		return v.sliceExpr(e, st, guard)
	case *ast.SelectorExpr:
		if x, ok := e.X.(*ast.Ident); ok && v.isPackageName(x) {
			if variable, isVar := v.info.Uses[e.Sel].(*types.Var); isVar {
				var val value
				if v.isAssigned(variable) {
					val = v.readGlobal(variable, e.Pos(), st, guard)
				} else {
					val = v.packageVariable(variable, e.Pos(), st)
				}
				v.noteStream(st, variable, val)
				return val
			}
		}
		// The field selection x.f follows a pointer where x is one, which
		// must then not be nil.
		selection := v.info.Selections[e]
		if selection == nil || selection.Kind() != types.FieldVal {
			v.unsupported(e.Pos(), rFuncMethodValue, "only fields can be selected; method values are not supported")
		}
		// A field of a struct that lies in memory is read on its own, as
		// Go reads it, and not as part of the whole struct. So is a field
		// of a variable that a function literal assigns.
		start := v.unit.start()
		if variable := v.assignedLocal(e); variable != nil && st.vals[variable] != nil {
			if _, captured := v.captured[variable]; captured && !v.boxed[variable] {
				lv := v.place(e)
				return v.readCapturedPart(st, guard, start, lv.local, lv.lo, len(lv.leaves), types.ExprString(e), e.Pos())
			}
		}
		if v.inMemory(e) && !hopsPointer(v.info.TypeOf(e.X), selection.Index()) {
			lv := v.lvalue(e, st, guard)
			val := v.readAt(st, guard, start, types.ExprString(e), e.Pos(), func(sink *state, mem memory) value {
				return v.loadIn(lv, sink, mem)
			})
			v.noteBody(st, e, val)
			return val
		}
		val := v.fields(v.eval(e.X, st, guard), v.info.TypeOf(e.X), selection.Index(), st, guard, e.Sel.Pos(), start, types.ExprString(e))
		v.noteBody(st, e, val)
		return val
	case *ast.CompositeLit:
		return v.literal(e, t, st, guard)
	case *ast.CallExpr:
		return v.callExpr(e, st, guard)
	case *ast.TypeAssertExpr:
		return v.assertion(e, st, guard, false)[0]
	case *ast.FuncLit:
		v.unsupported(e.Pos(), rLitValue, "a function literal is supported only where it is called or deferred, as the value that declares "+
			"a new variable which is only ever called, or where it is given a function type with a contract")
	}
	v.unsupported(e.Pos(), v.exprClass(e), "this expression is not supported")
	return nil
}

// evalAs evaluates an expression that is assigned to something of type want.
// It differs from eval only for nil, which has no type of its own.
func (v *fnVerifier) evalAs(e ast.Expr, want types.Type, st *state, guard []*logic.Term) value {
	if v.census != nil {
		stub, done := v.censusConversion(e, want, st)
		if done == nil {
			return stub
		}
		defer done()
	}
	if isFunc(want) && !v.isNil(e) {
		return v.functionValue(e, want, st, guard)
	}
	if isIface(want) && !v.isNil(e) {
		return v.interfaceValue(e, want, st, guard)
	}
	if isRealInterface(want) && !isError(want) && !isIface(want) {
		v.unsupported(e.Pos(), typeClass(want), fmt.Sprintf("values of type %s are not supported%s", want, unsupportedHint(want)))
	}
	if !v.isNil(e) {
		// A value of a concrete type converted to an error is an error
		// that holds it (dyntypes.go). Its origin is not known: what its
		// methods do is decided where the error is used.
		if from := v.info.TypeOf(e); isError(want) && !isError(from) {
			if hasTypeParam(from) {
				v.unsupported(e.Pos(), rGenericTypeParam, fmt.Sprintf("converting a %s to error is not supported: values whose type mentions a type parameter cannot be converted to an interface yet", from))
			}
			return value{v.typedError(e, from, v.evalConverted(e, want, st, guard), st, guard)}
		}
		return v.eval(e, st, guard)
	}
	_, isPointer := pointee(want)
	if !isError(want) && !sliceLike(want) && !isPointer && !isMap(want) && !holdsCodeRef(want) {
		v.unsupported(e.Pos(), withDetail(rOpNil, want.String()), fmt.Sprintf("nil of type %s is not supported", want))
	}
	return zeroValue(want)
}

// settled returns a value fit to be put into memory. Everything in memory is
// taken to be a value of its type, but a value computed on the right of &&
// or || was only checked on condition that it is evaluated at all. Such a
// value is replaced by an unknown one of the type that equals it under that
// condition.
func (v *fnVerifier) settled(st *state, guard []*logic.Term, val value, t types.Type) value {
	if len(guard) == 0 {
		return val
	}
	stored := v.unknown("stored", t, st)
	for i := range stored {
		st.assume(logic.Implies(logic.And(guard...), v.same(stored[i], val[i])))
	}
	return stored
}

// named returns a term that stands for t and is no larger than a leaf: t
// itself if it is one, or a new constant that the state is told equals it.
// A rule that puts an operand into its result more than once uses it, so
// that a chain of such operations does not double what it builds at each
// step. What the constant depends on is recorded for tieFailures, like the
// result of a call. A sequence is told to have the length and elements of
// t, which is how the verifier compares sequences everywhere.
func (v *fnVerifier) named(st *state, base string, t *logic.Term) *logic.Term {
	if len(t.Args) == 0 {
		return t
	}
	c := v.fresh(base, t.Sort)
	fact := v.same(c, t)
	if t.Sort == logic.Bool {
		fact = logic.Iff(c, t)
	}
	st.assume(fact)
	v.forwards = append(v.forwards, forward{given: []*logic.Term{t}, produced: []string{c.Name}, facts: []*logic.Term{fact}})
	return c
}

// pointedIn reads the struct a pointer points to in some memory.
func (v *fnVerifier) pointedIn(sink *state, mem memory, t types.Type, pointer value) value {
	var base types.Type
	if isStructType(t) {
		base = t
	}
	cells := resolveCells(v.cellsOf(t), pointer)
	val := v.fetchIn(sink, mem, cells, pointer[0], pointer[1], base)
	v.noteTyped(sink, val, t)
	v.noteReached(sink, cells, pointer[0], pointer[1], t, t)
	return val
}

// inMemory reports whether an expression is a struct, or a field of one,
// that lies in memory: a variable whose address is taken, what a pointer
// points to, an element of a slice, or a field of one of these.
func (v *fnVerifier) inMemory(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		variable, ok := v.info.ObjectOf(e).(*types.Var)
		return ok && (v.boxed[variable] || v.isAssigned(variable) || variable.Pkg() == v.pass.Pkg && v.isBoxedGlobal(variable))
	case *ast.StarExpr:
		_, ok := pointee(v.info.TypeOf(e.X))
		return ok
	case *ast.IndexExpr:
		t := v.info.TypeOf(e.X)
		return (sliceLike(t) && !isArray(elemType(t))) || (isArray(t) && !isArray(t.Underlying().(*types.Array).Elem()) && v.inMemory(e.X))
	case *ast.SelectorExpr:
		selection := v.info.Selections[e]
		if selection == nil || selection.Kind() != types.FieldVal {
			return false
		}
		if _, viaPointer := pointee(v.info.TypeOf(e.X)); viaPointer {
			return true
		}
		if hopsPointer(v.info.TypeOf(e.X), selection.Index()) {
			return true
		}
		return v.inMemory(e.X)
	}
	return false
}

// hopsPointer reports whether a path of field indices from a value of the
// type follows a pointer after its first step, as a field promoted from an
// embedded pointer does.
func hopsPointer(t types.Type, path []int) bool {
	if len(path) == 0 {
		return false
	}
	if object, ok := pointee(t); ok {
		t = object
	}
	for _, index := range path[:len(path)-1] {
		u, ok := t.Underlying().(*types.Struct)
		if !ok {
			return false
		}
		field := u.Field(index).Type()
		if _, ok := pointee(field); ok {
			return true
		}
		t = field
	}
	return false
}

// newObject creates a struct holding the given value in an allocation of its
// own and returns the pointer to it.
func (v *fnVerifier) newObject(st *state, t types.Type, val value) value {
	ref := v.allocForType(st, t, false)
	cells := ownPlace(v.cellsOf(t))
	v.putIn(st, structOrNil(t), cells, ref, logic.IntLit(0), val)
	v.noteBorn(st, ref, rowKeys(cells))
	v.newPointerStates(st, t, value{ref, logic.IntLit(0)})
	if _, box := isBox(t); box {
		// A box is a place of its own, not an element of an array.
		return value{ref, logic.IntLit(0), logic.False()}
	}
	return value{ref, logic.IntLit(0)}
}

// addressOf evaluates &x for a struct x: a variable, a struct another
// pointer points to, an element of a slice, or a field of one of these. The
// pointer it yields points into the allocation x is part of; a variable
// whose address is taken has one of its own, see findBoxed.
func (v *fnVerifier) addressOf(e ast.Expr, st *state, guard []*logic.Term) value {
	if numberArray(v.info.TypeOf(e)) {
		// A pointer to an array is the slice of the whole array
		// (arrayPointer), of one that lies in memory: a local variable
		// whose address is taken, or a field of a struct in memory.
		if !v.memArray(e) {
			v.unsupported(e.Pos(), pointerClass(v.info.TypeOf(e)), fmt.Sprintf("taking the address of %s is not supported: it is an array that does not lie in memory, "+
				"such as a package-level array or an element of a slice of arrays", types.ExprString(e)))
		}
		return v.arrayHeader(e, st, guard)
	}
	_, isStruct := repType(v.info.TypeOf(e)).(*types.Struct)
	single := boxable(v.info.TypeOf(e))
	_, named := ast.Unparen(e).(*ast.Ident)
	switch lv := v.place(e); {
	case single && named && lv.boxGlobal != nil:
		// A package-level variable whose address is taken lives in a box
		// of its own (kind 3, F42).
		return v.boxedPointer(st, lv.boxGlobal, e.Pos())
	case single && named && lv.box == nil:
		v.unsupported(e.Pos(), v.addressClass(e), interiorRefusal("taking the address of "+types.ExprString(e), v.info.TypeOf(e)))
	case single && lv.kind == placeMem && !named && lv.global == nil:
		// A field, an element of a slice, or an element of an array in
		// memory (including inside a kind-3 boxed global): an interior pointer (F42, F12 of F45).
		return v.interiorAddress(e, st, guard)
	case single && !named:
		v.unsupported(e.Pos(), v.addressClass(e), interiorRefusal("taking the address of "+types.ExprString(e), v.info.TypeOf(e)))
	case !isStruct && !single:
		v.unsupported(e.Pos(), pointerClass(v.info.TypeOf(e)), fmt.Sprintf("taking the address of %s is not supported: it is a %s, and only pointers to structs, numbers, booleans, and strings are supported",
			types.ExprString(e), v.info.TypeOf(e)))
	case lv.kind != placeMem:
		v.unsupported(e.Pos(), v.addressClass(e), fmt.Sprintf("taking the address of %s is not supported", types.ExprString(e)))
	}
	lv := v.lvalue(e, st, guard)
	if single {
		// A variable whose address is taken lives in a box of its own.
		return value{lv.ref, logic.Add(lv.at, logic.IntLit(lv.offset)), logic.False()}
	}
	return value{lv.ref, logic.Add(lv.at, logic.IntLit(lv.offset))}
}

// unary evaluates a unary operator.
func (v *fnVerifier) unary(e *ast.UnaryExpr, st *state, guard []*logic.Term) value {
	if e.Op == token.AND {
		t := v.info.TypeOf(e.X)
		_, isStruct := repType(t).(*types.Struct)
		if lit, ok := ast.Unparen(e.X).(*ast.CompositeLit); ok && isStruct {
			return v.newObject(st, t, v.literal(lit, t, st, guard))
		}
		if lit, ok := ast.Unparen(e.X).(*ast.CompositeLit); ok && numberArray(t) {
			v.refuseTooLarge(e.Pos(), t)
			array := t.Underlying().(*types.Array)
			val := v.literal(lit, t, st, guard)
			n := logic.IntLit(array.Len())
			made := v.allocSlice(st, array.Elem(), nil, n, n)
			if array.Len() > 0 {
				only := v.cellsOf(array.Elem())[0]
				st.storeRow(only.key, only.sort, made[0], val[0])
			}
			return made
		}
		return v.addressOf(e.X, st, guard)
	}
	operand := v.expr(e.X, st, guard)
	switch e.Op {
	case token.SUB:
		if operand.Sort == logic.Float {
			return value{v.opaque(e.Op, operand)}
		}
		v.checkFits(st, guard, logic.Neg(operand), v.info.TypeOf(e), e.Pos(), "negation")
		return value{logic.Neg(operand)}
	case token.ADD:
		return value{operand}
	case token.NOT:
		return value{logic.Not(operand)}
	case token.XOR:
		return value{v.complement(operand, v.info.TypeOf(e), e.Pos())}
	}
	if e.Op == token.ARROW {
		v.unsupported(e.Pos(), rChannel, fmt.Sprintf("operator %s is not supported", e.Op))
	}
	v.unsupported(e.Pos(), withDetail(rOpOther, e.Op.String()), fmt.Sprintf("operator %s is not supported", e.Op))
	return nil
}

// isNilRef states that a pointer, slice, map, function value, or interface
// value is nil: its reference is 0. A formula's A = nil for a slice is the
// same term.
func isNilRef(val value) *logic.Term {
	return logic.Eq(val[0], logic.RefLit(0))
}

// binaryExpr evaluates a binary operator. A comparison with nil asks the one
// thing known about an error, whether a pointer refers to anything, or
// whether a slice has an array.
func (v *fnVerifier) binaryExpr(e *ast.BinaryExpr, st *state, guard []*logic.Term) *logic.Term {
	if nilX, nilY := v.isNil(e.X), v.isNil(e.Y); (nilX || nilY) && (e.Op == token.EQL || e.Op == token.NEQ) {
		other := e.X
		if nilX {
			other = e.Y
		}
		t := v.info.TypeOf(other)
		val := v.eval(other, st, guard)
		_, isPointer := pointee(t)
		var isNil *logic.Term
		switch {
		case isError(t):
			isNil = logic.IsNil(val[0])
		case isPointer, sliceLike(t), isMap(t), holdsCodeRef(t):
			isNil = isNilRef(val)
		default:
			v.unsupported(e.Pos(), withDetail(rOpNil, t.String()), fmt.Sprintf("comparing a %s with nil is not supported", t))
		}
		if e.Op == token.NEQ {
			return logic.Not(isNil)
		}
		return isNil
	}
	if (isIface(v.info.TypeOf(e.X)) || isIface(v.info.TypeOf(e.Y))) && (e.Op == token.EQL || e.Op == token.NEQ) {
		return v.compareIfaces(e.X, e.Y, e.Op, st, guard, e.Pos())
	}
	if (isError(v.info.TypeOf(e.X)) || isError(v.info.TypeOf(e.Y))) && (e.Op == token.EQL || e.Op == token.NEQ) {
		return v.compareErrors(e.X, e.Y, e.Op, st, guard, e.Pos())
	}
	if array, ok := arrayPointer(v.info.TypeOf(e.X)); ok && (e.Op == token.EQL || e.Op == token.NEQ) {
		if array.Len() == 0 {
			v.unsupported(e.Pos(), rOpPointer, "pointers to values of size zero may or may not be equal, so comparing them is not supported")
		}
		// Two pointers to arrays are equal when both are nil, or when they
		// point to the same first element of the same allocation.
		a, b := v.eval(e.X, st, guard), v.eval(e.Y, st, guard)
		same := logic.And(logic.Eq(a[0], b[0]), logic.Or(logic.Eq(a[0], logic.RefLit(0)), logic.Eq(a[1], b[1])))
		if e.Op == token.NEQ {
			return logic.Not(same)
		}
		return same
	}
	if object, isPointer := pointee(v.info.TypeOf(e.X)); isPointer {
		if mayBeZeroSized(object) {
			v.unsupported(e.Pos(), rOpPointer, "pointers to values of size zero may or may not be equal, so comparing them is not supported")
		}
		// Two pointers are equal when both are nil, or when they point to
		// the same position of the same allocation.
		// Two pointers to single values are also in one region: an
		// element of an array and a place are two locations (R3).
		a, b := v.eval(e.X, st, guard), v.eval(e.Y, st, guard)
		at := logic.Eq(a[1], b[1])
		if len(a) == 3 && len(b) == 3 {
			at = logic.And(at, logic.Eq(a[2], b[2]))
		}
		same := logic.And(logic.Eq(a[0], b[0]), logic.Or(logic.Eq(a[0], logic.RefLit(0)), at))
		switch e.Op {
		case token.EQL:
			return same
		case token.NEQ:
			return logic.Not(same)
		}
		v.unsupported(e.Pos(), rOpPointer, fmt.Sprintf("operator %s is not supported for pointers", e.Op))
	}
	if e.Op == token.LAND || e.Op == token.LOR {
		// Go decides after the left operand whether to evaluate the right
		// one, and evaluates it after that decision.
		u := v.unit
		decided := u.pushCeiling()
		left := v.expr(e.X, st, guard)
		u.reach(decided)
		u.event()
		floor, floorEvents := u.floor, u.floorEvents
		u.floor, u.floorEvents = u.after, u.events
		defer func() { u.floor, u.floorEvents = floor, floorEvents }()
		if e.Op == token.LAND {
			return logic.And(left, v.expr(e.Y, st, append(slices.Clip(guard), left)))
		}
		return logic.Or(left, v.expr(e.Y, st, append(slices.Clip(guard), logic.Not(left))))
	}
	if t := v.info.TypeOf(e.X); (isStructType(t) || isArray(t)) && (e.Op == token.EQL || e.Op == token.NEQ) {
		left := v.eval(e.X, st, guard)
		right := v.evalAs(e.Y, t, st, guard)
		same := v.valuesEqual(t, left, right, types.ExprString(e.X), types.ExprString(e.Y), st, guard, e.OpPos)
		if e.Op == token.NEQ {
			return logic.Not(same)
		}
		return same
	}
	left := v.expr(e.X, st, guard)
	return v.binary(e.Op, left, v.expr(e.Y, st, guard), v.info.TypeOf(e), e.OpPos, st, guard)
}

// indexExpr evaluates s[i] for a slice or a string.
func (v *fnVerifier) indexExpr(e *ast.IndexExpr, st *state, guard []*logic.Term) value {
	t := v.info.TypeOf(e.X)
	switch {
	case isMap(t) && mapModelled(t):
		// Reading a key that is absent, or any key of a nil map, gives the
		// zero value.
		keyType, _ := mapParts(t)
		start := v.unit.start()
		ref, key := v.expr(e.X, st, guard), v.evalAs(e.Index, keyType, st, guard)[0]
		return v.readAt(st, guard, start, types.ExprString(e), e.Pos(), func(sink *state, mem memory) value {
			return v.mapValue(sink, mem, t, ref, key)
		})
	case isString(t):
		text, index := v.expr(e.X, st, guard), v.expr(e.Index, st, guard)
		v.checkIndex(st, guard, logic.Len(text), index, e.Pos())
		char := logic.Select(text, index)
		st.assume(logic.Implies(logic.And(guard...), v.typeFact(char, v.info.TypeOf(e))))
		return value{char}
	case isArray(t) && v.memArray(e.X):
		// An element of an array in memory is an element of the slice of
		// the whole array.
		start := v.unit.start()
		header, index := v.arrayHeader(e.X, st, guard), v.expr(e.Index, st, guard)
		v.checkIndex(st, guard, header[2], index, e.Pos())
		slice := types.NewSlice(t.Underlying().(*types.Array).Elem())
		return v.readAt(st, guard, start, types.ExprString(e), e.Pos(), func(sink *state, mem memory) value {
			element, _ := v.element(sink, mem, header, slice, index)
			return element
		})
	case isArray(t):
		arrVal, index := v.eval(e.X, st, guard), v.expr(e.Index, st, guard)
		v.checkIndex(st, guard, logic.IntLit(arrayLen(t)), index, e.Pos())
		if unrolledArray(t) {
			return v.unrolledAtNamed(st, arrVal, t, index)
		}
		element := logic.Select(arrVal[0], index)
		st.assume(logic.Implies(logic.And(guard...), v.typeFact(element, v.info.TypeOf(e))))
		return value{element}
	case sliceLike(t):
		start := v.unit.start()
		header, index := v.eval(e.X, st, guard), v.expr(e.Index, st, guard)
		if _, ok := arrayPointer(t); ok {
			// Go dereferences a pointer to an array to index it.
			v.checkNil(st, guard, header[0], e.Pos())
		}
		v.checkIndex(st, guard, header[2], index, e.Pos())
		if _, ok := elemLayout(elemType(t)); !ok {
			break
		}
		return v.readAt(st, guard, start, types.ExprString(e), e.Pos(), func(sink *state, mem memory) value {
			element, _ := v.element(sink, mem, header, t, index)
			return element
		})
	}
	v.unsupported(e.X.Pos(), withDetail(rIndex, t.String()), fmt.Sprintf("indexing a %s is not supported", t))
	return nil
}

// sliceExpr evaluates s[lo:hi] and s[lo:hi:max]. Slicing a slice yields a
// slice of the same array: no element is copied, and a write through either
// is seen through the other.
func (v *fnVerifier) sliceExpr(e *ast.SliceExpr, st *state, guard []*logic.Term) value {
	t := v.info.TypeOf(e.X)
	if isString(t) {
		return value{v.substring(e, st, guard)}
	}
	var header value
	switch {
	case isArray(t) && v.memArray(e.X):
		// Slicing an array takes its address, so the array lies in
		// memory (findBoxed); the slice is one of its run of cells.
		header = v.arrayHeader(e.X, st, guard)
		t = types.NewSlice(t.Underlying().(*types.Array).Elem())
	case sliceLike(t) && !isSlice(t):
		// Go dereferences a pointer to an array to slice it.
		header = v.eval(e.X, st, guard)
		v.checkNil(st, guard, header[0], e.Pos())
		t = types.NewSlice(elemType(t))
	case !isSlice(t):
		v.unsupported(e.Pos(), withDetail(rIndex, t.String()), fmt.Sprintf("slicing a %s is not supported", t))
	default:
		header = v.eval(e.X, st, guard)
	}
	bound := func(e ast.Expr, missing *logic.Term) *logic.Term {
		if e == nil {
			return missing
		}
		return v.expr(e, st, guard)
	}
	lo, hi, limit := bound(e.Low, logic.IntLit(0)), bound(e.High, header[2]), bound(e.Max, header[3])
	within := logic.And(logic.Le(logic.IntLit(0), lo), logic.Le(lo, hi), logic.Le(hi, limit), logic.Le(limit, header[3]))
	v.check(st, guard, within, e.Pos(), "slice bounds may be out of range")
	return value{header[0], v.elementAt(header, t, lo), logic.Sub(hi, lo), logic.Sub(limit, lo)}
}

// memArray reports whether an array lies in memory, where a slice of it
// can point: a local variable that the function slices or takes the
// address of (findBoxed), or a field of a struct that lies in memory.
func (v *fnVerifier) memArray(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		variable, ok := v.info.ObjectOf(x).(*types.Var)
		return ok && (v.boxed[variable] || variable.Pkg() == v.pass.Pkg && v.isBoxedGlobal(variable))
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok && v.isPackageName(id) {
			return false
		}
		return v.inMemory(x) && v.place(x).global == nil
	}
	return false
}

// arrayHeader returns the slice of the whole of an array that lies in
// memory: its allocation, the position of its first element, and its
// length as length and capacity. Nothing is read.
func (v *fnVerifier) arrayHeader(e ast.Expr, st *state, guard []*logic.Term) value {
	lv := v.lvalue(e, st, guard)
	n := logic.IntLit(arrayLen(lv.typ))
	if structArray(lv.typ) {
		return value{lv.ref, logic.Add(lv.at, logic.IntLit(lv.offset)), n, n}
	}
	return value{lv.ref, lv.cells[0].start(lv.at), n, n}
}

// fields follows a path of field indices from a value. A step through a
// pointer reads memory; start is the number of events before the operand
// was evaluated, and what names the selection.
func (v *fnVerifier) fields(cur value, t types.Type, path []int, st *state, guard []*logic.Term, pos token.Pos, start exprStart, what string) value {
	for _, index := range path {
		from := t
		object, viaPointer := pointee(t)
		if !viaPointer {
			next, fieldType, ok := v.member(st, st.mem, cur, t, index)
			if !ok {
				v.unsupported(pos, fieldClass(fieldType), fmt.Sprintf("this field has type %s, which is not supported", fieldType))
			}
			cur, t = next, fieldType
			continue
		}
		v.checkNil(st, guard, cur[0], pos)
		field := object.Underlying().(*types.Struct).Field(index).Type()
		if _, _, ok := fieldLeaves(object, index); !ok {
			v.unsupported(pos, fieldClass(field), fmt.Sprintf("this field has type %s, which is not supported", field))
		}
		pointer := cur
		cur = v.readAt(st, guard, start, what, pos, func(sink *state, mem memory) value {
			next, _, _ := v.member(sink, mem, pointer, from, index)
			return next
		})
		t = field
	}
	return cur
}

// literal evaluates a composite literal: a struct value, a new slice, or,
// where the & is left out inside another literal, a new object.
func (v *fnVerifier) literal(e *ast.CompositeLit, t types.Type, st *state, guard []*logic.Term) value {
	if object, ok := pointee(t); ok {
		return v.newObject(st, object, v.literal(e, object, st, guard))
	}
	if isMap(t) {
		return v.mapLiteral(e, t, st, guard)
	}
	switch u := repType(t).(type) {
	case *types.Struct:
		val := zeroValue(t)
		for i, element := range e.Elts {
			index, initial := i, element
			if pair, keyed := element.(*ast.KeyValueExpr); keyed {
				name := pair.Key.(*ast.Ident).Name
				index = slices.IndexFunc(slices.Collect(u.Fields()), func(field *types.Var) bool { return field.Name() == name })
				initial = pair.Value
			}
			lo, _, ok := fieldLeaves(t, index)
			if !ok {
				v.unsupported(element.Pos(), fieldClass(u.Field(index).Type()), fmt.Sprintf("field %s has unsupported type %s", u.Field(index).Name(), u.Field(index).Type()))
			}
			before := st.brk
			field := v.settled(st, guard, v.evalAs(initial, u.Field(index).Type(), st, guard), u.Field(index).Type())
			// An owned field of a struct made here holds nothing yet.
			if ownedFieldAt(t, index) {
				shown := types.TypeString(t, types.RelativeTo(v.pass.Pkg))
				name := u.Field(index).Name()
				v.checkOwnedStore(st, guard, field, nil, u.Field(index).Type(), t, initial, initial, before, name+" of the "+shown+" made here",
					func(making string) string { return shown + "{" + name + ": " + making + "}" }, initial.Pos())
			}
			copy(val[lo:], field)
		}
		return val
	case *types.Array:
		if unrolledArray(t) {
			val := zeroValue(t)
			stride := len(val) / int(u.Len())
			next := int64(0)
			for _, element := range e.Elts {
				initial := element
				if pair, keyed := element.(*ast.KeyValueExpr); keyed {
					key, exact := constant.Int64Val(v.info.Types[pair.Key].Value)
					if !exact {
						v.unsupported(pair.Key.Pos(), rLiteral, "this index of an array literal is not supported")
					}
					next, initial = key, pair.Value
				}
				elemVal := v.settled(st, guard, v.evalAs(initial, u.Elem(), st, guard), u.Elem())
				copy(val[int(next)*stride:], elemVal)
				next++
			}
			return val
		}
		// The zero array, with each element the literal gives stored at
		// its index: the one its key names, or the one after the element
		// before it.
		array := zeroValue(t)[0]
		next := int64(0)
		for _, element := range e.Elts {
			initial := element
			if pair, keyed := element.(*ast.KeyValueExpr); keyed {
				key, exact := constant.Int64Val(v.info.Types[pair.Key].Value)
				if !exact {
					v.unsupported(pair.Key.Pos(), rLiteral, "this index of an array literal is not supported")
				}
				next, initial = key, pair.Value
			}
			field := v.settled(st, guard, v.evalAs(initial, u.Elem(), st, guard), u.Elem())
			array = logic.Store(array, logic.IntLit(next), field[0])
			next++
		}
		return value{array}
	case *types.Slice:
		if _, ok := elemLayout(u.Elem()); !ok {
			v.unsupported(e.Pos(), elemClass(u.Elem()), fmt.Sprintf("slices of %s are not supported", u.Elem()))
		}
		var elements []value
		for _, element := range e.Elts {
			if _, keyed := element.(*ast.KeyValueExpr); keyed {
				v.unsupported(element.Pos(), rLiteral, "keyed slice literals are not supported")
			}
			elements = append(elements, v.settled(st, guard, v.evalAs(element, u.Elem(), st, guard), u.Elem()))
		}
		length := logic.IntLit(int64(len(e.Elts)))
		return v.allocSlice(st, u.Elem(), elements, length, length)
	}
	v.unsupported(e.Pos(), withDetail(rLiteral, t.String()), fmt.Sprintf("literals of type %s are not supported", t))
	return nil
}

// callExpr evaluates a call used as a value: a built-in, a conversion, or a
// call to a function with a single result.
func (v *fnVerifier) callExpr(e *ast.CallExpr, st *state, guard []*logic.Term) value {
	builtin := func(name string) bool { return isBuiltin(v.info, e, name) }
	switch {
	case builtin("len"), builtin("cap"):
		operand := v.eval(e.Args[0], st, guard)
		switch {
		case isMap(v.info.TypeOf(e.Args[0])) && builtin("len"):
			return v.readAt(st, guard, v.unit.start(), types.ExprString(e), e.Pos(), func(sink *state, mem memory) value {
				return value{v.mapLen(sink, mem, v.info.TypeOf(e.Args[0]), operand[0])}
			})
		case isMap(v.info.TypeOf(e.Args[0])):
			v.unsupported(e.Pos(), withDetail(rIndex, "cap of a map"), "cap of a map is not supported")
		case isString(v.info.TypeOf(e.Args[0])):
			return value{logic.Len(operand[0])}
		case isArray(v.info.TypeOf(e.Args[0])):
			// An operand that Go does not fold, as one with a call, is
			// evaluated for what it calls and checks; its length is the
			// array's, also as its capacity.
			return value{logic.IntLit(arrayLen(v.info.TypeOf(e.Args[0])))}
		case builtin("len"):
			return value{operand[2]}
		}
		return value{operand[3]}
	case builtin("min"), builtin("max"):
		name := ast.Unparen(e.Fun).(*ast.Ident).Name
		if _, _, multi := multiArgCall(v.info, e); multi {
			v.unsupported(e.Pos(), rCallMultiArgs, fmt.Sprintf("a call with several results as the arguments of %s is not supported yet; bind the results to variables first", name))
		}
		t := v.info.TypeOf(e)
		result := v.expr(e.Args[0], st, guard)
		if result.Sort == logic.Float {
			for _, arg := range e.Args[1:] {
				_ = v.expr(arg, st, guard)
			}
			if len(e.Args) == 1 {
				return value{result}
			}
			// Floating-point min/max propagates NaN and distinguishes -0/+0,
			// so yield an opaque float (D8 of F49).
			return value{v.fresh(name, logic.Float)}
		}
		for _, arg := range e.Args[1:] {
			other := v.expr(arg, st, guard)
			switch result.Sort {
			case logic.Int:
				// The least or greatest of two numbers is the one of them
				// that is at most, or at least, both. A new number with
				// those facts is what each step yields, so that a chain of
				// steps neither doubles what it builds nor needs a case
				// for each step to compare its ends.
				extreme := v.fresh(name, logic.Int)
				bound := func(a *logic.Term) *logic.Term {
					if name == "max" {
						return logic.Le(a, extreme)
					}
					return logic.Le(extreme, a)
				}
				fact := logic.And(bound(result), bound(other), logic.Or(logic.Eq(extreme, result), logic.Eq(extreme, other)))
				st.assume(fact)
				v.forwards = append(v.forwards, forward{given: []*logic.Term{result, other}, produced: []string{extreme.Name}, facts: []*logic.Term{fact}})
				result = extreme
			case logic.IntSeq:
				// Strings are compared lexicographically, which the logic
				// does not order; state only that the result is one of the
				// operands (D8 of F49).
				result = v.named(st, name, result)
				other = v.named(st, name, other)
				extreme := v.fresh(name, logic.IntSeq)
				fact := logic.Or(v.same(extreme, result), v.same(extreme, other))
				st.assume(fact)
				v.noteTyped(st, value{extreme}, t)
				v.forwards = append(v.forwards, forward{given: []*logic.Term{result, other}, produced: []string{extreme.Name}, facts: []*logic.Term{fact}})
				result = extreme
			default:
				v.unsupported(e.Pos(), withDetail(rBuiltin, name), fmt.Sprintf("%s on type %s is not supported", name, t))
			}
		}
		return value{result}
	case builtin("new"):
		t := v.info.TypeOf(e.Args[0])
		if array, ok := t.Underlying().(*types.Array); ok && numberArray(t) {
			// A new array, held as the slice of all of it (arrayPointer).
			v.refuseTooLarge(e.Pos(), t)
			var val value
			if !v.info.Types[e.Args[0]].IsType() {
				val = v.settled(st, guard, v.eval(e.Args[0], st, guard), t)
			}
			n := logic.IntLit(array.Len())
			made := v.allocSlice(st, array.Elem(), nil, n, n)
			if val != nil && array.Len() > 0 {
				only := v.cellsOf(array.Elem())[0]
				st.storeRow(only.key, only.sort, made[0], val[0])
			}
			return made
		}
		if _, isStruct := repType(t).(*types.Struct); !isStruct && !boxable(t) {
			v.unsupported(e.Pos(), pointerClass(t), fmt.Sprintf("new(%s) is not supported; only structs, numbers, booleans, strings, slices, maps, pointers, interface values, errors, and functions can be pointed to", t))
		}
		// new takes a type, or a value to start from.
		initial := zeroValue(t)
		if !v.info.Types[e.Args[0]].IsType() {
			initial = v.settled(st, guard, v.eval(e.Args[0], st, guard), t)
		}
		return v.newObject(st, storedAs(t), initial)
	case builtin("make"):
		return v.makeSlice(e, st, guard)
	case builtin("copy"):
		return v.copyInto(e, st, guard)
	case builtin("append"):
		return v.evalAppend(e, st, guard)
	case v.info.Types[e.Fun].IsType():
		return v.conversion(e, st, guard)
	}
	results := v.call(e, st, guard)
	if len(results) != 1 || results[0] == nil {
		v.unsupported(e.Pos(), rExprValueShape, "this call does not produce a single supported value")
	}
	return results[0]
}

// makeSlice evaluates make([]T, length) and make([]T, length, capacity).
func (v *fnVerifier) makeSlice(e *ast.CallExpr, st *state, guard []*logic.Term) value {
	t := v.info.TypeOf(e)
	if isMap(t) && mapModelled(t) {
		// A size is only a hint, but it is evaluated.
		for _, hint := range e.Args[1:] {
			v.check(st, guard, logic.Le(logic.IntLit(0), v.expr(hint, st, guard)), hint.Pos(), "make size may be negative")
		}
		return v.newMap(st, t)
	}
	if !isSlice(t) || len(e.Args) < 2 {
		v.unsupported(e.Pos(), makeClass(t), "make is only supported for slices with a length")
	}
	if _, ok := elemLayout(elemType(t)); !ok {
		v.unsupported(e.Pos(), elemClass(elemType(t)), fmt.Sprintf("slices of %s are not supported", elemType(t)))
	}
	length := v.expr(e.Args[1], st, guard)
	capacity := length
	v.check(st, guard, logic.Le(logic.IntLit(0), length), e.Args[1].Pos(), "make length may be negative")
	v.checkFits(st, guard, length, types.Typ[types.Int], e.Args[1].Pos(), "make length")
	if len(e.Args) == 3 {
		capacity = v.expr(e.Args[2], st, guard)
		v.check(st, guard, logic.Le(length, capacity), e.Args[2].Pos(), "make capacity may be less than the length")
		v.checkFits(st, guard, capacity, types.Typ[types.Int], e.Args[2].Pos(), "make capacity")
	}
	// What an initialiser reserves is reported like any other (F12 of the
	// review of F38): a variable whose array is larger than a declared
	// memory allows would break the bound every read of it states.
	v.uncaptured(func() {
		if !v.checkReserved(st, guard, capacity, elemType(t), e.Pos(), "the slice made") {
			v.checkMade(st, guard, capacity, elemType(t), e.Pos(), "the slice made")
		}
	})
	return v.allocSlice(st, elemType(t), nil, length, capacity)
}

// sameValue reports whether Go converts between two types without changing
// the value: the types are made the same way, struct tags aside, or are
// pointers to structs that are. What such a value refers to stays where it
// is, in the same regions of memory, since those do not depend on the names
// of types or on tags.
func sameValue(from, to types.Type) bool {
	a, fromPointer := repType(from).(*types.Pointer)
	b, toPointer := repType(to).(*types.Pointer)
	if fromPointer && toPointer {
		return types.IdenticalIgnoreTags(repType(a.Elem()), repType(b.Elem()))
	}
	return types.IdenticalIgnoreTags(repType(from), repType(to))
}

// conversion evaluates T(x). Conversions between integers must fit the
// target type, and one that involves a float yields an unknown value.
// string(x) of an integer is its UTF-8 encoding; see runeString.
// string(b) and []byte(s) copy, so the result holds the same bytes and
// shares nothing with the operand. Any other conversion must leave the value
// as it is.
func (v *fnVerifier) conversion(e *ast.CallExpr, st *state, guard []*logic.Term) value {
	from, to := v.info.TypeOf(e.Args[0]), v.info.TypeOf(e)
	bytes := func(t types.Type) bool {
		return isSlice(t) && types.Identical(elemType(t).Underlying(), types.Typ[types.Uint8])
	}
	if why := retypedHeld(from, to); why != "" {
		// A pointer converted between two named interface types or two
		// named function types of one underlying type would give what it
		// points to the contract of the other type, past every check of a
		// conversion of the value, at this store and at every later one
		// (F20 of the review of step 2 of F42).
		v.unsupported(e.Pos(), withDetail(rPointerTo, to.String()), fmt.Sprintf("converting %s from %s to %s is not supported: %s; convert the value it points to instead",
			types.ExprString(e.Args[0]), types.TypeString(from, types.RelativeTo(v.pass.Pkg)), types.TypeString(to, types.RelativeTo(v.pass.Pkg)), why))
	}
	switch {
	case v.isNil(e.Args[0]):
		return v.evalAs(e.Args[0], to, st, guard)
	case bytes(from) && isString(to):
		start := v.unit.start()
		header := v.eval(e.Args[0], st, guard)
		return v.readAt(st, guard, start, "the elements of "+types.ExprString(e.Args[0]), e.Pos(), func(sink *state, mem memory) value {
			text, _ := v.view(sink, mem, header, from)
			return value{text}
		})
	case isRuneSlice(from) && isString(to):
		return v.runeSliceToString(e, from, to, st, guard)
	case isString(from) && isRuneSlice(to):
		return v.stringToRuneSlice(e, from, to, st, guard)
	case isSlice(from) && func() bool { _, ok := arrayPointer(to); return ok }():
		// (*[N]T)(s) points to the first N elements of s, and panics when
		// s has fewer; it is nil for a nil s, which only N = 0 allows. It
		// is held as the slice of those N elements (arrayPointer).
		header := v.eval(e.Args[0], st, guard)
		array, _ := arrayPointer(to)
		n := logic.IntLit(array.Len())
		v.check(st, guard, logic.Le(n, header[2]), e.Pos(), "the conversion may panic: %s may be shorter than %s", types.ExprString(e.Args[0]), types.TypeString(array, types.RelativeTo(v.pass.Pkg)))
		isNil := logic.Eq(header[0], logic.RefLit(0))
		ref := header[0]
		if array.Len() == 0 {
			// A non-nil slice with capacity 0 (such as make([]T, 0)) points
			// to runtime.zerobase, which may already exist (F25 of the
			// review of step 3d).
			ref = logic.Ite(isNil, logic.RefLit(0), logic.Ite(logic.Le(header[3], logic.IntLit(0)), v.alloc(st, false), header[0]))
		}
		return value{ref, logic.Ite(isNil, logic.IntLit(0), header[1]), logic.Ite(isNil, logic.IntLit(0), n), logic.Ite(isNil, logic.IntLit(0), n)}
	case isSlice(from) && isArray(to):
		// [N]T(s) copies the first N elements of s, and panics when s
		// has fewer.
		start := v.unit.start()
		header := v.eval(e.Args[0], st, guard)
		n := logic.IntLit(arrayLen(to))
		v.check(st, guard, logic.Le(n, header[2]), e.Pos(), "the conversion may panic: %s may be shorter than %s", types.ExprString(e.Args[0]), types.TypeString(to, types.RelativeTo(v.pass.Pkg)))
		if unrolledArray(to) {
			return v.readAt(st, guard, start, "the elements of "+types.ExprString(e.Args[0]), e.Pos(), func(sink *state, mem memory) value {
				var out value
				for k := range arrayLen(to) {
					elem, _ := v.element(sink, mem, header, from, logic.IntLit(k))
					out = append(out, elem...)
				}
				return out
			})
		}
		return v.readAt(st, guard, start, "the elements of "+types.ExprString(e.Args[0]), e.Pos(), func(sink *state, mem memory) value {
			elements, _ := v.view(sink, mem, header, from)
			return value{logic.Subseq(elements, logic.IntLit(0), n)}
		})
	case isString(from) && bytes(to):
		// Go does not say how much capacity the new array has. The bytes go
		// into memory and the new slice is described by facts that hold
		// unconditionally, so on the right of && or || the string is first
		// replaced by one that is a string whether or not it is evaluated.
		text := v.settled(st, guard, value{v.expr(e.Args[0], st, guard)}, from)[0]
		return v.copiedBytes(st, text, to)
	}
	val := v.evalAs(e.Args[0], to, st, guard)
	source, isScalar := sortOf(from)
	target, _ := sortOf(to)
	numeric := func(sort logic.Sort) bool { return sort == logic.Int || sort == logic.Float }
	switch {
	case isScalar && numeric(source) && numeric(target) && (source == logic.Float || target == logic.Float):
		// Nothing is known about a float, so nothing is known about what
		// it converts to or from, beyond the type of the result.
		return v.unknown("converted", to, st)
	case isScalar && source == logic.Int && target == logic.Int:
		v.check(st, guard, v.typeFact(val[0], to), e.Pos(), "conversion may not fit %s", types.TypeString(to, nil))
		return val
	case isScalar && source == logic.Int && isString(to):
		return v.runeString(st, val[0], to)
	case types.Identical(from, to), isError(to), isIface(to):
		return val
	}
	// A conversion that leaves the value as it is must also leave it in
	// the same memory, which pointers and slices of differently named
	// types would not be.
	if sameValue(from, to) {
		return val
	}
	v.unsupported(e.Pos(), withDetail(rConvValue, from.String()+" to "+to.String()), fmt.Sprintf("converting a %s to a %s is not supported", from, to))
	return nil
}

// copiedBytes is []byte(s) of a string text, for a slice type to: a new
// array that holds the bytes of the string, with the length of the string
// and a capacity Go does not fix.
func (v *fnVerifier) copiedBytes(st *state, text *logic.Term, to types.Type) value {
	only := v.cellsOf(elemType(to))[0]
	// The length is named, so that what string(b) reads back holds the
	// string once.
	copied := value{v.alloc(st, true), logic.IntLit(0), v.named(st, "len", logic.Len(text)), v.fresh("cap", logic.Int)}
	// The bytes go into a region that the string may have been read
	// from.
	st.storeRow(only.key, only.sort, copied[0], v.apart(st, text, logic.SeqOf(logic.SeqOf(only.sort))))
	v.noteBorn(st, copied[0], rowKeys([]cell{only}))
	st.assume(v.wellFormed(copied, to, st.brk))
	return copied
}


// interiorAddress evaluates &x for a number, a boolean, or a string that is
// a field of a struct in memory, an element of a slice, or an element of an
// array in memory (F42). A field lies in the place region of its type, at
// its byte address, and the pointer's #arr is false; an element lies in the
// elem region at its position, and #arr is true.
func (v *fnVerifier) interiorAddress(e ast.Expr, st *state, guard []*logic.Term) value {
	if lv := v.place(e); lv.owned != nil {
		// A pointer to an owned field could replace what the owner owns
		// past the checks every store into an owned field gets (owns.go).
		v.unsupported(e.Pos(), v.addressClass(e), fmt.Sprintf("taking the address of %s is not supported: it is an owned field, and what a pointer to it "+
			"stores would escape the checks of a store into an owned field; assign the field itself", types.ExprString(e)))
	}
	lv := v.lvalue(e, st, guard)
	if lv.element != nil {
		// An element of an array in memory: the position of the run's
		// first element and the index.
		return value{lv.ref, logic.Add(lv.cells[0].start(lv.at), lv.elementIndex), logic.True()}
	}
	// A field of a struct that is an element of a slice is a field: the
	// region of the cell decides, not the path to it. The cells of a value
	// of several leaves, as a slice, all lie in one kind of region.
	c := lv.cells[0]
	for _, other := range lv.cells[1:] {
		if strings.HasPrefix(other.key, "elem ") != strings.HasPrefix(c.key, "elem ") || isPlaceKey(other.key) != isPlaceKey(c.key) || other.off != c.off {
			panic(fmt.Sprintf("vego: internal error: the leaves of %s lie in regions %s and %s", types.ExprString(e), c.key, other.key))
		}
	}
	switch {
	case strings.HasPrefix(c.key, "elem "):
		return value{lv.ref, c.start(lv.at), logic.True()}
	case isPlaceKey(c.key):
		return value{lv.ref, c.start(lv.at), logic.False()}
	}
	// The scan of the package found no address taken of the field, so it
	// lies in a region of its struct, where no pointer can point.
	panic(fmt.Sprintf("vego: internal error: the address of %s is taken, which lies in region %s and not in the place region of its type", types.ExprString(e), c.key))
}

// retypedHeld says why converting a pointer from one type to another would
// change the type of an interface value or a function value it points to,
// or returns "": the pointees are interface types or function types that
// are not identical, whose contracts may differ.
func retypedHeld(from, to types.Type) string {
	a, okA := from.Underlying().(*types.Pointer)
	b, okB := to.Underlying().(*types.Pointer)
	if !okA || !okB || types.Identical(a.Elem(), b.Elem()) {
		return ""
	}
	switch a.Elem().Underlying().(type) {
	case *types.Interface:
		return "the interface value it points to would be read and written under the contracts of another interface type"
	case *types.Signature:
		return "the function value it points to would be called under the contract of another function type"
	}
	return ""
}
