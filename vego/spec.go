package vego

import (
	"errors"
	"fmt"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/analysis"
	"maps"
	"math/big"
	"slices"
	"strings"

	"github.com/spachava753/laas/vego/internal/logic"
	"github.com/spachava753/laas/vego/internal/spans"
)

// specEnv gives meaning to the names in an annotation. In a contract, a
// parameter denotes the value passed in and what it referred to on entry, a
// primed path what it refers to on return, and a result the returned value.
// Inside a body, a name denotes the current value of the variable in scope.
type specEnv struct {
	v *fnVerifier
	// sink receives what is learned by reading memory; it may be nil.
	sink *state
	// fn is the function whose contract is read, and args and results the
	// values of its parameters and results. results is nil where results may
	// not be mentioned. given and givenPost replace what a parameter denotes,
	// plain and primed, by a ready-made term, and givenResults what a result
	// denotes.
	fn   *funcInfo
	args map[*types.Var]value
	// outs holds, for the contract of a recursive closure read on return,
	// the values of the captured variables it assigns, which x' names.
	outs         map[*types.Var]value
	results      []value
	given        map[*types.Var]*logic.Term
	givenPost    map[*types.Var]*logic.Term
	givenResults []*logic.Term
	// givenState replaces the state of a parameter or a result, plain or
	// primed, by a ready-made term, where given is set.
	givenState func(param *types.Var, state string, when logic.When) *logic.Term
	// givenRelation resolves fresh and within where given is set, which
	// otherwise cannot be read there; the tests of shipped entries answer
	// it from what they saw.
	givenRelation func(name string, paths []logic.Path) (*logic.Term, error)
	// givenSlice resolves cap(A) and A = nil of a parameter or a result,
	// and |m| of a map, where given is set; the tests of shipped entries
	// answer it from the real slice or map.
	givenSlice func(name string, last logic.Step, when logic.When) (*logic.Term, error)
	// givenLength resolves |b| of a parameter or a result that is an owner
	// with a length, where given is set; the tests of the shipped entries
	// of buffers answer it from the fields of the real value.
	givenLength func(v *types.Var, when logic.When) *logic.Term
	// givenPath, when set, answers a path through a parameter that the
	// tests of a shipped entry read from the real value, as |u.RawQuery|,
	// or returns nil to leave it to the rest.
	givenPath func(name string, steps []logic.Step, when logic.When) *logic.Term
	// now is the memory plain paths are read from, and post the memory
	// primed paths and results are read from, nil where there is none.
	now, post memory
	// oldMem, where set, is the memory old(p) reads a parameter p in, for
	// a requires under calls, where it is the memory at the call of the
	// trusted function; notOld holds the parameters old may not name
	// there, those of the function type. givenOld is what old(p) denotes
	// where given is set.
	oldMem   memory
	notOld   map[*types.Var]bool
	givenOld map[*types.Var]*logic.Term
	// before is the number below which everything that existed before the
	// call lies, for fresh.
	before *logic.Term
	// self and selfType are set for an invariant: names are the fields of
	// the struct self is, or points to.
	self     value
	selfType types.Type
	// st and pos are set inside a body: names are looked up in the scope at
	// pos and denote their values in st.
	st  *state
	pos token.Pos
	// applied holds, for each function parameter of a trusted contract
	// that its ensures applies, the sequence of what it returns for each
	// argument; see Apply.
	applied map[*types.Var]*logic.Term
	// packed holds, for a variadic parameter of a call written without
	// ..., the number of arguments its new slice holds, so that
	// fresh(result, readers) can name each of them.
	packed map[*types.Var]int
	// frames holds, for each quantifier being read, the state that gathers
	// the facts of its reads and the verifier's gatherer around it.
	frames []boundFrame
	// validFound, when set, receives the steps of each valid(x) read at
	// the formula's top level, outside any quantifier, with the memory
	// they are read in, for a frame (frames.go).
	validFound *[]validFound
}

// boundFrame is what OpenBound saves for one quantifier: its variables, the
// state that gathers the facts of its reads, and the gatherer around it.
type boundFrame struct {
	vars           []*logic.Term
	scratch, outer *state
}

// OpenBound starts gathering the facts of reads under a quantifier, in a
// function that lists a footprint: what a layer of memory keeps at the cell
// a bound variable names, what the types say of what is read there, and
// what the other parameters reach from it (O1 of the orchestrator's review
// of part 1). They hold in every state, and the quantifier takes them as
// premises and states them quantified on their own (Keep), so a fact about
// what the elements of a slice of pointers point to is kept across a write
// as it is at a read of one element.
func (e *specEnv) OpenBound(vars []*logic.Term) {
	frame := boundFrame{vars: vars, outer: e.v.boundSink}
	// Only a function whose other parameters are assumed apart from a
	// footprint it lists can use what is gathered, which is what a write
	// through that footprint keeps; elsewhere it would only cost.
	if e.sink != nil && e.v.listsFootprint() {
		outer := e.sink
		if e.v.boundSink != nil {
			outer = e.v.boundSink
		}
		frame.scratch = &state{brk: e.sink.brk, noted: map[string]bool{}, collecting: true, outer: outer}
	}
	e.frames = append(e.frames, frame)
	e.v.boundSink = frame.scratch
}

// CloseBound ends the gathering OpenBound started and returns the facts
// that mention the quantifier's variables. A fact that mentions only those
// of quantifiers around it goes to the one that binds them, and one that
// mentions none holds where the formula is read. A fact that mentions a
// variable no formula's quantifier binds, as one of the verifier's own
// quantifiers over the elements of a slice does, is left out: no
// quantifier here could hold it, and stating less is sound.
func (e *specEnv) CloseBound() []*logic.Term {
	frame := e.frames[len(e.frames)-1]
	e.frames = e.frames[:len(e.frames)-1]
	e.v.boundSink = frame.outer
	if frame.scratch == nil {
		return nil
	}
	outer := map[string]bool{}
	for _, f := range e.frames {
		for _, v := range f.vars {
			outer[v.Name] = true
		}
	}
	mine := map[string]bool{}
	for _, v := range frame.vars {
		mine[v.Name] = true
	}
	var here []*logic.Term
	for _, fact := range frame.scratch.hyps {
		ownBound, outerBound, stray := false, false, false
		walkBound(fact, func(name string) {
			switch {
			case mine[name]:
				ownBound = true
			case outer[name]:
				outerBound = true
			default:
				stray = true
			}
		})
		switch {
		case stray:
		case ownBound:
			here = append(here, fact)
		case outerBound:
			frame.outer.assume(fact)
		case e.sink != nil:
			e.sink.assume(fact)
		}
	}
	return here
}

// listsFootprint reports whether the function being verified lists in its
// Modifies a parameter whose footprint it writes: an interface value with a
// footprint, or a value that owns memory.
func (v *fnVerifier) listsFootprint() bool {
	if v.fn == nil {
		return false
	}
	for _, m := range v.fn.modifies {
		param := v.fn.paramNames[m.name]
		if param != nil && (isIface(param.Type()) && v.hasFootprint(param.Type()) || v.ownsMemory(param.Type())) {
			return true
		}
	}
	return false
}

// boundBefore makes what gathers the facts of reads under a quantifier
// state them, for a read of the memory before a call, with the bound on
// the objects that existed then, and returns what restores it. A value in
// that memory is a value of its type there, below that bound, which is
// true of the state before the call; with the bound after it, the fact
// would be a goal that an outcome of the existence check must meet (F43 of
// the review of O1), as the restatement of typedReads avoids for a read
// outside a quantifier.
func (e *specEnv) boundBefore(name string, when logic.When) func() {
	scratch := e.v.boundSink
	if scratch == nil || !scratch.collecting || e.before == nil || when == logic.Primed {
		return func() {}
	}
	if e.fn != nil {
		if _, isResult := e.fn.resultNames[name]; isResult {
			return func() {}
		}
	}
	saved := scratch.brk
	scratch.brk = e.before
	return func() { scratch.brk = saved }
}

// Keep states a fact that a quantifier made of the facts of its reads,
// where the formula is read. Only the outermost quantifier's is stated: a
// quantifier inside another has its facts as premises only, since stating
// them on their own nests a quantified fact in every quantified formula
// over pointers, which made a nested Requires cost past any limit (F44 of
// the review of O1), and what it would give, a fact kept across a write
// two quantifiers deep, is not proved at the default limit either way.
func (e *specEnv) Keep(fact *logic.Term) {
	if len(e.frames) > 0 || e.sink == nil {
		return
	}
	e.sink.assume(fact)
}

// walkBound calls visit with the name of each bound variable a term
// mentions that it does not bind itself.
func walkBound(t *logic.Term, visit func(name string)) {
	var walk func(t *logic.Term, inside map[string]bool)
	walk = func(t *logic.Term, inside map[string]bool) {
		if t.Op == logic.OpBound && !inside[t.Name] {
			visit(t.Name)
		}
		if (t.Op == logic.OpForall || t.Op == logic.OpExists) && len(t.Args) > 0 && t.Args[0].Op == logic.OpBound {
			inner := maps.Clone(inside)
			inner[t.Args[0].Name] = true
			for _, arg := range t.Args[1:] {
				walk(arg, inner)
			}
			return
		}
		for _, arg := range t.Args {
			walk(arg, inside)
		}
	}
	walk(t, map[string]bool{})
}

// Apply resolves f(x) in an ensures of a trusted contract, for a function
// parameter f with a contract under calls: what f returns for x, as the
// element x of a sequence that stands for f during the call. Any other
// name is a predicate.
func (e *specEnv) Apply(name string, args []*logic.Term) (*logic.Term, bool, error) {
	if e.fn == nil || e.fn.calls.len() == 0 {
		return nil, false, nil
	}
	param := e.fn.paramNames[name]
	cb := e.fn.calls.get(param)
	switch {
	case cb == nil:
		return nil, false, nil
	case !cb.applied:
		return nil, true, entryDefect{fmt.Errorf("%s cannot be applied here", name)}
	case e.results == nil && e.givenResults == nil:
		return nil, true, entryDefect{fmt.Errorf("%s(...) can only be used in ensures", name)}
	case len(args) != 1 || args[0].Sort != logic.Int:
		return nil, true, fmt.Errorf("%s takes one integer", name)
	}
	if e.applied == nil {
		e.applied = map[*types.Var]*logic.Term{}
	}
	if e.applied[param] == nil {
		sort, _ := sortOf(cb.sig.Results().At(0).Type())
		e.applied[param] = e.v.fresh("returns of "+name, logic.SeqOf(sort))
	}
	return logic.Select(e.applied[param], args[0]), true, nil
}

// Applies reports whether name is a function parameter with a contract
// under calls, which Apply gives a meaning; see logic.Applier.
func (e *specEnv) Applies(name string) bool {
	return e.fn != nil && e.fn.calls.len() > 0 && e.fn.calls.get(e.fn.paramNames[name]) != nil
}

var errNoValue = errors.New("value of unsupported type")

// errIncomparable is what a formula that compares values of a type
// argument meets at an instantiation where a formula cannot compare them,
// a struct; an ensures that an entry lists under compares is dropped there
// and nowhere else (calleeFormula).
var errIncomparable = errors.New("values that a formula cannot compare")

// incomparable is an error of reading a formula that is errIncomparable.
type incomparable struct{ error }

func (incomparable) Is(target error) bool { return target == errIncomparable }

// root resolves the name a path starts from. It returns either a value and
// its type or, for a constant, a finished term.
func (e *specEnv) root(name string) (val value, t types.Type, isResult bool, constant *logic.Term, err error) {
	if e.fn == nil {
		scope := e.v.scopeAt(e.pos)
		if scope == nil {
			return nil, nil, false, nil, fmt.Errorf("unknown name %s", name)
		}
		_, obj := scope.LookupParent(name, e.pos)
		if variable, ok := obj.(*types.Var); ok {
			if val := e.st.vals[variable]; val != nil {
				if e.v.boxed[variable] {
					// The variable lives in memory and holds a pointer to
					// its value.
					val = e.v.fetch(e.sink, e.now, ownPlace(e.v.cellsOf(storedAs(variable.Type()))), val[0], val[1])
				}
				return val, variable.Type(), false, nil, nil
			}
			return nil, nil, false, nil, fmt.Errorf("%s cannot be used in annotations: its type %s is not supported", name, variable.Type())
		}
		constant, err = e.v.constantNamed(obj, name)
		return nil, nil, false, constant, err
	}
	if param, ok := e.fn.paramNames[name]; ok {
		if e.args[param] == nil {
			return nil, nil, false, nil, fmt.Errorf("parameter %s has type %s, which cannot be used in a contract", name, param.Type())
		}
		return e.args[param], param.Type(), false, nil, nil
	}
	if index, ok := e.fn.resultNames[name]; ok {
		if e.results == nil {
			return nil, nil, false, nil, entryDefect{fmt.Errorf("result %s can only be used in Ensures", name)}
		}
		if e.results[index] == nil {
			return nil, nil, false, nil, errNoValue
		}
		return e.results[index], e.fn.results[index].Type(), true, nil, nil
	}
	constant, err = e.v.contractConstant(e.fn.spelling(), name)
	if err != nil {
		// A name that is no parameter, result, or constant is unknown
		// whatever the types of the parameters.
		err = entryDefect{err}
	}
	return nil, nil, false, constant, err
}

// packageVariable resolves a name that, with the field after it for a
// package name, is a package-level variable: one of this package, as
// ErrEmpty or limit, or of another, as io.EOF. It reports whether the name
// is one, and returns the steps after it. A contract keeps the meaning it
// had where it was written: a verified function sees the names of its
// file, an imported contract the variables its package recorded for its
// spellings, and a trusted contract the error variables of the function's
// own package by name and those of any package in the build by its path;
// see trustedErrorVariable. Only error variables may be named in a trusted
// contract or a contract of a type.
func (e *specEnv) packageVariable(name string, steps []logic.Step) (*types.Var, []logic.Step, bool, error) {
	var variable *types.Var
	rest := steps
	isResult := false
	if e.fn != nil {
		_, isResult = e.fn.resultNames[name]
	}
	switch {
	case e.fn == nil:
		scope := e.v.scopeAt(e.pos)
		if scope == nil {
			return nil, nil, false, nil
		}
		_, obj := scope.LookupParent(name, e.pos)
		variable, rest = e.v.packageVariableNamed(obj, steps)
	case e.fn.paramNames[name] != nil || isResult:
		return nil, nil, false, nil
	case e.fn.spelling().trust != nil:
		var err error
		variable, rest, err = e.trustedErrorVariable(name, steps)
		if err != nil {
			return nil, nil, true, err
		}
	case e.fn.spelling().imported != nil:
		imported := e.fn.spelling().imported
		spelled := name
		if len(steps) > 0 && steps[0].Field != "" {
			if key, ok := imported.Errors[name+"."+steps[0].Field]; ok {
				spelled, rest = name+"."+steps[0].Field, steps[1:]
				variable = e.v.lookupKey(key)
				if variable == nil {
					return nil, nil, true, fmt.Errorf("%s names %s, which is not known here", spelled, key)
				}
				break
			}
		}
		key, ok := imported.Errors[spelled]
		if !ok {
			return nil, nil, false, nil
		}
		if variable = e.v.lookupKey(key); variable == nil {
			return nil, nil, true, fmt.Errorf("%s names %s, which is not known here", spelled, key)
		}
	default:
		// A function type has no declaration of a function; its contract
		// is read where the type is declared.
		at := e.fn.spelling().obj.Pos()
		if decl := e.fn.spelling().decl; decl != nil {
			at = decl.Pos()
		}
		_, obj := e.v.pass.Pkg.Scope().Innermost(at).LookupParent(name, at)
		variable, rest = e.v.packageVariableNamed(obj, steps)
		if variable != nil && !isError(variable.Type()) && (e.fn.spelling().valueOf != nil || e.fn.spelling().methodOf != nil) {
			return nil, nil, true, fmt.Errorf("a contract of a function type or of a method of an interface cannot name the package-level variable %s yet",
				e.v.spelling(variable))
		}
	}
	if variable == nil {
		return nil, nil, false, nil
	}
	return variable, rest, true, nil
}

