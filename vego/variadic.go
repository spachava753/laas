package vego

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/spachava753/laas/vego/internal/logic"
)

// A call of a variadic function gives its last parameter, of type []T, one
// of two things. Written with ..., as in f(xs...), it is the slice itself,
// so the callee may write the caller's array and everything known about
// slice parameters that share memory applies. Written without, as in
// f(a, b), Go makes a new slice of the arguments, with length and capacity
// their number and a new array, or passes nil when there are none. Each
// argument is then converted to T, which is a conversion site like any
// other when T is an interface.

// passedArg is what a call gives one parameter of its callee.
type passedArg struct {
	param *types.Var
	// expr is the argument written for the parameter, followed by ... when
	// spread is set. It is nil for a pack.
	expr   ast.Expr
	spread bool
	// packed is set for the variadic parameter of a call written without
	// ..., and pack holds the arguments that go into its new slice.
	packed bool
	pack   []ast.Expr
}

// multiArgCall reports whether call passes the several results of a single
// call expression as its arguments, as in g(f()).
func multiArgCall(info *types.Info, call *ast.CallExpr) (*ast.CallExpr, *types.Tuple, bool) {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil, nil, false
	}
	tuple, ok := info.TypeOf(call.Args[0]).(*types.Tuple)
	if !ok {
		return nil, nil, false
	}
	inner, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok {
		return nil, nil, false
	}
	return inner, tuple, true
}

// evalMultiArgs evaluates the arguments of a call of the form g(f()), where
// f returns several values that fill g's parameters (including packing any
// trailing results for a variadic parameter). Implicit conversions to an
// interface or function type are refused so every conversion site stays
// checked; returns (nil, false) when call is not a multi-value call.
func (v *fnVerifier) evalMultiArgs(call *ast.CallExpr, params []*types.Var, variadic bool, st *state, guard []*logic.Term) ([]value, bool) {
	inner, tuple, ok := multiArgCall(v.info, call)
	if !ok {
		return nil, false
	}
	fixed := len(params)
	if variadic {
		fixed--
	}
	if tuple.Len() < fixed || (!variadic && tuple.Len() != fixed) {
		v.unsupported(call.Pos(), rCallMultiArgs, "a call with several results as the arguments of another call is not supported here")
	}
	checkSlot := func(from, want types.Type) {
		if _, ok := layoutOf(want); !ok {
			v.unsupported(inner.Pos(), typeClass(want), fmt.Sprintf("arguments of type %s are not supported", want))
		}
		if why := retypedHeld(from, want); why != "" {
			v.unsupported(inner.Pos(), withDetail(rPointerTo, want.String()), fmt.Sprintf("passing a result of %s from %s to %s is not supported: %s",
				types.ExprString(inner), from, want, why))
		}
		if (types.IsInterface(want) || isFunc(want)) && !types.Identical(from, want) {
			v.unsupported(inner.Pos(), rCallMultiArgs, fmt.Sprintf("passing a result of %s that converts from %s to %s is not supported yet; bind the results to variables first",
				types.ExprString(inner), from, want))
		}
	}
	for i := range fixed {
		checkSlot(tuple.At(i).Type(), params[i].Type())
	}
	var packElem types.Type
	if variadic && tuple.Len() > fixed {
		packElem = elemType(params[fixed].Type())
		if _, ok := elemLayout(packElem); !ok {
			v.unsupported(inner.Pos(), elemClass(packElem), fmt.Sprintf("arguments of type %s are not supported", packElem))
		}
		for i := fixed; i < tuple.Len(); i++ {
			checkSlot(tuple.At(i).Type(), packElem)
		}
	}
	innerVals := v.call(inner, st, guard)
	if len(innerVals) != tuple.Len() {
		v.unsupported(call.Pos(), rCallMultiArgs, "a call with several results as the arguments of another call is not supported here")
	}
	out := make([]value, len(params))
	for i := range fixed {
		if innerVals[i] == nil {
			v.unsupported(inner.Pos(), typeClass(params[i].Type()), fmt.Sprintf("arguments of type %s are not supported", params[i].Type()))
		}
		out[i] = innerVals[i]
	}
	if variadic {
		if tuple.Len() == fixed {
			out[fixed] = zeroValue(params[fixed].Type())
		} else {
			elements := make([]value, tuple.Len()-fixed)
			for j := range elements {
				if innerVals[fixed+j] == nil {
					v.unsupported(inner.Pos(), elemClass(packElem), fmt.Sprintf("arguments of type %s are not supported", packElem))
				}
				elements[j] = v.settled(st, guard, innerVals[fixed+j], packElem)
			}
			n := logic.IntLit(int64(len(elements)))
			out[fixed] = v.allocSlice(st, packElem, elements, n, n)
		}
	}
	return out, true
}

