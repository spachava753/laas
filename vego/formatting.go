package vego

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math/big"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/spachava753/laas/vego/internal/logic"
	"github.com/spachava753/laas/vego/internal/solver"
)

// Formatting runs code. Package fmt calls the Format, GoString, Error, and
// String methods of what it is given, and of what that holds, so a value
// passed to fmt.Println is code handed over as much as an error passed to
// a trusted function is. One rule decides what may be formatted, for
// fmt.Errorf, which is built in, and for every trusted function whose entry
// lists the parameter under formats: the values of fmt and log, and a
// project's own logging functions.
//
// A value may be formatted when formatting it runs no code: its type and
// everything inside it is plain (see plainReason), or it is an error of
// known origin, whose methods are those of the standard library or vouched
// for.

// isFmtFormatterMethod reports whether fn has signature Format(fmt.State, rune).
// In Go, interface satisfaction compares parameter types by identity, so param 0
// must be the defined type fmt.State (after resolving type aliases) and param 1
// must be rune (int32).
func isFmtFormatterMethod(fn *types.Func) bool {
	if fn == nil || fn.Name() != "Format" {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 0 {
		return false
	}
	p0, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Named)
	if !ok || p0.Obj().Pkg() == nil || p0.Obj().Pkg().Path() != "fmt" || p0.Obj().Name() != "State" {
		return false
	}
	return types.Identical(sig.Params().At(1).Type(), types.Typ[types.Rune])
}

// implementsFormatter reports whether t's method set implements fmt.Formatter.
func implementsFormatter(t types.Type) bool {
	sel := types.NewMethodSet(t).Lookup(nil, "Format")
	if sel == nil {
		return false
	}
	fn, _ := sel.Obj().(*types.Func)
	return isFmtFormatterMethod(fn)
}

// isFmtMethodFor reports whether fn is a method with an exact signature
// dispatched by package fmt under active (or only Format/Error when errOnly).
func isFmtMethodFor(fn *types.Func, active fmtActive, errOnly bool) bool {
	if fn == nil {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return false
	}
	zeroArgString := func() bool {
		return !sig.Variadic() && sig.Params().Len() == 0 &&
			sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
	}
	switch fn.Name() {
	case "Format":
		return active.formatter && isFmtFormatterMethod(fn)
	case "GoString":
		return active.goStringer && !errOnly && zeroArgString()
	case "Error":
		return (active.stringable || errOnly) && zeroArgString()
	case "String":
		return active.stringable && !errOnly && zeroArgString()
	}
	return false
}

// isReflectValueType reports whether t is the named type reflect.Value (not *reflect.Value).
// In Go's fmt/print.go:734-743, printArg unwraps reflect.Value via f.Interface()
// before handleMethods instead of calling (reflect.Value).String().
func isReflectValueType(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "reflect" && named.Obj().Name() == "Value"
}

// fmtMethodName returns the first fmt-dispatched method name (Format, GoString,
// Error, or String) that t's own method set implements with the exact signature
// package fmt checks, or "" if none.
func fmtMethodName(t types.Type) string {
	switch {
	case implementsFormatter(t):
		return "Format"
	case types.Implements(t, goStringerType):
		return "GoString"
	case types.Implements(t, errorType):
		return "Error"
	case types.Implements(t, stringerType):
		return "String"
	}
	return ""
}

// readFormats reads what the entry of a trusted function lists under
// formats: one parameter of type any or ...any, whose values the function
// formats, and at most one string parameter, its format.
//
// The claim is that the function formats those values as package fmt does
// and does nothing else with them: it runs only the methods of them that
// fmt runs, while the call lasts and on the goroutine that called it, keeps
// none of them, builds nothing longer than fmt would print, and formats
// every value before it writes anything its modifies lists or runs any code
// its runs lists, as fmt.Fprintf formats into a buffer and then calls
// w.Write once. vego checks at each call that formatting the values runs no
// code that is not plain, in the state of the call, which is the state in
// which they are formatted. A function it is handed to call, under calls,
// could run before, so formats goes without calls.
func (pv *pkgVerifier) readFormats(fn *funcInfo, entry *trustEntry) {
	if len(entry.formats) == 0 {
		return
	}
	sig := fn.obj.Type().(*types.Signature)
	for _, item := range entry.formats {
		param, ok := fn.paramNames[item.text]
		switch {
		case !ok || param == sig.Recv():
			fn.defect("its formats %q: %s is not a parameter", item.text, item.text)
		case fn.runs.get(param):
			fn.defect("its formats lists %s, which its runs lists too; a parameter is either formatted or run", item.text)
		case isString(param.Type()) && types.Identical(param.Type(), types.Typ[types.String]):
			if fn.format != nil {
				fn.defect("its formats lists two strings, %s and %s; it can list one, the format", fn.format.Name(), item.text)
			}
			fn.format = param
		case isAnyParam(sig, param):
			if fn.formatted != nil {
				fn.defect("its formats lists %s and %s; it can list one parameter of type any or ...any", fn.formatted.Name(), item.text)
			}
			fn.formatted = param
		default:
			fn.defect("its formats lists %s, of type %s; it can list a string, the format, and a parameter of type any or ...any", item.text, param.Type())
		}
	}
	if fn.formatted == nil {
		fn.defect("its formats lists no parameter of type any or ...any whose values it formats")
	}
	// What the function writes, and the code it runs, comes after the
	// values are formatted, which formats claims; a function it is handed
	// to call, under calls, may be called at any time.
	if len(entry.calls) > 0 {
		fn.defect("it lists formats and has calls; the values are checked in the state of the call, " +
			"which a function it calls before it formats them could change")
	}
}

// isAnyParam reports whether a parameter has type any, or is the variadic
// parameter ...any.
func isAnyParam(sig *types.Signature, param *types.Var) bool {
	t := param.Type()
	if sig.Variadic() && param == sig.Params().At(sig.Params().Len()-1) {
		t = elemType(t)
	}
	iface, ok := types.Unalias(t).(*types.Interface)
	return ok && iface.Empty()
}