// trustedErrorVariable resolves a name in a trusted contract that is not a
// parameter or a result. A contract of a function means the same wherever it
// is used, whatever the package that declares the function imports, so a
// name is a package-level error variable of that package, and a name with a
// field after it is the variable of that name in the package of the build
// whose path is the name, as in io.EOF. A longer path is written in quotes;
// see Qualified.
func (e *specEnv) trustedErrorVariable(name string, steps []logic.Step) (*types.Var, []logic.Step, error) {
	if variable := errorVariableOf(e.fn.spelling().obj.Pkg().Scope().Lookup(name), ""); variable != nil {
		return variable, steps, nil
	}
	if len(steps) == 0 || steps[0].Field == "" {
		return nil, nil, nil
	}
	pkg := e.v.lookupPackage(name)
	if pkg == nil {
		return nil, nil, nil
	}
	variable := errorVariableOf(pkg.Scope().Lookup(steps[0].Field), "")
	if variable == nil {
		return nil, nil, fmt.Errorf("package %s has no package-level error variable %s", name, steps[0].Field)
	}
	return variable, steps[1:], nil
}

// Qualified resolves a variable named by the path of its package in quotes,
// which only a trusted contract may use, and only for a path that is not a
// Go identifier: io.EOF is written without quotes, and example.com, a path
// with a dot, with them.
func (e *specEnv) Qualified(path, name string, steps []logic.Step, when logic.When) (*logic.Term, error) {
	spelled := fmt.Sprintf("%q.%s", path, name)
	switch {
	case e.fn == nil || e.fn.spelling().trust == nil || e.selfType != nil:
		return nil, fmt.Errorf("%s: a package path in quotes can only be used in a trusted contract; name the package as the file imports it", spelled)
	case token.IsIdentifier(path):
		return nil, fmt.Errorf("%s: write %s.%s, without quotes", spelled, path, name)
	}
	pkg := e.v.lookupPackage(path)
	if pkg == nil {
		return nil, fmt.Errorf("%s: package %s is not in the build of this package", spelled, path)
	}
	variable := errorVariableOf(pkg.Scope().Lookup(name), "")
	if variable == nil {
		return nil, fmt.Errorf("%s: package %s has no package-level error variable %s", spelled, path, name)
	}
	return e.errorVariableTerm(variable, steps, when)
}

// errorVariableTerm returns the constant for a package-level error variable
// named in an annotation and followed by steps, which it cannot have.
func (e *specEnv) errorVariableTerm(variable *types.Var, rest []logic.Step, when logic.When) (*logic.Term, error) {
	switch {
	case len(rest) > 0 && rest[len(rest)-1].Len:
		return nil, fmt.Errorf("%s is an error and has no length", variable.Name())
	case len(rest) > 0:
		return nil, fmt.Errorf("%s is an error variable and has no fields or elements", variable.Name())
	case when != logic.Now:
		return nil, fmt.Errorf("%s is an error variable of a package, which cannot be primed or put in old()", variable.Name())
	}
	sentinel, why := e.v.sentinelTerm(e.sink, variable)
	if why != "" {
		return nil, errors.New(why)
	}
	return sentinel, nil
}

// packageErrorVariable returns the package-level error variable that an
// object is, or that its first step selects when it is a package name, and
// the steps after it.
func (v *fnVerifier) packageErrorVariable(obj types.Object, steps []logic.Step) (*types.Var, []logic.Step) {
	if variable, rest := v.packageVariableNamed(obj, steps); variable != nil && isError(variable.Type()) {
		return variable, rest
	}
	return nil, nil
}

// packageVariableNamed returns the package-level variable that an object
// is, or that its first step selects when it is a package name, and the
// steps after it.
func (v *fnVerifier) packageVariableNamed(obj types.Object, steps []logic.Step) (*types.Var, []logic.Step) {
	field := ""
	if _, isPackage := obj.(*types.PkgName); isPackage && len(steps) > 0 && steps[0].Field != "" {
		field, steps = steps[0].Field, steps[1:]
	}
	if variable := packageVariableOf(obj, field); variable != nil {
		return variable, steps
	}
	return nil, nil
}

// errorVariableOf returns the package-level error variable that an object
// is, or, when the object is a package name, the one of that package with
// the given name, or nil.
func errorVariableOf(obj types.Object, field string) *types.Var {
	if variable := packageVariableOf(obj, field); variable != nil && isError(variable.Type()) {
		return variable
	}
	return nil
}

// packageVariableOf returns the package-level variable that an object is,
// or, when the object is a package name, the one of that package with the
// given name, or nil.
func packageVariableOf(obj types.Object, field string) *types.Var {
	if pkgName, ok := obj.(*types.PkgName); ok {
		if field == "" {
			return nil
		}
		obj = pkgName.Imported().Scope().Lookup(field)
	} else if field != "" {
		return nil
	}
	variable, ok := obj.(*types.Var)
	if !ok || variable.Pkg() == nil || variable.Parent() != variable.Pkg().Scope() {
		return nil
	}
	return variable
}

// reached is what a path leads to.
type reached struct {
	val      value
	typ      types.Type
	mem      memory // the memory the path was read from
	sink     *state // where facts about what it leads to may be noted; nil if it depends on a quantified variable
	isResult bool
	hops     int
	constant *logic.Term // set instead of val for a constant
	// start is the value the path starts from and path its hops, which
	// the address of what it leads to is computed from; see address.
	start value
	path  []hop
}

// writtenIn returns the package the annotation was written in: the package
// of the function inside a body, that of the type for an invariant, and
// that of the contract otherwise; nil for a contract shipped with vego.
func (e *specEnv) writtenIn() *types.Package {
	switch {
	case e.selfType != nil:
		object := e.selfType
		if target, ok := pointee(object); ok {
			object = target
		}
		if named, ok := types.Unalias(object).(*types.Named); ok {
			return named.Obj().Pkg()
		}
		return e.v.pass.Pkg
	case e.fn == nil:
		return e.v.pass.Pkg
	}
	return e.fn.writtenIn()
}

// locate follows a path of an annotation through values and memory.
func (e *specEnv) locate(name string, steps []logic.Step, when logic.When) (reached, error) {
	return e.locateAt(name, steps, when, false)
}

// locateAt is locate. With throughPointer, a path that ends in a pointer to
// a struct reads memory, since what is asked of it is read where it points.
func (e *specEnv) locateAt(name string, steps []logic.Step, when logic.When, throughPointer bool) (reached, error) {
	if e.fn == nil && e.st != nil {
		if c := e.v.visitedAt(name, e.pos); c != nil {
			return reached{}, fmt.Errorf("%s is the set of keys that the loop has visited; a formula reads it only as |%s|, has(%s, k), and in Forall k in %s", name, name, name, name)
		}
		if c := e.v.snapshotAt(name, e.pos); c != nil {
			taken, ok := e.st.snapshots[c]
			switch {
			case when != logic.Now:
				return reached{}, fmt.Errorf("%s is a snapshot, which has one value; it cannot be primed or put in old()", name)
			case len(steps) > 0:
				return reached{}, fmt.Errorf("%s is a snapshot of an integer or a boolean, and has no fields or elements", name)
			case !ok:
				panic(fmt.Sprintf("vego: internal error: the snapshot %s is read where it was not taken", name))
			}
			return reached{constant: taken}, nil
		}
	}
	if when == logic.Old && e.fn == nil {
		if variable, rest, named, err := e.packageVariable(name, steps); named && err == nil && e.v.isAssigned(variable) {
			return e.locateAssigned(variable, rest, when)
		}
		if variable, rest, named, err := e.packageVariable(name, steps); named && err == nil && variable.Pkg() == e.v.pass.Pkg && e.v.isBoxedGlobal(variable) {
			return e.locateBoxed(variable, rest, when)
		}
		// Inside a body, old(x) is the value on entry of the function being
		// verified, which is how its own contract sees x.
		entry := &specEnv{v: e.v, sink: e.sink, fn: e.v.fn, args: e.v.entry, now: memory{}}
		param, isParam := e.v.fn.paramNames[name]
		if own := e.v.fn.ownParams; own != nil {
			// In a function literal verified on its own, old names its own
			// parameter, whatever the contract of its type calls it.
			param, isParam = own[name]
			renamed := *e.v.fn
			renamed.paramNames = own
			entry.fn = &renamed
		}
		if !isParam {
			return reached{}, fmt.Errorf("old(%s): %s is not a parameter", name, name)
		}
		// A variable declared in the body, such as a parameter of a
		// function literal, may hide the parameter here.
		if scope := e.v.scopeAt(e.pos); scope != nil {
			if _, obj := scope.LookupParent(name, e.pos); obj != param {
				return reached{}, fmt.Errorf("old(%s): %s here is not the parameter of %s but a variable that hides it; rename the variable",
					name, name, e.v.fn.obj.Name())
			}
		}
		return entry.locate(name, steps, logic.Now)
	}
	if e.selfType != nil {
		return e.locateField(name, steps, when)
	}
	if variable, rest, named, err := e.packageVariable(name, steps); named {
		switch {
		case err != nil:
			return reached{}, err
		case isError(variable.Type()):
			sentinel, err := e.errorVariableTerm(variable, rest, when)
			return reached{constant: sentinel}, err
		}
		return e.locateVariable(variable, rest, when)
	}
	if len(steps) > 0 && steps[0].Field != "" {
		// A constant of another package, as in s2.ErrSyntax.
		if constant, _, ok := e.qualifiedConst(name, steps[0].Field); ok {
			if len(steps) > 1 || when != logic.Now {
				return reached{}, fmt.Errorf("%s.%s is a constant and has no fields or elements, and cannot be primed or put in old()", name, steps[0].Field)
			}
			return reached{constant: constant}, nil
		}
	}
	if when == logic.Primed && e.fn != nil && e.fn.closure != nil {
		if variable := e.fn.paramNames[name]; variable != nil && slices.Contains(e.fn.closure.outputs, variable) {
			if e.outs == nil || e.post == nil {
				return reached{}, fmt.Errorf("%s' describes the value on return and is only allowed in Ensures", name)
			}
			hops, final, err := plan(variable.Type(), steps, e.writtenIn())
			if err != nil {
				return reached{}, fmt.Errorf("%s%v", name, err)
			}
			val := e.outs[variable]
			cur, ground := e.v.follow(e.sink, e.post, val, hops)
			found := reached{val: cur, typ: final, mem: e.post, hops: len(hops), start: val, path: hops, sink: e.sink}
			if !ground {
				found.sink = e.v.boundSink
			}
			return found, nil
		}
	}
	val, t, isResult, constant, err := e.root(name)
	switch {
	case err != nil:
		return reached{}, err
	case when == logic.Old && (isResult || constant != nil):
		return reached{}, fmt.Errorf("old(%s): %s is not a parameter", name, name)
	case constant != nil && len(steps) > 0:
		return reached{}, fmt.Errorf("%s is a constant and has no fields or elements", name)
	case constant != nil && when == logic.Primed:
		return reached{}, fmt.Errorf("%s' is not a program variable and cannot be primed", name)
	case constant != nil:
		return reached{constant: constant}, nil
	}
	hops, final, err := plan(t, steps, e.writtenIn())
	if err != nil {
		wrapped := fmt.Errorf("%s%v", name, err)
		if errors.Is(err, errIncomparable) && e.genericAt(name, steps) != nil {
			return reached{}, incomparable{wrapped}
		}
		return reached{}, wrapped
	}
	mem := e.now
	switch {
	case when == logic.Old && e.oldMem != nil:
		if param := e.fn.paramNames[name]; param == nil || e.notOld[param] {
			return reached{}, fmt.Errorf("old(%s): %s is not a parameter of %s", name, name, e.fn.obj.Name())
		}
		mem = e.oldMem
	case isResult && when == logic.Primed:
		return reached{}, fmt.Errorf("%s is a result and already denotes the state on return; drop the prime", name)
	case isResult:
		mem = e.post
	case when == logic.Primed && e.fn == nil:
		return reached{}, fmt.Errorf("%s' is only allowed in Ensures; inside a body %s already denotes the current value", name, name)
	case when == logic.Primed && e.post == nil:
		return reached{}, fmt.Errorf("%s' describes the state on return and is only allowed in Ensures", name)
	case when == logic.Primed:
		_, pointer := pointee(final)
		// A state of what a pointer points to, or of what an interface
		// value holds, lies in memory.
		if !reachesMemory(hops, final) && !(throughPointer && (pointer || isIface(final))) {
			return reached{}, fmt.Errorf("%s is passed by value, so only its value on entry is visible to callers; drop the prime", name)
		}
		mem = e.post
	}
	cur, ground := e.v.follow(e.sink, mem, val, hops)
	found := reached{val: cur, typ: final, mem: mem, isResult: isResult, hops: len(hops), start: val, path: hops}
	if !ground {
		found.sink = e.v.boundSink
	}
	if ground {
		found.sink = e.sink
	}
	return found, nil
}

// locateField follows a path of an invariant, which starts at a field of
// the value the invariant is stated of, or is a constant.
func (e *specEnv) locateField(name string, steps []logic.Step, when logic.When) (reached, error) {
	if when != logic.Now {
		return reached{}, fmt.Errorf("an invariant describes one state, so %s cannot be primed or put in old()", name)
	}
	hops, final, err := plan(e.selfType, append([]logic.Step{{Field: name}}, steps...), e.writtenIn())
	if err != nil {
		// A name that is a field stays a field, also when the field cannot
		// be used; only a name that is no field can be a constant.
		object := e.selfType
		if target, ok := pointee(object); ok {
			object = target
		}
		var home *types.Package
		if named, ok := types.Unalias(object).(*types.Named); ok {
			home = named.Obj().Pkg()
		}
		if found, _, _ := types.LookupFieldOrMethod(e.selfType, true, home, name); found != nil {
			return reached{}, errors.New(strings.TrimPrefix(err.Error(), "."))
		}
		if variable, _ := e.v.packageVariableNamed(e.v.pass.Pkg.Scope().Lookup(name), steps); variable != nil {
			if isError(variable.Type()) {
				return reached{}, fmt.Errorf("an invariant cannot name the error variable %s yet", name)
			}
			return reached{}, fmt.Errorf("an invariant cannot name the package-level variable %s yet", name)
		}
		constant, constErr := e.v.contractConstant(e.fn.spelling(), name)
		switch {
		case constErr != nil:
			return reached{}, fmt.Errorf("%s is neither a field of the type nor a constant", name)
		case len(steps) > 0:
			return reached{}, fmt.Errorf("%s is a constant and has no fields or elements", name)
		}
		return reached{constant: constant}, nil
	}
	cur, ground := e.v.follow(e.sink, e.now, e.self, hops)
	found := reached{val: cur, typ: final, mem: e.now, hops: len(hops), start: e.self, path: hops}
	if ground {
		found.sink = e.sink
	}
	return found, nil
}