// bindArgs pairs the arguments of a call with the parameters of its callee,
// given in order without the receiver. It reports false for a call whose
// arguments are the results of a single call, as in g(f()), whose values
// have no expressions of their own.
func bindArgs(info *types.Info, call *ast.CallExpr, params []*types.Var, variadic bool) ([]passedArg, bool) {
	if len(call.Args) == 1 {
		if _, several := info.TypeOf(call.Args[0]).(*types.Tuple); several {
			return nil, false
		}
	}
	fixed := len(params)
	if variadic {
		fixed--
	}
	if len(call.Args) < fixed || (!variadic && len(call.Args) != fixed) {
		return nil, false
	}
	bound := make([]passedArg, 0, len(params))
	for i := range fixed {
		bound = append(bound, passedArg{param: params[i], expr: call.Args[i]})
	}
	if !variadic {
		return bound, true
	}
	last := params[fixed]
	if call.Ellipsis.IsValid() {
		if len(call.Args) != len(params) {
			return nil, false
		}
		return append(bound, passedArg{param: last, expr: call.Args[fixed], spread: true}), true
	}
	return append(bound, passedArg{param: last, packed: true, pack: call.Args[fixed:]}), true
}

// paramsOf lists the parameters of a signature, without the receiver.
func paramsOf(sig *types.Signature) []*types.Var {
	params := make([]*types.Var, sig.Params().Len())
	for i := range params {
		params[i] = sig.Params().At(i)
	}
	return params
}

// bindCall is bindArgs for a callee of the given signature, and stops the
// verification of a call it cannot pair.
func (v *fnVerifier) bindCall(call *ast.CallExpr, sig *types.Signature) []passedArg {
	bound, ok := bindArgs(v.info, call, paramsOf(sig), sig.Variadic())
	if !ok {
		v.unsupported(call.Pos(), rCallMultiArgs, "a call with several results as the arguments of another call is not supported yet")
	}
	return bound
}

// bindParams is bindCall for a call through a value or an interface
// value, whose contract lists the parameters of its signature without the
// receiver.
func (v *fnVerifier) bindParams(call *ast.CallExpr, fn *funcInfo) []passedArg {
	bound, ok := bindArgs(v.info, call, fn.params, fn.obj.Type().(*types.Signature).Variadic())
	if !ok {
		v.unsupported(call.Pos(), rCallMultiArgs, "a call with several results as the arguments of another call is not supported yet")
	}
	return bound
}

// text spells what a call gives a parameter, for messages. A spread is
// named by the slice, which is what a Modifies clause would list.
func (a passedArg) text() string {
	switch {
	case a.packed && len(a.pack) == 0:
		return "nil"
	case a.packed:
		parts := make([]string, len(a.pack))
		for i, e := range a.pack {
			parts[i] = types.ExprString(e)
		}
		return strings.Join(parts, ", ")
	}
	return types.ExprString(a.expr)
}

// evalPassed evaluates what a call gives one parameter: the argument as the
// parameter takes it, or, for a pack, a new slice of its arguments, each
// converted to the element type. The arguments are operands of the call
// like any other, and the slice is made once they have all been evaluated.
// Nothing can refer to its array yet, so it is apart from every argument,
// though what its elements refer to is the caller's.
func (v *fnVerifier) evalPassed(a passedArg, st *state, guard []*logic.Term) value {
	t := a.param.Type()
	if v.census != nil && v.pkgVerifier.census.assumedParams[a.param] {
		// A value of an unnamed function type handed to what the census
		// takes with the weakest contract, which a Calls annotation might
		// give a contract (F4 of the design review of F41); a literal is
		// walked as one no attempt entered.
		v.census.note(v.pkgVerifier, a.expr.Pos(), withDetail(rAssumedCalls, types.ExprString(a.expr)), "")
		return v.unknown("census", t, st)
	}
	if !a.packed {
		if _, ok := layoutOf(t); !ok {
			v.unsupported(a.expr.Pos(), typeClass(t), fmt.Sprintf("arguments of type %s are not supported", t))
		}
		// Go converts the slice that sort.Slice is handed to any, and the
		// view takes it as the slice it is; see sortslice.go.
		for _, view := range v.pkgVerifier.sliceViews {
			if view.Type().(*types.Signature).Params().At(0) == a.param.Origin() {
				inner := ast.Unparen(a.expr)
				v.converting[inner]++
				defer func() { v.converting[inner]-- }()
			}
		}
		return v.evalAs(a.expr, t, st, guard)
	}
	if len(a.pack) == 0 {
		return zeroValue(t)
	}
	elem := elemType(t)
	if _, ok := elemLayout(elem); !ok {
		v.unsupported(a.pack[0].Pos(), elemClass(elem), fmt.Sprintf("arguments of type %s are not supported", elem))
	}
	elements := make([]value, len(a.pack))
	for i, e := range a.pack {
		elements[i] = v.settled(st, guard, v.evalAs(e, elem, st, guard), elem)
	}
	n := logic.IntLit(int64(len(a.pack)))
	return v.allocSlice(st, elem, elements, n, n)
}