// plainReason says why formatting a value of a type may run code, follow
// pointers, or not end, or returns "" when it cannot: the type has none of
// the methods fmt calls, and it is a basic type, a slice of plain
// elements, or a struct of plain fields. fmt prints such a value element
// by element and field by field and calls nothing. Only the value's own
// method set counts: fmt reaches what it formats through an interface,
// where nothing is addressable, so methods of a pointer to it are never
// called.
//
// A type that holds itself, as type Nest []Nest or a struct with a slice
// of itself, is not plain: such a slice can hold itself, n[0] = n, and fmt
// would then follow it until the stack runs out. visiting holds the types
// on the way to t, and a type met twice on one way is such a cycle.
func plainReason(t types.Type, visiting map[types.Type]bool) string {
	if visiting[t] {
		return fmt.Sprintf("%s holds itself, so a value of it can hold itself, which fmt would follow without end", t)
	}
	visiting[t] = true
	defer delete(visiting, t)
	if isReflectValueType(t) {
		return "reflect.Value is unwrapped by fmt, which may run methods of the value it holds"
	}
	if name := fmtMethodName(t); name != "" {
		return fmt.Sprintf("%s has a method %s, which fmt would call", t, name)
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		if u.Kind() == types.UnsafePointer {
			return fmt.Sprintf("%s is a pointer, which fmt would follow", t)
		}
		return ""
	case *types.Slice:
		return plainReason(u.Elem(), visiting)
	case *types.Struct:
		for field := range u.Fields() {
			if isArray(field.Type()) {
				return fmt.Sprintf("%s holds an array in field %s, which verified code cannot format yet", t, field.Name())
			}
			if why := plainReason(field.Type(), visiting); why != "" {
				return why
			}
		}
		return ""
	case *types.Pointer:
		return fmt.Sprintf("%s is a pointer, which fmt would follow", t)
	case *types.Interface:
		return fmt.Sprintf("%s is an interface, which can hold a value with methods that fmt would call", t)
	case *types.Array:
		// The size of what fmt writes for an array is not bounded yet; a
		// slice of it is.
		return fmt.Sprintf("%s is an array, which verified code cannot format yet; format a slice of it, as in a[:]", t)
	}
	return fmt.Sprintf("%s cannot be formatted by verified code", t)
}

// verbUse is one use of an operand by package fmt.
type verbUse struct {
	verb   rune // 'T', 'p', 'v', 's', 'd', 'w', etc. (0 when isStar)
	sharpV bool // '#' with 'v' or 'w'
	isStar bool // consumed by '*' width or '.*' precision via intFromArg
}

// operandVerbs is the set of verb uses for one operand of a formatting call.
// known is false when the format is not a constant or uses forms parseFormatVerbs
// does not track (explicit '[n]' indices, width/precision > 6 digits, or '%w'
// on a non-shipped project formats entry).
type operandVerbs struct {
	known bool
	uses  []verbUse
}

// parseFormatVerbs parses a constant format string following Go's fmt/print.go
// doPrintf (Go 1.26.6 and Go 1.27.3) and returns the exact verb uses for each
// of the numArgs operands. Returns (nil, false) when the format uses explicit
// argument indices '[...]', widths/precisions over maxFormatDigits (6) digits,
// or '%w' on a non-shipped formats entry (whose wrapErrs setting is unknown).
func parseFormatVerbs(format string, numArgs int, wrapErrs, shipped bool) ([]operandVerbs, bool) {
	uses := make([][]verbUse, numArgs)
	argNum := 0
	end := len(format)
	for i := 0; i < end; {
		for i < end && format[i] != '%' {
			i++
		}
		if i >= end {
			break
		}
		i++ // consume '%'
		sharp := false
		fastHandled := false
		for ; i < end; i++ {
			c := format[i]
			switch c {
			case '#':
				sharp = true
			case '0', '+', '-', ' ':
			default:
				if 'a' <= c && c <= 'z' && argNum < numArgs {
					v := rune(c)
					if v == 'w' && !shipped {
						return nil, false
					}
					sv := (v == 'v' || v == 'w') && sharp
					uses[argNum] = append(uses[argNum], verbUse{verb: v, sharpV: sv})
					argNum++
					i++
					fastHandled = true
				}
				goto afterSimple
			}
		}
	afterSimple:
		if fastHandled {
			continue
		}
		// Explicit argument index before width.
		if i < end && format[i] == '[' {
			return nil, false
		}
		// Width.
		if i < end && format[i] == '*' {
			i++
			if argNum < numArgs {
				uses[argNum] = append(uses[argNum], verbUse{isStar: true})
				argNum++
			}
		} else {
			start := i
			for i < end && '0' <= format[i] && format[i] <= '9' {
				i++
			}
			if i-start > maxFormatDigits {
				return nil, false
			}
		}
		// Precision (fmt/print.go:1100 checks i+1 < end so trailing '.' is a verb).
		if i+1 < end && format[i] == '.' {
			i++
			if i < end && format[i] == '[' {
				return nil, false
			}
			if i < end && format[i] == '*' {
				i++
				if argNum < numArgs {
					uses[argNum] = append(uses[argNum], verbUse{isStar: true})
					argNum++
				}
			} else {
				start := i
				for i < end && '0' <= format[i] && format[i] <= '9' {
					i++
				}
				if i-start > maxFormatDigits {
					return nil, false
				}
			}
		}
		// Explicit argument index before verb.
		if i < end && format[i] == '[' {
			return nil, false
		}
		if i >= end {
			break
		}
		verb, size := utf8.DecodeRuneInString(format[i:])
		i += size
		switch verb {
		case '%':
			continue
		case '[':
			return nil, false
		default:
			if argNum < numArgs {
				if verb == 'w' && !shipped {
					return nil, false
				}
				sv := (verb == 'v' || verb == 'w') && sharp
				uses[argNum] = append(uses[argNum], verbUse{verb: verb, sharpV: sv})
				argNum++
			}
		}
	}
	// Extra arguments (since no '[n]' index was used, p.reordered is false)
	// are always printed with verb 'v' and sharpV false (fmt/print.go:1166-1182).
	for k := argNum; k < numArgs; k++ {
		uses[k] = append(uses[k], verbUse{verb: 'v', sharpV: false})
	}
	out := make([]operandVerbs, numArgs)
	for k := range out {
		out[k] = operandVerbs{known: true, uses: uses[k]}
	}
	return out, true
}

