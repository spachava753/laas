package vego

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"github.com/spachava753/laas/vego/internal/logic"
	"golang.org/x/tools/go/types/typeutil"
)

// binary builds the term for a binary operator applied to two evaluated
// operands. Division and remainder first have to show a non-zero divisor.
func (v *fnVerifier) binary(op token.Token, x, y *logic.Term, t types.Type, pos token.Pos, st *state, guard []*logic.Term) *logic.Term {
	switch {
	case x.Sort == logic.Err:
		// Two interface values holding the same uncomparable dynamic type,
		// such as a slice type with an Error method, panic when compared.
		v.unsupported(pos, rErrCompare, "comparing two errors can panic when they hold an uncomparable type; "+
			"compare with nil")
	case x.Sort == logic.Float || x.Sort == logic.FloatSeq:
		// Floats, and arrays of them, compare by value, and a NaN is
		// not equal to itself.
		return v.opaque(op, x)
	case x.Sort == logic.Param || x.Sort == logic.ParamSeq:
		// An opaque comparable type parameter may be instantiated with a
		// float (where NaN != NaN), so Go == / != is modeled as an opaque
		// bool. Call-site checkTypeArgs enforces strictlyComparable so
		// equality cannot panic (Q1).
		if op == token.EQL || op == token.NEQ {
			return v.opaque(op, x)
		}
		v.unsupported(pos, withDetail(rOpOther, op.String()), fmt.Sprintf("operator %s is not supported here", op))
	case x.Sort == logic.Ref && op == token.EQL:
		return logic.Eq(x, y)
	case x.Sort == logic.Ref && op == token.NEQ:
		return logic.Ne(x, y)
	case x.Sort == logic.Ref || x.Sort == logic.Bool && op != token.EQL && op != token.NEQ:
		v.unsupported(pos, withDetail(rOpOther, op.String()), fmt.Sprintf("operator %s is not supported here", op))
	case x.Sort.IsSeq() && op == token.ADD:
		joined := logic.Concat(x, y)
		v.checkAlloc(st, guard, logic.Len(joined), types.Typ[types.Uint8], pos, "the joined string")
		return joined
	case x.Sort.IsSeq() && (op == token.EQL || op == token.NEQ):
		same := logic.SeqEq(x, y, v.bound("k"))
		if op == token.NEQ {
			return logic.Not(same)
		}
		return same
	case x.Sort.IsSeq():
		return v.opaque(op, x)
	}
	switch op {
	case token.ADD, token.SUB, token.MUL:
		result := logic.Add(x, y)
		switch op {
		case token.SUB:
			result = logic.Sub(x, y)
		case token.MUL:
			result = logic.Mul(x, y)
		}
		v.checkFits(st, guard, result, t, pos, operation(op))
		return result
	case token.QUO, token.REM:
		v.check(st, guard, logic.Ne(y, logic.IntLit(0)), pos, "possible division by zero")
		if op == token.REM {
			return logic.Mod(x, y)
		}
		// The only quotient that does not fit is the least value over -1.
		if least, _, ok := v.intRange(t); ok && least.Sign() < 0 {
			wraps := logic.And(logic.Eq(x, logic.BigLit(least)), logic.Eq(y, logic.IntLit(-1)))
			v.check(st, guard, logic.Not(wraps), pos, "division may overflow %s", types.TypeString(t, nil))
		}
		return logic.Div(x, y)
	case token.SHL, token.SHR:
		return v.shift(op, x, y, t, pos, st, guard)
	case token.AND, token.OR, token.XOR, token.AND_NOT:
		return v.bitwise(op, x, y, t, pos, st)
	case token.EQL:
		return logic.Eq(x, y)
	case token.NEQ:
		return logic.Ne(x, y)
	case token.LSS:
		return logic.Lt(x, y)
	case token.LEQ:
		return logic.Le(x, y)
	case token.GTR:
		return logic.Lt(y, x)
	case token.GEQ:
		return logic.Le(y, x)
	}
	v.unsupported(pos, withDetail(rOpOther, op.String()), fmt.Sprintf("operator %s is not supported", op))
	return nil
}

// call verifies a call modularly: the callee's precondition must hold, its
// measure must decrease when the call is recursive, what its Modifies
// clauses list is forgotten, and its postcondition is assumed. The callee's
// body is never inspected, so an unannotated callee tells the caller nothing.
func (v *fnVerifier) call(call *ast.CallExpr, st *state, guard []*logic.Term) []value {
	if lit := v.literalOf(call); lit != nil {
		return v.callLiteral(call, lit, st, guard)
	}
	if cb := v.sourceCallback(call); cb != nil {
		return v.callSourceParam(call, cb, st, guard)
	}
	if rc := v.fn.closure; rc != nil {
		// A parameter under Calls of the function around a recursive
		// closure is one the closure captures, with no contract of its own.
		if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
			outer := v.pkgVerifier.funcs[v.info.Defs[rc.outer.Name].(*types.Func)]
			if variable, ok := v.info.Uses[id].(*types.Var); ok && outer != nil && outer.calls.len() > 0 && outer.calls.get(variable) != nil {
				v.unsupported(call.Pos(), rClosure, fmt.Sprintf("%s calls %s, a parameter that a Calls annotation of %s gives a contract, which a recursive closure "+
					"cannot call yet; call it in %s", closureName(rc.variable), id.Name, rc.outer.Name.Name, rc.outer.Name.Name))
			}
		}
	}
	if isBuiltin(v.info, call, "recover") {
		v.unsupported(call.Pos(), rRecover, recoverRefused)
	}
	// json.NewEncoder(w).Encode(v) in one expression; see json.go.
	if w := v.pkgVerifier.encoderInPlace(call); w != nil {
		return v.callEncoder(call, w, st, guard)
	}
	// json.NewDecoder(io.LimitReader(r, n)).Decode(v) in one expression;
	// see jsondecode.go.
	if made, limit, limited := v.pkgVerifier.decoderInPlace(call); limited {
		return v.callDecoder(call, limit, st, guard)
	} else if made != nil {
		v.unsupported(call.Pos(), rJSON, "json.NewDecoder(r).Decode reads from r without a limit, until the first value is whole, however long it is; "+
			"write json.NewDecoder(io.LimitReader(r, n)).Decode(&x), with n the most it may read")
	}
	method, viaValue := throughValue(v.info, call)
	switch {
	case viaValue:
		return v.callValue(call, st, guard)
	case method != nil:
		return v.callMethod(call, method, st, guard)
	}
	callee := v.pkgVerifier.calleeAt(call)
	if builtin, ok := typeutil.Callee(v.info, call).(*types.Builtin); ok && callee == nil {
		advice := ""
		if builtin.Name() == "copy" {
			advice = " here; copy is supported as a statement, as the whole right-hand side of an assignment, or as a returned value"
		}
		v.unsupported(call.Pos(), withDetail(rBuiltin, builtin.Name()), fmt.Sprintf("the built-in function %s is not supported yet%s", builtin.Name(), advice))
	}
	if callee == nil {
		v.unsupported(call.Pos(), rCallForm, "only calls to named functions and methods are supported")
	}
	if why := jsonEncoderUse(callee); why != "" {
		v.unsupported(call.Pos(), rJSON, why)
	}
	if why := jsonDecoderUse(callee); why != "" {
		v.unsupported(call.Pos(), rJSON, why)
	}
	// The receiver and the arguments are evaluated before the call, which
	// is an event in the order Go fixes; see order.go.
	u := v.unit
	operands := u.pushCeiling()
	made := unitCall{name: callee.Name(), pos: call.Pos()}
	var results []value
	switch {
	case errorConstructor(callee):
		if _, _, multi := multiArgCall(v.info, call); multi {
			v.unsupported(call.Pos(), rCallMultiArgs, fmt.Sprintf("a call with several results as the arguments of %s is not supported yet; bind the results to variables first", callee.Name()))
		}
		v.checkRecursion(&funcInfo{obj: callee}, nil, st, guard, call)
		results = []value{{v.newError(call, st, guard)}}
		u.reach(operands)
		made.pure = true
	case isErrorsIs(callee):
		if _, _, multi := multiArgCall(v.info, call); multi {
			v.unsupported(call.Pos(), rCallMultiArgs, "a call with several results as the arguments of errors.Is is not supported yet; bind the results to variables first")
		}
		v.checkRecursion(&funcInfo{obj: callee}, nil, st, guard, call)
		results = []value{{v.errorsIs(call, st, guard)}}
		u.reach(operands)
		made.pure = true
	case isAsCall(callee):
		if _, _, multi := multiArgCall(v.info, call); multi {
			v.unsupported(call.Pos(), rCallMultiArgs, fmt.Sprintf("a call with several results as the arguments of %s is not supported yet; bind the results to variables first", callee.Name()))
		}
		v.checkRecursion(&funcInfo{obj: callee}, nil, st, guard, call)
		kind, _ := isErrorsAs(callee)
		results = v.errorsAs(call, kind, st, guard)
		u.reach(operands)
		made.pure = true
	default:
		fn, cut := v.contractFor(call, callee, st, guard)
		if cut {
			// The path has ended here; the results stand for nothing.
			u.reach(operands)
			results = v.nothingKnown(callee, st)
			break
		}
		if mayExit(fn) {
			v.checkExitAllowed(call.Pos(), v.calleeName(callee))
		}
		if _, _, multi := multiArgCall(v.info, call); multi {
			if fn.prints != nil || fn.decoded != nil || fn.calls.len() > 0 || fn.formatted != nil || fn.encoded != nil {
				v.unsupported(call.Pos(), rCallMultiArgs, fmt.Sprintf("a call with several results as the arguments of %s is not supported yet; bind the results to variables first", v.calleeName(callee)))
			}
		}
		if writer, write := v.printedInto(call, fn); writer != nil {
			// A buffer or a Writer formatted into: the Sprint function and
			// the writer's own Write; see prints.go.
			results = v.callPrinted(call, fn, writer, write, st, guard, func() { u.reach(operands) })
			break
		}
		if fn.decoded != nil {
			// json.Unmarshal: a contract made for the call; see
			// jsondecode.go.
			results = v.callDecode(call, fn, st, guard, func() { u.reach(operands) }, nil)
			break
		}
		if fn.calls.len() > 0 {
			// What the call runs may read and write anything the caller may.
			results = v.callHanding(call, fn, st, guard, operands)
			break
		}
		if fn.closure != nil && v.census != nil && (fn.closure.refused != "" || capturesBoxed(fn.closure, v.boxed) != nil) {
			// A census goes on past the refusal of a closure: its calls
			// are taken with the weakest contract, and its body is walked
			// as a literal no attempt entered.
			v.census.note(v.pkgVerifier, call.Pos(), withDetail(rAssumedClosure, fn.closure.variable.Name()), "")
			v.arguments(call, callee, st, guard)
			u.reach(operands)
			results = v.nothingKnown(callee, st)
			break
		}
		if fn.closure != nil {
			results = v.callClosure(call, callee, fn, st, guard, operands)
			break
		}
		args := v.arguments(call, callee, st, guard)
		u.reach(operands)
		formatted := v.checkFormattedAlloc(st, guard, call, fn, args, v.held)
		v.checkFormatRuns(call, v.formatRuns(call, fn), st, guard)
		encoded := v.checkEncodedAlloc(st, guard, call, fn, args, v.held, 0)
		made.pure = v.callMemoryFree(fn, callee.Type().(*types.Signature))
		results = v.invoke(call, fn, args, st, guard)
		// What Marshal returns is no longer than what it builds, which
		// the bound counts all of (json.go).
		if encoded != nil && len(results) > 0 && len(results[0]) == 4 {
			// A slice is its array, its offset, its length, and its
			// capacity.
			st.assume(logic.Implies(logic.And(guard...), logic.Le(results[0][2], encoded)))
		}
		// What Sprintf returns is what fmt wrote, which is no longer than
		// the bound when the bound counts all of it.
		if formatted != nil && returnsFormatted(callee) {
			st.assume(logic.Implies(logic.And(guard...), logic.Le(logic.Len(results[0][0]), formatted)))
		}
	}
	u.calls = append(u.calls, made)
	u.event()
	return results
}