// Path resolves a path of an annotation; see logic.Env. A path that ends in
// a slice of single values yields the sequence of its elements; one that
// ends in a struct, or in a slice of structs, has no value of its own.
func (e *specEnv) Path(name string, steps []logic.Step, when logic.When) (*logic.Term, error) {
	defer e.boundBefore(name, when)()
	steps, err := e.resolveSteps(steps)
	if err != nil {
		return nil, err
	}
	if last := len(steps) - 1; last >= 0 && steps[last].Holds != nil {
		return e.holdsPath(name, steps[:last], steps[last].Holds, when)
	}
	if last := len(steps) - 1; last >= 0 && steps[last].As != nil {
		return e.asPath(name, steps[:last], steps[last].As, when)
	}
	if e.fn == nil && e.st != nil {
		if c := e.v.visitedAt(name, e.pos); c != nil {
			return e.visitedPath(c, steps, when)
		}
	}
	if err := e.genericPath(name, steps); err != nil {
		return nil, err
	}
	if last := len(steps) - 1; last >= 0 && steps[last].ElemSize {
		return e.elemSize(name, steps[:last], when)
	}
	if e.givenPath != nil {
		if term := e.givenPath(name, steps, when); term != nil {
			return term, nil
		}
	}
	if _, ok := e.readyMade(name, when); ok && len(steps) == 1 && (steps[0].Keys || steps[0].Has) && e.givenSlice != nil {
		// The keys of a map a parameter or a result holds, which the
		// tests of shipped entries answer from the real map.
		return e.givenSlice(name, steps[0], when)
	}
	if last := len(steps) - 1; last >= 0 && steps[last].Keys {
		found, err := e.locate(name, steps[:last], when)
		switch {
		case err != nil:
			return nil, err
		case found.constant != nil || !isMap(found.typ):
			return nil, fmt.Errorf("%s is not a map, so a quantifier cannot range over its keys; it ranges over Z, an interval, or the keys of a map", spell(name, steps[:last]))
		}
		return keyPlaceholder(found.typ), nil
	}
	if last := len(steps) - 1; last >= 0 && steps[last].State != "" {
		return e.state(name, steps[:last], steps[last].State, when)
	}
	if e.fn != nil && e.fn.receiver != nil && e.fn.paramNames[name] == e.fn.receiver {
		example := "closed"
		if states := e.v.ifaceStatesOf(e.fn.receiver.Type()); len(states) > 0 {
			example = states[0].name
		}
		return nil, fmt.Errorf("%s names the receiver, which a contract can use only as the argument of a state, as in %s(%s), and in Modifies",
			name, example, name)
	}
	if last := len(steps) - 1; last >= 0 && (steps[last].Cap || steps[last].Nil || steps[last].Addr) {
		return e.sliceOrAddress(name, steps[:last], steps[last], when)
	}
	measured := len(steps) > 0 && steps[len(steps)-1].Len
	if measured {
		steps = steps[:len(steps)-1]
	}
	if asked := len(steps) > 0 && steps[len(steps)-1].Has; asked {
		// has(m, k): the path leads to the map, and the key is looked up.
		key := steps[len(steps)-1].Index
		found, err := e.locate(name, steps[:len(steps)-1], when)
		switch {
		case err != nil:
			return nil, err
		case found.constant != nil || !isMap(found.typ):
			return nil, fmt.Errorf("has(%s, ...): %s is not a map", spell(name, steps[:len(steps)-1]), spell(name, steps[:len(steps)-1]))
		case key.Sort != keyPlaceholder(found.typ).Sort:
			return nil, fmt.Errorf("has(%s, ...): the key has type %s, which is not what the map is indexed by", name, key.Sort)
		}
		sink := found.sink
		if hasBound(key) {
			// Under a quantifier over the keys, what holds of the map goes
			// to what gathers the quantifier's facts only for a map whose
			// values refer to memory, which a write through a footprint
			// may keep; see mapValue.
			sink = nil
			if _, elem := mapParts(found.typ); holdsMemory(elem) {
				sink = e.v.boundSink
			}
		}
		e.v.noteMap(sink, found.mem, found.typ, found.val[0], key)
		return e.v.mapHas(found.sink, found.mem, found.typ, found.val[0], key), nil
	}
	if e.givenLength != nil && measured && len(steps) == 0 && e.fn != nil {
		if param, ok := e.fn.paramNames[name]; ok && ownerLength(param.Type()) != nil {
			return e.givenLength(param, when), nil
		}
		if i, ok := e.fn.resultNames[name]; ok && ownerLength(e.fn.results[i].Type()) != nil {
			return e.givenLength(e.fn.results[i], when), nil
		}
	}
	if base, ok := e.readyMade(name, when); ok {
		if measured && len(steps) == 0 && !base.Sort.IsSeq() && e.givenSlice != nil {
			// The number of keys of a map.
			return e.givenSlice(name, logic.Step{Len: true}, when)
		}
		// A ready-made term stands for the parameter; it can only be indexed.
		for _, step := range steps {
			if step.Field != "" || !base.Sort.IsSeq() {
				return nil, fmt.Errorf("%s cannot be used this way here", name)
			}
			base = logic.Select(base, step.Index)
		}
		if measured && base.Sort.IsSeq() {
			base = logic.Len(base)
		}
		return base, nil
	}
	found, err := e.locateAt(name, steps, when, measured)
	switch {
	case err != nil:
		return nil, err
	case measured && found.constant == nil && isSlice(found.typ):
		return found.val[2], nil
	case measured && found.constant == nil && isString(found.typ):
		return logic.Len(found.val[0]), nil
	case measured && found.constant == nil && isArray(found.typ):
		return logic.IntLit(arrayLen(found.typ)), nil
	case measured && found.constant == nil && sliceLike(found.typ):
		return logic.IntLit(arrayLen(found.typ.Underlying().(*types.Pointer).Elem())), nil
	case measured && found.constant == nil && isMap(found.typ):
		return e.v.mapLen(found.sink, found.mem, found.typ, found.val[0]), nil
	case measured && found.constant == nil && ownerLength(found.typ) != nil:
		return e.ownerLength(found)
	case measured:
		return nil, fmt.Errorf("%s is not a slice, a string, a map, a strings.Builder, or a bytes.Buffer, and has no length", spell(name, steps))
	case found.constant != nil:
		return found.constant, nil
	}
	if isFunc(found.typ) {
		// A function value can only be compared with nil.
		return logic.FuncVal(found.val[0]), nil
	}
	if isIface(found.typ) {
		// So can an interface value: two that are not nil may hold the
		// same value under different references.
		return logic.IfaceVal(found.val[0]), nil
	}
	if _, single := sortOf(found.typ); single {
		return found.val[0], nil
	}
	if isArray(found.typ) {
		if !numberArray(found.typ) {
			return nil, fmt.Errorf("%s is an array of %s, which a formula cannot compare or use as a whole; index it and name a field", spell(name, steps), found.typ.Underlying().(*types.Array).Elem())
		}
		// An array is the sequence of its elements, compared element by
		// element; floats are not, since == of floats is not equality.
		if found.val[0].Sort == logic.FloatSeq {
			return nil, fmt.Errorf("%s is an array of floats, which a formula cannot compare or use as a whole; name its elements", spell(name, steps))
		}
		return found.val[0], nil
	}
	if array, isArrPtr := arrayPointer(found.typ); isArrPtr {
		if array.Len() == 0 {
			return logic.Pair(found.val[0], nil), nil
		}
		return logic.Pair(found.val[0], found.val[1]), nil
	}
	if object, isPointer := pointee(found.typ); isPointer {
		// Two pointers to values without size may or may not be equal, so
		// such a pointer can only be compared with nil.
		if mayBeZeroSized(object) {
			return logic.Pair(found.val[0], nil), nil
		}
		if len(found.val) == 3 {
			return logic.PairIn(found.val[0], found.val[1], found.val[2]), nil
		}
		return logic.Pair(found.val[0], found.val[1]), nil
	}
	if isSlice(found.typ) {
		if seq, ok := e.v.view(found.sink, found.mem, found.val, found.typ); ok {
			return seq, nil
		}
		err := fmt.Errorf("%s is a slice of %s; index it and name a field", spell(name, steps), elemType(found.typ))
		if gt := e.genericTypeAt(name, steps); gt != nil && isSlice(gt) && hasTypeParam(elemType(gt)) {
			return nil, incomparable{err}
		}
		return nil, err
	}
	if generic := e.genericAt(name, steps); generic != nil {
		return nil, incomparable{fmt.Errorf("a value of type %s, which is %s here, is a struct, and a formula cannot compare a struct or use it as a whole",
			generic.Obj().Name(), types.TypeString(found.typ, types.RelativeTo(e.v.pass.Pkg)))}
	}
	return nil, fmt.Errorf("%s is a %s; name one of its fields", spell(name, steps), found.typ)
}

// ownerLength returns the shipped declaration of what |x| is for a value
// of type t, a struct that owns memory or a pointer to one, when the
// declaration gives a length; nil otherwise.
func ownerLength(t types.Type) *ownsDecl {
	if object, isPointer := pointee(t); isPointer {
		t = object
	}
	if decl, _ := ownsDeclOf(t); decl != nil && decl.length != nil {
		return decl
	}
	return nil
}

// ownerLength resolves |x| of an owner, a struct or a pointer to one, by
// the length its declaration gives: a formula over the fields of the
// struct, read in the package of the type. The struct is read once, and
// the formula takes its fields from that value, so the pointer is not put
// into the term once per field read. What the declaration holds of every
// value is stated where the length is read, of a struct a pointer that is
// not nil points to.
func (e *specEnv) ownerLength(found reached) (*logic.Term, error) {
	decl := ownerLength(found.typ)
	object, isPointer := pointee(found.typ)
	self := found.val
	var notNil *logic.Term
	if isPointer {
		self = e.v.fetch(found.sink, found.mem, e.v.cellsOf(object), found.val[0], found.val[1])
		e.v.noteTyped(found.sink, self, object)
		notNil = logic.Lt(logic.IntLit(0), found.val[0])
	} else {
		object = found.typ
	}
	// The formula is read as of the type the declaration names, whose
	// fields lie as those of a type defined over it do.
	_, _, declared := ownsDeclared(object)
	env := &specEnv{v: e.v, sink: found.sink, fn: &funcInfo{}, now: found.mem, self: self, selfType: declared}
	length, err := e.v.res.IntTerm(decl.length, env)
	if err != nil {
		panic(fmt.Sprintf("vego: internal error: the length %q of %s cannot be read: %v", decl.lengthText, object, err))
	}
	for i, node := range decl.holds {
		held, err := e.v.res.Formula(node, env)
		if err != nil {
			panic(fmt.Sprintf("vego: internal error: %q, held by %s, cannot be read: %v", decl.holdsText[i], object, err))
		}
		if found.sink != nil {
			if notNil != nil {
				held = logic.Implies(notNil, held)
			}
			found.sink.assume(held)
		}
	}
	return length, nil
}

// growthHint returns, for a requires of a method of a buffer that bounds
// what it can grow to by MaxAlloc or MaxInt, a note that says what bound
// on each length it reads, and on each integer parameter it names, is
// enough, as in "; it holds when |b| <= 1000000000 and |s| <= 1000000000":
// the largest power of ten at which the clause holds on this platform.
// Nobody derives such a bound from 65536. It returns "" for any other
// clause.
func (v *fnVerifier) growthHint(c *clause, node *logic.Node, pre *specEnv, passed map[*types.Var]string) string {
	text := c.text[node.Start:node.End]
	if !strings.Contains(text, "MaxAlloc") && !strings.Contains(text, "MaxInt") {
		return ""
	}
	var names []string
	seen := map[string]bool{}
	var visit func(n *logic.Node)
	visit = func(n *logic.Node) {
		switch {
		case n.Kind == logic.NLen && len(n.Kids) == 1 && n.Kids[0].Kind == logic.NField:
			// The length of a field reached from a parameter, as
			// |u.RawQuery|.
			root, path := n.Kids[0], ""
			for root.Kind == logic.NField {
				path, root = "."+root.Name+path, root.Kids[0]
			}
			if root.Kind == logic.NIdent {
				if param, ok := pre.fn.paramNames[root.Name]; ok && !seen["|"+root.Name+path+"|"] {
					seen["|"+root.Name+path+"|"] = true
					names = append(names, "|"+passed[param]+path+"|")
				}
			}
			return
		case n.Kind == logic.NLen && len(n.Kids) == 1 && n.Kids[0].Kind == logic.NIdent:
			if param, ok := pre.fn.paramNames[n.Kids[0].Name]; ok && !seen["|"+n.Kids[0].Name+"|"] {
				seen["|"+n.Kids[0].Name+"|"] = true
				// The length of what &b points to is |b|.
				shown := passed[param]
				if inner, ok := strings.CutPrefix(shown, "(&"); ok && strings.HasSuffix(inner, ")") {
					shown = strings.TrimSuffix(inner, ")")
				} else {
					shown = strings.TrimPrefix(shown, "&")
				}
				names = append(names, "|"+shown+"|")
			}
			return
		case n.Kind == logic.NIdent:
			if param, ok := pre.fn.paramNames[n.Name]; ok && isInteger(param.Type()) && !seen[n.Name] {
				seen[n.Name] = true
				names = append(names, passed[param])
			}
		}
		for _, kid := range n.Kids {
			visit(kid)
		}
	}
	visit(node)
	if len(names) == 0 {
		return ""
	}
	for bound := new(big.Int).Exp(big.NewInt(10), big.NewInt(15), nil); bound.Cmp(big.NewInt(1)) > 0; bound.Div(bound, big.NewInt(10)) {
		env := &boundedEnv{specEnv: pre, bound: logic.BigLit(new(big.Int).Set(bound))}
		var term *logic.Term
		var err error
		v.quietly(func() { term, err = v.resolverOf(c).Formula(node, env) })
		if err != nil {
			return ""
		}
		if holds, known := groundHolds(term); known && holds {
			clauses := make([]string, len(names))
			for i, name := range names {
				clauses[i] = fmt.Sprintf("%s <= %s", name, bound)
				// What a call through prints writes is formatted, and no
				// formula names it (see prints.go).
				if strings.HasPrefix(name, "|[]byte(") && strings.HasSuffix(name, "(...))|") {
					clauses[i] = fmt.Sprintf("what is formatted is at most %s bytes, which the bound on formatting gives", bound)
				}
			}
			return "; it holds when " + strings.Join(clauses, " and ")
		}
	}
	return ""
}