// callOperandVerbs returns the per-operand verb information for a formatting call.
// When format is nil (Print/Println/Sprint/Sprintln/Fprint/Fprintln), every operand
// is formatted once with %v (!sharpV). When format is a compile-time string constant,
// parseFormatVerbs computes exact per-operand verbs; otherwise every operand has
// known=false.
func callOperandVerbs(info *types.Info, format ast.Expr, numArgs int, wrapErrs, shipped bool) []operandVerbs {
	out := make([]operandVerbs, numArgs)
	if format == nil {
		for i := range out {
			out[i] = operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}
		}
		return out
	}
	if tv, ok := info.Types[format]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		if parsed, ok := parseFormatVerbs(constant.StringVal(tv.Value), numArgs, wrapErrs, shipped); ok {
			return parsed
		}
	}
	return out
}

// fmtCall is a method that fmt calls on a value it formats: Error, or
// String for a type that is no error. deref is set when the value is a
// pointer and the method has a value receiver, so that fmt calls it on what
// the pointer points to.
type fmtCall struct {
	method *types.Func
	deref  bool
}

// errorType, stringerType, and goStringerType are the predeclared-signature
// interfaces by which fmt decides whether it calls Error, String, or GoString.
var (
	errorType    = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	stringerType = types.NewInterfaceType([]*types.Func{types.NewFunc(token.NoPos, nil, "String",
		types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false))}, nil).Complete()
	goStringerType = types.NewInterfaceType([]*types.Func{types.NewFunc(token.NoPos, nil, "GoString",
		types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false))}, nil).Complete()
)

// formatPlan describes what package fmt runs for one formatted operand under ov.
type formatPlan struct {
	kind     fmtOpKind
	call     *fmtCall // non-nil when concrete Error() or String() may be called
	hasW     bool     // true if %w may wrap this operand in fmt.Errorf
	walk     bool     // true if printValue may walk t
	ptrDeref bool     // true if printValue may dereference top-level *Struct at depth 0
	why      string   // non-empty when formatting this operand is refused
}

// fmtActive records which fmt interfaces handleMethods may dispatch during printValue.
type fmtActive struct {
	formatter  bool
	goStringer bool
	stringable bool
}

// isPointerKind reports whether fmt's fmtPointer prints the address of values
// of type t directly without calling badVerb (fmt/print.go:545).
func isPointerKind(t types.Type) bool {
	if t == nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Chan, *types.Signature:
		return true
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	}
	return false
}

// isStringableVerb reports whether handleMethods dispatches Error() or String()
// for u (fmt/print.go:638-670).
func isStringableVerb(u verbUse, wrapErrs bool) bool {
	if u.isStar || u.sharpV {
		return false
	}
	switch u.verb {
	case 'v', 's', 'x', 'X', 'q':
		return true
	case 'w':
		return wrapErrs
	}
	return false
}

// isNonDerefPointee reports whether a pointer *elem is never dereferenced by
// fmt's printValue even at depth 0 (fmt/print.go:906-912): basic non-unsafe
// types and nested pointers fall through to fmtPointer.
func isNonDerefPointee(elem types.Type) bool {
	switch u := elem.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.UnsafePointer
	case *types.Pointer:
		return true
	}
	return false
}