// signatureMemoryFree reports whether no receiver, parameter, or result of
// a signature refers to memory. A contract over such a signature that
// names no package-level variable whose value refers to memory reads no
// memory and means the same whatever memory holds; see callMemoryFree.
func signatureMemoryFree(sig *types.Signature) bool {
	if sig.Recv() != nil && !memoryFree(sig.Recv().Type()) {
		return false
	}
	for _, tuple := range []*types.Tuple{sig.Params(), sig.Results()} {
		for variable := range tuple.Variables() {
			if !memoryFree(variable.Type()) {
				return false
			}
		}
	}
	return true
}

// noEntryCan says, for a function of the standard library that verified
// code calls in a form of its own or not at all, why no trusted contract
// for it can be true. The message for a function without a contract would
// otherwise advise writing one.
var noEntryCan = map[string]string{
	"errors.As": "it stores what it finds through the pointer it is handed and runs the As and Unwrap methods of the errors it searches, " +
		"so no trusted contract for it can be true; compare with an error variable, or use errors.Is",
	"errors.AsType": "it runs the As and Unwrap methods of the errors it searches, so no trusted contract for it can be true; " +
		"compare with an error variable, or use errors.Is",
	// Each reads until its reader ends, which a reader that never ends
	// or never makes progress breaks, and an entry claims that its
	// function returns (D2 of F35; ReadFile and ReadString for the same
	// reason).
	"io.Copy": copyRemedy("it reads from src until src returns io.EOF, so it does not return from a reader that never ends, and it calls the ReadFrom of dst " +
		"or the WriteTo of src, which no entry covers, since they too read or write until the end"),
	"io.CopyBuffer": copyRemedy("it reads from src until src returns io.EOF, so it does not return from a reader that never ends, and it calls the ReadFrom of dst " +
		"or the WriteTo of src, which no entry covers, since they too read or write until the end"),
	"io.CopyN": copyRemedy("it loops for ever over a reader that returns no bytes and no error, which the documentation of io.Reader allows, and it calls the ReadFrom of dst, " +
		"which no entry covers"),
	"(*bufio.Writer).ReadFrom": copyRemedy("it reads from r until r returns io.EOF, so it does not return from a reader that never ends"),
	"(*bufio.Reader).WriteTo":  copyRemedy("it reads from the reader it keeps until that returns io.EOF, so it does not return from a reader that never ends"),
}

// copyRemedy completes the message of noEntryCan for a function that
// reads until its reader ends.
func copyRemedy(why string) string {
	return why + "; an entry claims that its function returns, so none ships; under the declaration that inputs end, read a reader it covers " +
		"with io.ReadAll and write what that returns, or copy with a loop that calls Read until it returns an error and writes what each Read returned, " +
		"under // @Variant unread(r); without the declaration, copy with such a loop that calls Read at most a number of times you choose; " +
		"the guide shows the first two under Copying from a reader that ends and the last under Copying from a reader to a writer"
}

// contractFor returns the contract a call is checked against, after making
// sure that the callee is one vego can call and that its contract is usable.
//
// A contract that cannot be read in full is reported at the call, and the
// call relies only on what can be; see viewOf. When nothing can be relied
// on, the path ends at the call, under guard.
func (v *fnVerifier) contractFor(call *ast.CallExpr, callee *types.Func, st *state, guard []*logic.Term) (*funcInfo, bool) {
	sig := callee.Type().(*types.Signature)
	switch {
	case sig.Recv() != nil && sig.RecvTypeParams() != nil:
		v.unsupported(call.Pos(), rGenericMethod, "calls of methods of generic types are not supported yet")
	case sig.TypeParams() != nil:
		v.unsupported(call.Pos(), rGenericCalled, "calls to generic functions are not supported yet")
	case sig.Recv() != nil && isRealInterface(sig.Recv().Type()):
		v.unsupported(call.Pos(), rIfaceForm, "calls through an interface are not supported yet")
	}
	if made := v.pkgVerifier.instanceOf[callee]; made != nil {
		v.checkGenericCallee(call, callee, made)
	}
	if why := v.pkgVerifier.sortSliceRefusal(call, callee); why != "" {
		v.unsupported(call.Pos(), rSortSlice, why)
	}
	// Nothing may be called on trust that is not written down: the callee
	// is either verified against its annotations or has a trusted contract.
	fn := v.contractOf(callee)
	v.noteAssumed(call.Pos(), fn, rAssumedModule, callee.FullName())
	if fn != nil && fn.inputsOnly && v.census != nil {
		v.census.note(v.pkgVerifier, call.Pos(), withDetail(rDeclaredInputs, callee.FullName()), "")
	}
	if fn == nil && sig.Recv() != nil && growingMethods[callee.Name()] && growsUnbounded(sig.Recv().Type()) != "" {
		// A contract a user might add would be false; say what to write
		// instead.
		v.unsupported(call.Pos(), withDetail(rEntryImpossible, callee.FullName()), fmt.Sprintf("it calls %s, which has no shipped entry: it reads through the io.Reader it is handed, which it "+
			"type-asserts, and grows the buffer by what that reader returns; read with Read in a loop and write what it returns with Write",
			v.calleeName(callee)))
	}
	if why := noEntryCan[callee.FullName()]; fn == nil && why != "" {
		// A contract a user might add could not be true; say why, and
		// what to write instead.
		v.unsupported(call.Pos(), withDetail(rEntryImpossible, callee.FullName()), fmt.Sprintf("it calls %s, which is not supported yet: %s", v.calleeName(callee), why))
	}
	if fn == nil {
		v.unsupported(call.Pos(), v.callClass(callee), fmt.Sprintf(
			"it calls %s, which has no contract; annotate %s with // @ annotations so that it is verified, "+
				"%s", callee.Name(), callee.Name(), v.addEntryAdvice(callee.FullName())))
	}
	view := v.viewOf(fn)
	v.reportUnusable(call.Pos(), view, v.calleeName(callee))
	if view.cut {
		v.cut(st, guard)
		return view.fn, true
	}
	fn = view.fn
	if fn.trust != nil {
		v.noteUse(fn, call.Pos())
		if _, _, multi := multiArgCall(v.info, call); multi && (fn.prints != nil || fn.decoded != nil || fn.calls.len() > 0 || fn.formatted != nil || fn.encoded != nil) {
			v.unsupported(call.Pos(), rCallMultiArgs, fmt.Sprintf("a call with several results as the arguments of %s is not supported yet; bind the results to variables first", v.calleeName(callee)))
		}
		v.checkHandedOver(call, fn)
		v.checkNotHandable(call, fn)
		// What a parameter under formats is given is checked by the rule
		// for formatting: a value passed as any, or each argument of a
		// pack, on its own; formattedArgs refuses a slice passed with ...,
		// since what its elements hold is not known.
		if fn.formatted != nil {
			format, args := v.formattedCallArgs(call, fn)
			ovs := callOperandVerbs(v.info, format, len(args), false, fnFormatsShipped(fn))
			for i, arg := range args {
				v.checkFormattable(arg, fn.obj.Name(), false, ovs[i])
			}
		}
		// What a parameter under encodes is given is checked by the walk
		// of encoding/json; see json.go.
		v.checkEncodable(call, fn)
		v.checkDecodable(call, fn)
	}
	return fn, false
}

// nothingKnown returns values of the results of a call after which the
// path has ended: values of their types of which nothing else is known.
func (v *fnVerifier) nothingKnown(callee *types.Func, st *state) []value {
	sig := callee.Type().(*types.Signature)
	results := make([]value, sig.Results().Len())
	for i := range results {
		if _, ok := layoutOf(sig.Results().At(i).Type()); ok {
			results[i] = v.unknown("cut", sig.Results().At(i).Type(), st)
		}
	}
	return results
}

// calleeName names a function in a message: by its name in this package,
// and in full in another.
func (v *fnVerifier) calleeName(callee *types.Func) string {
	if callee.Pkg() == v.pass.Pkg {
		return callee.Name()
	}
	return callee.FullName()
}

// checkNotHandable refuses a function literal, a function, or a method
// value written as the argument of a trusted function's parameter that its
// entry lists under runs and gives no contract under calls, and whose type
// has no contract. Made into a value of that type it would need a contract
// the type does not have; the entry is where to give one.
func (v *fnVerifier) checkNotHandable(call *ast.CallExpr, fn *funcInfo) {
	sig := fn.obj.Type().(*types.Signature)
	if _, _, multi := multiArgCall(v.info, call); multi {
		fixed := sig.Params().Len()
		if sig.Variadic() {
			fixed--
		}
		for i := range fixed {
			param := sig.Params().At(i)
			if (fn.runs.get(param) || fn.keeps.get(param) != nil) && fn.calls.get(param) == nil && isFunc(param.Type()) && v.valueContract(param.Type()) == nil {
				v.unsupported(call.Pos(), rCallMultiArgs, fmt.Sprintf("a call with several results as the arguments of %s is not supported yet; bind the results to variables first", fn.obj.Name()))
			}
		}
		return
	}
	for _, passed := range v.bindCall(call, sig) {
		param, arg := passed.param, passed.expr
		// A parameter whose type has a contract takes a value made of the
		// type, which is checked where it is made. A variadic parameter is
		// a slice, which is no function.
		if passed.packed || (!fn.runs.get(param) && fn.keeps.get(param) == nil) || fn.calls.get(param) != nil || !isFunc(param.Type()) || v.valueContract(param.Type()) != nil {
			continue
		}
		what := types.ExprString(arg)
		switch inner := ast.Unparen(arg).(type) {
		case *ast.FuncLit:
			what = "the function literal"
		default:
			if named, method := v.valueForm(inner); named == nil && method == nil {
				continue
			}
		}
		if !fn.runs.get(param) {
			// What a function keeps runs after the call, which a contract
			// under calls cannot describe.
			v.unsupported(arg.Pos(), rHandEntry, fmt.Sprintf("%s is handed to %s as %s, which its trusted contract lists under keeps, and whose type %s has no contract; "+
				"declare a named function type with a contract and pass a value of it", what, fn.obj.Name(), param.Name(), param.Type()))
		}
		v.unsupported(arg.Pos(), rHandEntry, fmt.Sprintf("%s is handed to %s as %s, which its trusted contract lists under runs with no contract under calls; "+
			"give %s a contract under calls in the entry for %s", what, fn.obj.Name(), param.Name(), param.Name(), fn.trust.key))
	}
}