// isInteger reports whether t is an integer type.
func isInteger(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Info()&types.IsInteger != 0
}

// boundedEnv reads every length of a parameter, and every integer
// parameter, as bound, for growthHint.
type boundedEnv struct {
	*specEnv
	bound *logic.Term
}

func (e *boundedEnv) Path(name string, steps []logic.Step, when logic.When) (*logic.Term, error) {
	if param, ok := e.fn.paramNames[name]; ok {
		fields := len(steps) > 1
		for _, step := range steps[:max(len(steps)-1, 0)] {
			fields = fields && step.Field != ""
		}
		switch {
		case len(steps) == 1 && steps[0].Len, fields && steps[len(steps)-1].Len:
			return e.bound, nil
		case len(steps) == 0 && isInteger(param.Type()):
			return e.bound, nil
		}
	}
	return e.specEnv.Path(name, steps, when)
}

// groundHolds decides a formula of integer literals, sums, products,
// comparisons, and conjunctions; known is false for anything else.
func groundHolds(t *logic.Term) (holds, known bool) {
	switch t.Op {
	case logic.OpTrue:
		return true, true
	case logic.OpFalse:
		return false, true
	case logic.OpAnd:
		for _, arg := range t.Args {
			if h, k := groundHolds(arg); !k || !h {
				return false, k
			}
		}
		return true, true
	case logic.OpNot:
		h, k := groundHolds(t.Args[0])
		return !h, k
	case logic.OpLe, logic.OpLt, logic.OpEq:
		a, ka := groundValue(t.Args[0])
		b, kb := groundValue(t.Args[1])
		if !ka || !kb {
			return false, false
		}
		switch t.Op {
		case logic.OpLe:
			return a.Cmp(b) <= 0, true
		case logic.OpLt:
			return a.Cmp(b) < 0, true
		}
		return a.Cmp(b) == 0, true
	}
	return false, false
}

// groundValue evaluates an integer term of literals, sums, negations, and
// products.
func groundValue(t *logic.Term) (*big.Int, bool) {
	switch t.Op {
	case logic.OpIntLit:
		return t.Value(), true
	case logic.OpNeg:
		a, k := groundValue(t.Args[0])
		if !k {
			return nil, false
		}
		return new(big.Int).Neg(a), true
	case logic.OpAdd, logic.OpMul:
		sum := big.NewInt(0)
		if t.Op == logic.OpMul {
			sum = big.NewInt(1)
		}
		for _, arg := range t.Args {
			a, k := groundValue(arg)
			if !k {
				return nil, false
			}
			if t.Op == logic.OpAdd {
				sum.Add(sum, a)
			} else {
				sum.Mul(sum, a)
			}
		}
		return sum, true
	}
	return nil, false
}

// genericTypeAt returns, in the contract of an instantiation of a generic
// function, the type that a path leads to in the generic signature, or nil.
func (e *specEnv) genericTypeAt(name string, steps []logic.Step) types.Type {
	if e.fn == nil || e.fn.genericTypes == nil {
		return nil
	}
	root, isParam := e.fn.paramNames[name]
	if index, isResult := e.fn.resultNames[name]; isResult && !isParam {
		root = e.fn.results[index]
	}
	t := e.fn.genericTypes[root]
	for _, step := range steps {
		switch {
		case step.Deref:
			p, ok := repType(t).(*types.Pointer)
			if !ok {
				return nil
			}
			t = p.Elem()
		case step.Field != "":
			cur := t
			if p, ok := repType(cur).(*types.Pointer); ok {
				cur = p.Elem()
			}
			obj, _, _ := types.LookupFieldOrMethod(cur, false, e.writtenIn(), step.Field)
			field, ok := obj.(*types.Var)
			if !ok {
				return nil
			}
			t = field.Type()
		default:
			switch u := coreType(t).(type) {
			case *types.Slice, *types.Array:
				t = u.(interface{ Elem() types.Type }).Elem()
			case *types.Map:
				t = u.Elem()
			default:
				return nil
			}
		}
	}
	return t
}

// genericAt returns, in the contract of an instantiation of a generic
// function, the type parameter that a path leads to in the generic
// signature, or nil.
func (e *specEnv) genericAt(name string, steps []logic.Step) *types.TypeParam {
	t := e.genericTypeAt(name, steps)
	if t == nil {
		return nil
	}
	param, _ := types.Unalias(t).(*types.TypeParam)
	return param
}

// genericPath refuses, in the contract of an instantiation of a generic
// function, a path that names a field, a state, or the address of a value
// whose type in the generic signature is a type parameter; see
// throughTypeParam.
func (e *specEnv) genericPath(name string, steps []logic.Step) error {
	if e.fn == nil || e.fn.genericTypes == nil {
		return nil
	}
	root, isParam := e.fn.paramNames[name]
	if index, isResult := e.fn.resultNames[name]; isResult && !isParam {
		root = e.fn.results[index]
	}
	if root == nil || e.fn.genericTypes[root] == nil {
		return nil
	}
	return throughTypeParam(name, e.fn.genericTypes[root], steps, e.v.stateNamed)
}

// elemSize resolves elemsize(A): the size in bytes of an element of the
// slice A on the target, which depends only on its type and reads nothing.
// For a slice of values of size zero it is 0.
func (e *specEnv) elemSize(name string, steps []logic.Step, when logic.When) (*logic.Term, error) {
	what := spell(name, steps)
	var t types.Type
	if _, ok := e.readyMade(name, when); ok {
		root, isParam := e.fn.paramNames[name]
		if index, isResult := e.fn.resultNames[name]; isResult && !isParam {
			root = e.fn.results[index]
		}
		_, final, err := plan(root.Type(), steps, e.writtenIn())
		if err != nil {
			return nil, fmt.Errorf("%s%v", name, err)
		}
		t = final
	} else {
		found, err := e.locate(name, steps, when)
		if err != nil {
			return nil, err
		}
		if found.constant == nil {
			t = found.typ
		}
	}
	if t == nil || !sliceLike(t) {
		return nil, fmt.Errorf("elemsize(%s): %s is not a slice or pointer to an array; elemsize is the size of an element", what, what)
	}
	return e.v.noteSizeTerm(e.sink, elemType(t)), nil
}

// sliceOrAddress resolves cap(A), A = nil for a slice A, and &x.f: the
// capacity, whether the slice is nil, as code's A == nil asks it, and the
// address of a struct that the path reaches through memory.
func (e *specEnv) sliceOrAddress(name string, steps []logic.Step, last logic.Step, when logic.When) (*logic.Term, error) {
	what := spell(name, steps)
	if _, ok := e.readyMade(name, when); ok {
		if e.givenSlice != nil && len(steps) == 0 && !last.Addr {
			return e.givenSlice(name, last, when)
		}
		if last.Nil {
			return nil, logic.NotSlice
		}
		return nil, fmt.Errorf("%s cannot be used this way here", name)
	}
	found, err := e.locate(name, steps, when)
	switch {
	case err != nil:
		return nil, err
	case last.Nil && found.constant == nil && isString(found.typ):
		return nil, fmt.Errorf("%s is a string, which is never nil; compare |%s| with 0", what, what)
	case last.Nil && (found.constant != nil || !isSlice(found.typ)):
		return nil, logic.NotSlice
	case last.Nil:
		e.v.noteNamed(found.val[0], " = nil")
		return isNilRef(found.val), nil
	case last.Cap && found.constant == nil && ownerLength(found.typ) != nil:
		owner := found.typ
		if object, isPointer := pointee(owner); isPointer {
			owner = object
		}
		return nil, fmt.Errorf("cap(%s): %s is a %s, whose capacity no contract speaks of; its length |%s| is what bounds what it can grow to",
			what, what, types.TypeString(owner, nil), what)
	case last.Cap && found.constant == nil && sliceLike(found.typ) && !isSlice(found.typ):
		array, _ := arrayPointer(found.typ)
		return logic.IntLit(array.Len()), nil
	case last.Cap && (found.constant != nil || !isSlice(found.typ)):
		return nil, fmt.Errorf("cap(%s): %s is not a slice; only a slice has a capacity", what, what)
	case last.Cap:
		e.v.noteNamed(found.val[3], "")
		return found.val[3], nil
	}
	return e.address(what, found)
}

// noteNamed records that a formula names the capacity of a slice, or
// compares it with nil: the search for an input on which a contract forces
// success then also tries slices with more capacity than length, or nil
// ones; see addSlice. What is recorded is the constant the part was read
// from: the part itself for a slice the function holds, and the region for
// one that lies in memory, as a field behind a pointer or an element does,
// which is the name the sample gives that part.
func (v *fnVerifier) noteNamed(part *logic.Term, how string) {
	for part.Op == logic.OpSelect {
		part = part.Args[0]
	}
	if part.Op != logic.OpConst {
		return
	}
	if v.namedInFormulas == nil {
		v.namedInFormulas = map[string]bool{}
	}
	v.namedInFormulas[part.Name+how] = true
}

// address returns the pointer to what a path leads to, as code's &x.f
// computes it: the allocation and position of the struct or element that
// the last pointer or slice of the path leads into, and the offsets of the
// fields selected in it since. Nothing is read beyond that pointer or
// slice, and nothing is checked: for a nil pointer it is a pointer with the
// allocation 0, which is nil, where Go would panic.
func (e *specEnv) address(what string, found reached) (*logic.Term, error) {
	_, isStruct := repType(found.typ).(*types.Struct)
	if found.constant != nil || !isStruct {
		return nil, fmt.Errorf("&%s: %s has type %s, and & gives only pointers to structs", what, what, found.typ)
	}
	ref, at, inMemory := e.location(found)
	if !inMemory {
		return nil, fmt.Errorf("&%s: %s is not reached through a pointer or an element of a slice, so it has no address a formula can name", what, what)
	}
	if mayBeZeroSized(found.typ) {
		// Two pointers to values without size may or may not be equal, as
		// for a pointer read from memory.
		return logic.Pair(ref, nil), nil
	}
	return logic.Pair(ref, at), nil
}

// location returns the allocation and the byte position of what a path
// leads to, and reports whether it lies in memory: reached through a
// pointer or an element of a slice.
func (e *specEnv) location(found reached) (ref, position *logic.Term, inMemory bool) {
	cur, ground := found.start, true
	var at *logic.Term
	var offset int64
	for i, h := range found.path {
		reads := e.sink
		if !ground {
			reads = e.v.boundSink
		}
		object, viaPointer := pointee(h.from)
		switch {
		case h.field >= 0 && viaPointer:
			ref, at, offset, inMemory = cur[0], cur[1], e.v.fieldOffset(object, h.field), true
		case h.field >= 0:
			offset += e.v.fieldOffset(h.from, h.field)
		case sliceLike(h.from):
			ref, at, offset, inMemory = cur[0], e.v.elementAt(cur, h.from, h.index), 0, true
		case isArray(h.from) && structArray(h.from):
			if inMemory {
				size := e.v.slotSpan(h.from.Underlying().(*types.Array).Elem())
				at = logic.Add(at, logic.Add(logic.IntLit(offset), logic.Mul(h.index, logic.IntLit(size))))
				offset = 0
			}
		default:
			inMemory = false
		}
		if i < len(found.path)-1 {
			next, _ := e.v.follow(reads, found.mem, cur, found.path[i:i+1])
			cur = next
			ground = ground && (h.index == nil || !hasBound(h.index))
		}
	}
	if !inMemory {
		return nil, nil, false
	}
	return ref, logic.Add(at, logic.IntLit(offset)), true
}

// arraySlice turns an operand of apart or within that is an array in
// memory, a field of a struct reached through a pointer or an element of
// a slice, into the slice of the whole array, which shares its cells.
func (e *specEnv) arraySlice(found reached, spelled string) (reached, error) {
	if found.constant != nil || !isArray(found.typ) {
		return found, nil
	}
	ref, at, inMemory := e.location(found)
	if !inMemory {
		return found, fmt.Errorf("%s is an array that is not reached through a pointer or an element of a slice, so no slice shares its memory", spelled)
	}
	n := logic.IntLit(arrayLen(found.typ))
	start := at
	if !structArray(found.typ) {
		start = e.v.cellsOf(found.typ)[0].start(at)
	}
	found.val, found.typ = value{ref, start, n, n}, types.NewSlice(found.typ.Underlying().(*types.Array).Elem())
	return found, nil
}

// state resolves name(x) for a state of a struct, read from the value x or
// where the pointer x points; see stateDecl.
func (e *specEnv) state(name string, steps []logic.Step, state string, when logic.When) (*logic.Term, error) {
	if (state == "ends" || state == "unread") && !e.v.stateNamed(state) {
		return e.readerGhost(name, steps, state, when)
	}
	if !e.v.stateNamed(state) {
		return nil, &logic.NoState{}
	}
	what := spell(name, steps)
	if e.givenState != nil && e.fn != nil && len(steps) == 0 {
		if param, isParam := e.fn.paramNames[name]; isParam {
			if t := e.givenState(param, state, when); t != nil {
				return t, nil
			}
		}
		if index, isResult := e.fn.resultNames[name]; isResult {
			if t := e.givenState(e.fn.results[index], state, when); t != nil {
				return t, nil
			}
		}
	}
	found, err := e.locateAt(name, steps, when, true)
	switch {
	case err != nil:
		return nil, err
	case found.constant != nil:
		return nil, &logic.NoState{Msg: fmt.Sprintf("%s(%s): %s is a constant and has no state", state, what, what)}
	case isIface(found.typ):
		return e.ifaceState(what, found.typ, found.val[0], found.sink, found.mem, state)
	}
	object, viaPointer := pointee(found.typ)
	if !viaPointer {
		object = found.typ
	}
	var decls []stateDecl
	if u, isStruct := object.Underlying().(*types.Struct); isStruct {
		decls = statesOf(u)
	}
	index := slices.IndexFunc(decls, func(d stateDecl) bool { return d.name == state })
	if index < 0 && viaPointer && e.v.pointerReceiverChanger(found.typ) {
		if why := e.v.pointerStatesWhy(found.typ); why != "" {
			return nil, fmt.Errorf("%s(%s): the states of what %s points to are not kept: %s", state, what, what, why)
		}
		// A state that an interface the pointer's type implements declares,
		// which is about what the pointer points to (S0b of F34).
		var named []ifaceState
		for _, s := range e.v.pointerStates(found.typ) {
			if s.name == state {
				named = append(named, s)
			}
		}
		switch {
		case len(named) > 1:
			return nil, fmt.Errorf("%s(%s) is ambiguous: %s has the state %s of %s and of %s", state, what, found.typ,
				state, named[0].owner.Name(), named[1].owner.Name())
		case len(named) == 1:
			e.v.notePointerKey(found.sink, found.val)
			return e.v.fetch(found.sink, found.mem, []cell{stateCell}, pkey(found.val), named[0].position())[0], nil
		}
	}
	if index < 0 {
		has := "no states"
		if len(decls) == 1 {
			has = "the state " + decls[0].name
		}
		if len(decls) > 1 {
			names := make([]string, len(decls))
			for i, d := range decls {
				names[i] = d.name
			}
			has = "the states " + strings.Join(names, ", ")
		}
		return nil, &logic.NoState{Msg: fmt.Sprintf("%s(%s): %s is a %s, which has %s", state, what, what, found.typ, has)}
	}
	leaves, _ := layoutOf(object)
	position := len(leaves) - len(decls) + index
	if !viaPointer {
		return found.val[position], nil
	}
	return e.v.fetch(found.sink, found.mem, e.v.cellsOf(object)[position:position+1], found.val[0], found.val[1])[0], nil
}