// plainWalkReason checks whether fmt's printValue walk of t at depth is safe
// (no unverified methods, no pointer dereferences of cycles/unmodeled types, no
// interfaces, maps, chans, funcs, or arrays).
//
// stickyRO reflects Go's reflect.Value flagStickyRO (reflect/value.go:1275-1284):
// set only when stepping into an unexported non-embedded struct field, and
// inherited by all descendants. An unexported embedded struct field sets only
// flagEmbedRO (skipSelf=true on the embedded struct itself, but its exported
// fields clear flagEmbedRO and CAN have methods called by fmt). stickyRO
// suppresses handleMethods only; printValue still walks all fields.
func plainWalkReason(t types.Type, depth int, stickyRO, skipSelf, safePtrVerbs bool, active fmtActive, visiting map[types.Type]bool) string {
	if !skipSelf && !stickyRO {
		if isReflectValueType(t) {
			return "reflect.Value is unwrapped by fmt, which may run methods of the value it holds"
		}
		switch {
		case active.formatter && implementsFormatter(t):
			return fmt.Sprintf("%s has a method Format, which fmt would call", t)
		case active.goStringer && types.Implements(t, goStringerType):
			return fmt.Sprintf("%s has a method GoString, which fmt would call", t)
		case active.stringable && types.Implements(t, errorType):
			return fmt.Sprintf("%s has a method Error, which fmt would call", t)
		case active.stringable && types.Implements(t, stringerType):
			return fmt.Sprintf("%s has a method String, which fmt would call", t)
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		if u.Kind() == types.UnsafePointer {
			return fmt.Sprintf("%s is a pointer, which fmt would follow", t)
		}
		return ""
	case *types.Pointer:
		if _, isTP := types.Unalias(u.Elem()).(*types.TypeParam); isTP {
			return fmt.Sprintf("%s points to a type parameter, which may have methods that fmt would call", t)
		}
		if depth > 0 {
			if safePtrVerbs || isNonDerefPointee(u.Elem()) {
				// fmt/print.go:905 skips dereferencing at depth > 0, and
				// fmtPointer will not hit badVerb (or even at depth 0 will not
				// dereference basic/pointer pointees).
				return ""
			}
			return fmt.Sprintf("%s is a pointer, which fmt would follow", t)
		}
		if _, isStruct := u.Elem().Underlying().(*types.Struct); isStruct {
			if visiting[t] {
				return fmt.Sprintf("%s holds itself, so a value of it can hold itself, which fmt would follow without end", t)
			}
			visiting[t] = true
			defer delete(visiting, t)
			// For an unnamed pointer *S, MethodSet(S) is a subset of MethodSet(*S),
			// so depth-0 handleMethods already checked all value-receiver methods of S.
			// For a defined pointer type (type NamedPtr *S), MethodSet(NamedPtr) is
			// empty and fmt DOES call S's methods at depth 1 (S1-3).
			_, isUnnamedPtr := types.Unalias(t).(*types.Pointer)
			return plainWalkReason(u.Elem(), 1, false, isUnnamedPtr, safePtrVerbs, active, visiting)
		}
		if isNonDerefPointee(u.Elem()) {
			return ""
		}
		return fmt.Sprintf("%s is a pointer, which fmt would follow", t)
	case *types.Slice:
		if visiting[t] {
			return fmt.Sprintf("%s holds itself, so a value of it can hold itself, which fmt would follow without end", t)
		}
		visiting[t] = true
		defer delete(visiting, t)
		return plainWalkReason(u.Elem(), depth+1, stickyRO, false, safePtrVerbs, active, visiting)
	case *types.Struct:
		if visiting[t] {
			return fmt.Sprintf("%s holds itself, so a value of it can hold itself, which fmt would follow without end", t)
		}
		visiting[t] = true
		defer delete(visiting, t)
		for field := range u.Fields() {
			if isArray(field.Type()) {
				return fmt.Sprintf("%s holds an array in field %s, which verified code cannot format yet", t, field.Name())
			}
			fieldStickyRO := stickyRO || (!field.Exported() && !field.Embedded())
			skipEmbeddedSelf := !field.Exported() && field.Embedded()
			if why := plainWalkReason(field.Type(), depth+1, fieldStickyRO, skipEmbeddedSelf, safePtrVerbs, active, visiting); why != "" {
				return why
			}
		}
		return ""
	case *types.Interface:
		return fmt.Sprintf("%s is an interface, which can hold a value with methods that fmt would call", t)
	case *types.Array:
		return fmt.Sprintf("%s is an array, which verified code cannot format yet; format a slice of it, as in a[:]", t)
	}
	return fmt.Sprintf("%s cannot be formatted by verified code", t)
}

// classifyFormatArg decides what fmt runs when formatting a value of type t
// under ov (with wrapErrs true for fmt.Errorf).
func classifyFormatArg(t types.Type, ov operandVerbs, wrapErrs bool) formatPlan {
	if t == nil {
		return formatPlan{kind: opPlain}
	}
	if b, ok := t.(*types.Basic); ok && b.Kind() == types.UntypedNil {
		if ov.known && len(ov.uses) > 0 {
			allStar := true
			allType := true
			for _, u := range ov.uses {
				allStar = allStar && u.isStar
				allType = allType && (u.isStar || u.verb == 'T')
			}
			if allStar {
				return formatPlan{kind: opStar}
			}
			if allType {
				return formatPlan{kind: opType}
			}
		}
		return formatPlan{kind: opPlain}
	}
	if ov.known && len(ov.uses) > 0 {
		allStar := true
		allType := true
		allPtr := true
		for _, u := range ov.uses {
			allStar = allStar && u.isStar
			allType = allType && (u.isStar || u.verb == 'T')
			allPtr = allPtr && (u.isStar || u.verb == 'p')
		}
		if allStar {
			return formatPlan{kind: opStar}
		}
		if allType {
			return formatPlan{kind: opType}
		}
		if allPtr && isPointerKind(t) {
			return formatPlan{kind: opPtrAddr}
		}
	}
	if hasTypeParam(t) {
		return formatPlan{why: fmt.Sprintf("%s mentions a type parameter, which may be instantiated with a type whose methods fmt would call", t)}
	}
	if isError(t) {
		hasW := !ov.known || slices.ContainsFunc(ov.uses, func(u verbUse) bool { return u.verb == 'w' })
		return formatPlan{kind: opError, hasW: hasW}
	}
	if isReflectValueType(t) {
		return formatPlan{why: "reflect.Value is unwrapped by fmt, which may run methods of the value it holds"}
	}
	if types.IsInterface(t) {
		return formatPlan{why: fmt.Sprintf("%s is an interface, which can hold a value with methods that fmt would call", t)}
	}
	// Concrete non-reflect.Value type.
	isErrImpl := types.Implements(t, errorType)
	isStrImpl := types.Implements(t, stringerType)
	isFmtImpl := implementsFormatter(t)
	isGoStrImpl := types.Implements(t, goStringerType)
	ptrKind := isPointerKind(t)

	// Check Formatter and GoStringer only for verbs that actually reach them.
	if isFmtImpl {
		callsFormatter := !ov.known
		if ov.known {
			for _, u := range ov.uses {
				if u.isStar || u.verb == 'T' || (u.verb == 'p' && ptrKind) {
					continue
				}
				if u.verb == 'w' && (!wrapErrs || !isErrImpl) {
					// Invalid %w hits badVerb with p.erroring=true, skipping Format().
					continue
				}
				callsFormatter = true
			}
		}
		if callsFormatter {
			return formatPlan{why: fmt.Sprintf("%s has a method Format, which fmt would call; of the methods fmt calls, only String and Error can be checked", t)}
		}
	}
	if isGoStrImpl {
		callsGoString := !ov.known || slices.ContainsFunc(ov.uses, func(u verbUse) bool { return !u.isStar && u.sharpV })
		if callsGoString {
			return formatPlan{why: fmt.Sprintf("%s has a method GoString, which fmt would call; of the methods fmt calls, only String and Error can be checked", t)}
		}
	}

	hasW := isErrImpl && (!ov.known || slices.ContainsFunc(ov.uses, func(u verbUse) bool { return u.verb == 'w' }))
	methodName := ""
	switch {
	case isErrImpl:
		methodName = "Error"
	case isStrImpl:
		methodName = "String"
	}

	callsMethod := false
	walksValue := false
	safePtrVerbs := ov.known
	active := fmtActive{formatter: true, goStringer: !ov.known, stringable: !ov.known}
	if !ov.known {
		callsMethod = methodName != ""
		walksValue = true
	} else {
		for _, u := range ov.uses {
			if u.isStar || u.verb == 'T' || (u.verb == 'p' && ptrKind) {
				continue
			}
			if methodName != "" && isStringableVerb(u, wrapErrs) {
				// handleMethods returns handled=true; printValue never runs.
				callsMethod = true
				continue
			}
			walksValue = true
			switch u.verb {
			case 'v', 'p', 'b', 'o', 'd', 'x', 'X':
			default:
				// fmtPointer calls badVerb (resetting depth to 0) on other verbs.
				safePtrVerbs = false
			}
			if u.sharpV {
				active.goStringer = true
			}
			if isStringableVerb(u, wrapErrs) {
				active.stringable = true
			}
		}
	}

	var call *fmtCall
	if callsMethod {
		sel := types.NewMethodSet(t).Lookup(nil, methodName)
		if sel == nil || len(sel.Index()) > 1 {
			return formatPlan{why: fmt.Sprintf("%s inherits %s from an embedded field, which verified code cannot check yet", t, methodName)}
		}
		method, ok := sel.Obj().(*types.Func)
		if !ok || isIfaceMethod(method) {
			return formatPlan{why: fmt.Sprintf("%s inherits %s from an embedded interface, which can hold arbitrary code", t, methodName)}
		}
		_, isPointer := t.Underlying().(*types.Pointer)
		_, pointerReceiver := types.Unalias(method.Type().(*types.Signature).Recv().Type()).(*types.Pointer)
		deref := isPointer && !pointerReceiver
		if deref {
			obj, ok := pointee(t)
			if !ok {
				return formatPlan{why: fmt.Sprintf("%s points to a type that verified code cannot dereference to call %s", t, methodName)}
			}
			if _, hasLayout := layoutOf(obj); !hasLayout {
				return formatPlan{why: fmt.Sprintf("%s points to a type that verified code cannot dereference to call %s", t, methodName)}
			}
		}
		call = &fmtCall{method: method, deref: deref}
	}

	if walksValue {
		if why := plainWalkReason(t, 0, false, true, safePtrVerbs, active, map[types.Type]bool{}); why != "" {
			if callsMethod {
				return formatPlan{why: fmt.Sprintf("%s has a method %s, and for verbs that do not call it fmt prints what it holds, where %s", t, methodName, why)}
			}
			return formatPlan{why: why}
		}
	}

	if callsMethod && !walksValue {
		return formatPlan{kind: opMethod, call: call, hasW: hasW}
	}
	if callsMethod && walksValue {
		// Unknown verb on a plain Stringer/Error: may call method or walk plain value.
		ptr, isPointer := t.Underlying().(*types.Pointer)
		ptrDeref := isPointer && isStructType(ptr.Elem())
		return formatPlan{kind: opPlain, call: call, hasW: hasW, walk: true, ptrDeref: ptrDeref}
	}
	// walksValue && !callsMethod.
	if ptr, isPointer := t.Underlying().(*types.Pointer); isPointer {
		if _, isStruct := ptr.Elem().Underlying().(*types.Struct); isStruct {
			return formatPlan{kind: opPlain, hasW: hasW, walk: true, ptrDeref: true}
		}
		return formatPlan{kind: opDirectPtr, hasW: hasW, walk: true}
	}
	return formatPlan{kind: opPlain, hasW: hasW, walk: true}
}

// formatMethod is the verb-independent form of classifyFormatArg (used when
// verbs are not known).
func formatMethod(t types.Type) (*fmtCall, string) {
	plan := classifyFormatArg(t, operandVerbs{}, false)
	return plan.call, plan.why
}

// checkFormattable refuses a value that the function named by who formats,
// when formatting it may run code nobody has checked, and returns the
// method that formatting it calls, if any; see checkFormatRuns. errorf is
// set for fmt.Errorf, which keeps what %w is given.
func (v *fnVerifier) checkFormattable(arg ast.Expr, who string, errorf bool, ov operandVerbs) formatPlan {
	t := v.info.TypeOf(arg)
	plan := classifyFormatArg(t, ov, errorf)
	if plan.kind == opError {
		// Formatting an error runs its methods, which known origin of
		// either kind makes harmless.
		if !v.knownError(v.bodyOrigins(), arg, -1) {
			v.unsupported(arg.Pos(), withDetail(rErrUnknown, "formatted"), fmt.Sprintf("formatting %s would run the methods of an error whose origin is not known; "+
				"only an error made by errors.New or fmt.Errorf, here or in a verified function, one that a contract vouches for, or one that holds a value of a type whose errors have a known origin, "+
				"can be formatted%s", types.ExprString(arg), v.originWhy(arg)))
		}
		return plan
	}
	if plan.why != "" {
		v.unsupported(arg.Pos(), rFormatCode, fmt.Sprintf("%s formats %s, a value of type %s, and that may run code nobody has checked: %s; "+
			"only numbers, booleans, strings, and slices and structs of them, pointers to such structs, errors of known origin, "+
			"and values whose String or Error method has a contract that modifies nothing can be formatted",
			who, types.ExprString(arg), t, plan.why))
	}
	if errorf && plan.hasW {
		if why := v.typedOriginWhy(t); why != "" {
			// %w would keep it in the tree of the new error, whose methods
			// would then not be the standard library's, unless they are those
			// of a type whose errors have a known origin (S4 of F33).
			v.unsupported(arg.Pos(), withDetail(rErrUnknown, "wrapped"), fmt.Sprintf("fmt.Errorf formats %s, a value of type %s, which is an error that %%w would wrap; "+
				"only an error of known origin can be wrapped, and errors of this type have none: %s", types.ExprString(arg), t, why))
		}
	}
	run := plan.call
	if run == nil {
		return plan
	}
	method := v.checkMethodCallee(arg, run.method)
	name := method.Name()
	fn := v.contractOf(method)
	if fn == nil {
		v.unsupported(arg.Pos(), rFormatCode, fmt.Sprintf("%s formats %s, and fmt would call %s, which has no contract; annotate %s with // @ annotations "+
			"so that it is verified, %s",
			who, types.ExprString(arg), run.method.FullName(), name, v.addEntryAdvice(run.method.FullName())))
	}
	// A contract that cannot be read is reported here; the path ends where
	// the methods are run, in checkFormatRuns.
	view := v.viewOf(fn)
	v.reportUnusable(arg.Pos(), view, v.calleeName(run.method))
	if view.cut {
		return plan
	}
	if len(fn.modifies) > 0 {
		v.unsupported(arg.Pos(), rFormatCode, fmt.Sprintf("%s formats %s, and fmt may call %s any number of times, which modifies memory; "+
			"only a String or Error method that modifies nothing can be run by formatting", who, types.ExprString(arg), run.method.FullName()))
	}
	if fn.trust != nil {
		v.noteUse(fn, arg.Pos())
		if recv := fn.obj.Type().(*types.Signature).Recv(); recv != nil {
			if fn.runs.get(recv) || fn.keeps.get(recv) != nil {
				v.noteEntriesIn(recv.Type(), arg.Pos())
			}
			if !fn.runs.get(recv) && fn.keeps.get(recv) == nil && holdsCode(recv.Type(), map[types.Type]bool{}) {
				v.unsupported(arg.Pos(), rHandUnknownCode, fmt.Sprintf("%s is formatted via %s, which is trusted, and is a value of type %s, which is or holds %s; "+
					"%s could run code through it that nobody has seen. If its contract holds whatever that code does, "+
					"list %s under runs in the contract if %s runs it only while the call lasts, or under keeps, with where it keeps it, "+
					"if it keeps it in a result or a parameter for later calls",
					types.ExprString(arg), fn.obj.FullName(), recv.Type(), heldCode(recv.Type(), map[types.Type]bool{}),
					fn.obj.Name(), recv.Name(), fn.obj.Name()))
			}
		}
	}
	return plan
}

// fmtRun is a call of a method that formatting makes: the operand as it
// was given, and its value then.
type fmtRun struct {
	call *fmtCall
	arg  ast.Expr
	val  value
	who  string
}

// checkFormatRuns proves, for each method that formatting calls, what it
// requires of its receiver, and the receiver's invariant, in the state in
// which the function that formats runs: at its call, or at a return for a
// deferred call. fmt and every such method write nothing a caller can see,
// so that is the state of every call fmt makes of the method, and it may
// make any number of them. Each counts as a call of the method for the
// variant of the function, and fmt calls a method with a value receiver
// through a pointer only when the pointer is not nil.
func (v *fnVerifier) checkFormatRuns(call *ast.CallExpr, runs []fmtRun, st *state, guard []*logic.Term) {
	for _, run := range runs {
		method := v.checkMethodCallee(run.arg, run.call.method)
		view := v.viewOf(v.contractOf(method))
		if view.cut {
			v.cut(st, guard)
			continue
		}
		fn := view.fn
		recvVar := fn.params[0]
		recv := run.val
		shown := types.ExprString(run.arg)
		name := run.call.method.Name()
		if run.call.deref {
			v.check(st, guard, logic.Ne(recv[0], logic.RefLit(0)), run.arg.Pos(),
				"%s formats %s and calls %s on what it points to, and %s may be nil", run.who, shown, name, shown)
			object, _ := pointee(v.info.TypeOf(run.arg))
			pointer := recv
			v.quietly(func() { recv = v.pointedIn(st, st.mem, object, pointer) })
		}
		args := map[*types.Var]value{recvVar: recv}
		v.quietly(func() {
			v.checkInvariants(st, guard, st.mem, recv, recvVar.Type(), run.arg.Pos(), "what "+run.who+" formats as "+shown)
			pre := &specEnv{v: v, sink: st, fn: fn, args: args, now: st.mem}
			for _, c := range fn.requires {
				v.checkClause(c, pre, st, guard, run.arg.Pos(), fmt.Sprintf("precondition of %s may not hold where %s formats %s", name, run.who, shown))
			}
			v.checkRecursion(fn, pre, st, guard, call)
		})
	}
}

// heldOperands returns the values the operands of a call of a trusted
// function with formats have now, for a deferred call that formats them
// later.
func (v *fnVerifier) heldOperands(call *ast.CallExpr, fn *funcInfo) map[ast.Expr]value {
	held := map[ast.Expr]value{}
	if fn.formatted != nil {
		_, args := v.formattedCallArgs(call, fn)
		for _, arg := range args {
			if val, ok := v.held[ast.Unparen(arg)]; ok {
				held[ast.Unparen(arg)] = val
			}
		}
	}
	return held
}

// formattedCallArgs returns the format expression (or nil) and the expressions
// a call gives the parameter that a trusted function formats, refusing a slice
// passed with ....
func (v *fnVerifier) formattedCallArgs(call *ast.CallExpr, fn *funcInfo) (ast.Expr, []ast.Expr) {
	var format ast.Expr
	var args []ast.Expr
	for _, passed := range v.bindCall(call, fn.obj.Type().(*types.Signature)) {
		switch {
		case passed.param == fn.format:
			format = passed.expr
		case passed.param != fn.formatted:
		case passed.spread:
			v.unsupported(passed.expr.Pos(), rFormatPack, fmt.Sprintf("%s formats what the slice %s holds, which can be anything; "+
				"list the values in the call instead, so that each is checked", fn.obj.Name(), types.ExprString(passed.expr)))
		case passed.packed:
			args = append(args, passed.pack...)
		default:
			args = append(args, passed.expr)
		}
	}
	return format, args
}

// fnFormatsShipped reports whether fn is a shipped trusted entry.
func fnFormatsShipped(fn *funcInfo) bool {
	return fn != nil && fn.trust != nil && fn.trust.file != nil && fn.trust.file.shipped
}

// formatRuns returns the methods that formatting what a call gives a
// trusted function will call, with the values given, once its arguments
// have been evaluated.
func (v *fnVerifier) formatRuns(call *ast.CallExpr, fn *funcInfo) []fmtRun {
	if fn.formatted == nil {
		return nil
	}
	format, args := v.formattedCallArgs(call, fn)
	ovs := callOperandVerbs(v.info, format, len(args), false, fnFormatsShipped(fn))
	var runs []fmtRun
	for i, arg := range args {
		plan := classifyFormatArg(v.info.TypeOf(arg), ovs[i], false)
		if plan.call != nil {
			runs = append(runs, fmtRun{call: plan.call, arg: arg, val: v.held[ast.Unparen(arg)], who: fn.obj.Name()})
		}
	}
	return runs
}

// fmtSlack is what a function that formats may build beyond what fmt
// prints: a logger's header and newline, or a prefix that a logging
// function of a project adds. What the name of a file in a logger's header
// takes beyond it is assumed, and so is the prefix of the standard logger,
// which code that is not verified sets.
const fmtSlack = 4096

// loggerPrefix is the longest prefix of a *log.Logger whose state ready
// holds, which log.New requires of its prefix. A method of such a logger
// that prints builds that much more than fmtSlack.
const loggerPrefix = 4096

// slackOf is what a function that formats may build beyond what fmt prints.
func slackOf(callee *types.Func) int64 {
	if sig, ok := callee.Type().(*types.Signature); ok && sig.Recv() != nil {
		if object, isPointer := pointee(sig.Recv().Type()); isPointer {
			if named, ok := types.Unalias(object).(*types.Named); ok && named.Obj().Pkg() != nil &&
				named.Obj().Pkg().Path() == "log" && named.Obj().Name() == "Logger" {
				return fmtSlack + loggerPrefix
			}
		}
	}
	return fmtSlack
}

// checkFormatAlloc proves that what a function builds from what it formats
// can be allocated: twice what fmtBound counts, plus fmtSlack, plus a page,
// since the buffer fmt writes into grows by append (see appendTo). format
// is the expression of the format, or nil, with its value; operands are the
// values formatted, as they were before they were converted to any. It
// returns the bound on what fmt writes when that bound counts all of it,
// and nil otherwise.
func (v *fnVerifier) checkFormatAlloc(st *state, guard []*logic.Term, call *ast.CallExpr, who string, slack int64, format ast.Expr, formatVal value, operands []fmtOperand) *logic.Term {
	spec := fmtSpec{line: true}
	if format != nil {
		if tv := v.info.Types[format]; tv.Value != nil && tv.Value.Kind() == constant.String {
			spec = constantSpec(constant.StringVal(tv.Value))
		} else {
			length := logic.Len(formatVal[0])
			spec = fmtSpec{verbs: length, length: length, width: fmtMaxWidth, precision: fmtMaxWidth, expands: true}
		}
	}
	size := fmtBound(spec, operands)
	bound := size.term()
	built := logic.Add(bound, logic.IntLit(slack))
	needed := logic.Add(logic.Mul(built, logic.IntLit(2)), logic.IntLit(1<<16))
	goal := logic.Le(needed, logic.BigLit(v.maxAlloc()))
	done := v.at(call.Pos())
	result, declared := v.sizedAttempt(st, guard, goal, call.Pos())
	done()
	if result != solver.Proved {
		v.report(call.Pos(), rObligation, "what %s builds from what it formats may be more than can be allocated%s%s%s", who, v.formatHint(st, guard, size, slack, format, formatVal),
			v.sizeNote(st, guard, goal), limitNote(result))
	}
	// A goal that only the declared memory proved is not assumed.
	if !declared {
		st.assume(logic.Implies(logic.And(guard...), goal))
	}
	if !size.complete {
		return nil
	}
	return bound
}

// formatHint says, for a bound that is not proved to fit, what would make
// it fit: a bound on each length it counts that the facts at the call do not
// bound already, and on a format that is not a constant, chosen so that the
// bound fits on this platform once the rest of it is counted.
func (v *fnVerifier) formatHint(st *state, guard []*logic.Term, size fmtSize, slack int64, format ast.Expr, formatVal value) string {
	// What the bound may be: half of what can be allocated, less a page
	// and what may be built beyond what fmt prints.
	room := new(big.Int).Sub(v.maxAlloc(), big.NewInt(1<<16))
	room.Rsh(room, 1).Sub(room, big.NewInt(slack))
	n := size.suggest(room.Int64())
	var clauses []string
	stated := true
	if !size.spec.line && size.spec.verbs.Op != logic.OpIntLit && !v.quickly(st, guard, logic.Le(logic.Len(formatVal[0]), logic.IntLit(fmtFormatHint))) {
		clause := fmt.Sprintf("|%s| <= %d", types.ExprString(format), fmtFormatHint)
		clauses = append(clauses, clause)
		stated = v.fromParameter(format) && v.requiresBounds(st, guard, clause, logic.Le(logic.Len(formatVal[0]), logic.IntLit(fmtFormatHint)))
	}
	seen := map[string]bool{}
	for _, l := range size.each.lens {
		bounded := logic.Le(l.length, logic.IntLit(n))
		if n == 0 || seen[l.name] || v.quickly(st, guard, bounded) {
			continue
		}
		seen[l.name] = true
		clause := fmt.Sprintf("|%s| <= %d", l.name, n)
		clauses = append(clauses, clause)
		stated = stated && l.param && v.requiresBounds(st, guard, clause, bounded)
	}
	switch {
	case len(clauses) == 0:
		return "; bound the lengths of the strings and slices it formats, and of a format that is not a constant"
	case stated:
		return "; bound what it formats, as in // @Requires " + strings.Join(clauses, " And ")
	}
	return "; it fits when " + strings.Join(clauses, " and ") + ", so check the lengths before the call, or bound what the values are made of"
}

// requiresBounds reports whether a clause, written as a Requires of the
// function and so read in the state on entry, would prove the goal here:
// it would not when the function assigned the parameter or wrote the memory
// the clause reads before this point.
func (v *fnVerifier) requiresBounds(st *state, guard []*logic.Term, text string, goal *logic.Term) bool {
	node, err := logic.ParseFormula(text)
	if err != nil {
		return false
	}
	var entry *logic.Term
	v.quietly(func() {
		entry, err = v.res.Formula(node, &specEnv{v: v, sink: st, fn: v.fn, args: v.entry, now: memory{}})
	})
	return err == nil && v.quickly(st, guard, logic.Implies(entry, goal))
}

// fromParameter reports whether an expression is a parameter of the
// function, or a field of one, which a Requires clause can name.
func (v *fnVerifier) fromParameter(e ast.Expr) bool {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			param, ok := v.info.Uses[x].(*types.Var)
			return ok && v.lit == nil && slices.Contains(v.fn.params, param)
		case *ast.SelectorExpr:
			e = x.X
		default:
			return false
		}
	}
}