// checkHandedOver looks at what a call gives to a trusted function. Such a
// function is believed to write nothing but what its contract lists, and
// its author can vouch for that only as far as its own code goes. An error,
// or anything else that carries code chosen elsewhere, would let it run
// methods nobody has seen, which could write memory the caller reasons
// about. So such a value is passed only to a parameter that the contract
// lists under runs, which says in the open that the contract is claimed to
// hold whatever code arrives there. An error whose origin is known needs no
// such claim, as for formatting: its methods are those of the standard
// library.
func (v *fnVerifier) checkHandedOver(call *ast.CallExpr, fn *funcInfo) {
	sig := fn.obj.Type().(*types.Signature)
	type passed struct {
		param *types.Var
		arg   ast.Expr
		// t is the type the argument is passed as: the parameter's, or the
		// element type of the new slice of a pack.
		t types.Type
		// resultIdx is >= 0 when arg is a multi-value call whose i-th result
		// supplies param, and -1 otherwise.
		resultIdx int
	}
	var handed []passed
	if sig.Recv() != nil {
		// A method expression, T.Method(x), takes its receiver as an
		// argument; only a call on a value is supported.
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if selection := v.info.Selections[selector]; !ok || selection == nil || selection.Kind() != types.MethodVal {
			v.unsupported(call.Pos(), rCallForm, "this method call is not supported")
		}
		handed = append(handed, passed{sig.Recv(), selector.X, sig.Recv().Type(), -1})
	}
	if inner, tuple, multi := multiArgCall(v.info, call); multi {
		params := paramsOf(sig)
		fixed := len(params)
		if sig.Variadic() {
			fixed--
		}
		for i := range tuple.Len() {
			if i < fixed {
				handed = append(handed, passed{params[i], inner, params[i].Type(), i})
			} else if sig.Variadic() {
				handed = append(handed, passed{params[fixed], inner, elemType(params[fixed].Type()), i})
			}
		}
	} else {
		for _, bound := range v.bindCall(call, sig) {
			if !bound.packed {
				handed = append(handed, passed{bound.param, bound.expr, bound.param.Type(), -1})
				continue
			}
			// Each argument of a pack is an element of a new slice that
			// holds nothing else.
			for _, arg := range bound.pack {
				handed = append(handed, passed{bound.param, arg, elemType(bound.param.Type()), -1})
			}
		}
	}
	for _, h := range handed {
		param, arg, t := h.param, h.arg, h.t
		// What runs claims for a value whose type has a contract holds
		// only for values that meet it, so the proof rests on the entries
		// that give the types it can hold contracts.
		if fn.runs.get(param) || fn.keeps.get(param) != nil {
			v.noteEntriesIn(param.Type(), arg.Pos())
		}
		// What a parameter under formats is given is checked by the rule
		// for formatting; see checkFormatted.
		if fn.runs.get(param) || fn.keeps.get(param) != nil || (param == fn.formatted && param != nil) || (param == fn.encoded && param != nil) || (param == fn.decoded && param != nil) || !holdsCode(t, map[types.Type]bool{}) {
			continue
		}
		// Known origin of either kind makes every method harmless.
		if isError(t) && v.knownError(v.bodyOrigins(), arg, h.resultIdx) {
			continue
		}
		what := "an error whose origin is not known" + v.originWhy(arg)
		if !isError(t) {
			what = fmt.Sprintf("a value of type %s, which is or holds %s", t, heldCode(t, map[types.Type]bool{}))
		}
		v.unsupported(arg.Pos(), rHandUnknownCode, fmt.Sprintf("%s is passed to %s, which is trusted, and is %s; "+
			"%s could run code through it that nobody has seen. If its contract holds whatever that code does, "+
			"list %s under runs in the contract if %s runs it only while the call lasts, or under keeps, with where it keeps it, "+
			"if it keeps it in a result or a parameter for later calls", types.ExprString(arg), fn.obj.Name(), what, fn.obj.Name(), param.Name(), fn.obj.Name()))
	}
}

// heldAs returns, for the three types of the standard library whose fields
// say less of what they can hold than their package does, the type that
// says it, and replaced = true; every rule that asks whether a value can
// hold code walks that type instead. Its field of type unsafe.Pointer
// would otherwise count as anything at all.
//
//   - sync/atomic.Pointer[T] holds a *T: its one field v is unexported, and
//     package sync/atomic only loads, stores, swaps, and compares it as a
//     *T, so anything else in it needs unsafe, which code that is not
//     verified is assumed not to use to give memory another type.
//   - runtime.Pinner holds the pointers it pins, which nothing reads as
//     values or calls, so it holds nothing: held is nil.
//   - strings.Replacer holds nothing of a caller (F6 of the review of the
//     design of F43): its field r, an interface whose methods have exported
//     names, is set only by buildOnce from build, which returns the
//     replacers of package strings, holding strings and tables, in Go
//     1.26.6 and 1.27.3 alike; its once and oldnew hold no code: held is
//     nil.
//
// The types are matched by the path of their package and their name, not
// by their shape. sync/atomic.Value and the other types of sync/atomic are
// walked as they are declared.
func heldAs(t types.Type) (held types.Type, replaced bool) {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return nil, false
	}
	switch path, name := named.Obj().Pkg().Path(), named.Obj().Name(); {
	case path == "sync/atomic" && name == "Pointer" && named.TypeArgs().Len() == 1:
		return types.NewPointer(named.TypeArgs().At(0)), true
	case path == "sync/atomic" && name == "Pointer" && named.TypeParams().Len() == 1:
		return types.NewPointer(named.TypeParams().At(0)), true
	case path == "runtime" && name == "Pinner", path == "strings" && name == "Replacer":
		return nil, true
	}
	return nil, false
}

// heldCode names what a value of a type that holdsCode accepts can hold
// that carries code, the first that holdsCode finds.
func heldCode(t types.Type, seen map[types.Type]bool) string {
	if t == nil || seen[t] {
		return ""
	}
	seen[t] = true
	if held, replaced := heldAs(t); replaced {
		return heldCode(held, seen)
	}
	switch u := t.Underlying().(type) {
	case *types.Interface:
		if isError(t) {
			return "an error"
		}
		return "an interface value"
	case *types.Signature:
		return "a function value"
	case *types.Chan:
		return "a channel"
	case *types.Basic:
		if u.Kind() == types.UnsafePointer {
			return "an unsafe.Pointer"
		}
	case *types.Pointer:
		return heldCode(u.Elem(), seen)
	case *types.Slice:
		return heldCode(u.Elem(), seen)
	case *types.Array:
		if u.Len() == 0 {
			return ""
		}
		return heldCode(u.Elem(), seen)
	case *types.Map:
		if what := heldCode(u.Key(), seen); what != "" {
			return what
		}
		return heldCode(u.Elem(), seen)
	case *types.Struct:
		for field := range u.Fields() {
			if what := heldCode(field.Type(), seen); what != "" {
				return what
			}
		}
	case *types.Tuple:
		for variable := range u.Variables() {
			if what := heldCode(variable.Type(), seen); what != "" {
				return what
			}
		}
	}
	return ""
}

// holdsCode reports whether a value of a type can hold, however deep, a
// value whose methods or body are chosen where the value is made: an
// interface, a function, a channel through which one may arrive, or an
// unsafe.Pointer, which may point to any of these.
func holdsCode(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	if held, replaced := heldAs(t); replaced {
		return holdsCode(held, seen)
	}
	switch u := t.Underlying().(type) {
	case *types.Interface, *types.Signature, *types.Chan:
		return true
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	case *types.Pointer:
		return holdsCode(u.Elem(), seen)
	case *types.Slice:
		return holdsCode(u.Elem(), seen)
	case *types.Array:
		if u.Len() == 0 {
			return false
		}
		return holdsCode(u.Elem(), seen)
	case *types.Map:
		return holdsCode(u.Key(), seen) || holdsCode(u.Elem(), seen)
	case *types.Struct:
		for field := range u.Fields() {
			if holdsCode(field.Type(), seen) {
				return true
			}
		}
	case *types.Tuple:
		for variable := range u.Variables() {
			if holdsCode(variable.Type(), seen) {
				return true
			}
		}
	}
	return false
}

// arguments evaluates the receiver and the arguments of a call, in the
// state in which the call is written.
func (v *fnVerifier) arguments(call *ast.CallExpr, callee *types.Func, st *state, guard []*logic.Term) map[*types.Var]value {
	sig := callee.Type().(*types.Signature)
	args := map[*types.Var]value{}
	if sig.Recv() != nil {
		args[sig.Recv()] = v.receiver(call, sig.Recv(), st, guard)
	}
	params := paramsOf(sig)
	if vals, ok := v.evalMultiArgs(call, params, sig.Variadic(), st, guard); ok {
		for i, param := range params {
			args[param] = vals[i]
		}
		return args
	}
	for _, passed := range v.bindCall(call, sig) {
		args[passed.param] = v.evalPassed(passed, st, guard)
	}
	return args
}

// invoke applies the contract of a callee to arguments that have been
// evaluated: at the call itself, or earlier for a deferred call, which runs
// when the function returns with the arguments it was given at the defer
// statement.
//
// What it reads of memory is what the contract says, which is not a read Go
// makes; the receiver and the arguments have been read already.
func (v *fnVerifier) invoke(call *ast.CallExpr, fn *funcInfo, args map[*types.Var]value, st *state, guard []*logic.Term) []value {
	var results []value
	v.quietly(func() { results = v.apply(call, fn, args, st, guard) })
	return results
}