// stateNamed reports whether some type that the package can see has a
// state of the name: a struct or interface of the shipped files, an
// interface of the project's trust file, of this package, or of a package
// it is built with.
func (pv *pkgVerifier) stateNamed(name string) bool {
	if stateNamed(name) || (pv.projectTrust != nil && slices.ContainsFunc(slices.Collect(maps.Values(pv.projectTrust.states)),
		func(decls []stateDecl) bool {
			return slices.ContainsFunc(decls, func(d stateDecl) bool { return d.name == name })
		})) {
		return true
	}
	if pv.importedStateNames == nil {
		pv.importedStateNames = map[string]bool{}
		var facts []analysis.ObjectFact
		if pv.pass.AllObjectFacts != nil {
			facts = pv.pass.AllObjectFacts()
		}
		built := map[*types.Package]bool{}
		var visit func(pkg *types.Package)
		visit = func(pkg *types.Package) {
			if !built[pkg] {
				built[pkg] = true
				for _, imported := range pkg.Imports() {
					visit(imported)
				}
			}
		}
		visit(pv.pass.Pkg)
		for _, fact := range facts {
			if states, ok := fact.Fact.(*stateFact); ok && built[fact.Object.Pkg()] {
				for _, n := range states.Names {
					pv.importedStateNames[n] = true
				}
			}
		}
	}
	for _, states := range pv.ownStates {
		if slices.ContainsFunc(states, func(s ifaceState) bool { return s.name == name }) {
			return true
		}
	}
	return pv.importedStateNames[name]
}

// stateNamed reports whether some type has a state of the name in the
// shipped files.
func stateNamed(name string) bool {
	for _, byType := range shippedStates() {
		for _, decls := range byType {
			if slices.ContainsFunc(decls, func(d stateDecl) bool { return d.name == name }) {
				return true
			}
		}
	}
	return false
}

// readyMade returns the term that was given for a parameter or a result in
// place of a value, if one was.
func (e *specEnv) readyMade(name string, when logic.When) (*logic.Term, bool) {
	if e.fn == nil || e.given == nil {
		return nil, false
	}
	if index, isResult := e.fn.resultNames[name]; isResult && index < len(e.givenResults) {
		return e.givenResults[index], true
	}
	param, isParam := e.fn.paramNames[name]
	if !isParam || e.given[param] == nil {
		return nil, false
	}
	if when == logic.Primed {
		return e.givenPost[param], e.givenPost[param] != nil
	}
	if when == logic.Old && e.givenOld != nil {
		return e.givenOld[param], e.givenOld[param] != nil
	}
	return e.given[param], true
}

// reachesMemory reports whether a path reads anything from memory, which is
// the only thing that can differ between entry and return for a parameter.
func reachesMemory(hops []hop, final types.Type) bool {
	for _, h := range hops {
		if _, viaPointer := pointee(h.from); viaPointer || h.deref || (h.field < 0 && (sliceLike(h.from) || isMap(h.from))) {
			return true
		}
	}
	return isSlice(final) || isMap(final)
}

// Relation resolves fresh(x) and within(a, b); see logic.Env.
func (e *specEnv) Relation(name string, paths []logic.Path) (*logic.Term, error) {
	if e.given != nil && e.givenRelation != nil {
		return e.givenRelation(name, paths)
	}
	if e.given != nil {
		return nil, fmt.Errorf("%s cannot be used here", name)
	}
	if name == "valid" {
		return e.valid(paths[0])
	}
	found := make([]reached, len(paths))
	var spreadPaths []int
	for i, path := range paths {
		var err error
		if err := e.genericPath(path.Root, path.Steps); err != nil {
			return nil, err
		}
		if found[i], err = e.locate(path.Root, path.Steps, path.When); err != nil {
			return nil, err
		}
		spelled := spell(path.Root, path.Steps)
		if name == "apart" || name == "within" {
			if found[i], err = e.arraySlice(found[i], spelled); err != nil {
				return nil, err
			}
		}
		_, isPointer := pointee(found[i].typ)
		switch {
		case name == "fresh" && i > 0 && found[i].constant == nil && isSlice(found[i].typ) && isIface(elemType(found[i].typ)) && e.v.hasFootprint(elemType(found[i].typ)):
			// Of a slice of such values, as io.MultiReader keeps, it is
			// said only where a call packs its arguments into the slice, so
			// that the slice's elements are known: there it is a finite
			// statement, one footprint for each.
			if !slices.Contains(spreadPaths, i) {
				spreadPaths = append(spreadPaths, i)
			}
			continue
		case name == "fresh" && i > 0:
			// What the first argument refers to may lie in the footprints
			// of the others, which are interface values that have one.
			if found[i].constant != nil || !isIface(found[i].typ) || !e.v.hasFootprint(found[i].typ) {
				return nil, fmt.Errorf("fresh(%s, %s): %s is not an interface value whose methods write behind it, so it has no footprint for %s to lie in",
					spell(paths[0].Root, paths[0].Steps), spelled, spelled, spell(paths[0].Root, paths[0].Steps))
			}
			continue
		case name == "within" && i == 1 && found[i].constant == nil && isIface(found[i].typ):
			// Within an interface value is within its footprint.
			if !e.v.hasFootprint(found[i].typ) {
				return nil, fmt.Errorf("within(%s, %s): %s is an interface value whose methods write nothing behind it, so nothing lies within it",
					spell(paths[0].Root, paths[0].Steps), spelled, spelled)
			}
			if isIface(found[0].typ) {
				return nil, fmt.Errorf("within(%s, %s): %s is an interface value, and what lies within another one's footprint can be said only of a pointer, a slice, or a map",
					spell(paths[0].Root, paths[0].Steps), spelled, spell(paths[0].Root, paths[0].Steps))
			}
			continue
		case name == "within" && i == 0 && isMap(found[i].typ) && len(paths) == 2:
			// A map lies within a footprint, which holds it whole; whether
			// the second path is one is checked once it is read.
			continue
		case name == "apart" && found[i].constant == nil && isPointer:
			// A pointer to a number, a boolean, or a string against a
			// pointer to a struct, a slice, or another such pointer (F42);
			// a pair without one is refused below.
		case name == "apart" && (found[i].constant != nil || !sliceLike(found[i].typ)):
			return nil, fmt.Errorf("apart(%s, ...): %s is not a slice, a pointer to an array, or a pointer to a number, a boolean, or a string; apart says that two slices share no memory, "+
				"or that such a pointer does not point into a struct, a slice, or where another one points", spelled, spelled)
		case name == "apart":
		case name == "fresh" && found[i].constant == nil && isIface(found[i].typ):
			// The states of an interface value lie at its home, which
			// is new when what it holds is.
		case found[i].constant != nil || (!isPointer && !sliceLike(found[i].typ) && !isMap(found[i].typ)):
			if name == "fresh" {
				return nil, fmt.Errorf("fresh(%s): %s is not a pointer, a slice, a map, or an interface value", spelled, spelled)
			}
			return nil, fmt.Errorf("%s(%s): %s is not a pointer, a slice, or a map", name, spelled, spelled)
		case name == "within" && isMap(found[i].typ):
			return nil, fmt.Errorf("within(%s): %s is a map, and nothing lies within a map or holds one", spelled, spelled)
		}
	}
	if len(spreadPaths) > 0 {
		// A slice of writers or readers stands for its elements where a
		// call packed them. Anywhere else, in the checks of the entry
		// itself, its length is unknown, and the clause says nothing of
		// where the footprint lies; a call that hands a slice whole sees
		// it so too, and the write through what it returns is refused
		// (decided by the orchestrator).
		var ys []reached
		known := true
		for i := 1; i < len(found); i++ {
			if !slices.Contains(spreadPaths, i) {
				ys = append(ys, found[i])
				continue
			}
			param := e.fn.paramNames[paths[i].Root]
			n, packed := e.packed[param]
			if !packed || len(paths[i].Steps) > 0 || param == nil {
				known = false
				break
			}
			for k := range n {
				elem, err := e.locate(paths[i].Root, []logic.Step{{Index: logic.IntLit(int64(k))}}, paths[i].When)
				if err != nil {
					return nil, err
				}
				ys = append(ys, elem)
			}
		}
		if e.fn == nil || e.before == nil || e.post == nil || !found[0].isResult || len(paths[0].Steps) > 0 || !isIface(found[0].typ) {
			return nil, fmt.Errorf("fresh(%s, %s): a slice of interface values can hold the footprint only of a result that is an interface value, in an Ensures",
				spell(paths[0].Root, paths[0].Steps), spell(paths[spreadPaths[0]].Root, paths[spreadPaths[0]].Steps))
		}
		if !known {
			// What the result holds is new; where its footprint lies is
			// not said.
			return logic.Or(isNilRef(found[0].val), logic.And(logic.Le(e.before, home(found[0].val[0])), logic.Le(e.before, skey(found[0].val[0])))), nil
		}
		// A pack of no arguments is nil, whose elements have no
		// footprints, and the result's footprint is then new.
		found = append(found[:1], ys...)
	}
	first := found[0].val
	if name == "apart" {
		if obj0, isPtr0 := pointee(found[0].typ); isPtr0 && hasTypeParam(obj0) && mayBeZeroSized(obj0) {
			return nil, fmt.Errorf("apart(%s, %s): %s points to a value whose size may be zero, so apart is not supported",
				spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps), spell(paths[0].Root, paths[0].Steps))
		}
		if obj1, isPtr1 := pointee(found[1].typ); isPtr1 && hasTypeParam(obj1) && mayBeZeroSized(obj1) {
			return nil, fmt.Errorf("apart(%s, %s): %s points to a value whose size may be zero, so apart is not supported",
				spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps), spell(paths[1].Root, paths[1].Steps))
		}
	}
	if name == "apart" && (isSinglePointer(found[0].typ) || isSinglePointer(found[1].typ)) {
		return e.v.singleApart(found[0], found[1], spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps))
	}
	if name == "apart" && (!sliceLike(found[0].typ) || !sliceLike(found[1].typ)) {
		return nil, fmt.Errorf("apart(%s, %s): apart says that two slices share no memory, or that a pointer to a number, a boolean, or a string does not point "+
			"into a struct, a slice, or where another one points; of two pointers to structs it is not supported yet",
			spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps))
	}
	if name == "apart" {
		// What two slices may reach, up to their capacities, does not
		// meet: the assumption made of slice parameters, by the same term.
		a, b := elemType(found[0].typ), elemType(found[1].typ)
		if typeKey(a) != typeKey(b) {
			if hasTypeParam(a) || hasTypeParam(b) {
				return nil, fmt.Errorf("apart(%s, %s): apart between slices of %s and %s is not supported when a type parameter is involved",
					spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps),
					types.TypeString(a, types.RelativeTo(e.v.pass.Pkg)), types.TypeString(b, types.RelativeTo(e.v.pass.Pkg)))
			}
			return nil, fmt.Errorf("apart(%s, %s): a slice of %s and a slice of %s never share memory, so there is nothing to state",
				spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps),
				types.TypeString(a, types.RelativeTo(e.v.pass.Pkg)), types.TypeString(b, types.RelativeTo(e.v.pass.Pkg)))
		}
		return e.v.separate(first, found[1].val, found[0].typ), nil
	}
	if name == "within" && isIface(found[1].typ) {
		// Within an interface value is in its footprint as it is where the
		// path is read: on return in an Ensures, as a value that hands out
		// memory of its own, such as a header, may make it then.
		rows := e.now
		if e.post != nil {
			rows = e.post
		}
		return logic.And(logic.Not(isNilRef(found[1].val)), e.v.withinRow(found[0], home(found[1].val[0]), rows)), nil
	}
	if name == "within" && isMap(found[0].typ) {
		spelled := spell(paths[0].Root, paths[0].Steps)
		return nil, fmt.Errorf("within(%s): %s is a map, and nothing lies within a map or holds one", spelled, spelled)
	}
	if name == "within" {
		// Inside means inside the capacity, which is what a write through
		// a slice, or an append to it, can reach. A slice without capacity
		// reaches nothing, and so lies within anything; a nil pointer
		// points nowhere, and so lies within nothing.
		outer := found[1].val
		if obj0, isPtr0 := pointee(found[0].typ); isPtr0 && hasTypeParam(obj0) && mayBeZeroSized(obj0) {
			return nil, fmt.Errorf("within(%s, %s): %s points to a value whose size may be zero, so within is not supported",
				spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps), spell(paths[0].Root, paths[0].Steps))
		}
		if obj1, isPtr1 := pointee(found[1].typ); isPtr1 && hasTypeParam(obj1) && mayBeZeroSized(obj1) {
			return nil, fmt.Errorf("within(%s, %s): %s points to a value whose size may be zero, so within is not supported",
				spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps), spell(paths[1].Root, paths[1].Steps))
		}
		if (hasTypeParam(found[0].typ) || hasTypeParam(found[1].typ)) && !types.Identical(repType(found[0].typ), repType(found[1].typ)) {
			return nil, fmt.Errorf("within(%s, %s): within across different types involving a type parameter is not supported",
				spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps))
		}
		// A pointer to a number, a boolean, or a string points to a box,
		// which lies in no slice and no struct, and in which nothing lies
		// but what points to it (ptrvalues.go, F20).
		if isSinglePointer(found[0].typ) && !isSinglePointer(found[1].typ) {
			return e.v.singleWithin(e.sink, found[0], found[1], spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps))
		}
		if object, isPointer := pointee(found[1].typ); isPointer && !types.Identical(found[0].typ.Underlying(), found[1].typ.Underlying()) {
			if _, boxed := isBox(object); boxed {
				spelled := spell(paths[1].Root, paths[1].Steps)
				return nil, fmt.Errorf("within(%s, %s): %s points to a value of type %s, in which nothing lies but what points to it",
					spell(paths[0].Root, paths[0].Steps), spelled, spelled,
					types.TypeString(found[1].typ.Underlying().(*types.Pointer).Elem(), types.RelativeTo(e.v.pass.Pkg)))
			}
		}
		if object, isPointer := pointee(found[0].typ); isPointer {
			if _, boxed := isBox(object); boxed && !types.Identical(found[0].typ.Underlying(), found[1].typ.Underlying()) {
				spelled := spell(paths[0].Root, paths[0].Steps)
				return nil, fmt.Errorf("within(%s, %s): %s points to a value of type %s, which lies within a struct or a slice and not within another such pointer; "+
					"within of two such pointers would say that they are equal", spelled, spell(paths[1].Root, paths[1].Steps), spelled,
					types.TypeString(found[0].typ.Underlying().(*types.Pointer).Elem(), types.RelativeTo(e.v.pass.Pkg)))
			}
		}
		inside := logic.And(logic.Eq(first[0], outer[0]), spans.Inside(e.v.extent(first, found[0].typ), e.v.extent(outer, found[1].typ)))
		if sliceLike(found[0].typ) {
			// A slice or a pointer to an array lies in the bytes of a struct
			// only where the struct holds an array of its elements, which
			// Go's types allow and nothing else does.
			if outerObject, isPointer := pointee(found[1].typ); isPointer && !holdsArrayOf(outerObject, elemType(found[0].typ)) {
				inside = logic.False()
			}
			if isSlice(found[0].typ) {
				return logic.Or(logic.Le(first[3], logic.IntLit(0)), inside, e.v.withinOwned(e.sink, found[0], found[1])), nil
			}
			return logic.Or(logic.And(logic.Not(logic.Eq(first[0], logic.RefLit(0))), inside), e.v.withinOwned(e.sink, found[0], found[1])), nil
		}
		// A pointer to a struct inside a struct lies where a field of its
		// type does: without unsafe, the bytes of the outer struct are its
		// fields and nothing else. A slice target covers a range, so this
		// matters only for a pointer within a pointer.
		object, _ := pointee(found[0].typ)
		if outerObject, isPointer := pointee(found[1].typ); isPointer && !mayBeZeroSized(object) {
			offsets := e.v.offsetsOf(outerObject, object)
			if len(offsets) == 0 {
				return nil, fmt.Errorf("within(%s, %s): no field of %s, at any depth, has the type %s, so %s cannot lie within %s",
					spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps),
					types.TypeString(outerObject, types.RelativeTo(e.v.pass.Pkg)), types.TypeString(object, types.RelativeTo(e.v.pass.Pkg)),
					spell(paths[0].Root, paths[0].Steps), spell(paths[1].Root, paths[1].Steps))
			}
			var at []*logic.Term
			for _, offset := range offsets {
				at = append(at, logic.Eq(first[1], logic.Add(outer[1], logic.IntLit(offset))))
			}
			inStruct := logic.And(logic.Not(logic.Eq(first[0], logic.RefLit(0))), logic.Eq(first[0], outer[0]), logic.Or(at...))
			return logic.Or(inStruct, e.v.withinOwned(e.sink, found[0], found[1])), nil
		}
		return logic.Or(logic.And(logic.Not(logic.Eq(first[0], logic.RefLit(0))), inside), e.v.withinOwned(e.sink, found[0], found[1])), nil
	}
	where := "is allowed in an Ensures, where it says what the call allocated, and in an Invariant or an Assert inside a body, " +
		"where it says what the function allocated since it was entered"
	switch {
	case e.selfType != nil:
		return nil, fmt.Errorf("an invariant of a type describes one state, so it cannot say what was allocated since a call began; fresh %s", where)
	case e.fn == nil && e.st != nil:
		// Inside a body, what the path leads to now was allocated since the
		// function was entered: the bound the check of every write uses
		// for memory the function may write without a Modifies entry.
		return e.v.freshOf(e.sink, found[0], e.now, e.v.entryBrk, found[1:], memory{}), nil
	case e.before == nil || e.post == nil:
		return nil, fmt.Errorf("fresh says what was allocated since a call began, and nothing has been allocated where this annotation is read; fresh %s", where)
	case found[0].hops == 0 && !found[0].isResult:
		return nil, fmt.Errorf("fresh(%s): %s was passed in, so the call did not create it", paths[0].Root, paths[0].Root)
	}
	// What a path leads to on return is what the call may have created.
	after, err := e.locate(paths[0].Root, paths[0].Steps, map[bool]logic.When{false: logic.Primed}[found[0].isResult])
	if err != nil {
		return nil, err
	}
	return e.v.freshOf(e.sink, after, e.post, e.before, found[1:], e.now), nil
}