// formatted returns an operand of formatting, with the value an expression
// had as it was converted, or nil for an expression that held one.
func (v *fnVerifier) formatted(st *state, e ast.Expr, held value, ov operandVerbs, wrapErrs bool) fmtOperand {
	if v.isNil(e) {
		// nil, which formats as <nil> or %!d(<nil>).
		plan := classifyFormatArg(types.Typ[types.UntypedNil], ov, wrapErrs)
		return fmtOperand{kind: plan.kind, t: types.Typ[types.UntypedNil]}
	}
	t := v.info.TypeOf(e)
	plan := classifyFormatArg(t, ov, wrapErrs)
	switch plan.kind {
	case opStar, opType, opPtrAddr, opDirectPtr, opMethod, opError:
		return fmtOperand{kind: plan.kind, t: t, assumed: plan.call != nil, name: types.ExprString(e), param: v.fromParameter(e)}
	}
	if held == nil {
		return fmtOperand{t: types.Typ[types.UntypedNil]}
	}
	if plan.ptrDeref {
		pointer := t.Underlying().(*types.Pointer)
		// fmt prints what the pointer points to, or <nil>, as it is now.
		var object value
		v.quietly(func() { object = v.pointedIn(st, st.mem, pointer.Elem(), held) })
		return fmtOperand{kind: opPlain, val: object, t: pointer.Elem(), pointer: true, assumed: plan.call != nil, name: types.ExprString(e), param: v.fromParameter(e)}
	}
	return fmtOperand{kind: opPlain, val: held, t: t, assumed: plan.call != nil, name: types.ExprString(e), param: v.fromParameter(e)}
}