// apply does the work of invoke.
func (v *fnVerifier) apply(call *ast.CallExpr, fn *funcInfo, args map[*types.Var]value, st *state, guard []*logic.Term) []value {
	callee := fn.obj
	sig := callee.Type().(*types.Signature)
	passed := map[*types.Var]string{}
	passedExpr := map[*types.Var]ast.Expr{}
	if sig.Recv() != nil {
		passed[sig.Recv()] = types.ExprString(ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
		passedExpr[sig.Recv()] = ast.Unparen(call.Fun).(*ast.SelectorExpr).X
	}
	if fn.receiver != nil {
		passed[fn.receiver] = types.ExprString(ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
	}
	// A call made up to check a function used as a value has no
	// arguments of its own, and its parameters are named as they are.
	var bound []passedArg
	if inner, _, multi := multiArgCall(v.info, call); multi {
		for i, param := range paramsOf(sig) {
			passed[param] = fmt.Sprintf("result %d of %s", i+1, types.ExprString(inner))
		}
	} else {
		bound, _ = bindArgs(v.info, call, paramsOf(sig), sig.Variadic())
		for _, b := range bound {
			passed[b.param] = b.text()
			if !b.packed {
				passedExpr[b.param] = b.expr
			}
		}
	}
	// A recursive closure is handed each variable it captures as it is.
	if rc := fn.closure; rc != nil {
		for variable, id := range rc.args {
			passed[variable], passedExpr[variable] = variable.Name(), id
		}
	}
	// A call through a function value or an interface value is named as
	// it is written.
	name := callee.Name()
	if fn.valueOf != nil || fn.methodOf != nil {
		name = types.ExprString(call.Fun)
	}
	// An entry that holds only in an initialiser is refused anywhere else.
	if fn.trust != nil && fn.trust.initialiserOnly && !v.inInitialiser {
		v.unsupported(call.Pos(), rCallInitOnly, initialiserOnlyWhy(callee))
	}
	for _, pair := range overlapping(fn) {
		v.check(st, guard, v.separate(args[pair[0]], args[pair[1]], pair[0].Type()), call.Pos(),
			"the slices passed to %s as %s and %s may overlap", name, describe(pair[0]), describe(pair[1]))
	}
	for _, pair := range v.sharing(fn) {
		if args[pair[0]] != nil && args[pair[1]] != nil {
			reported := v.reports
			why := "they may be one value, hold one value, or hold a value and one that wraps it"
			what := "the interface values"
			if !isIface(pair[0].Type()) || !isIface(pair[1].Type()) {
				why, what = "the interface value may hold the pointer", "the interface value and the pointer"
			}
			v.check(st, guard, v.apartHomes(args[pair[0]], pair[0].Type(), args[pair[1]], pair[1].Type()), call.Pos(),
				"%s passed to %s as %s and %s may share their states: %s, and %s may rely on them not doing so", what, name, describe(pair[0]), describe(pair[1]), why, name)
			premises, claims := v.statesOutside(st.mem.region(footprintRegion, footprintSort), args[pair[0]], args[pair[1]], pair[0].Type(), pair[1].Type())
			// One report for a pair: values that may be one value may also
			// change each other's states.
			if len(claims) > 0 && v.reports == reported {
				for _, fact := range premises {
					st.assume(fact)
				}
				v.check(st, guard, logic.And(claims...), call.Pos(),
					"the interface values passed to %s as %s and %s may change each other's states: one may wrap the other, and %s may rely on "+
						"the methods of each not changing the states of the other", name, describe(pair[0]), describe(pair[1]), name)
			}
		}
	}
	// The contract speaks about memory as it is now, before the call.
	before, existed := maps.Clone(st.mem), st.brk
	// Every constant made from here on stands for something the call
	// produced: a result, or memory it may have written.
	mark, known := len(v.made), len(st.hyps)
	for _, param := range fn.params {
		if args[param] != nil {
			v.checkInvariants(st, guard, before, args[param], param.Type(), call.Pos(), "what is passed to "+name+" as "+describe(param))
		}
	}
	pre := &specEnv{v: v, sink: st, fn: fn, args: args, now: before}
	// A logger in a variable is ready outside its own calls (loggers.go).
	inertLogger := v.loggerCall(call, fn, pre, st)
	// A call that may lead back to the function under verification through
	// calls that name their callee, the cycles whose Variant checkRecursion
	// asks.
	self := v.callGraph().byObj[v.fn.obj]
	recursive := len(fn.requires) > 0 && self != nil && v.fn.decl != nil && v.fn.spelled == nil && v.fn.measure != nil &&
		v.cycleFor(self, call, fn, true) != nil
	// Under a declared memory the clauses an entry declares for it come
	// first; when one is not proved, it is reported alone (F22 of the
	// review of step 2c).
	declaredHeld := true
	v.uncaptured(func() { declaredHeld = v.checkDeclaredClauses(fn, name, pre, st, guard, call.Pos()) })
	v.checkWrittenFiles(fn, name, args, st, guard, call.Pos())
	v.checkEndsPairs(fn, name, args, st, guard, call.Pos())
	for _, c := range fn.requires {
		// A bound of what a buffer can grow to, or of what a trusted
		// function allocates: the message says what bound on each length
		// is enough.
		if fn.trust != nil && (sig.Recv() != nil && ownerLength(sig.Recv().Type()) != nil || strings.Contains(c.text, "MaxAlloc")) {
			// A bound of what a buffer can grow to: the message says
			// what bound on each length is enough.
			for _, node := range c.node.Conjuncts() {
				text := strings.Join(strings.Fields(c.text[node.Start:node.End]), " ")
				if !declaredHeld && (strings.Contains(text, "MaxAlloc") || strings.Contains(text, "MaxInt")) {
					st.assume(logic.Implies(logic.And(guard...), v.formula(c, node, pre)))
					continue
				}
				if !strings.Contains(text, "MaxAlloc") {
					v.check(st, guard, v.formula(c, node, pre), call.Pos(), "precondition of %s may not hold: %s%s", name, text, v.growthHint(c, node, pre, passed))
					continue
				}
				check := func() {
					saved := v.alsoDeclared
					v.alsoDeclared = func(decl *sizesDecl) *logic.Term { return v.declaredClauses(fn, pre, decl) }
					v.checkSized(st, guard, v.formula(c, node, pre), call.Pos(), "precondition of %s may not hold: %s%s", name, text, v.growthHint(c, node, pre, passed))
					v.alsoDeclared = saved
				}
				// What an initialiser reserves by a number, at a call of
				// an entry of class N, is reported where it stands (F12 of
				// the review of F38); what it builds from what exists is
				// as before.
				if len(fn.trust.declared) > 0 {
					v.uncaptured(check)
				} else {
					check()
				}
			}
			continue
		}
		// A conjunct of a verified function's precondition that names
		// MaxAlloc is a size goal; the rest of the clause is checked as
		// any other.
		if fn.trust == nil && !v.inInitialiser && strings.Contains(c.text, "MaxAlloc") {
			sized := func(node *logic.Node) bool { return strings.Contains(c.text[node.Start:node.End], "MaxAlloc") }
			for _, node := range c.node.Conjuncts() {
				if !sized(node) {
					continue
				}
				text := strings.Join(strings.Fields(c.text[node.Start:node.End]), " ")
				check := func() { v.checkSized(st, guard, v.formula(c, node, pre), call.Pos(), "precondition of %s may not hold: %s", name, text) }
				// At a call that recurses, as for every conjunct (F18 of
				// the review of step 2a).
				if recursive {
					v.withoutMemory(check)
				} else {
					check()
				}
			}
			saved := v.skipConjunct
			v.skipConjunct = func(node *logic.Node) bool { return sized(node) || saved != nil && saved(node) }
			v.stateNote = v.stateHint(c, fn, args, st)
			if recursive {
				v.withoutMemory(func() { v.checkClause(c, pre, st, guard, call.Pos(), "precondition of "+name+" may not hold") })
			} else {
				v.checkClause(c, pre, st, guard, call.Pos(), "precondition of "+name+" may not hold")
			}
			v.stateNote = nil
			v.skipConjunct = saved
			continue
		}
		// A verified function called from an initialiser outside its
		// Requires may write what its frame proof excluded, as a group's
		// variables: reported where it stands, whatever reads the variable
		// (F1 of the design review of F32). So may what a value or an
		// interface value runs, which may be a verified function of the
		// package checked against the contract of its type (F22).
		if v.inInitialiser && (fn.trust == nil || fn.valueOf != nil || fn.methodOf != nil) {
			saved, before := v.capturing, v.reports
			v.capturing = nil
			v.checkClause(c, pre, st, guard, call.Pos(), "precondition of "+name+" may not hold in an initialiser, where a verified function relies on it for what it writes")
			v.capturing = saved
			// Such a run shows nothing of the variable either.
			v.initFailed = v.initFailed || v.reports != before
			continue
		}
		v.stateNote = v.stateHint(c, fn, args, st)
		if recursive {
			// The precondition of a call that recurses carries what it
			// says to the function's entry, where its Variant is asked, as
			// an invariant carries it to a loop's head (F1 of F38).
			v.withoutMemory(func() { v.checkClause(c, pre, st, guard, call.Pos(), "precondition of "+name+" may not hold") })
		} else {
			v.checkClause(c, pre, st, guard, call.Pos(), "precondition of "+name+" may not hold")
		}
		v.stateNote = nil
	}
	if v.inInitialiser {
		if v.initChecked == nil {
			v.initChecked = map[*ast.CallExpr]bool{}
		}
		v.initChecked[call] = true
		// F17: once an initialiser reads a variable whose own initialiser did
		// not verify, passing a code-holding argument to a verified function
		// (or contracted value/method) that may call through values or modify
		// state cannot be relied on even when the callee has no Requires.
		if v.initSawUnreliable && (fn.trust == nil || fn.valueOf != nil || fn.methodOf != nil) && v.calleeMayUseCode(fn.obj, fn) {
			saved := v.capturing
			v.capturing = nil
			v.report(call.Pos(), rObligation, "%s is called in an initialiser after reading a variable whose initialiser does not verify, "+
				"and takes a code-holding argument whose contract cannot be relied on", name)
			v.capturing = saved
			v.initFailed = true
		}
	}
	v.checkRecursion(fn, pre, st, guard, call)
	written := v.targets(fn, args, st, before)
	// What the callee never assigns it leaves as it was (S1).
	written = v.keepUnassigned(fn, written)
	_, reached := v.reachedTargets(call, fn, st, before)
	written = append(written, reached...)
	written = v.dropInert(fn, args, written)
	// A call of one of the methods that print on an inert logger in a
	// variable changes nothing a caller can see (loggers.go).
	if inertLogger {
		recv := fn.params[0]
		written = slices.DeleteFunc(slices.Clone(written), func(t target) bool { return t.param == recv || t.part && t.ownerParam == recv })
	}
	v.checkTrustedWrites(call, fn, written)
	// What an owner owns grows only by memory the call creates: the owns
	// section claims it of the shipped contracts, and it holds of a
	// verified function, whose own calls are such. Nothing says it of any
	// other function, so a call of one that may write an owner is not
	// followed.
	if verified := fn.trust == nil && fn.valueOf == nil && fn.methodOf == nil; !verified && (fn.trust == nil || fn.trust.file == nil || !fn.trust.file.shipped) {
		for _, t := range written {
			if t.owner != nil {
				what := t.text
				if t.param != nil {
					what = passed[t.param]
				}
				v.unsupported(call.Pos(), rOwnsUntrusted, fmt.Sprintf("%s may modify %s, a %s, which owns memory, and only a contract that comes with vego or a verified function "+
					"says how what such a value owns may change", name, what, types.TypeString(t.ownerType, types.RelativeTo(v.pass.Pkg))))
			}
		}
		// Nor what such a value that it returns owns (owns.go).
		for result := range sig.Results().Variables() {
			if owner := reachesSourceOwner(result.Type(), map[types.Type]bool{}); owner != nil {
				v.unsupported(call.Pos(), rOwnsUntrusted, fmt.Sprintf("%s returns a %s, which holds a %s, which owns memory, and only a contract that comes with vego or a verified function "+
					"says what such a value owns; verify %s", name, types.TypeString(result.Type(), types.RelativeTo(v.pass.Pkg)),
					types.TypeString(owner, types.RelativeTo(v.pass.Pkg)), name))
			}
		}
	}
	v.checkReachedApart(st, guard, call, fn, args, written, passed, passedExpr, name)
	if fn.trust == nil && fn.valueOf == nil && fn.methodOf == nil {
		v.checkOwnArguments(call, name)
	}
	// When the struct of an owner may not be written, what it owns is not
	// reported again.
	ownerRefused := map[int]bool{}
	footprintRefused := map[int]bool{}
	for _, t := range written {
		if t.part && ownerRefused[t.mod] {
			continue
		}
		// A value whose footprint may not be written is reported once,
		// not again for its states, which the same entry lists.
		if t.besideFootprint && footprintRefused[t.mod] {
			continue
		}
		reportsBefore := v.reports
		// A target is named by the argument passed for its parameter, and
		// a part of an owner by the owner's.
		param := t.param
		if t.part && t.mod >= 0 {
			param = fn.paramNames[fn.modifies[t.mod].name]
		}
		base := "what it calls " + t.text
		if param != nil {
			base = passed[param]
		}
		// A package-level variable has the same name in the caller.
		if t.reached || v.variableOfTarget(t) != nil {
			base = t.text
		}
		if t.part {
			base = "what " + base + " owns"
		}
		what := base
		if t.row {
			what = "the states of " + base
		}
		// What a method writes behind the receiver of a value it is made
		// into is something no clause of that contract can list.
		remedy := ""
		if v.heldReceiver != nil && t.mod >= 0 && fn.paramNames[fn.modifies[t.mod].name] == v.heldReceiver {
			remedy = v.heldRemedy
		}
		unlisted := ""
		if t.param != nil && passedExpr[t.param] != nil {
			unlisted = v.notListable(passedExpr[t.param], call.Pos())
		}
		if t.reached {
			unlisted = "code of this package that the call may run writes it; list it in a // @Modifies clause"
		}
		// What an owner owns is covered by a clause that lists the owner,
		// or a struct that holds it, and not by a slice that holds it
		// (F6 of the review of step 1).
		if owner := passedExpr[param]; t.part && remedy == "" && owner != nil && v.notListable(owner, call.Pos()) == "" {
			shown := strings.TrimPrefix(types.ExprString(ast.Unparen(owner)), "&")
			remedy = "list " + shown + " in a // @Modifies clause, which covers what it owns"
			// A local cannot be listed: what it owns must be new.
			if variable := v.localVar(owner); variable != nil && !slices.Contains(v.fn.params, variable) {
				remedy = "what " + shown + " owns is not known to be new; make the owner here, or have the contract of the call that returns it say fresh(result)"
			}
			if _, element := ast.Unparen(owner).(*ast.IndexExpr); element {
				remedy += "; a slice listed whole covers its elements, not what they own"
			}
		}
		if t.fp {
			// A value made over a writer writes what the writer writes,
			// which is what to list (F35 of the review of step 4).
			if t.ref.Op == logic.OpSelect && t.ref.Args[1].Op == logic.OpConst && remedy == "" {
				if conv, ok := v.convertedAt[t.ref.Args[1].Name]; ok {
					// A value converted here writes what it holds.
					remedy = fmt.Sprintf("it is %s, converted at %s; %s", conv.memory, v.placeOf(conv.at), conv.remedy)
				} else if at := v.convertedInLoop(call); at.IsValid() {
					remedy = fmt.Sprintf("%s holds a value converted at %s in a loop, and at the head of the loop nothing is known of the footprint of a value "+
						"converted in an earlier iteration; convert it after the loop, or before it", types.ExprString(ast.Unparen(call.Fun).(*ast.SelectorExpr).X), v.placeOf(at))
				} else if from, ok := v.returnedBy[t.ref.Args[1].Name]; ok && len(from.freshIn) > 0 {
					remedy = fmt.Sprintf("it may lie in the footprint of %s, as the contract of %s at %s says; list %s in a // @Modifies clause",
						strings.Join(from.freshIn, " or "), from.call, v.placeOf(from.at), strings.Join(from.freshIn, " and "))
				} else if ok && from.spread != "" {
					remedy = fmt.Sprintf("it is a value that %s returned at %s, and its contract places its footprint in those of what %s holds, "+
						"which no // @Modifies clause can list yet; pass the values written out, one argument each, and list each of them",
						from.call, v.placeOf(from.at), from.spread)
				} else if ok {
					remedy = fmt.Sprintf("it is a value that %s returned at %s, and its contract does not say where its footprint lies, "+
						"as fresh(%s, w) says of a value that writes what w writes or memory it makes; "+
						"what a value made over a slice of writers or readers writes cannot be said yet",
						from.call, v.placeOf(from.at), spelledResult(from.fn, from.result))
				}
			}
			// A local declared from a conversion between interfaces holds
			// the converted value, whose footprint is what to list (F18 of
			// the review of step 5).
			if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && remedy == "" && t.param == fn.receiver {
				if variable := v.localVar(sel.X); variable != nil && !slices.Contains(v.fn.params, variable) && !v.findReassigned(v.bodyOrigin())[variable] {
					init := ast.Unparen(v.declaredFrom(variable))
					if conv, isCall := init.(*ast.CallExpr); isCall && len(conv.Args) == 1 && v.info.Types[conv.Fun].IsType() {
						init = ast.Unparen(conv.Args[0])
					}
					if init != nil && isIface(v.info.TypeOf(init)) && !types.Identical(v.info.TypeOf(init), variable.Type()) {
						remedy = fmt.Sprintf("%s holds %s, converted at %s; list %s in a // @Modifies clause",
							variable.Name(), types.ExprString(init), v.placeOf(init.Pos()), types.ExprString(init))
					}
				}
			}
			before := v.reports
			v.checkFootprintWrite(st, guard, t, call.Pos(), fmt.Sprintf("%s may modify the footprint of %s", name, base), remedy, unlisted)
			v.checkFootprintRanged(st, guard, t, call.Pos(), name)
			if v.reports > before {
				footprintRefused[t.mod] = true
			}
			continue
		}
		// The rows of ends and unread of a bufio.Reader or a Scanner change
		// only with its struct, the target before them, which the frame
		// check covers (inputs.go).
		if t.row && t.besideStruct && slices.ContainsFunc(t.cells, func(c cell) bool { return c.key == unreadRegion }) {
			continue
		}
		// A nil interface value holds nothing, so it has no states, and a
		// call that writes them writes nothing where it is nil.
		writes := guard
		if ref, read := isKeyRead(t.ref); t.row && read {
			writes = append(slices.Clip(guard), logic.Not(isNilRef(value{ref})))
		}
		// A variable of another package is part of the state of its
		// package, which the caller covers by naming a package (D1).
		if variable := v.variableOfTarget(t); variable != nil && variable.Pkg() != v.pass.Pkg && remedy == "" {
			what, unlisted = v.stateRemedy(variable, fn)
		}
		// So is what a fixed variable of another package refers to.
		if variable := v.fixedVariableAt(t.ref); variable != nil && variable.Pkg() != v.pass.Pkg && remedy == "" {
			_, remedy = v.stateRemedy(variable, fn)
			what = fmt.Sprintf("what %s refers to, part of the state of package %s", v.spelling(variable), variable.Pkg().Path())
		}
		v.checkWriteOr(st, writes, t.reach(v.pkgVerifier), call.Pos(), fmt.Sprintf("%s may modify %s", name, what), remedy, unlisted)
		if t.owner != nil && v.reports > reportsBefore {
			ownerRefused[t.mod] = true
		}
	}
	v.checkRangedCall(st, guard, written, call.Pos(), name)
	// What a call that runs what it is handed is like at its start, before
	// anything it writes is forgotten.
	var atCall *state
	if fn.calls.len() > 0 {
		atCall = st.clone()
	}
	// The invariants of the groups the call may assume hold before it, and
	// those of the groups it may change hold after it (V3).
	lockGroups := v.callLockGroups(call, fn)
	v.proveGroups(st, guard, v.groupsCovered(v.frame, v.callGroups(call, fn)), call.Pos(), "before the call to "+name+", which may assume it",
		func(g *varGroup) bool { return slices.Contains(lockGroups, g) })
	// A call that may change the states of a value itself, as one whose
	// contract lists an interface value with states, is not named: its
	// writes are not why the states count as another value's.
	if !slices.ContainsFunc(written, func(t target) bool { return t.row }) {
		// The call as written, with its receiver: bw.WriteString, not
		// WriteString.
		v.epochBy = fmt.Sprintf("%s at %s", types.ExprString(call.Fun), v.placeOf(call.Pos()))
	}
	for _, t := range written {
		v.havoc(st, t, guard)
	}
	v.epochBy = ""
	// A verified callee restores the invariants it may change, and a lock
	// clause where it is a function outside code can enter; a trusted one
	// restores nothing, as Lock leaves a mutex held, so what is known of
	// the group after it is what its contract and the frame say.
	if fn.trust == nil && !(v.inInitialiser && v.initSawUnreliable) {
		withLock := fn.valueOf != nil || fn.methodOf != nil || fn.obj == nil || fn.obj.Pkg() != v.pass.Pkg || v.lockBoundary(fn)
		for _, g := range v.groupsCovered(written, v.varGroups) {
			if g.refused == "" {
				v.assumeGroup(st, guard, st.mem, g, "the call to "+name+" at "+v.placeOf(call.Pos()), withLock)
			}
		}
	}
	var applied map[*types.Var]*logic.Term
	if fn.calls.len() > 0 {
		applied = v.runHanded(call, fn, args, written, atCall, st, mark)
	}
	if u := v.unit; len(written) > 0 && u != nil {
		u.wrote(st, "the call to "+name)
	}
	// Whatever the callee created may be part of a footprint afterwards,
	// of a value it wrote or of one it returned, whose home may be an old
	// one; what existed before keeps its place in every footprint.
	if (!v.growsNothing(fn) || v.literalsStoreOwned(call)) && !hasFootprintTarget(written) {
		var notRun *logic.Term
		if len(guard) > 0 {
			notRun = logic.Not(logic.And(guard...))
		}
		grown := v.grow(st, existed, notRun)
		// GR: a call that writes no footprint grows the row of a home
		// that existed only by a store into a cell of that row.
		if apart, ok := v.growsOnlyThroughTargets(fn, written); ok {
			grown.apart = apart
		}
		v.growing = append(v.growing, grown)
	}
	// The callee may have created objects, if it ran.
	st.brk = v.fresh("brk", logic.Ref)
	st.assume(logic.Le(existed, st.brk))
	// What an owner owns grows only by memory the call creates. It is
	// stated once the call's bound is known: what is new lies at or past
	// existed and below the bound after the call, which the type facts of
	// what is read here say; stated before it, a buffer that must move,
	// as a zero Builder must, could be nowhere.
	for _, t := range written {
		if t.owner != nil {
			st.assume(logic.Implies(logic.And(guard...), v.ownerGrowth(st, before, st.mem, t.owner, t.ownerType, existed)))
		}
	}
	// What a converted owner owns grows the same way across a call that
	// writes a footprint, which may run its methods: they are verified,
	// and so keep G, and no other code writes an owner of the project.
	if hasFootprintTarget(written) {
		for i, owner := range v.convertedOwners {
			st.assume(logic.Implies(logic.And(guard...), v.ownerGrowth(st, before, st.mem, owner, v.convertedOwnerTypes[i], existed)))
		}
		for i, bw := range v.convertedBufios {
			if readyTerm := v.bufioReadyTerm(st, st.mem, bw, v.convertedBufioTypes[i]); readyTerm != nil {
				st.assume(logic.Implies(logic.And(guard...), logic.Implies(logic.Ne(bw[0], logic.RefLit(0)), readyTerm)))
			}
		}
		for i, ptr := range v.convertedImmutables {
			if keep := v.immutableFieldsKept(st, before, st.mem, ptr, v.convertedImmutableTypes[i], map[types.Type]bool{}); keep != nil {
				st.assume(logic.Implies(logic.And(guard...), logic.Implies(logic.Ne(ptr[0], logic.RefLit(0)), keep)))
			}
		}
	}
	// A footprint the call grew holds only what exists after it.
	for _, grown := range v.growing {
		grown.after = st.brk
	}
	v.growing = nil
	if len(guard) > 0 {
		st.assume(logic.Implies(logic.Not(logic.And(guard...)), logic.Eq(st.brk, existed)))
	}
	results := make([]value, sig.Results().Len())
	for i := range results {
		if _, ok := layoutOf(sig.Results().At(i).Type()); ok {
			results[i] = v.unknown(name, sig.Results().At(i).Type(), st)
			// A write through what a trusted function returned that the
			// caller may not make is reported with the function's name.
			_, isPointer := pointee(sig.Results().At(i).Type())
			if sliceLike(sig.Results().At(i).Type()) || isPointer || isIface(sig.Results().At(i).Type()) || isMap(sig.Results().At(i).Type()) {
				for _, leaf := range results[i] {
					if leaf.Sort == logic.Ref && leaf.Op == logic.OpConst {
						from := returned{fn: fn, result: i, call: name, at: call.Pos()}
						// The receiver is an argument too, as for what
						// (*bytes.Buffer).Bytes places within b.
						withReceiver := bound
						if sig.Recv() != nil {
							withReceiver = append([]passedArg{{param: sig.Recv(), expr: v.receiverPath(ast.Unparen(call.Fun).(*ast.SelectorExpr))}}, bound...)
						} else if sel, isSel := ast.Unparen(call.Fun).(*ast.SelectorExpr); isSel && fn.receiver != nil {
							// The receiver an interface method names, as w of
							// what (net/http.ResponseWriter).Header places
							// within w.
							withReceiver = append([]passedArg{{param: fn.receiver, expr: sel.X}}, bound...)
						}
						from.param, from.within, from.unlessNew = withinArgument(fn, i, withReceiver)
						from.freshIn, from.spread = freshArguments(fn, i, bound)
						v.returnedBy[leaf.Name] = from
					}
				}
			}
		}
	}
	post := &specEnv{v: v, sink: st, fn: fn, args: args, results: results, now: before, post: st.mem, before: existed, applied: applied, packed: map[*types.Var]int{}}
	if fn.closure != nil {
		// What a recursive closure hands back for the variables it
		// assigns; where the call did not run, they are as they were.
		post.outs = map[*types.Var]value{}
		for _, variable := range fn.closure.outputs {
			if args[variable] == nil {
				continue
			}
			out := v.unknown(variable.Name(), variable.Type(), st)
			if len(guard) > 0 {
				same := make([]*logic.Term, len(out))
				for i := range out {
					same[i] = logic.Eq(out[i], args[variable][i])
				}
				st.assume(logic.Implies(logic.Not(logic.And(guard...)), logic.And(same...)))
			}
			post.outs[variable] = out
		}
		v.closureOuts = post.outs
	}
	if _, tuple, multi := multiArgCall(v.info, call); multi && sig.Variadic() {
		fixed := sig.Params().Len() - 1
		post.packed[sig.Params().At(fixed)] = tuple.Len() - fixed
	}
	for _, b := range bound {
		if b.packed {
			post.packed[b.param] = len(b.pack)
		}
	}
	// What the types guarantee of everything the call took and produced.
	// The state only holds such facts for the elements that were actually
	// read, and both the check of a trusted promise below and the proof
	// that this call succeeds may need the rest. The proof and the search
	// for the outcomes of the call take what the types say of the
	// arguments in memory before the call and of the results, and not
	// what they say of the arguments in the memory the call wrote: the
	// questions of a search that must find a model are where Z3 gives up
	// on quantified facts over written memory, and leaving facts out only
	// makes a path likelier to be reached and a call likelier to be a
	// source of failure, which is the side the always-fails check errs on.
	// The check of the promise, which must find every contradiction,
	// takes them all.
	given := slices.Clip(guard)
	for i, result := range results {
		if result != nil {
			given = append(given, v.deepFacts(st.mem, result, sig.Results().At(i).Type(), st.brk))
		}
	}
	involved := slices.Clip(given)
	for _, param := range fn.params {
		if args[param] != nil {
			typedBefore := v.deepFacts(before, args[param], param.Type(), st.brk)
			given = append(given, typedBefore)
			involved = append(involved, typedBefore, v.deepFacts(st.mem, args[param], param.Type(), st.brk))
		}
	}
	// Nobody has proved what a trusted contract promises. If the promise
	// contradicts what is known at this call, everything after the call
	// would be provable, so that is looked for and reported. A state that
	// was contradictory already, given what the types guarantee, belongs to
	// a path that is never taken, and the contract is not to blame for it.
	// Resolving the promise notes more of what the types guarantee, so that
	// is done before the state is looked at for the first time.
	// F17: once an initialiser reads a variable whose own initialiser did not
	// verify, do not assume postconditions or post-call invariants of calls,
	// leaving their results fresh and unconstrained so unreliable values can
	// never prove a downstream Requires.
	if !(v.inInitialiser && v.initSawUnreliable) {
		promised := make([]*logic.Term, len(fn.ensures))
		kept := make([][]validFound, len(fn.ensures))
		v.lazyRows = true
		for i, c := range fn.ensures {
			post.validFound = &kept[i]
			promised[i] = v.calleeFormula(c, post)
			post.validFound = nil
		}
		v.lazyRows = false
		// The question for a contradiction takes what the claims of this
		// promise stand for. Claims that earlier calls left stay lazy in it, so
		// a promise that contradicts an earlier call's fresh is not found here;
		// what those claims say is less than their promises, so nothing false
		// follows from them either.
		claimDefs := v.claimDefs
		v.claimDefs = nil
		// A contract that says its function never returns contradicts every
		// state after the call, which is what it claims (exits.go).
		dead := (fn.trust == nil && fn.valueOf == nil && fn.methodOf == nil) || neverReturns(fn) || v.quickly(st, involved, logic.False())
		for i, promise := range promised {
			st.assume(logic.Implies(logic.And(guard...), promise))
			// Where the promise says valid(x) with no condition around it,
			// a frame may start from it (frames.go). A clause that names a
			// result with no value is not assumed (calleeFormula), and what
			// its reading found is not kept either.
			if len(guard) == 0 && promise.Op != logic.OpTrue {
				keepValid(st, fn.ensures[i], kept[i], "the call to "+name+" at "+v.placeOf(call.Pos()))
			}
		}
		if !dead && v.quickly(st, append(slices.Clip(involved), claimDefs...), logic.False()) {
			what := "trusted contract of " + name
			switch {
			case fn.valueOf != nil:
				what = "contract of " + fn.obj.Name()
			case fn.methodOf != nil:
				what = "contract of " + methodTitle(fn.methodOf)
			}
			v.report(call.Pos(), rObligation, "the %s cannot be true of this call: what it promises contradicts what is known here", what)
		}
		// A verified function has proved the invariants of what it hands back.
		// A trusted one has proved nothing, so nothing is assumed of it, and
		// neither is anything of a function value or an interface value,
		// which may come from code that is not verified.
		if fn.trust == nil && fn.valueOf == nil && fn.methodOf == nil {
			for _, param := range fn.params {
				if args[param] != nil {
					var origType types.Type
					if fn.genericTypes != nil {
						origType = fn.genericTypes[param]
					}
					v.assumeInvariantsOrig(st, guard, st.mem, args[param], param.Type(), origType, "the call to "+name+" at "+v.placeOf(call.Pos()))
				}
			}
			for i, result := range results {
				if result != nil {
					var origType types.Type
					if fn.genericTypes != nil && i < len(fn.results) {
						origType = fn.genericTypes[fn.results[i]]
					}
					v.assumeInvariantsOrig(st, guard, st.mem, result, sig.Results().At(i).Type(), origType, "the call to "+name+" at "+v.placeOf(call.Pos()))
				}
			}
		}
	}
	// What this call produced depends on whatever it was given; that is
	// recorded for tieFailures.
	handed := forward{produced: slices.Clip(v.made[mark:]), facts: slices.Clip(st.hyps[known:])}
	for _, taken := range st.chosen {
		handed.path = append(handed.path, taken.cond)
	}
	for _, param := range fn.params {
		handed.given = append(handed.given, args[param]...)
	}
	v.forwards = append(v.forwards, handed)
	v.noteFailureSource(fn, results, st, given, handed)
	return results
}

// receiver evaluates the receiver of a method call as the method takes it.
// A method with a value receiver called on a pointer gets a copy of the
// struct. A method with a pointer receiver called on a struct gets a pointer
// to it: the struct is a variable, one that another pointer points to, an
// element of a slice, or a field of one of these.
func (v *fnVerifier) receiver(call *ast.CallExpr, recv *types.Var, st *state, guard []*logic.Term) value {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	selection := v.info.Selections[sel]
	if !ok || selection == nil || selection.Kind() != types.MethodVal {
		v.unsupported(call.Pos(), rCallForm, "this method call is not supported")
	}
	if _, ok := layoutOf(recv.Type()); !ok {
		v.unsupported(call.Pos(), typeClass(recv.Type()), fmt.Sprintf("receivers of type %s are not supported", recv.Type()))
	}
	// The operand is followed through the embedded structs the method is
	// promoted from. where is the position of the current struct while it
	// is known to lie in memory.
	// The operand is evaluated once, as Go does: a struct that lies in
	// memory is located, and its value read from there only when the method
	// needs it. A pointer receiver takes its address and reads nothing.
	t := v.info.TypeOf(sel.X)
	path := selection.Index()
	_, wantPointer := recv.Type().Underlying().(*types.Pointer)
	start, what := v.unit.start(), "the receiver of "+types.ExprString(sel)
	// A struct that a fixed package-level variable holds, or a field of
	// one, is a value: a method with a value receiver gets a copy of it, as
	// s := v would (F9 of the design review of F32).
	root := v.addressRoot(sel.X)
	fixed := root != nil && !v.isAssigned(root) && !v.isBoxedGlobal(root)
	// A pointer method of a single value takes the address of the variable
	// that holds it, which lives in a box; any other place of a single value
	// is inside a struct, a slice, an array, or a package-level variable,
	// and a pointer to it would be an interior pointer (A4 of the design
	// review of F37).
	if wantPointer && len(path) == 1 && numberArray(t) {
		if !v.memArray(sel.X) {
			v.unsupported(call.Pos(), pointerClass(t), fmt.Sprintf("calling %s takes the address of %s, which is an array that does not lie in memory",
				sel.Sel.Name, types.ExprString(sel.X)))
		}
		return v.arrayHeader(sel.X, st, guard)
	}
	if wantPointer && len(path) == 1 && boxable(t) && !isPointerType(t) {
		if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok {
			if variable, ok := v.info.ObjectOf(id).(*types.Var); ok && v.boxed[variable] && st.vals[variable] != nil {
				return st.vals[variable]
			}
		}
		// A field in memory, an element of a slice, or an element of an
		// array in memory (including a kind-3 boxed global): the method gets
		// its boxed or interior pointer (F42, F12 of F45).
		if v.inMemory(sel.X) {
			if lv := v.place(sel.X); lv.kind == placeMem && lv.global == nil {
				if _, named := ast.Unparen(sel.X).(*ast.Ident); named && lv.boxGlobal != nil {
					return v.boxedPointer(st, lv.boxGlobal, sel.X.Pos())
				}
				return v.interiorAddress(sel.X, st, guard)
			}
		}
		v.unsupported(call.Pos(), v.addressClass(sel.X), interiorRefusal(fmt.Sprintf("calling %s takes the address of %s, which", sel.Sel.Name, types.ExprString(sel.X)), t))
	}
	if _, isStruct := t.Underlying().(*types.Struct); isStruct && !fixed && v.inMemory(sel.X) {
		if lv := v.place(sel.X); lv.kind == placeMem && lv.global == nil {
			// The struct is followed by its position, and only the embedded
			// pointers on the way are read.
			lv = v.lvalue(sel.X, st, guard)
			where := value{lv.ref, logic.Add(lv.at, logic.IntLit(lv.offset))}
			for _, index := range path[:len(path)-1] {
				field := t.Underlying().(*types.Struct).Field(index).Type()
				if array, isArrPtr := arrayPointer(field); isArrPtr {
					if _, _, ok := fieldLeaves(t, index); !ok {
						v.unsupported(sel.Sel.Pos(), fieldClass(field), fmt.Sprintf("this field has type %s, which is not supported", field))
					}
					from, at := types.NewPointer(t), where
					cur := v.readAt(st, guard, start, what, sel.Sel.Pos(), func(sink *state, mem memory) value {
						read, _, _ := v.member(sink, mem, at, from, index)
						return read
					})
					if wantPointer {
						return cur
					}
					v.checkNil(st, guard, cur[0], sel.Pos())
					slice := types.NewSlice(array.Elem())
					return v.readAt(st, guard, start, what, sel.Pos(), func(sink *state, mem memory) value {
						elements, _ := v.view(sink, mem, cur, slice)
						return value{logic.Subseq(elements, logic.IntLit(0), logic.IntLit(array.Len()))}
					})
				}
				object, isPointer := pointee(field)
				if !isPointer {
					where = value{where[0], logic.Add(where[1], logic.IntLit(v.fieldOffset(t, index)))}
					t = field
					continue
				}
				if _, _, ok := fieldLeaves(t, index); !ok {
					v.unsupported(sel.Sel.Pos(), fieldClass(field), fmt.Sprintf("this field has type %s, which is not supported", field))
				}
				from, at := types.NewPointer(t), where
				where = v.readAt(st, guard, start, what, sel.Sel.Pos(), func(sink *state, mem memory) value {
					read, _, _ := v.member(sink, mem, at, from, index)
					return read
				})
				v.checkNil(st, guard, where[0], sel.Sel.Pos())
				t = object
			}
			if wantPointer && numberArray(t) {
				run := v.cellsOf(t)[0]
				n := logic.IntLit(arrayLen(t))
				return value{where[0], run.start(where[1]), n, n}
			}
			if wantPointer && boxable(t) && !isPointerType(t) {
				// The embedded field the method is promoted from, which is
				// addressable since its type has a pointer method (F42).
				return value{where[0], where[1], logic.False()}
			}
			if wantPointer {
				return where
			}
			return v.readAt(st, guard, start, what, sel.Pos(), func(sink *state, mem memory) value {
				return v.pointedIn(sink, mem, t, where)
			})
		}
	}
	var where value
	cur := v.eval(sel.X, st, guard)
	for _, index := range path[:len(path)-1] {
		object, viaPointer := pointee(t)
		if viaPointer {
			v.checkNil(st, guard, cur[0], sel.Sel.Pos())
			where = cur
		} else {
			object = t
		}
		fieldType := object.Underlying().(*types.Struct).Field(index).Type()
		if _, _, ok := fieldLeaves(object, index); !ok {
			v.unsupported(sel.Sel.Pos(), fieldClass(fieldType), fmt.Sprintf("this field has type %s, which is not supported", fieldType))
		}
		from, pointer := t, cur
		var next value
		if viaPointer {
			next = v.readAt(st, guard, start, what, sel.Sel.Pos(), func(sink *state, mem memory) value {
				read, _, _ := v.member(sink, mem, pointer, from, index)
				return read
			})
		} else {
			// A field of a struct value is part of the value, not memory.
			next, _, _ = v.member(nil, nil, cur, t, index)
		}
		if where != nil {
			where = value{where[0], logic.Add(where[1], logic.IntLit(v.fieldOffset(object, index)))}
		}
		cur, t = next, fieldType
	}
	object, havePointer := pointee(t)
	array, haveArrPtr := arrayPointer(t)
	havePointer = havePointer || haveArrPtr
	switch {
	case wantPointer == havePointer:
		return cur
	case wantPointer && where != nil && numberArray(t):
		run := v.cellsOf(t)[0]
		n := logic.IntLit(arrayLen(t))
		return value{where[0], run.start(where[1]), n, n}
	case wantPointer && where != nil && boxable(t) && !isPointerType(t):
		// An embedded field of the struct a pointer points to, which is
		// addressable since its type has a pointer method (F42).
		return value{where[0], where[1], logic.False()}
	case wantPointer && where != nil:
		return where
	case wantPointer:
		v.unsupported(call.Pos(), v.addressClass(sel.X), fmt.Sprintf(
			"calling %s takes the address of %s, which is not supported", sel.Sel.Name, types.ExprString(sel.X)))
	}
	v.checkNil(st, guard, cur[0], sel.Pos())
	if haveArrPtr {
		slice := types.NewSlice(array.Elem())
		return v.readAt(st, guard, start, what, sel.Pos(), func(sink *state, mem memory) value {
			elements, _ := v.view(sink, mem, cur, slice)
			return value{logic.Subseq(elements, logic.IntLit(0), logic.IntLit(array.Len()))}
		})
	}
	return v.readAt(st, guard, start, what, sel.Pos(), func(sink *state, mem memory) value {
		return v.pointedIn(sink, mem, object, cur)
	})
}

// deepFacts states what the type of a value guarantees beyond the value
// itself: that the bytes of a string are bytes, that the elements of a slice
// are values of the element type, field by field and down to the bytes of
// their strings, and the same for the fields of the object a pointer refers
// to. It stops at the pointers found there, since what can be reached has
// no end.
func (v *fnVerifier) deepFacts(mem memory, val value, t types.Type, brk *logic.Term) *logic.Term {
	return logic.And(v.wellFormed(val, t, brk), v.contentFacts(mem, val, t, brk, true))
}

// contentFacts states what the types guarantee of what a value contains or
// refers to.
func (v *fnVerifier) contentFacts(mem memory, val value, t types.Type, brk *logic.Term, follow bool) *logic.Term {
	object, isPointer := pointee(t)
	switch u := t.Underlying().(type) {
	case *types.Basic:
		if isString(t) {
			return v.elementFacts(val[0], types.Typ[types.Uint8])
		}
	case *types.Pointer:
		if arr, isArrPtr := arrayPointer(t); isArrPtr {
			index := v.bound("k")
			inRange := logic.And(logic.Le(logic.IntLit(0), index), logic.Lt(index, val[2]))
			element, _ := v.element(nil, mem, val, t, index)
			return logic.Forall(index, logic.Implies(inRange, v.wellFormed(element, arr.Elem(), brk)))
		}
		if !isPointer || !follow {
			break
		}
		target := v.fetch(nil, mem, resolveCells(v.cellsOf(object), val), val[0], val[1])
		return logic.And(v.wellFormed(target, object, brk), v.contentFacts(mem, target, object, brk, false))
	case *types.Struct:
		var facts []*logic.Term
		for i := range u.NumFields() {
			// What an unexported field of a type of another package holds
			// no formula of this package names: what its types guarantee
			// is left unsaid, which loses nothing a proof here can use,
			// and keeps quantified facts about a buffer that a Scanner or
			// a Writer owns out of every question after a call of it.
			if f := u.Field(i); !f.Exported() && f.Pkg() != v.pass.Pkg {
				continue
			}
			if lo, hi, ok := fieldLeaves(t, i); ok {
				facts = append(facts, v.contentFacts(mem, val[lo:hi], u.Field(i).Type(), brk, follow))
			}
		}
		return logic.And(facts...)
	case *types.Array:
		if !unrolledArray(t) {
			break
		}
		n := int(u.Len())
		stride := len(val) / n
		facts := make([]*logic.Term, n)
		for k := range n {
			facts[k] = v.contentFacts(mem, val[k*stride:(k+1)*stride], u.Elem(), brk, follow)
		}
		return logic.And(facts...)
	case *types.Map:
		// Whatever a map has for a key, present or not, is a complete value
		// of the value type.
		if !mapModelled(t) {
			break
		}
		leaves, _ := elemLayout(u.Elem())
		index := v.bound("k")
		held := make(value, len(leaves))
		for i, lf := range leaves {
			held[i] = logic.Select(v.row(nil, mem, mapOwner(t)+"#val"+lf.path, lf.sort, val[0]), index)
		}
		return logic.Forall(index, v.wellFormed(held, u.Elem(), brk))
	case *types.Slice:
		// Every element is a complete value of the element type: numbers in
		// range, pointers to something that exists, slices that are slices.
		leaves, ok := elemLayout(u.Elem())
		if !ok {
			break
		}
		index := v.bound("k")
		inRange := logic.And(logic.Le(logic.IntLit(0), index), logic.Lt(index, val[2]))
		element, _ := v.element(nil, mem, val, t, index)
		facts := []*logic.Term{logic.Forall(index, logic.Implies(inRange, v.wellFormed(element, u.Elem(), brk)))}
		for i, lf := range leaves {
			if lf.part == partValue && lf.sort.IsSeq() {
				// The elements hold strings, whose bytes are bytes.
				at := v.bound("k")
				within := logic.And(logic.Le(logic.IntLit(0), at), logic.Lt(at, val[2]))
				text, _ := v.element(nil, mem, val, t, at)
				facts = append(facts, logic.Forall(at, logic.Implies(within, v.elementFacts(text[i], types.Typ[types.Uint8]))))
			}
		}
		return logic.And(facts...)
	}
	return logic.True()
}

// elementFacts states that every element of a sequence is a value of the
// given type.
func (v *fnVerifier) elementFacts(seq *logic.Term, elem types.Type) *logic.Term {
	index := v.bound("k")
	inRange := logic.And(logic.Le(logic.IntLit(0), index), logic.Lt(index, logic.Len(seq)))
	return logic.Forall(index, logic.Implies(inRange, v.typeFact(logic.Select(seq, index), elem)))
}

// noteFailureSource records a call that may make the success of the function
// under verification unpredictable; whether it does is decided once the
// function has been executed, by tieFailures. A call that provably succeeds never
// does. Otherwise a trusted callee does when it returns an error and its
// contract never forces success; a callee verified in another package says
// in its published contract whether it is excused for that reason; and a
// callee verified in this package is only noted, since whether it is excused
// is decided once every function has been verified. In each case the call
// must be reachable. facts holds the guard of the call and what the types
// guarantee of its outputs, and made what the call produced: its results
// and the memory it may have written.
func (v *fnVerifier) noteFailureSource(fn *funcInfo, results []value, st *state, facts []*logic.Term, made forward) {
	defer v.asking(failureCheck)()
	if !v.tracksFailure {
		// Nothing reads the sources of a function that returns no error,
		// or of code that is checked for some other purpose. Whether a
		// trusted contract forces success is still settled, for the
		// trust report.
		if fn.trust != nil || fn.valueOf != nil || fn.methodOf != nil {
			for _, index := range errorResults(fn) {
				if results[index] != nil {
					v.trustForces(fn)
				}
			}
		}
		return
	}
	path := append(slices.Clip(st.hyps), facts...)
	local := fn.decl != nil
	for _, index := range errorResults(fn) {
		if results[index] == nil {
			continue
		}
		source := ((fn.trust != nil || fn.valueOf != nil || fn.methodOf != nil) && !v.trustForces(fn)) || (fn.imported != nil && fn.imported.Excused)
		if (!local && !source) || v.proves(path, logic.IsNil(results[index][0]), 0) {
			continue
		}
		if v.canReach(path) {
			source := failureSource{outputs: map[string]bool{}}
			if local {
				source.callee = fn
			}
			for _, name := range made.produced {
				source.outputs[name] = true
			}
			source.origins = []forward{made}
			v.sources = append(v.sources, source)
		}
	}
	// What a trusted function returns is just as unpredictable when it is
	// not an error: nothing but its contract says what comes back. A
	// function whose success hangs on that cannot promise success either.
	// Where the contract does determine the results, nothing will be found
	// to depend on them.
	if (fn.trust != nil || fn.valueOf != nil || fn.methodOf != nil) && len(errorResults(fn)) == 0 && len(made.produced) > 0 && v.canReach(path) {
		source := failureSource{outputs: map[string]bool{}, origins: []forward{made}}
		for _, name := range made.produced {
			source.outputs[name] = true
		}
		v.sources = append(v.sources, source)
	}
}

// failureSource is a call whose outcome nothing predicts: the callee if it
// is verified in this package, and the names of everything it produced.
type failureSource struct {
	callee *funcInfo
	// outputs names what the call produced, and whatever tieFailures finds
	// to depend on that: what later calls produced that were given any of
	// it, and the unknowns loops put in place of variables that held it.
	outputs map[string]bool
	// origins holds the calls that produced the outputs.
	origins []forward
}

// otherwise states of other values, named by estranged, what is known of
// the outputs: that they are something the calls could have produced. That
// is what each call added to the state, which is what the types and its
// contract guarantee, and for the unknowns of a loop what holds at its
// head: their types and the invariants. A later call was made on some path, and with another
// outcome of the first call execution might not have come that way, so what
// a call guarantees is stated on condition of the branches that led to it,
// with the outputs replaced in those too.
func (source *failureSource) otherwise() []*logic.Term {
	var facts []*logic.Term
	for _, call := range source.origins {
		reached := make([]*logic.Term, len(call.path))
		for i, cond := range call.path {
			reached[i], _ = estranged(cond, source.outputs)
		}
		for _, fact := range call.facts {
			if other, mentioned := estranged(fact, source.outputs); mentioned {
				facts = append(facts, logic.Implies(logic.And(reached...), other))
			}
		}
	}
	return facts
}

// forward is a call as tieFailures needs it: what the call was given, the
// names of what it produced, the facts it added, and the conditions of the
// branches taken on the way to it.
type forward struct {
	given    []*logic.Term
	produced []string
	facts    []*logic.Term
	path     []*logic.Term
}

// estranged returns a term with every constant of the given names replaced
// by another constant, and reports whether there was one.
func estranged(t *logic.Term, names map[string]bool) (*logic.Term, bool) {
	if t.Op == logic.OpConst && names[t.Name] {
		return logic.Const(t.Name+" otherwise", t.Sort), true
	}
	changed := false
	args := make([]*logic.Term, len(t.Args))
	for i, arg := range t.Args {
		replaced, did := estranged(arg, names)
		args[i], changed = replaced, changed || did
	}
	if !changed {
		return t, false
	}
	return logic.WithArgs(t, args), true
}

// failure is a return, with the errors it returns and the conditions of the
// branches taken on the way to it. It serves for a return that may succeed
// as well as for one that may fail.
type failure struct {
	errs []*logic.Term
	path []choice
	// facts is everything known at the return.
	facts []*logic.Term
}

// tieFailures decides, once the function has been executed, which of the
// calls whose failure nothing predicts make the function itself
// unpredictable: those it fails because of. A call whose error is ignored
// does not excuse a function that then fails for a reason of its own.
//
// A call makes the function unpredictable when it decides between failure
// and success: some return of an error that may not be nil, and some return
// of one that may be nil, each depend on what the call produced, or on what
// a later call that was given any of that produced. A function that fails
// whatever the call does has nothing to be excused for. A return depends on
// the call in one of two ways: whether the error it returns is nil does, or
// the condition of a branch taken on the way to it does. A branch that was
// certain to be taken is not looked at.
//
// Something depends on the results when it cannot be proved to stay as it
// is once they are replaced by other values the call could have returned.
// A read of memory next to where a result lies stays as it is; so does
// anything every value of the result's type satisfies. What a later call
// reads of the results out of memory is not followed, and a function that
// depends on the call only in that way is not excused.
//
// A loop forgets the variables it assigns. The end of the body is where it
// is seen what an iteration leaves in such a variable; if that depends on a
// call, the unknown that stands for the variable afterwards does too. What
// a loop forgets of memory is not followed in this way.
func (v *fnVerifier) tieFailures() {
	defer v.asking(failureCheck)()
	if !v.tracksFailure {
		return
	}
	// What a call produced spreads: to the unknown that stands for a
	// variable a loop forgot, if what an iteration leaves in the variable
	// depends on it, and to what a later call produced, if that call was
	// given any of it. Each can enable the other, and loops are not
	// executed in the order they run, so this is repeated until nothing is
	// added.
	for i := range v.sources {
		source := &v.sources[i]
		summarised := map[*forward]bool{}
		for changed := true; changed; {
			changed = false
			for _, l := range v.left {
				// What the iteration leaves depends on the call if the
				// value does, or if the variable was given a value on a
				// way through the body that the call chose.
				depends := v.dependsOn(source, l.facts, l.val) || (l.val.Name != l.name && v.chosenBy(source, l.facts, l.path))
				if !source.outputs[l.name] && depends {
					source.outputs[l.name], changed = true, true
					if !summarised[l.loop] {
						summarised[l.loop] = true
						source.origins = append(source.origins, *l.loop)
					}
				}
			}
			for _, call := range v.forwards {
				fed := slices.ContainsFunc(call.given, func(part *logic.Term) bool {
					_, mentioned := estranged(part, source.outputs)
					return mentioned
				})
				if fed && len(call.produced) > 0 && !source.outputs[call.produced[0]] {
					for _, name := range call.produced {
						source.outputs[name] = true
					}
					source.origins, changed = append(source.origins, call), true
				}
			}
		}
	}
	for index := range v.sources {
		source := &v.sources[index]
		// The call must make the difference: some return of an error and
		// some return without one both depend on it.
		decides := func(outcome failure) bool {
			return v.chosenBy(source, outcome.facts, outcome.path) ||
				slices.ContainsFunc(outcome.errs, func(err *logic.Term) bool { return v.dependsOn(source, outcome.facts, err) })
		}
		// Each must also be an outcome that some input reaches, the
		// failure with an error that is one and the success with none;
		// that the solver could not rule it out is not enough.
		reached := func(outcome failure, succeeds bool) bool {
			none := make([]*logic.Term, len(outcome.errs))
			for i, err := range outcome.errs {
				none[i] = logic.IsNil(err)
			}
			how := logic.And(none...)
			if !succeeds {
				how = logic.Not(how)
			}
			return decides(outcome) && v.canReach(append(slices.Clone(outcome.facts), how))
		}
		tied := slices.ContainsFunc(v.failures, func(outcome failure) bool { return reached(outcome, false) }) &&
			slices.ContainsFunc(v.successes, func(outcome failure) bool { return reached(outcome, true) })
		switch {
		case !tied:
		case source.callee != nil:
			v.reached[source.callee] = true
		default:
			v.outside = true
		}
	}
}

// dependsOn reports whether a value depends on what a call produced: it
// mentions some of it, and cannot be proved, from the facts given, to stay
// as it is when all of it is replaced by other values the call could have
// produced. Of an error only whether it is nil is compared.
func (v *fnVerifier) dependsOn(source *failureSource, facts []*logic.Term, val *logic.Term) bool {
	if val.Sort == logic.Err {
		val = logic.IsNil(val)
	}
	other, mentioned := estranged(val, source.outputs)
	if !mentioned {
		return false
	}
	stays := v.same(val, other)
	if val.Sort == logic.Bool {
		stays = logic.Iff(val, other)
	}
	return !v.proves(slices.Concat(facts, source.otherwise()), stays, quickEffort)
}

// chosenBy reports whether one of the branches taken was chosen by what a
// call produced: it was not certain to be taken, given the facts known
// before it, and its condition depends on what the call produced.
func (v *fnVerifier) chosenBy(source *failureSource, facts []*logic.Term, path []choice) bool {
	return slices.ContainsFunc(path, func(taken choice) bool {
		return !v.proves(facts[:taken.before], taken.cond, quickEffort) && v.dependsOn(source, facts, taken.cond)
	})
}

// forgottenPart is one part of the value of a variable that a loop made
// unknown: the variable, and which part.
type forgottenPart struct {
	variable *types.Var
	index    int
}

// leftover is what an iteration of a loop left in a variable that the loop
// forgot, for one part of its value: the name of the unknown that stands
// for that part at the head and after the loop, the part at the end of the
// body, and what was known there.
type leftover struct {
	name  string
	val   *logic.Term
	facts []*logic.Term
	// loop says what is known of the unknowns of the loop at its head.
	loop *forward
	// path holds the branches taken in the body on the way to its end.
	path []choice
}

// calleeFormula resolves a callee's postcondition at a call site. A result of
// an unsupported type has no term, so a clause that mentions it is skipped.
func (v *fnVerifier) calleeFormula(c *clause, env *specEnv) *logic.Term {
	// For an instantiation of a verified generic function, drop individual
	// top-level conjuncts that are incomparable at the instantiated type (such
	// as *r = v on a struct or r = x on float64) while keeping all other
	// conjuncts (such as fresh(r) or |r| = |s|). Never drop inside negations.
	if env.fn != nil && env.fn.genericTypes != nil && env.fn.trust == nil {
		var kept []*logic.Term
		for _, conj := range c.node.Conjuncts() {
			t, err := v.resolverOf(c).Formula(conj, env)
			switch {
			case errors.Is(err, errNoValue):
				continue
			case errors.Is(err, errIncomparable) || errors.As(err, new(*logic.IncomparableError)):
				continue
			case err != nil:
				v.misread(c, err)
			}
			v.noteIs(env.sink, t)
			kept = append(kept, t)
		}
		if len(kept) == 0 {
			return logic.True()
		}
		return logic.And(kept...)
	}
	t, err := v.resolverOf(c).Formula(c.node, env)
	switch {
	case errors.Is(err, errNoValue):
		return logic.True()
	case c.compares && (errors.Is(err, errIncomparable) || errors.As(err, new(*logic.IncomparableError))):
		// An ensures that holds where its values can be compared says
		// nothing at this instantiation.
		return logic.True()
	case err != nil:
		v.misread(c, err)
	}
	v.noteIs(env.sink, t)
	return t
}

// checkRecursion looks at every call for a way back to the function under
// verification; see callgraph.go. A cycle that goes only through calls that
// name their callee needs a Variant on each function of it, decreasing at
// the call; one that goes through a call with no static callee, of an
// interface method or a function value, or through code of another
// package, is reported: no Variant can be checked across such a call.
// Calls that a function used as a value makes are not recursion of the
// function around it, and stratification bounds them.
func (v *fnVerifier) checkRecursion(callee *funcInfo, pre *specEnv, st *state, guard []*logic.Term, call *ast.CallExpr) {
	self := v.callGraph().byObj[v.fn.obj]
	if self == nil || v.fn.decl == nil || v.fn.spelled != nil {
		return
	}
	through, direct := v.cycleFor(self, call, callee, false), v.cycleFor(self, call, callee, true)
	// A trusted function of this package has a body to verify instead.
	if callee.trust != nil && byFunc(v.callGraph().byObj, v.pkgVerifier.originOf(callee.obj)) != nil && (through != nil || direct != nil) {
		shown := direct
		if shown == nil {
			shown = through
		}
		remedy := fmt.Sprintf("verify %s instead of trusting it", callee.obj.Name())
		if v.pkgVerifier.instanceOf[callee.obj] != nil {
			remedy = fmt.Sprintf("%s is generic and cannot be verified yet, so break the cycle", callee.obj.Name())
		}
		v.report(call.Pos(), rRecursionTrusted, "%s is trusted and calls back into %s, so that this call ends cannot be proved; %s; the cycle: %s",
			callee.obj.Name(), v.fn.obj.Name(), remedy, v.describeCycle(shown))
		return
	}
	if through != nil {
		// An edge into code of another package that only the types allow
		// is one the user cannot see; the message says what makes it.
		for _, step := range through.steps {
			if step.why != "" {
				why, advice, ok := strings.Cut(step.why, "\n")
				if !ok {
					advice = "Hand that code a value whose type holds no interface value and no function value, or keep what it may reach from calling back"
				}
				v.report(call.Pos(), recursionClass(through), "this call may not end: %s; %s, so a cycle goes through code of another package, and no Variant can be checked across it; %s",
					v.describeCycle(through), why, advice)
				return
			}
		}
		v.report(call.Pos(), recursionClass(through), "this call may not end: %s; a cycle that goes through a call with no static callee, of an interface method or "+
			"a function value, or through code of another package, cannot be shown to end, since no Variant can be checked across such a call. "+
			"Break the cycle", v.describeCycle(through))
	}
	if direct == nil {
		return
	}
	shown := "; the cycle: " + v.describeCycle(direct)
	// A recursive closure recurses only through itself (D7).
	if (v.fn.closure != nil || callee.closure != nil) && (v.fn.closure != callee.closure || len(direct.steps) > 1) {
		v.unsupported(call.Pos(), rClosure, "this call is part of a cycle of calls that goes through a recursive closure and another function, "+
			"which is not supported yet: a recursive closure may call itself, but no cycle may lead back to it through other functions"+shown)
	}
	for _, fn := range []*funcInfo{v.fn, callee} {
		if fn.measure == nil {
			place := "in the doc comment of " + fn.obj.Name()
			if fn.closure != nil {
				place = "above the assignment " + fn.closure.variable.Name() + " = func..."
			}
			v.report(call.Pos(), rObligation, "recursive call needs a // @Variant annotation %s to prove termination%s", place, shown)
			return
		}
	}
	after, isLeft := v.readKeysLeft(callee.measure, pre)
	if isLeft != (v.measureLeft != nil) {
		v.unsupported(call.Pos(), rClosure, "the Variants of the functions of this cycle have two forms, |A \\ S| and a number, which cannot be compared; "+
			"give them one form")
	}
	if isLeft {
		v.checkVariant(st, guard, v.keysLeftDecreases(callee.measure, v.measureLeft, after, st), call.Pos(),
			"variant may not decrease in recursive call: %s", callee.measure.text)
		return
	}
	measure := v.intTerm(callee.measure, pre)
	v.checkVariant(st, guard, logic.Lt(measure, v.measure), call.Pos(),
		"variant may not decrease in recursive call: %s", callee.measure.text)
}

// convertedInLoop returns where a value was converted to an interface value
// in a loop and assigned to the variable that a call through an interface
// value is made on, or token.NoPos.
func (v *fnVerifier) convertedInLoop(call *ast.CallExpr) token.Pos {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || v.bodyOrigin() == nil {
		return token.NoPos
	}
	id, ok := ast.Unparen(selector.X).(*ast.Ident)
	if !ok {
		return token.NoPos
	}
	variable, _ := v.info.ObjectOf(id).(*types.Var)
	if variable == nil || !isIface(variable.Type()) {
		return token.NoPos
	}
	found := token.NoPos
	var walk func(n ast.Node, inLoop bool)
	walk = func(n ast.Node, inLoop bool) {
		ast.Inspect(n, func(m ast.Node) bool {
			switch m := m.(type) {
			case *ast.ForStmt:
				if m != n {
					walk(m.Body, true)
					return false
				}
			case *ast.RangeStmt:
				if m != n {
					walk(m.Body, true)
					return false
				}
			case *ast.AssignStmt:
				if !inLoop || len(m.Lhs) != len(m.Rhs) {
					return true
				}
				for i, lhs := range m.Lhs {
					if target, isIdent := ast.Unparen(lhs).(*ast.Ident); isIdent && v.info.ObjectOf(target) == variable && !isIface(v.info.TypeOf(m.Rhs[i])) {
						found = m.Rhs[i].Pos()
					}
				}
			}
			return true
		})
	}
	walk(v.bodyOrigin(), false)
	return found
}

// receiverPath returns the expression of what a method call passes as the
// receiver: the operand of the selector, followed by every embedded field
// the selection goes through, as h.Buffer for h.Bytes() when Holder embeds
// a *bytes.Buffer, so that a message names the path a Modifies clause
// lists (F10 of the review of step 2).
func (v *fnVerifier) receiverPath(sel *ast.SelectorExpr) ast.Expr {
	var path ast.Expr = sel.X
	selection := v.info.Selections[sel]
	if selection == nil {
		return path
	}
	t := selection.Recv()
	index := selection.Index()
	for _, i := range index[:len(index)-1] {
		object := t
		if target, isPointer := pointee(t); isPointer {
			object = target
		}
		u, isStruct := object.Underlying().(*types.Struct)
		if !isStruct {
			return sel.X
		}
		field := u.Field(i)
		path = &ast.SelectorExpr{X: path, Sel: ast.NewIdent(field.Name())}
		t = field.Type()
	}
	return path
}