// freshSince states that what a value refers to was allocated at or past a
// bound. A slice without capacity shares nothing with anything, and a nil
// interface value holds nothing, so both count as fresh; a nil pointer or
// map does not, so fresh(p) gives p != nil.
// For a pointer or slice whose element may have size zero (such as an opaque
// type parameter T), Go's runtime.zerobase may share an existing address when
// $sizeof == 0, so fresh requires before <= ref only when $sizeof > 0 (D2).
func (v *fnVerifier) freshSince(sink *state, before *logic.Term, found reached) *logic.Term {
	switch {
	case isIface(found.typ):
		return logic.Or(isNilRef(found.val), logic.And(logic.Le(before, home(found.val[0])), logic.Le(before, skey(found.val[0]))))
	case isSlice(found.typ):
		elem := elemType(found.typ)
		if mayBeZeroSized(elem) {
			sz := v.noteSizeTerm(sink, elem)
			return logic.Or(logic.Le(found.val[3], logic.IntLit(0)), logic.Implies(logic.Lt(logic.IntLit(0), sz), logic.Le(before, found.val[0])))
		}
		return logic.Or(logic.Le(found.val[3], logic.IntLit(0)), logic.Le(before, found.val[0]))
	}
	if obj, isPtr := pointee(found.typ); isPtr && mayBeZeroSized(obj) {
		sz := v.noteSizeTerm(sink, obj)
		return logic.And(logic.Lt(logic.IntLit(0), found.val[0]), logic.Implies(logic.Lt(logic.IntLit(0), sz), logic.Le(before, found.val[0])))
	}
	return logic.Le(before, found.val[0])
}

// spell writes a path the way an annotation does.
func spell(name string, steps []logic.Step) string {
	for _, step := range steps {
		switch {
		case step.Deref:
			name = "*" + name
		case step.Assert != nil:
			name += ".(" + step.Assert.String() + ")"
		case step.Field != "":
			name += "." + step.Field
		case step.Index != nil:
			name += "[" + step.Index.String() + "]"
		}
	}
	return name
}

// hop is one step of a path through values and memory: the selection of a
// field, by its index in the struct, or of an element.
type hop struct {
	from  types.Type // the type the step applies to: a struct, a pointer to one, a slice, a string, or an error
	field int        // -1 for an element
	index *logic.Term
	// deref is set for *p of a pointer to an array (arrayPointer).
	deref bool
	// assert is the type whose value an error holds, for err.(T).
	assert types.Type
}

// plan checks a path against the type it starts from, and returns its hops
// and the type it ends in. A field promoted from an embedded struct takes
// one hop for each struct on the way. from is the package the formula was
// written in, nil for a contract shipped with vego: only there may it name
// an unexported field.
func plan(t types.Type, steps []logic.Step, from *types.Package) ([]hop, types.Type, error) {
	var hops []hop
	spelled := ""
	for _, step := range steps {
		if step.Deref {
			if array, ok := arrayPointer(t); ok {
				hops = append(hops, hop{from: t, field: -1, deref: true})
				t = array
				continue
			}
			// *p reads the one field of the box p points to (ptrvalues.go).
			pointer, isPointer := repType(t).(*types.Pointer)
			switch {
			case !isPointer:
				return nil, nil, fmt.Errorf("%s has type %s, and * follows only a pointer", spelled, t)
			case isStructType(pointer.Elem()):
				return nil, nil, incomparable{fmt.Errorf("%s points to a struct, which a formula cannot name as a whole after *; name its fields", spelled)}
			case !boxable(pointer.Elem()):
				return nil, nil, fmt.Errorf("%s has type %s, and * follows only a pointer to a number, a boolean, a string, a slice, a map, a pointer, an interface value, an error, or a function", spelled, t)
			}
			hops = append(hops, hop{from: t, field: 0})
			t = pointer.Elem()
			continue
		}
		if step.Assert != nil {
			target, resolved := step.Assert.Resolved.(types.Type)
			switch {
			case !resolved:
				return nil, nil, fmt.Errorf("%s.(%s) cannot be used here", spelled, step.Assert)
			case !isError(t) && !isIface(t):
				return nil, nil, fmt.Errorf("%s.(%s): a %s is not an error or an interface value", spelled, step.Assert, t)
			case hasTypeParam(target):
				return nil, nil, fmt.Errorf("%s.(%s): %s mentions a type parameter, which is not supported in a type assertion yet", spelled, step.Assert, step.Assert)
			case isRealInterface(target):
				return nil, nil, fmt.Errorf("%s.(%s): %s is an interface, and naming what a value holds as another interface is not supported yet", spelled, step.Assert, step.Assert)
			}
			if _, named := canonicalName(target); !named {
				return nil, nil, fmt.Errorf("%s.(%s): %s is declared inside a function, and nothing tells it apart from another type there", spelled, step.Assert, step.Assert)
			}
			if _, ok := layoutOf(target); !ok || holdsArrayValue(target) || reachesArrayPointer(target, nil) {
				return nil, nil, fmt.Errorf("%s.(%s): values of %s are not supported", spelled, step.Assert, step.Assert)
			}
			hops = append(hops, hop{from: t, field: -1, assert: target})
			spelled += ".(" + step.Assert.String() + ")"
			t = target
			continue
		}
		if step.Field == "" {
			keyed := isMap(t) && mapModelled(t)
			want := logic.Int
			if keyed {
				want = keyPlaceholder(t).Sort
			}
			if step.Index != nil && step.Index.Sort != want {
				return nil, nil, fmt.Errorf("%s: the index has type %s, which is not what a %s is indexed by", spelled, step.Index.Sort, t)
			}
			switch {
			case keyed:
				hops = append(hops, hop{from: t, field: -1, index: step.Index})
				_, t = mapParts(t)
			case sliceLike(t):
				hops = append(hops, hop{from: t, field: -1, index: step.Index})
				t = elemType(t)
				if _, ok := elemLayout(t); !ok {
					return nil, nil, fmt.Errorf("%s has type %s, which is not supported", spelled, t)
				}
			case isString(t):
				hops = append(hops, hop{from: t, field: -1, index: step.Index})
				t = types.Typ[types.Uint8]
			case isArray(t):
				if _, ok := layoutOf(t); !ok {
					return nil, nil, fmt.Errorf("%s has type %s, which is not supported", spelled, t)
				}
				hops = append(hops, hop{from: t, field: -1, index: step.Index})
				t = t.Underlying().(*types.Array).Elem()
			default:
				return nil, nil, fmt.Errorf("%s: a %s cannot be indexed", spelled, t)
			}
			spelled += "[...]"
			continue
		}
		object := t
		if target, ok := pointee(t); ok {
			object = target
		}
		if _, ok := object.Underlying().(*types.Struct); !ok {
			return nil, nil, fmt.Errorf("%s.%s: a %s has no fields", spelled, step.Field, t)
		}
		var home *types.Package
		if named, ok := types.Unalias(object).(*types.Named); ok {
			home = named.Obj().Pkg()
		}
		found, path, _ := types.LookupFieldOrMethod(t, true, home, step.Field)
		if _, ok := found.(*types.Var); !ok {
			return nil, nil, fmt.Errorf("%s.%s: %s has no field %s", spelled, step.Field, object, step.Field)
		}
		spelled += "." + step.Field
		for _, index := range path {
			hops = append(hops, hop{from: t, field: index})
			object = t
			if target, ok := pointee(t); ok {
				object = target
			}
			field := object.Underlying().(*types.Struct).Field(index)
			if !field.Exported() && (from == nil || field.Pkg() == nil || field.Pkg().Path() != from.Path()) {
				return nil, nil, unexportedField(spelled, field, object, from)
			}
			if d := hiddenOf(object, index); d != nil {
				return nil, nil, fmt.Errorf("%s: %s", spelled, hiddenReason(d, field.Name()))
			}
			t = field.Type()
		}
		if _, ok := layoutOf(t); !ok {
			return nil, nil, fmt.Errorf("%s has type %s, which is not supported", spelled, t)
		}
	}
	return hops, t, nil
}

// unexportedField reports a path that names an unexported field of a struct
// declared in another package than the formula. Such a field may change
// between versions of Go or of the module, and what another goroutine may
// do to it, as to the fields of a sync.Mutex, is not known; a formula speaks
// of such a type through its exported fields and its states.
func unexportedField(spelled string, field *types.Var, object types.Type, from *types.Package) error {
	where := "a contract shipped with vego"
	if from != nil {
		where = "package " + from.Path()
	}
	instead := ""
	if u, ok := object.Underlying().(*types.Struct); ok {
		if decls := statesOf(u); len(decls) > 0 {
			instead = fmt.Sprintf("; %s has the state %s, which a formula names as %s(x) for a value or a pointer x", object, decls[0].name, decls[0].name)
		}
	}
	return fmt.Errorf("%s: %s is an unexported field of %s, declared in package %s, and a formula in %s cannot name it%s",
		spelled, field.Name(), object, field.Pkg().Path(), where, instead)
}

// follow reads a path, without the checks execution makes: an annotation
// may speak of p.f where p is nil, and then says nothing useful. It reports
// false when the path depends on a quantified variable; nothing can then be
// noted about the memory it reads.
func (v *fnVerifier) follow(sink *state, mem memory, cur value, hops []hop) (value, bool) {
	ground := true
	for _, h := range hops {
		reads := sink
		if !ground {
			reads = v.boundSink
		}
		switch {
		case h.assert != nil:
			if !isError(h.from) {
				v.meetDynamic(sink)
				v.meetHeldType(sink, h.assert)
			}
			cur = v.heldRead(reads, cur[0], h.assert)
			ground = ground && !hasBound(cur[0])
		case h.deref:
			array, _ := arrayPointer(h.from)
			slice := types.NewSlice(array.Elem())
			elements, _ := v.view(reads, mem, cur, slice)
			cur = value{logic.Subseq(elements, logic.IntLit(0), logic.IntLit(array.Len()))}
		case h.field >= 0:
			cur, _, _ = v.member(reads, mem, cur, h.from, h.field)
		case isMap(h.from):
			if !ground {
				reads = v.boundSink
			}
			cur = v.mapValue(reads, mem, h.from, cur[0], h.index)
			ground = ground && !hasBound(h.index)
		case sliceLike(h.from):
			// The array is known as long as the slice is, whatever the
			// index.
			cur, _ = v.element(reads, mem, cur, h.from, h.index)
			ground = ground && !hasBound(h.index)
		case isArray(h.from) && unrolledArray(h.from):
			ground = ground && !hasBound(h.index)
			cur = v.unrolledAtFormula(cur, h.from, h.index)
		default:
			ground = ground && !hasBound(h.index)
			cur = value{logic.Select(cur[0], h.index)}
		}
	}
	return cur, ground
}

// hasBound reports whether a term mentions a quantified variable.
func hasBound(t *logic.Term) bool {
	if t.Op == logic.OpBound {
		return true
	}
	for _, arg := range t.Args {
		if hasBound(arg) {
			return true
		}
	}
	return false
}

// modTarget is one entry of a Modifies clause.
type modTarget struct {
	name string // the parameter the path starts from
	// pkgPath is set for an entry that is an import path, which names the
	// state of that package (pkgstate.go).
	pkgPath string
	// behind is set for behind(r), the footprint of the receiver r of a
	// method of an interface with states (F28).
	behind bool
	// steps holds, for each step of the path, the name of a field or the
	// index of an element.
	steps  []modStep
	text   string
	clause *clause
}