// checkFormattedAlloc is checkFormatAlloc for a call of a trusted function
// whose entry lists formats, once its arguments have been evaluated, in the
// state where it runs; held gives the values the operands had as they were
// converted. What a pointer points to is read in that state.
func (v *fnVerifier) checkFormattedAlloc(st *state, guard []*logic.Term, call *ast.CallExpr, fn *funcInfo, args map[*types.Var]value, held map[ast.Expr]value) *logic.Term {
	if fn.formatted == nil {
		return nil
	}
	var format ast.Expr
	var argExprs []ast.Expr
	for _, passed := range v.bindCall(call, fn.obj.Type().(*types.Signature)) {
		switch {
		case passed.param == fn.format:
			format = passed.expr
		case passed.param == fn.formatted && passed.packed:
			argExprs = append(argExprs, passed.pack...)
		case passed.param == fn.formatted:
			argExprs = append(argExprs, passed.expr)
		}
	}
	ovs := callOperandVerbs(v.info, format, len(argExprs), false, fnFormatsShipped(fn))
	operands := make([]fmtOperand, len(argExprs))
	for i, e := range argExprs {
		operands[i] = v.formatted(st, e, held[ast.Unparen(e)], ovs[i], false)
	}
	var formatVal value
	if fn.format != nil {
		formatVal = args[fn.format]
	}
	return v.checkFormatAlloc(st, guard, call, fn.obj.Name(), slackOf(fn.obj), format, formatVal, operands)
}