type modStep struct {
	field string
	index *logic.Node
	deref bool
}

// newModTargets turns the parsed list of a Modifies clause into targets.
func newModTargets(nodes []*logic.Node, c *clause) []*modTarget {
	var list []*modTarget
	for _, node := range nodes {
		target := &modTarget{text: c.text[node.Start:node.End], clause: c}
		if node.Kind == logic.NStr {
			target.pkgPath = node.Name
			list = append(list, target)
			continue
		}
		if node.Kind == logic.NCall && node.Name == "behind" {
			target.name, target.behind = node.Kids[0].Name, true
			list = append(list, target)
			continue
		}
		for n := node; ; n = n.Kids[0] {
			if n.Kind == logic.NIdent {
				target.name = n.Name
				break
			}
			step := modStep{field: n.Name}
			switch n.Kind {
			case logic.NIndex:
				step = modStep{index: n.Kids[1]}
			case logic.NDeref:
				step = modStep{deref: true}
			}
			target.steps = append([]modStep{step}, target.steps...)
		}
		list = append(list, target)
	}
	return list
}

// shape describes a Modifies entry without evaluating it: which regions it
// reaches into, and how its positions follow from the value of a parameter
// when the entry names what that parameter itself points to or holds.
type shape struct {
	param *types.Var
	// also holds, for an entry that names an assigned package-level
	// variable, the shape of what its value refers to, beside its storage.
	also []shape
	// row is set for the states of an interface value, and fp for its
	// footprint.
	row   bool
	fp    bool
	cells []cell
	// owner is set for a pointer to a struct that owns some of its fields,
	// and typ is the type the path ends in.
	owner bool
	typ   types.Type
	// elem is set for the elements of a slice and mapType for a map; else
	// the entry is a struct or a part of one.
	elem    types.Type
	mapType types.Type
	// direct is set when the allocation is the one the parameter itself
	// points into or holds, and not one read out of memory. For a pointer,
	// lo and hi then bound the positions from where the pointer points.
	direct bool
	lo, hi int64
}

// located is where a path has led: a value, and, while the value lies in
// memory, the allocation, the position of the struct or element it is part
// of, and its cells counted from there.
type located struct {
	val   value
	typ   types.Type
	ref   *logic.Term
	at    *logic.Term
	cells []cell
}

// locateTarget follows the path of a Modifies entry. With mem nil it only
// follows the types, which is enough to tell what kind of memory the entry
// covers. A path that ends in a pointer means the whole struct it points to;
// one that ends in a slice means the elements of the slice, up to its
// capacity; one that ends in a map means the map; any other path must lead
// to something that lies in memory, and means that.
func (v *fnVerifier) locateTarget(fn *funcInfo, m *modTarget, args map[*types.Var]value, sink *state, mem memory) (shape, target, error) {
	param, ok := fn.paramNames[m.name]
	if !ok {
		if pkg, named, err := v.modifiesPackage(fn, m); named {
			if err != nil {
				return shape{}, target{}, err
			}
			return v.stateTarget(fn, m, pkg, sink, mem)
		}
		if variable := v.modifiesVariableOf(fn, m); variable != nil {
			return v.variableTarget(fn, m, variable, args, sink, mem)
		}
		if why := v.notImported(fn, m); why != "" {
			return shape{}, target{}, errors.New(why)
		}
		return shape{}, target{}, fmt.Errorf("%s is not a parameter", m.name)
	}
	if m.behind {
		switch {
		case (fn.receiver == nil || param != fn.receiver) && fn.trust != nil && fn.methodOf == nil && fn.valueOf == nil:
			// A function entry may name the footprint of a parameter
			// alone, a claim that it changes none of its states (F20 of
			// the review of S2 of F35).
			if why := v.behindParamWhy(fn, param); why != "" {
				return shape{}, target{}, errors.New(why)
			}
		case fn.receiver == nil || param != fn.receiver:
			return shape{}, target{}, fmt.Errorf("behind(%s) names the footprint of the receiver of a method of an interface with states, "+
				"and %s is not the receiver of such a method; list %s itself", m.name, m.name, m.name)
		case !v.hasStates(param.Type()):
			return shape{}, target{}, fmt.Errorf("behind(%s): %s has no states, so Modifies %s names its footprint already; write Modifies %s",
				m.name, param.Type(), m.name, m.name)
		}
	}
	if generic := fn.genericTypes[param]; generic != nil {
		steps := make([]logic.Step, len(m.steps))
		for i, step := range m.steps {
			steps[i] = logic.Step{Field: step.field}
			if step.index != nil {
				steps[i].Index = logic.IntLit(0)
			}
		}
		if err := throughTypeParam(m.name, generic, steps, v.stateNamed); err != nil {
			return shape{}, target{}, err
		}
	}
	symbolic := mem == nil
	if !symbolic && args[param] == nil {
		return shape{}, target{}, fmt.Errorf("parameter %s has type %s, which is not supported", m.name, param.Type())
	}
	return v.walkTarget(fn, m, param, located{val: args[param], typ: param.Type()}, param.Type(), symbolic, args, sink, mem)
}

// walkTarget follows the path of a Modifies entry from its root: a
// parameter, whose value is given, or the storage of an assigned
// package-level variable, which lies in memory at root's ref and at with
// root's cells, and then param is nil.
func (v *fnVerifier) walkTarget(fn *funcInfo, m *modTarget, param *types.Var, root located, rootType types.Type, symbolic bool,
	args map[*types.Var]value, sink *state, mem memory) (shape, target, error) {
	steps := make([]logic.Step, len(m.steps))
	for i, step := range m.steps {
		steps[i] = logic.Step{Field: step.field, Deref: step.deref}
		if step.index == nil {
			continue
		}
		// What is indexed decides what the index is: a map with strings for
		// keys takes a string, everything else a number.
		_, indexed, err := plan(rootType, steps[:i], fn.writtenIn())
		if err != nil {
			return shape{}, target{}, fmt.Errorf("%s%v", m.name, err)
		}
		want, placeholder := logic.Int, logic.IntLit(0)
		if isMap(indexed) {
			placeholder = keyPlaceholder(indexed)
			want = placeholder.Sort
		}
		steps[i].Index = placeholder
		if !symbolic {
			index, err := v.resolverOf(m.clause).Term(step.index, &specEnv{v: v, sink: sink, fn: fn, args: args, now: mem}, want)
			if err != nil && want == logic.IntSeq {
				return shape{}, target{}, fmt.Errorf("a %s is indexed by a string: %w", indexed, err)
			}
			if err != nil {
				return shape{}, target{}, err
			}
			steps[i].Index = index
		}
	}
	hops, final, err := plan(rootType, steps, fn.writtenIn())
	if err != nil {
		return shape{}, target{}, fmt.Errorf("%s%v", m.name, err)
	}
	if len(m.steps) > 0 && m.steps[len(m.steps)-1].deref && !holdsMemory(final) && !isIface(final) {
		// What a pointer to a number, a boolean, or a string points to is
		// named by the pointer.
		inner := strings.TrimPrefix(m.text, "*")
		return shape{}, target{}, fmt.Errorf("Modifies names what a pointer points to by the pointer: write %s, not *%s", inner, inner)
	}
	// Follow the hops, keeping track of where the value lies. first is set
	// while the allocation is still the one the parameter points into.
	cur := root
	first, inMemory := true, root.cells != nil
	inVar := inMemory && len(root.cells) > 0 && isVarRegion(root.cells[0].key)
	indexedInVar := false
	// entry is set while the path is at a key of a map, which a path that
	// ends there names: whether the map has the key, what it holds there,
	// and how many keys the map has.
	type mapEntry struct {
		t        types.Type
		ref, key *logic.Term
		direct   bool
	}
	var entry *mapEntry
	afterEntry := false
	// inStruct is the type of the struct in memory at cur.at, which a path
	// to some of its fields went through, and offset the position of what
	// the path reaches from cur.at.
	var inStruct types.Type
	var offset int64
	if inMemory && !inVar && isStructType(rootType) {
		inStruct = rootType
	}
	for i, h := range hops {
		if entry != nil {
			entry, afterEntry = nil, true
		}
		object, viaPointer := pointee(h.from)
		switch {
		case h.field >= 0 && viaPointer:
			lo, hi, _ := fieldLeaves(object, h.field)
			first, inMemory, inVar = i == 0, true, false
			if !symbolic {
				cur.ref, cur.at = cur.val[0], cur.val[1]
				cur.val, _, _ = v.member(sink, mem, cur.val, h.from, h.field)
			}
			cur.cells = v.cellsOf(object)[lo:hi]
			inStruct = object
			offset = v.structOffsets(object)[h.field]
		case h.field >= 0:
			lo, hi, _ := fieldLeaves(h.from, h.field)
			if !symbolic {
				cur.val = cur.val[lo:hi]
			}
			if !inVar {
				offset += v.structOffsets(h.from)[h.field]
			}
			if inMemory {
				cur.cells = cur.cells[lo:hi]
			}
		case h.deref:
			inMemory, inVar = false, false
		case sliceLike(h.from):
			first, inMemory, inVar = false, true, false
			if !symbolic {
				cur.ref, cur.at = cur.val[0], v.elementAt(cur.val, h.from, h.index)
				cur.val, _ = v.element(sink, mem, cur.val, h.from, h.index)
			}
			cur.cells = v.cellsOf(elemType(h.from))
			inStruct = elemType(h.from)
			offset = 0
		case isArray(h.from) && unrolledArray(h.from):
			elem := h.from.Underlying().(*types.Array).Elem()
			first = false
			if inVar {
				if !symbolic {
					cur.val = v.unrolledAtFormula(cur.val, h.from, h.index)
				}
				inMemory, inVar, indexedInVar = false, false, true
				continue
			}
			if !symbolic {
				if inMemory {
					cur.at = logic.Add(cur.at, logic.Add(logic.IntLit(offset), logic.Mul(h.index, logic.IntLit(v.slotSpan(elem)))))
				}
				cur.val = v.unrolledAtFormula(cur.val, h.from, h.index)
			}
			if inMemory {
				cells := v.cellsOf(elem)
				if refArray(h.from) {
					floored := slices.Clone(cells)
					for j := range floored {
						floored[j].floored = true
					}
					cells = floored
					inStruct = nil
				} else {
					inStruct = elem
				}
				cur.cells = cells
				offset = 0
			}
		case isArray(h.from):
			whole := m.text
			if at := strings.LastIndex(whole, "["); at > 0 {
				whole = whole[:at]
			}
			return shape{}, target{}, fmt.Errorf("%s is an element of an array; Modifies names the array, %s", m.text, whole)
		default:
			// What a map has for a key is an entry of the map, and a byte
			// of a string no place that can be written through this path.
			inMemory = false
			if isMap(h.from) {
				entry = &mapEntry{t: h.from, direct: i == 0}
				if !symbolic {
					entry.ref, entry.key = cur.val[0], mapKey(h.index)
					cur.val = v.mapValue(sink, mem, h.from, cur.val[0], h.index)
				}
			}
		}
	}
	form := shape{param: param}
	t := target{text: m.text, clause: m.clause}
	if isOpaqueTypeParam(final) && (len(hops) > 0 || entry != nil) {
		return shape{}, target{}, fmt.Errorf("%s has type parameter %s, which may be instantiated with a pointer, slice, map, or struct; name what holds it in Modifies instead (for example, %s)",
			m.text, final, m.name)
	}
	object, isPointer := pointee(final)
	switch {
	case isPointer:
		form.cells, form.direct, form.hi = v.cellsOf(object), len(hops) == 0, v.span(object)
		if !symbolic {
			t.ref, t.span = cur.val[0], v.extent(cur.val, final)
			t.base = ptrTo(v.structAt(object, t.ref, t.span.Base()))
			t.owned = v.ownedParts(sink, mem, cur.val, final, map[types.Type]bool{})
			if len(t.owned) > 0 {
				t.owner, t.ownerType = cur.val, final
			}
		}
		form.owner, form.typ = v.ownsMemory(object), final
		t.single = true
	case sliceLike(final):
		form.cells, form.elem, form.direct = v.cellsOf(elemType(final)), elemType(final), len(hops) == 0
		if !symbolic {
			t.ref = cur.val[0]
			t.span = v.extent(cur.val, final)
		}
	case isMap(final):
		form.mapType, form.direct = final, len(hops) == 0
		if !symbolic {
			t.ref = cur.val[0]
		}
	case isIface(final) && v.hasFootprint(final) && (m.behind || fn.receiver == nil || m.name != fn.receiver.Name() || !v.hasStates(final)):
		// The footprint of what the interface value holds, which lies in
		// the row of its home in the footprint region; see footprint.go.
		// The value itself, a field or an element, is not part of it.
		form.direct, form.fp = len(hops) == 0, true
		if inMemory {
			t.holder = cur.cells
		}
		if !symbolic {
			t.ref, t.rows = home(cur.val[0]), mem.region(footprintRegion, footprintSort)
			t.skey = skey(cur.val[0])
		}
		t.fp = true
		// The entry also covers every state of what the value holds, as
		// an entry of the trust file did before the value had a footprint
		// (D2: no contract changes its meaning), except for the receiver
		// of a method whose interface declares no state, which changes
		// none (F7 (a)), and for behind(r), the footprint alone, beside r,
		// which names the states of the receiver of a method of an
		// interface with states and nothing else (F28).
		receiverOfMethod := fn.receiver != nil && m.name == fn.receiver.Name()
		if !m.behind && (v.hasStates(final) || !receiverOfMethod) {
			form.cells, form.row = v.rowCells(), true
			t.row = true
		}
	case isIface(final):
		// Every state of what the interface value holds, which lies in
		// the row of its home; see ifacestate.go. The value itself, a
		// field or an element, is not part of it.
		if fn.trust == nil && !v.hasStates(final) {
			return shape{}, target{}, fmt.Errorf("%s has type %s, which has no states; an entry for an interface value covers the states of what it holds, "+
				"and to assign %s itself, list what holds it", m.text, final, m.text)
		}
		form.cells, form.direct, form.row = v.rowCells(), len(hops) == 0, true
		if inMemory {
			t.holder = cur.cells
		}
		if !symbolic {
			t.ref = skey(cur.val[0])
		}
		t.row = true
	case entry != nil:
		// An entry of a map whose values are not references: the entry of
		// one whose values are is covered by the map, since the path names
		// what such a value refers to.
		form.mapType, form.direct = entry.t, entry.direct
		if !symbolic {
			t.ref, t.key = entry.ref, entry.key
		}
	case afterEntry && !inMemory:
		return shape{}, target{}, fmt.Errorf("%s is part of a value that a map holds, which a Modifies clause names only as a whole entry of the map", m.text)
	case !inMemory && indexedInVar:
		whole := m.text
		if at := strings.LastIndex(whole, "["); at > 0 {
			whole = whole[:at]
		}
		return shape{}, target{}, fmt.Errorf("%s is an element of an array; Modifies names the array, %s", m.text, whole)
	case !inMemory:
		return shape{}, target{}, fmt.Errorf("%s is passed by value, so the caller cannot see a change to it", m.text)
	default:
		form.cells, form.direct = cur.cells, first
		form.lo, form.hi = bounds(cur.cells)
		if !inVar && (isStructType(final) || isArray(final)) {
			if size := v.slotSpan(final); size > 0 {
				form.lo, form.hi = offset, offset+size
			}
		}
		if !inVar && v.ownsMemory(final) && isStructType(final) {
			form.owner, form.typ = true, types.NewPointer(final)
		}
		if !symbolic {
			t.ref = cur.ref
			if inStruct != nil && !isStructType(inStruct) {
				t.span = spans.Elements(cur.at, logic.Add(cur.at, logic.IntLit(1)), v.slotSpan(inStruct))
			} else {
				t.span = spans.Bytes(logic.Add(cur.at, logic.IntLit(form.lo)), logic.Add(cur.at, logic.IntLit(form.hi)))
			}
			if !inVar && inStruct != nil && isStructType(inStruct) {
				t.base = ptrTo(v.structAt(inStruct, cur.ref, cur.at))
			}
			// A path that ends at an owner held by value, a field or an
			// element, names what it owns too (F6 of the review of step 1).
			if !inVar && v.ownsMemory(final) && isStructType(final) {
				owner := value{cur.ref, logic.Add(cur.at, logic.IntLit(offset))}
				t.owned = v.ownedParts(sink, mem, owner, types.NewPointer(final), map[types.Type]bool{})
				if len(t.owned) > 0 {
					t.owner, t.ownerType = owner, types.NewPointer(final)
				}
			}
			// The cells are counted from the struct, the target from its
			// first position.
			shifted := make([]cell, len(cur.cells))
			for i, c := range cur.cells {
				// A run keeps its length and the size of its elements.
				shifted[i] = c
				shifted[i].off = c.off - form.lo
			}
			form.cells = shifted
		}
		t.single = true
	}
	t.cells, t.elem, t.mapType = form.cells, form.elem, form.mapType
	if isPointer && !symbolic {
		// What a pointer to a single value points to is a place or an
		// element of an array, as its #arr says.
		t.cells = resolveCells(t.cells, cur.val)
	}
	if form.direct && len(m.steps) == 0 {
		t.param = param
	}
	return form, t, nil
}