// returnsFormatted reports whether a function is one of those of fmt
// documented to return the string they format: Sprintf, Sprint, and
// Sprintln.
func returnsFormatted(callee *types.Func) bool {
	if callee.Pkg() == nil || callee.Pkg().Path() != "fmt" {
		return false
	}
	switch callee.Name() {
	case "Sprintf", "Sprint", "Sprintln":
		return true
	}
	return false
}

// callFormatOperandsFor extracts the format expression (if any), formatted
// operand expressions, per-operand verb info, wrapErrs, and whether a variadic
// slice spread or multi-return tuple was passed for a formatting call with the
// given signature, entry, and errorf flag.
func (pv *pkgVerifier) callFormatOperandsFor(call *ast.CallExpr, sig *types.Signature, entry *trustEntry, errorf bool) (format ast.Expr, operands []ast.Expr, ovs []operandVerbs, wrapErrs, spread, ok bool) {
	if errorf {
		if len(call.Args) == 0 {
			return nil, nil, nil, true, false, true
		}
		if len(call.Args) == 1 {
			if _, multi := pv.info.TypeOf(call.Args[0]).(*types.Tuple); multi {
				return nil, call.Args, make([]operandVerbs, 1), true, true, true
			}
		}
		format = call.Args[0]
		if call.Ellipsis.IsValid() {
			if len(call.Args) > 1 {
				operands = call.Args[1:]
			}
			return format, operands, make([]operandVerbs, len(operands)), true, true, true
		}
		operands = call.Args[1:]
		return format, operands, callOperandVerbs(pv.info, format, len(operands), true, true), true, false, true
	}
	if entry == nil || len(entry.formats) == 0 || sig == nil {
		return nil, nil, nil, false, false, false
	}
	if len(call.Args) == 1 {
		if _, multi := pv.info.TypeOf(call.Args[0]).(*types.Tuple); multi {
			return nil, call.Args, make([]operandVerbs, 1), false, true, true
		}
	}
	params := paramsOf(sig)
	if pv.methodExpression(call) && sig.Recv() != nil {
		params = append([]*types.Var{sig.Recv()}, params...)
	}
	bound, matched := bindArgs(pv.info, call, params, sig.Variadic())
	if !matched {
		return nil, call.Args, make([]operandVerbs, len(call.Args)), false, true, true
	}
	for _, b := range bound {
		if b.param == sig.Recv() || !slices.ContainsFunc(entry.formats, func(f trustFormula) bool { return f.text == b.param.Name() }) {
			continue
		}
		if isString(b.param.Type()) && types.Identical(b.param.Type(), types.Typ[types.String]) {
			format = b.expr
			continue
		}
		if !isAnyParam(sig, b.param) {
			continue
		}
		if b.spread {
			spread = true
			operands = append(operands, b.expr)
			continue
		}
		if b.packed {
			operands = append(operands, b.pack...)
		} else {
			operands = append(operands, b.expr)
		}
	}
	if spread {
		return format, operands, make([]operandVerbs, len(operands)), false, true, true
	}
	shipped := entry.file != nil && entry.file.shipped
	return format, operands, callOperandVerbs(pv.info, format, len(operands), false, shipped), false, false, true
}

// callFormatOperands extracts the format expression (if any), formatted operand
// expressions, per-operand verb info, wrapErrs, and whether a variadic slice
// was spread into the formatted parameter for a static formatting call.
func (pv *pkgVerifier) callFormatOperands(call *ast.CallExpr) (format ast.Expr, operands []ast.Expr, ovs []operandVerbs, wrapErrs, spread, ok bool) {
	callee := pv.staticCalleeAt(call)
	if callee == nil {
		return nil, nil, nil, false, false, false
	}
	errorf := errorConstructor(callee) && callee.Name() == "Errorf"
	var entry *trustEntry
	if !errorf {
		entry = pv.entryFor(pv.originOf(callee).FullName())
	}
	return pv.callFormatOperandsFor(call, callee.Type().(*types.Signature), entry, errorf)
}

// formattedMethods returns the String and Error methods that a call may run
// by formatting what it is given: a call of fmt.Errorf, or of a trusted
// function whose entry lists formats. Such a call is a call of each of them,
// for recursion and for what may call through a value.
func (pv *pkgVerifier) formattedMethods(call *ast.CallExpr) []*types.Func {
	fmas := pv.formattedMethodArgs(call)
	if len(fmas) == 0 {
		return nil
	}
	methods := make([]*types.Func, len(fmas))
	for i, fm := range fmas {
		methods[i] = fm.method
	}
	return methods
}