// targets evaluates the Modifies clauses of a function for the given
// arguments, reading memory as it is when the function is entered.
func (v *fnVerifier) targets(fn *funcInfo, args map[*types.Var]value, sink *state, mem memory) []target {
	var list []target
	for i, m := range fn.modifies {
		_, t, err := v.locateTarget(fn, m, args, sink, mem)
		if err != nil {
			v.misread(m.clause, err)
		}
		t.mod = i
		list = append(list, splitStates(t, v.rowCells())...)
		for _, also := range t.also {
			also.mod = i
			list = append(list, splitStates(also, v.rowCells())...)
			for _, part := range also.owned {
				part.mod, part.text, part.clause, part.part, part.ownerParam = i, also.text, also.clause, true, nil
				list = append(list, part)
			}
		}
		for _, part := range t.owned {
			part.mod, part.text, part.clause, part.part, part.ownerParam = i, t.text, t.clause, true, t.param
			list = append(list, part)
		}
	}
	return v.withPointerStates(list, sink)
}

// withPointerStates adds, after each target that is a struct a pointer of
// a type with states points to, the target of the row of its states (A5 of
// S0b of F34).
func (v *fnVerifier) withPointerStates(list []target, sink *state) []target {
	var out []target
	for _, t := range list {
		out = append(out, t)
		if states, ok := v.pointerStatesTarget(t); ok {
			v.notePointerKey(sink, value{t.base.ref, t.base.at.Base()})
			out = append(out, states)
		}
		if rows, ok := v.readerTarget(t); ok {
			v.notePointerKey(sink, value{t.base.ref, t.base.at.Base()})
			out = append(out, rows)
		}
	}
	return out
}

// splitStates gives a target that covers both the footprint of an
// interface value and its states two targets: the footprint lies at the
// home of the value and its states at their own key (S0b of F34).
func splitStates(t target, cells []cell) []target {
	if !t.fp || !t.row {
		return []target{t}
	}
	if t.skey == nil {
		panic("internal error: a footprint target that covers states has no key of its states")
	}
	states := t
	states.fp, states.rows, states.ref, states.skey = false, nil, t.skey, nil
	states.cells, states.owned, states.also, states.besideFootprint = cells, nil, nil, true
	t.row = false
	return []target{t, states}
}

// holdsArrayOf reports whether a value of type t holds, in itself and not
// behind a pointer, an array whose elements are of type elem.
func holdsArrayOf(t, elem types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Array:
		return types.Identical(u.Elem(), elem) || holdsArrayOf(u.Elem(), elem)
	case *types.Struct:
		for field := range u.Fields() {
			if holdsArrayOf(field.Type(), elem) {
				return true
			}
		}
	}
	return false
}

// valid resolves valid(x): what a boundary assumes of x, the invariants of
// its type and, through its owned pointer fields and the owners it holds
// by value, of what it owns, for a pointer on condition that it is not nil.
// The clauses are those of each type's package, read with its constants,
// so a formula can say it of a type whose fields it cannot name. It is
// refused in the invariant of a type, which carries the invariants of what
// it owns already, in a trust entry, and for a type with no invariant.
func (e *specEnv) valid(path logic.Path) (*logic.Term, error) {
	spelled := spell(path.Root, path.Steps)
	switch {
	case e.self != nil:
		return nil, fmt.Errorf("valid(%s) cannot stand in the invariant of a type: the invariant of a struct already includes those of what its owned fields point to", spelled)
	case e.fn != nil && e.fn.trust != nil:
		return nil, fmt.Errorf("valid(%s) cannot stand in a trusted contract; state the clauses it stands for", spelled)
	}
	if err := e.genericPath(path.Root, path.Steps); err != nil {
		return nil, err
	}
	// valid(p') of a pointer reads the struct it points to on return, as a
	// state of what a pointer points to is read.
	found, err := e.locateAt(path.Root, path.Steps, path.When, true)
	if err != nil {
		return nil, err
	}
	object, isPointer := pointee(found.typ)
	if _, boxed := isBox(object); isPointer && boxed {
		isPointer = false
	}
	if found.constant != nil || !isStructType(found.typ) && !(isPointer && isStructType(object)) {
		return nil, fmt.Errorf("valid(%s): %s is not a struct or a pointer to one", spelled, spelled)
	}
	steps := e.v.invariantSteps(found.sink, found.mem, found.val, found.typ, nil, "", map[types.Type]bool{})

	if len(steps) == 0 {
		if !isPointer {
			object = found.typ
		}
		return nil, fmt.Errorf("valid needs a struct type with an invariant, and %s has none, neither its own nor through what it owns",
			types.TypeString(object, types.RelativeTo(e.v.pass.Pkg)))
	}
	var conjuncts []*logic.Term
	var clauses [][]*logic.Term
	for _, step := range steps {
		if step.set.broken {
			why := "an Invariant annotation of " + step.set.name.Name() + " could not be read, or they contradict each other, as reported at them"
			if step.set.name.Pkg() != e.v.pass.Pkg {
				why = "the annotations of package " + step.set.name.Pkg().Path() + " could not all be read"
			}
			return nil, fmt.Errorf("valid(%s): the invariants of %s cannot be used: %s", spelled, step.set.name.Name(), why)
		}
		env := e.v.invariantEnv(step.set, found.sink, found.mem, step.val, step.t)
		var terms []*logic.Term
		for _, c := range step.set.clauses {
			term := logic.Implies(logic.And(step.guard...), e.v.formula(c, c.node, env))
			conjuncts = append(conjuncts, term)
			terms = append(terms, term)
		}
		clauses = append(clauses, terms)
	}
	if e.validFound != nil && found.sink == e.sink && len(e.frames) == 0 {
		*e.validFound = append(*e.validFound, validFound{steps: steps, mem: found.mem, terms: clauses})
	}
	return logic.And(conjuncts...), nil
}

// isSinglePointer reports whether a type is a pointer to a number, a
// boolean, or a string.
func isSinglePointer(t types.Type) bool {
	object, isPointer := pointee(t)
	if !isPointer {
		return false
	}
	held, boxed := isBox(object)
	return boxed && singleValue(held)
}

// singleIn states that a pointer to a single value points into what y
// refers to: a struct a pointer points to, the capacity of a slice, or the
// place another such pointer points to. It points to a field of the struct
// when it points to a place at the position of a field of its type at any
// depth, and to an element of an array the struct holds when it points to
// an element within the run of such an array; it points into the slice
// when it points to an element within its capacity. A place is no element
// of an array, and in step 1 of F42 an element of an array of a type wider
// than a byte lies in no struct.
func (v *fnVerifier) singleIn(p, y reached, ps, ys string) (*logic.Term, error) {
	held, _ := isBox(mustPointee(p.typ))
	if hasTypeParam(held) && mayBeZeroSized(held) {
		return nil, fmt.Errorf("%s points to a value whose size may be zero, which is not supported here", ps)
	}
	if objY, isPtrY := pointee(y.typ); isPtrY && hasTypeParam(objY) && mayBeZeroSized(objY) {
		return nil, fmt.Errorf("%s points to a value whose size may be zero, which is not supported here", ys)
	}
	pv := p.val
	notNil := logic.Not(logic.Eq(pv[0], logic.RefLit(0)))
	same := logic.Eq(pv[0], y.val[0])
	switch {
	case isSinglePointer(y.typ):
		other, _ := isBox(mustPointee(y.typ))
		if typeKey(untagged(repType(held))) != typeKey(untagged(repType(other))) {
			if hasTypeParam(held) || hasTypeParam(other) {
				return nil, fmt.Errorf("relating %s and %s is not supported when a type parameter is involved", ps, ys)
			}
			return nil, fmt.Errorf("%s and %s point to values of two types, which are never one value, so there is nothing to state", ps, ys)
		}
		return logic.And(notNil, same, logic.Eq(pv[1], y.val[1]), logic.Eq(pv[2], y.val[2])), nil
	case sliceLike(y.typ):
		elem := elemType(y.typ)
		// The pointer's position in the stretch of the slice, counted as
		// the region it points into counts: an element at its index in an
		// array of its type and at its floor in a run inside a struct, a
		// place at its byte (internal/spans).
		extent := v.extent(y.val, y.typ)
		inElem := logic.And(notNil, same, extent.Holds(spans.Region{Elem: true, Size: v.slotSpan(held)}, pv[1]))
		inPlace := logic.And(notNil, same, extent.Holds(spans.AtBytes, pv[1]))
		if typeKey(untagged(repType(held))) == typeKey(untagged(repType(elem))) {
			// An element of the slice.
			return logic.And(inElem, pv[2]), nil
		}
		if hasTypeParam(held) || hasTypeParam(elem) {
			return nil, fmt.Errorf("relating %s and %s is not supported when a type parameter is involved", ps, ys)
		}
		// A field of an element, which lies at a place, or an element of a
		// byte array an element holds, at its byte position: in the slice's
		// array, inside its stretch of bytes (F14 of the review of step 1
		// of F42). In step 1 an element of an array of a wider type lies
		// in no struct.
		place, run := false, false
		if isStructType(elem) {
			for _, c := range v.cellsOf(elem) {
				switch {
				case c.isRun() && typeKey(untagged(repType(held))) == strings.TrimPrefix(c.key, "elem "):
					run = true
				case !c.isRun() && c.key == "place "+typeKey(untagged(repType(held))):
					place = true
				}
			}
		}
		switch {
		case place && run:
			return logic.Or(logic.And(inPlace, logic.Not(pv[2])), logic.And(inElem, pv[2])), nil
		case place:
			return logic.And(inPlace, logic.Not(pv[2])), nil
		case run:
			return logic.And(inElem, pv[2]), nil
		}
		return nil, fmt.Errorf("%s points to a %s and %s is a slice of %s, of which no element holds a %s that a pointer can point to, so there is nothing to state",
			ps, types.TypeString(held, types.RelativeTo(v.pass.Pkg)), ys, types.TypeString(elem, types.RelativeTo(v.pass.Pkg)),
			types.TypeString(held, types.RelativeTo(v.pass.Pkg)))
	}
	object, _ := pointee(y.typ)
	if hasTypeParam(held) || hasTypeParam(object) {
		return nil, fmt.Errorf("relating %s and %s is not supported when a type parameter is involved", ps, ys)
	}
	var places, elements []*logic.Term
	for _, c := range v.cellsOf(object) {
		switch {
		case c.isRun() && typeKey(untagged(repType(held))) == strings.TrimPrefix(c.key, "elem "):
			elements = append(elements, logic.And(logic.Le(c.start(y.val[1]), pv[1]), logic.Lt(pv[1], c.end(y.val[1]))))
		case !c.isRun() && c.key == "place "+typeKey(untagged(repType(held))):
			places = append(places, logic.Eq(pv[1], c.start(y.val[1])))
		}
	}
	if len(places) == 0 && len(elements) == 0 {
		return nil, fmt.Errorf("no field of %s that a pointer can point to has the type %s, at any depth, so %s cannot point into %s",
			types.TypeString(object, types.RelativeTo(v.pass.Pkg)), types.TypeString(held, types.RelativeTo(v.pass.Pkg)), ps, ys)
	}
	at := logic.Or(logic.And(logic.Not(pv[2]), logic.Or(places...)), logic.And(pv[2], logic.Or(elements...)))
	return logic.And(notNil, same, at), nil
}

// singleWithin is within(p, y) for a pointer p to a single value: p points
// into y, or into what y owns when y is an owner.
func (v *fnVerifier) singleWithin(sink *state, p, y reached, ps, ys string) (*logic.Term, error) {
	owner := false
	if object, isPointer := pointee(y.typ); isPointer {
		owner = len(sourceOwnedFields(object)) > 0
	}
	in, err := v.singleIn(p, y, ps, ys)
	switch {
	case err != nil && (!owner || hasTypeParam(p.typ) || hasTypeParam(y.typ)):
		return nil, fmt.Errorf("within(%s, %s): %v", ps, ys, err)
	case err != nil:
		in = logic.False()
	}
	return logic.Or(in, v.withinOwned(sink, p, y)), nil
}

// singleApart is apart(x, y) when one of them is a pointer to a single
// value: that pointer, which is nil or does not point into what the other
// refers to (singleIn), or into where the other points.
func (v *fnVerifier) singleApart(x, y reached, xs, ys string) (*logic.Term, error) {
	if !isSinglePointer(x.typ) {
		x, y, xs, ys = y, x, ys, xs
	}
	in, err := v.singleIn(x, y, xs, ys)
	if err != nil {
		return nil, fmt.Errorf("apart(%s, %s): %v", xs, ys, err)
	}
	if isSinglePointer(y.typ) || sliceLike(y.typ) {
		return logic.Not(in), nil
	}
	return logic.Or(logic.Eq(y.val[0], logic.RefLit(0)), logic.Not(in)), nil
}

// mustPointee returns what a pointer type points to.
func mustPointee(t types.Type) types.Type {
	object, _ := pointee(t)
	return object
}
