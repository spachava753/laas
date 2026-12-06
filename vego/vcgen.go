package vego

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spachava753/laas/vego/internal/logic"
	"github.com/spachava753/laas/vego/internal/solver"
	"github.com/spachava753/laas/vego/internal/spans"
)

// maxBranches bounds the number of conditional branches explored in one
// function, since every if statement doubles the number of paths.
const maxBranches = 4000

// unsupported is panicked when a function uses a construct outside the
// verified fragment; abort when an error has already been reported.
type (
	unsupported struct {
		pos token.Pos
		msg string
		// class is what the census counts the refusal as; see census.go.
		class refusal
	}
	abort struct{}
)

// ctrl holds the continuations of the innermost enclosing loop.
type ctrl struct {
	brk  func(*state)
	cont func(*state)
}

// loopSpec collects the annotations written directly above a loop.
type loopSpec struct {
	invariants []*clause
	variant    *clause
	// visited is the Visited clause of a range over a map, which
	// checkVisited has placed.
	visited *clause
	// label is the label of the loop, which break and continue may name
	// (labels.go).
	label *types.Label
}

type fnVerifier struct {
	*pkgVerifier
	fn *funcInfo
	// unmarked, while set, holds the marks of the facts that the goals
	// being asked may not rest on: those of a Variant and of a loop
	// invariant (sizes.go). The proofs of attempt, quickly, and prove
	// leave them out, and unmarkedHit records whether any was left out.
	// dropped caches what withoutMarked makes of each hypothesis.
	unmarked    map[*logic.Term]bool
	unmarkedHit bool
	dropped     map[*logic.Term]*logic.Term
	// replaced caches what replacedHyps makes of each hypothesis.
	replaced map[*logic.Term]*logic.Term
	// alsoDeclared, while set, gives what a declared memory would ask at
	// the site of the size goal being asked beside it, of class N, for the
	// hint of sizeNote.
	alsoDeclared func(decl *sizesDecl) *logic.Term
	// converting counts, for each expression that Go converts to an
	// interface type, the evaluations of it under way that check the
	// conversion; see converted.
	converting map[ast.Expr]int
	// held records, for each expression converted to an interface, the
	// value it had as it was converted, for the bound on what formatting
	// it writes; see fmtsize.go.
	held map[ast.Expr]value
	// heldReceiver is set in the check of a method made into a function
	// value or a method of an interface value: the receiver of the method,
	// which the contract of what it is made into cannot name, and
	// heldRemedy what a write behind it calls for instead; see madeAs.
	heldReceiver *types.Var
	heldRemedy   string
	// entry holds the values of the parameters on entry, entryBrk the number
	// below which everything that existed on entry lies, and inputs the names
	// of the constants that stand for the state on entry.
	entry    map[*types.Var]value
	entryBrk *logic.Term
	// converted holds the references of the interface values that
	// conversions of concrete values in the function made; see
	// interfaceValue.
	converted []*logic.Term
	// keyedPointers holds the pointers whose keys of states the function
	// reads, kept apart pairwise (S0b of F34).
	keyedPointers []value
	// convertedStructs holds the structs that pointers converted to an
	// interface with a footprint point to, which the fact between struct
	// values is stated against; see distinctStructs.
	convertedStructs []structValue
	// readBase is the struct a read of memory under way reads a cell of,
	// or nil; see fetchIn.
	readBase *structValue
	// storeBases holds, for each write of a cell of a place region made
	// through a struct value, that value's type and the cell's offset in
	// it, and nextBase is the one the write under way records; skips holds
	// the chains of place regions with the stores R6 drops for a read, by
	// the chain and the read; see skipApart.
	storeBases map[*logic.Term]storeBase
	nextBase   *storeBase
	skips      map[skipKey]*logic.Term
	// writeBase is the struct type the write that checkWriteOr checks is
	// made through, or nil; see cannotCover.
	writeBase types.Type
	// freshAllocRefs holds refs created by sized allocations in this function
	// so havocOverlapping skips writes to provably fresh generic allocations.
	freshAllocRefs map[*logic.Term]bool
	// cycleCache caches cycleThrough per (self, call, callee, wantResolved)
	// across unmerged paths of this function.
	cycleCache map[cycleCacheKey]*cycle
	// convertedAt holds, by the constant of an interface value, where a
	// value with a structural footprint was converted to it; see
	// conversion.
	convertedAt map[string]conversion
	// namedInFormulas holds the constants of slices whose capacity a
	// formula names, and, followed by " = nil", those a formula compares
	// with nil; see noteNamed.
	namedInFormulas map[string]bool
	inputs          map[string]bool
	// bitTerms holds the unknowns that stand for powers of two and for the
	// bitwise and of two operands, by what they stand for, and lowZeros how
	// many low bits of such an unknown are known to be zero; see bits.go.
	bitTerms map[string]*logic.Term
	lowZeros map[string]uint
	// oobSeqs caches the uninterpreted fallback sequences used by
	// unrolledAtFormula for out-of-bounds formula indices on unrolled arrays.
	oobSeqs map[string]*logic.Term
	// bitOrigins holds, by the term, how the result of a bitwise operator
	// was made.
	bitOrigins map[string]bitOrigin
	// looped holds the defer statements that lie inside a loop of their
	// own frame, the function or a literal.
	looped map[*ast.DeferStmt]bool
	// boundLits holds the variables bound to a literal used in place, lit the
	// literal whose body is being executed, inlining the literals being
	// executed, and sites the calls through which they were reached; see
	// literals.go.
	boundLits map[*types.Var]*ast.FuncLit
	lit       *litFrame
	// ranges holds the ranges over maps whose bodies are being verified,
	// innermost last; see visited.go.
	ranges   []*activeRange
	inlining map[*ast.FuncLit]bool
	sites    []inlineSite
	// captured holds, with a number of its own, every variable that a
	// function literal assigns and that is declared outside it, and that
	// does not live in memory. A call of the literal can change it, so
	// within a unit it is read like memory; see snapshot.
	captured map[*types.Var]int
	// boxed holds the variables of the function that live in memory because
	// their address is taken. Such a variable holds a pointer to the struct
	// that is its value.
	boxed map[*types.Var]bool
	// frame is what the Modifies clauses allow the function to write, and
	// used marks the entries some write could not do without.
	frame []target
	used  []bool
	// forbidden holds what the trusted functions running the code being
	// executed may write themselves, which that code may not; and handing
	// the functions handed over at the call being applied. See
	// callbacks.go.
	forbidden []forbidden
	handing   map[*types.Var]*handOver
	// handInvariants holds, for a call that hands functions to parameters
	// with a contract under calls or Calls, the invariant of their runs
	// written above the statement that makes it; see handInvariantCall.
	handInvariants map[*ast.CallExpr][]*clause
	// closureOuts holds what the call of a recursive closure being applied
	// hands back for the variables it assigns; see callClosure.
	closureOuts map[*types.Var]value
	// layers holds, by the name of the constant that stands for a forgotten
	// region, what is still known of the region.
	layers map[string]*layer
	// epochs holds, by name, what each call or loop that writes footprints
	// left of memory; growing the growth layers of the footprint region
	// whose bound after the call is not set yet; and reaches the separation
	// of each listed footprint parameter, assumed on entry. See
	// footprint.go.
	epochs  map[string]*epoch
	growing []*layer
	reaches []separation
	// memFlowDone is the analysis of where the values of the body come
	// from, and ranged the range statements by their ranged expression;
	// see memorigins.go.
	memFlowDone *memFlow
	// ownFlowDone is the analysis of ownership of the body, or ownFlowNone
	// set when the body meets no owner; ownForce runs it anyway, for a
	// summary. See ownorigins.go.
	ownFlowDone *ownFlow
	ownFlowNone bool
	ownForce    bool
	// chooseStates is, in the check of a method of a value verified code
	// made, the receiver of the interface method whose states the check
	// chooses after the call (chosenEnsures).
	chooseStates *types.Var
	// convertsOwner is set once the function has converted an owner to an
	// interface value with a footprint; from then on a store into an owned
	// field leaves a follow layer (followStore).
	convertsOwner bool
	// convertedOwners are the owners the function converted, whose growth
	// a call that writes a footprint keeps: every code that may write them
	// keeps G (ownerGrowth after footprint calls in calls.go).
	convertedOwners     []value
	convertedOwnerTypes []types.Type
	// convertedBufios are strictly scoped *bufio.Writer values converted to an
	// interface (D8 of F44), whose ready(bw) state is monotone-true across
	// calls that write a footprint because neither bw nor the interface value
	// can escape to Reset or copy *bw.
	convertedBufios     []value
	convertedBufioTypes []types.Type
	// convertedImmutables are pointers to unexported structs with Rule-3
	// immutable interface fields converted to an interface (D5 of F44), whose
	// immutable fields cannot be overwritten by any code across footprint calls.
	convertedImmutables     []value
	convertedImmutableTypes []types.Type
	ranged              map[ast.Expr]*ast.RangeStmt
	// joins holds, by the name of the constant that stands for it, each
	// region a join of the ends of a function literal made.
	joins    map[string]*joinedRegion
	names    map[string]int
	branches int
	measure  *logic.Term
	// measureLeft is the Variant of the function read on entry when it is
	// of the form |A \ S|, which is no term; see keysLeft.
	measureLeft *keysLeft
	// entryGoal, while checkClause reads a goal, gathers what memory held
	// on entry refers to at its reads, its premises, once each by its text
	// in entryNoted; see noteEntryRefs.
	entryGoal  *[]*logic.Term
	entryNoted map[string]bool
	// originBody, when set, is the body of the declared function whose
	// origins of errors a function value made in it is judged by; see
	// bodyOrigins.
	originBody *ast.BlockStmt
	// unsplit is set while a statement is executed before which nothing
	// can be put, the post statement of a for loop and the init statement
	// of an else if; see unit.sometimes. elseIfs holds, by the position of
	// their keyword, the if statements that follow an else.
	unsplit bool
	elseIfs map[token.Pos]bool
	// unit is the evaluation of the operands of the statement being
	// executed, in which reads of memory are recorded so that their order
	// relative to the calls that write memory can be checked; see order.go.
	unit *unit
	// tracksFailure is set while a function that returns an error is
	// verified, whose report under the always-fails rule reads what
	// noteFailureSource and tieFailures find; nothing else does.
	tracksFailure bool
	// outside records that execution reached a call whose failure no
	// contract predicts; reached holds the verified callees returning an
	// error that execution reached, which may turn out to be excused.
	outside bool
	reached map[*funcInfo]bool
	// sources holds the calls reached so far whose failure nothing
	// predicts, and failures the returns of an error. A source only counts
	// if the function fails because of it; see tieFailures. made lists the
	// names of the constants made so far, in order, and forgotten holds, by
	// the name of the unknown that stands for it, each error variable the
	// loop entered last made unknown.
	made      []string
	sources   []failureSource
	failures  []failure
	successes []failure
	forgotten map[string]forgottenPart
	// left holds what the iterations of loops left in such variables.
	left []leftover
	// forwards holds every call made, for tieFailures.
	forwards []forward
	// lenient is set when only the contract of a function is examined, not
	// its body: parameters and results of types vego does not model are
	// then left without a value instead of being an error.
	lenient bool
	// typing holds the facts that state what the types of the parameters
	// guarantee, which mention every parameter whether or not the contract
	// does.
	typing map[*logic.Term]bool
	// lazyRows is set while what a callee promises is resolved, and
	// rowClaims holds, by footprint region, what such promises said of rows;
	// see rowNewOrIn.
	lazyRows bool
	// skipPollution is the call whose own stores the fact before it leaves
	// out; see memOrigins.
	skipPollution *ast.CallExpr
	rowClaims     map[string][]rowClaim
	// stretchClaims is rowClaims for stretches of memory, and lazyStretch
	// makes one while a promise is resolved.
	stretchClaims map[string][]stretchClaim
	lazyStretch   func(ref *logic.Term, stretch spans.Span) *logic.Term
	// claimDefs holds what each boolean of a row or a stretch claim
	// stands for, quantified, for the one question that looks for a
	// contradiction in a promise: assumed only at the cells read, two
	// claims that cannot both hold would never meet.
	claimDefs []*logic.Term
	// boundSink, while a quantifier of a formula is read, gathers the
	// facts of reads under it; see specEnv.OpenBound.
	boundSink *state
	// misreadAs, when set, receives an annotation that cannot be resolved,
	// in place of the diagnostic at the annotation.
	misreadAs func(c *clause, err error)
	// distinct holds the errors met that differ from each other: those
	// made in the body and those of sentinels. background holds the facts
	// noted so far that speak of inputs alone and are true of every input,
	// by their text in backgroundSeen; see fact.
	distinct []*logic.Term
	// opaqueErrors holds the opaque error variables met, and madeHere the
	// errors made in the body; see noteOpaque.
	opaqueErrors, madeHere []*logic.Term
	// typedMet says that the function met an error a conversion of a
	// value of a concrete type made, and typedTypes holds the types of
	// those on which == is identity, in the order met (dyntypes.go).
	typedMet   bool
	typedTypes []types.Type
	// isPairs holds the applications of is met, error and target, which
	// a type met later states what errors.Is reports of (typedTrees).
	isPairs [][2]*logic.Term
	// asPairs holds the walks of errors.As and errors.AsType asked; see
	// noteAs.
	asPairs []asPair
	// ifaceConversions holds the conversions to interfaces other than
	// error made so far, whose tags and held values are stated once the
	// path meets dynamic types (dynMetIn), and metTypes the types whose
	// held values an error converted to an interface shares (F34).
	// keyedFacts holds what conversions say of keyedByHeld, which only
	// what an interface value holds is read with, stated with the rest.
	ifaceConversions []ifaceConversion
	metTypes         []types.Type
	keyedFacts       []*logic.Term
	// madeTypes holds, by the name of an error a call of errors.New or
	// fmt.Errorf made, the canonical name of its type when it is known.
	madeTypes map[string]string
	// taggedTypes holds the types whose tags the function may state, and
	// ifaceTargets the interfaces it asserts to; see noteTagged.
	taggedTypes  []types.Type
	ifaceTargets []types.Type
	// eqPairs holds the comparisons of two interface values made so far;
	// see ifacesEqual.
	eqPairs []eqPair
	// madeFixed holds the references of the fixed variables met whose
	// initialisers made an allocation with a size, which are apart, and
	// fixedMet the fixed variables met; see fixedValue.
	madeFixed []*logic.Term
	fixedMet  map[string]fixedMet
	// inertVals holds the names of the values of the inert fixed variables
	// met; see inertFixed and dropInert.
	inertVals map[string]bool
	// assignedMet holds, by key, the assigned package-level variables the
	// function read, which the always-fails check samples.
	assignedMet map[string]*types.Var
	// inInitialiser is set while an initialiser of a package-level
	// variable is run as code (initcalls.go).
	inInitialiser bool
	// labels holds where break and continue with a label go while the
	// statement the label labels is verified; see labels.go.
	labels map[*types.Label]*labelTarget
	// exitReached is set once a call that may end the process has been
	// made in the function's own frame; see verify.
	exitReached bool
	// deferring counts the deferred calls being run at a return; a call
	// that may end the process is refused while it is not zero.
	deferring int
	// epochBy names the call whose targets are being forgotten, and
	// stateNote ends the message of a check that fails while it is set;
	// see stateHint.
	epochBy   string
	stateNote func(st *state, guard []*logic.Term, conjunct *logic.Term) string
	// initFailed is set when such a run reported a call outside its
	// Requires; initChecked records calls whose initialiser checks already
	// ran before any early abort (F17 of F45).
	initFailed  bool
	initChecked map[*ast.CallExpr]bool
	// skipConjunct, when set, leaves a conjunct out of the clauses that
	// checkClauseFramed proves: a lock clause where it is not proved.
	skipConjunct func(*logic.Node) bool
	// boxedMet holds, by key, the kind-3 variables the function met; see
	// noteBoxed.
	boxedMet map[string]*types.Var
	// writesOf holds what each node of the call graph writes of the
	// package-level variables of the package; see nodeWrites.
	writesOf map[*callNode][]*types.Var
	// initStorage holds the variables that the check of a group's
	// initialisation reads from storage, fixed ones too (varinv.go).
	initStorage map[*types.Var]bool
	// groupReading is set while the invariants of a group are read.
	groupReading bool
	// groupNames collects, while the initialisation of a group is
	// checked, the package-level variables its invariants read.
	groupNames map[*types.Var]bool
	// tieLater is set when tieFailures was put off; see verified.
	tieLater bool
	// typedReads, when set, receives the values whose type facts reads
	// note; see canBeMet.
	typedReads *[]typedRead
	// unusableSets holds the sets of invariants whose use has been
	// reported as impossible, once for each function; see
	// unusableInvariants.
	unusableSets map[*invariantSet]bool
	// lostContents says, for each package-level variable read whose
	// initialiser made what it refers to and some use in the build lets a
	// reference to that out, that its contents are not known to stay as
	// initialised and where; every obligation that fails says it.
	lostContents   []string
	background     []*logic.Term
	backgroundSeen map[string]bool
	// trees holds the errors met whose tree is known, and isTargets the
	// targets of is met outside quantifiers, by their text in targetSeen;
	// see noteTree and noteIs.
	trees      []errorTree
	isTargets  []*logic.Term
	targetSeen map[string]bool
	// frameNames is set while a frame is asked: names are made in its
	// namespace, and what it materializes is dropped after; see frames.go.
	frameNames *frameNamespace
	// lastFrame is the last frame asked from an entry that did not hold,
	// and explaining the one whose clause check is proving, whose report
	// then says why it was not kept; see explainFrame.
	lastFrame, explaining *frameFailure
	// lastSplit is the answer of the split question of a loop invariant
	// that did not hold, which stands for the conjunct's own proof; see
	// framedLoop.
	lastSplit *solver.Result
	// census is set for a verifier of an attempt of a census; see
	// census.go.
	census *censusFunc
}

// run executes one task on a function, turning the panics that abandon a
// verification into diagnostics.
func (pv *pkgVerifier) run(fn *funcInfo, task func(v *fnVerifier)) {
	v := pv.newVerifier(fn)
	defer pv.costing(fn)()
	defer func() {
		switch r := recover().(type) {
		case nil, abort:
		case unsupported:
			pv.report(r.pos, r.class, "cannot verify %s: %s", fn.obj.Name(), r.msg)
		case logic.TooLarge:
			at := fn.obj.Pos()
			if fn.decl != nil {
				at = fn.decl.Name.Pos()
			}
			pv.report(at, rFormulaLimit, "cannot verify %s: a formula built to verify it has grown beyond %d nodes, "+
				"which is the limit; split the function, or the expressions in it, into smaller ones", fn.obj.Name(), logic.MaxSize)
		default:
			panic(r)
		}
	}()
	task(v)
}

// newVerifier returns a verifier for one function, with nothing known yet.
func (pv *pkgVerifier) newVerifier(fn *funcInfo) *fnVerifier {
	return &fnVerifier{
		pkgVerifier: pv, fn: fn, entry: map[*types.Var]value{}, names: map[string]int{},
		reached: map[*funcInfo]bool{}, bitTerms: map[string]*logic.Term{}, lowZeros: map[string]uint{}, bitOrigins: map[string]bitOrigin{}, forgotten: map[string]forgottenPart{}, inputs: map[string]bool{}, layers: map[string]*layer{}, typing: map[*logic.Term]bool{}, rowClaims: map[string][]rowClaim{}, convertedAt: map[string]conversion{}, stretchClaims: map[string][]stretchClaim{},
		backgroundSeen: map[string]bool{}, targetSeen: map[string]bool{}, inlining: map[*ast.FuncLit]bool{}, joins: map[string]*joinedRegion{},
		converting: map[ast.Expr]int{},
		held:       map[ast.Expr]value{},
		epochs:     map[string]*epoch{},
	}
}

// bodyOrigins returns what the variables of the function being verified are
// assigned, from the body of the declared function it is part of: a
// function value made there is verified on its own, but the variables it
// captures are assigned around it.
func (v *fnVerifier) bodyOrigins() *origins {
	body := v.originBody
	if body == nil && v.fn.decl != nil {
		body = v.fn.decl.Body
	}
	if body == nil {
		return emptyOrigins(v.info)
	}
	return v.originsOf(body)
}

// enter builds the state on function entry: parameters hold arbitrary values
// that satisfy the precondition, slice parameters with the same element type
// share no element, and results hold their zero values.
func (v *fnVerifier) enter() *state {
	fn := v.fn
	st := &state{vals: map[*types.Var]value{}, mem: memory{}, brk: logic.Const("brk", logic.Ref), noted: map[string]bool{}}
	v.entryBrk = st.brk
	v.inputs[st.brk.Name] = true
	st.assume(logic.Le(logic.IntLit(1), st.brk))
	for i, param := range fn.params {
		leaves, ok := layoutOf(param.Type())
		if !ok && v.lenient {
			continue
		}
		if !ok {
			// A receiver or a parameter without a name is still named in
			// the message, which would otherwise read "parameter  has".
			what := "parameter " + param.Name()
			if param.Name() == "" {
				what = "a parameter without a name"
				if fn.obj != nil && fn.obj.Type().(*types.Signature).Recv() == param {
					what = "the receiver, which has no name,"
				}
			}
			// A census goes on without the parameter; a use of it refuses
			// with the class of its type.
			if v.censusRefuse(param.Pos(), typeClass(param.Type()), fmt.Sprintf("%s has unsupported type %s%s", what, param.Type(), unsupportedHint(param.Type()))) {
				continue
			}
			v.unsupported(param.Pos(), typeClass(param.Type()), fmt.Sprintf("%s has unsupported type %s%s", what, param.Type(), unsupportedHint(param.Type())))
		}
		v.refuseTooLarge(param.Pos(), param.Type())
		// Every parameter is its own unknown, including blank ones, which
		// all share the name "_".
		name := param.Name()
		if name == "" || name == "_" {
			name = fmt.Sprintf("_@%d", i)
		}
		// The $ keeps the names of parameters apart from the names the
		// verifier uses itself, such as that of the bound of memory.
		name = "$" + name
		val := make(value, len(leaves))
		for j, lf := range leaves {
			val[j] = logic.Const(name+lf.path, lf.sort)
			v.inputs[val[j].Name] = true
		}
		st.vals[param], v.entry[param] = val, val
		typed := v.wellFormed(val, param.Type(), st.brk)
		v.typing[typed] = true
		st.assume(typed)
	}
	if fn.receiver != nil {
		// The receiver of the contract of an interface method is an
		// interface value like a parameter.
		val := value{logic.Const("$"+fn.receiver.Name(), logic.Ref)}
		v.inputs[val[0].Name] = true
		st.vals[fn.receiver], v.entry[fn.receiver] = val, val
		typed := v.wellFormed(val, fn.receiver.Type(), st.brk)
		v.typing[typed] = true
		st.assume(typed)
		// A method is never run on a nil interface value: the call
		// panics before it.
		st.assume(logic.Not(isNilRef(val)))
	}
	for _, pair := range overlapping(fn) {
		if v.entry[pair[0]] != nil && v.entry[pair[1]] != nil {
			st.assume(v.separate(v.entry[pair[0]], v.entry[pair[1]], pair[0].Type()))
		}
	}
	// Interface parameters with states that are not nil have homes of
	// their own, which every caller has shown.
	for _, pair := range v.sharing(fn) {
		if v.entry[pair[0]] != nil && v.entry[pair[1]] != nil {
			st.assume(v.apartHomes(v.entry[pair[0]], pair[0].Type(), v.entry[pair[1]], pair[1].Type()))
			// And the states of each lie outside the footprint of the
			// other (F28).
			premises, claims := v.statesOutside(logic.Const(entryRegion+footprintRegion, footprintSort), v.entry[pair[0]], v.entry[pair[1]], pair[0].Type(), pair[1].Type())
			for _, fact := range append(premises, claims...) {
				st.assume(fact)
			}
		}
	}
	// Every caller has proved the invariants of what it passes.
	for _, param := range fn.params {
		if v.entry[param] != nil {
			v.assumeInvariants(st, nil, memory{}, v.entry[param], param.Type(), "entry")
		}
	}
	for _, result := range fn.results {
		_, ok := layoutOf(result.Type())
		if !ok && v.lenient {
			continue
		}
		if !ok && v.censusRefuse(fn.obj.Pos(), typeClass(result.Type()), fmt.Sprintf("result type %s is not supported%s", result.Type(), unsupportedHint(result.Type()))) {
			continue
		}
		if !ok {
			v.unsupported(fn.obj.Pos(), typeClass(result.Type()), fmt.Sprintf("result type %s is not supported%s", result.Type(), unsupportedHint(result.Type())))
		}
		v.refuseTooLarge(result.Pos(), result.Type())
		st.vals[result] = zeroValue(result.Type())
	}
	v.noteEndsPairs(st)
	pre := &specEnv{v: v, sink: st, fn: fn, args: v.entry, now: memory{}}
	for _, c := range fn.requires {
		v.assumeKeeping(st, c, pre, "entry")
	}
	// The invariants of the groups the function names hold when it is
	// called (V3). One it reaches only through calls it cannot break, since
	// its frame covers none of the group's variables, so it needs nothing of
	// them.
	for _, g := range v.groupsNamed(fn) {
		v.assumeGroup(st, nil, memory{}, g, "entry", v.lockBoundary(fn))
	}
	v.frame = v.targets(fn, v.entry, st, memory{})
	v.used = make([]bool, len(v.frame))
	v.enterReaches(st)
	return st
}

// findLooped returns, for every defer statement of a body, whether it lies
// inside a loop of its own frame, the function or a literal.
func findLooped(body *ast.BlockStmt) map[*ast.DeferStmt]bool {
	looped := map[*ast.DeferStmt]bool{}
	var scan func(root ast.Node, inLoop bool)
	scan = func(root ast.Node, inLoop bool) {
		ast.Inspect(root, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				if n != root {
					scan(n.Body, false)
					return false
				}
			case *ast.ForStmt, *ast.RangeStmt:
				if n != root && !inLoop {
					scan(n, true)
					return false
				}
			case *ast.DeferStmt:
				looped[n] = inLoop
			}
			return true
		})
	}
	scan(body, false)
	return looped
}

// findBoxed returns the variables whose address a function body takes: with
// &x or &x.f, or by calling a method with a pointer receiver on x or x.f,
// or using such a method as a value, as in x.M. Such a variable is kept in memory, in an allocation of its own that is
// created where the variable is declared, so that a pointer to it is like
// any other pointer: a write through the pointer changes the variable, and
// a write to the variable is seen through the pointer.
func (v *fnVerifier) findBoxed(body *ast.BlockStmt) map[*types.Var]bool {
	boxed := map[*types.Var]bool{}
	targets := v.placeTargets(body)
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.UnaryExpr:
			if root := v.localRoot(n.X); n.Op == token.AND && root != nil && !(targets[n] && boxable(root.Type())) {
				boxed[root] = true
			}
		case *ast.SliceExpr:
			// Slicing an array takes its address.
			if root := v.localRoot(n.X); root != nil && isArray(v.info.TypeOf(n.X)) {
				boxed[root] = true
			}
		case *ast.SelectorExpr:
			// A call of a method with a pointer receiver, and a method
			// value of one, take the address of the receiver.
			sel := n
			selection := v.info.Selections[sel]
			if selection == nil || selection.Kind() != types.MethodVal {
				break
			}
			recv := selection.Obj().Type().(*types.Signature).Recv()
			if _, wantPointer := recv.Type().Underlying().(*types.Pointer); !wantPointer {
				break
			}
			// The method may be promoted from an embedded struct, whose
			// address is then the one taken; a pointer on the way there
			// means that it is not part of the variable.
			t, path := v.info.TypeOf(sel.X), selection.Index()
			for _, index := range path[:len(path)-1] {
				object, isStruct := t.Underlying().(*types.Struct)
				if !isStruct {
					return true
				}
				t = object.Field(index).Type()
			}
			// A method of a single value takes the address of a variable
			// that holds one directly; one reached through a field is an
			// interior pointer, refused at the call (receiver).
			// A pointer is passed as it is: only a value has its address
			// taken by a method with a pointer receiver.
			if _, isStruct := t.Underlying().(*types.Struct); !isStruct && !numberArray(t) && !(boxable(t) && !isPointerType(t) && len(path) == 1) {
				break
			}
			if root := v.localRoot(sel.X); root != nil {
				boxed[root] = true
			}
		}
		return true
	})
	return boxed
}

// localRoot returns the local variable of a modelled struct type that an
// expression is, or is a field of, without a pointer in between.
func (v *fnVerifier) localRoot(e ast.Expr) *types.Var {
	// A variable of a single value lives in memory only when its own
	// address is taken.
	outer := ast.Unparen(e)
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			variable, ok := v.info.ObjectOf(x).(*types.Var)
			if !ok || variable.IsField() || variable.Parent() == v.pass.Pkg.Scope() || variable.Pkg() != v.pass.Pkg {
				return nil
			}
			_, isStruct := variable.Type().Underlying().(*types.Struct)
			if _, modelled := layoutOf(variable.Type()); !(isStruct || isArray(variable.Type()) || boxable(variable.Type()) && ast.Unparen(e) == outer) || !modelled {
				return nil
			}
			return variable
		case *ast.SelectorExpr:
			selection := v.info.Selections[x]
			if selection == nil || selection.Kind() != types.FieldVal {
				return nil
			}
			t := v.info.TypeOf(x.X)
			for _, index := range selection.Index() {
				object, isStruct := t.Underlying().(*types.Struct)
				if !isStruct {
					return nil
				}
				t = object.Field(index).Type()
			}
			e = x.X
		case *ast.IndexExpr:
			// &a[i] of an array that a variable holds puts the array in
			// memory, as slicing it does.
			if !isArray(v.info.TypeOf(x.X)) {
				return nil
			}
			e = x.X
		default:
			return nil
		}
	}
}

// bind gives a variable that is being created its first value. One that
// lives in memory gets a new allocation, so each execution of a declaration
// creates a variable of its own.
func (v *fnVerifier) bind(st *state, variable *types.Var, val value) {
	checkGrowth(val)
	if v.boxed[variable] {
		val = v.newObject(st, storedAs(variable.Type()), val)
	}
	st.vals[variable] = val
}

// current returns the value a variable has, or nil if it has none.
func (v *fnVerifier) current(st *state, variable *types.Var) value {
	val := st.vals[variable]
	if val != nil && v.boxed[variable] {
		return v.pointedIn(st, st.mem, storedAs(variable.Type()), val)
	}
	return val
}

// verify symbolically executes one annotated function from a state that
// satisfies its precondition and checks every obligation met on the way.
// Afterwards every entry of its Modifies clauses must have been needed, so
// that the clauses cannot promise callers less than the function keeps.
func (v *fnVerifier) verify() {
	fn := v.fn
	if fn.decl.Body == nil {
		v.unsupported(fn.decl.Pos(), rNoBody, "the function has no body")
	}
	sig := fn.obj.Type().(*types.Signature)
	if sig.TypeParams() != nil || sig.RecvTypeParams() != nil {
		if why := checkGenericTypeParams(sig); why != "" {
			v.unsupported(fn.decl.Pos(), rGenericConstraint, why)
		}
	}
	if fn.closure != nil {
		v.censusCheck("checkClosure", v.checkClosure)
	}
	v.censusCheck("checkSourceCallsUses", v.checkSourceCallsUses)
	for _, rc := range v.pkgVerifier.closures {
		if rc.outer == fn.decl && rc.refused != "" {
			v.censusCheck(fmt.Sprintf("closure %d", rc.lit.Pos()), func() { v.unsupported(rc.refusedAt, rClosure, rc.refused) })
		}
	}
	v.censusCheck("checkCopies", func() { v.checkCopies(fn.decl) })
	// A variable whose name means something else in annotations would be
	// read as that other thing, silently.
	v.censusCheck("names", func() { v.checkNames() })
	// A defer statement puts a call off until its own frame returns, the
	// function or the literal it is written in, so only a loop of that
	// frame repeats it.
	v.looped = findLooped(fn.decl.Body)
	v.boxed = v.findBoxed(fn.decl.Body)
	for _, rc := range v.pkgVerifier.closures {
		if variable := capturesBoxed(rc, v.boxed); rc.outer == fn.decl && variable != nil {
			v.censusCheck(fmt.Sprintf("captures %d", rc.lit.Pos()), func() {
				v.unsupported(rc.lit.Pos(), rClosure, fmt.Sprintf("%s captures %s, whose address is taken in %s, by & or by a method with a pointer receiver or "+
					"by slicing it, so that it lives in memory; a recursive closure cannot capture such a variable yet", closureName(rc.variable), variable.Name(), fn.obj.Name()))
			})
		}
	}
	v.captured = map[*types.Var]int{}
	v.censusCheck("classifyLiterals", v.classifyLiterals)
	v.censusCheck("checkHidden", func() { v.checkHidden(fn.decl.Body) })
	v.censusCheck("checkNotWritten", func() { v.checkNotWritten(fn.decl.Body) })
	v.reportOwnOrigins()
	st := v.enter()
	for _, variable := range slices.Concat(fn.params, fn.results) {
		if v.boxed[variable] && st.vals[variable] != nil {
			v.bind(st, variable, st.vals[variable])
		}
	}
	// A census asks nothing of the contract it looks at the function with:
	// whether its Requires can be met, or speak of the return, is what an
	// annotation of the user's decides (F2 of the design review of F41).
	if v.census == nil {
		v.checkEntry(st)
	}
	if left, ok := v.readKeysLeft(fn.measure, &specEnv{v: v, sink: st, fn: fn, args: v.entry, now: memory{}}); ok {
		// A count of keys is never negative.
		v.measureLeft = left
	} else if fn.measure != nil {
		v.measure = v.intTerm(fn.measure, &specEnv{v: v, sink: st, fn: fn, args: v.entry, now: memory{}})
		v.checkVariant(st, nil, logic.Le(logic.IntLit(0), v.measure), fn.decl.Name.Pos(),
			"variant of the function may be negative: %s", fn.measure.text)
	}
	body := fn.decl.Body
	v.seq(body.List, body.Lbrace, body.Rbrace, st, ctrl{}, func(end *state) {
		v.censusCheck("end", func() { v.returned(end, nil, body.Rbrace) })
	})
	// A conversion to an interface type of a value without an expression
	// of its own was not checked anywhere.
	if unplaced := v.findConversions().unplaced[fn.decl]; len(unplaced) > 0 {
		v.censusCheck("unplaced", func() {
			v.unsupported(unplaced[0], rConvUnplaced, "Go converts a value to an interface type here, and which expression it converts could not be told, "+
				"as for one result of a call with several, so the conversion cannot be checked; assign the value to a variable of its own type first")
		})
	}
	// A census proves nothing, so what follows, which judges what was
	// proved, does not run.
	if v.census != nil {
		return
	}
	// Which calls decide the failures only says whether the function is
	// excused by the always-fails check, which a function that reported a
	// fault of its own is judged by only if a caller needs it; see
	// verified.
	if v.fn.reportedHere && v.tracksFailure {
		v.tieLater = true
	} else {
		v.tieFailures()
	}
	// An Exits annotation that no call of the body needs is reported, as
	// Modifies is checked, so that it cannot stay once the exit is gone.
	if c := fn.exitsClause; c != nil && !v.exitReached && !fn.failed {
		v.report(c.pos, rObligation, "%s has an Exits annotation, but nothing it calls may end the process; remove it, "+
			"since an Exits annotation must say exactly whether the function may end the process", fn.obj.Name())
	}
	needed := map[int]bool{}
	for i, t := range v.frame {
		needed[t.mod] = needed[t.mod] || v.used[i]
	}
	reported := map[int]bool{}
	for _, t := range v.frame {
		// After a failure the state may hold a false assumption, under
		// which nothing is needed. A clause that names an owner gives
		// several targets, and is needed when one of them is.
		if !needed[t.mod] && !fn.failed && !reported[t.mod] && (fn.closure == nil || !fn.closure.outputMods[t.mod]) {
			reported[t.mod] = true
			v.report(t.clause.pos, rObligation, "Modifies lists %s, but %s never needs to modify it; "+
				"a Modifies clause must list exactly what the function may write", t.text, fn.obj.Name())
		}
	}
}

// checkNames refuses a variable whose name means something else in
// annotations, which would be read as that other thing, silently.
func (v *fnVerifier) checkNames() {
	fn := v.fn
	ast.Inspect(fn.decl, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			variable, isVar := v.info.Defs[id].(*types.Var)
			local := !slices.Contains(fn.params, variable) && !slices.Contains(fn.results, variable)
			if isVar && !variable.IsField() && fn.ambiguous(id.Name, local) {
				v.unsupported(id.Pos(), rAmbiguousName, fmt.Sprintf("the variable %s has a name that means something else in annotations; rename it", id.Name))
			}
		}
		return true
	})
}

// checkEntry checks the contract a function is verified against where it
// starts: that something can satisfy its Requires, and that its Ensures
// speaks of the return.
func (v *fnVerifier) checkEntry(st *state) {
	fn := v.fn
	// A precondition that nothing satisfies would make every claim about
	// the function provable.
	if v.quickly(st, nil, logic.False()) {
		if why := v.lockContradiction(fn); why != "" {
			v.report(fn.decl.Name.Pos(), rAnnotationFault, "%s", why)
		} else {
			v.report(fn.decl.Name.Pos(), rAnnotationFault, "nothing can satisfy the Requires clauses of %s together with what the types of its parameters guarantee, "+
				"so verifying it would prove nothing", fn.obj.Name())
		}
	} else {
		v.checkDeclaredRequires(st)
		v.checkHiddenRequires(st)
	}
	for _, refused := range v.entryOnly(st) {
		v.report(refused.clause.pos, rAnnotationFault, "%s", refused.message(fn.obj.Name()))
	}
}

func (v *fnVerifier) unsupported(pos token.Pos, class refusal, msg string) {
	class.check()
	v.censusRefused()
	panic(unsupported{pos, msg, class})
}

// misread handles an annotation that cannot be resolved: it is reported at
// the annotation, and the verification of the function is abandoned.
func (v *fnVerifier) misread(c *clause, err error) {
	if v.misreadAs != nil {
		v.misreadAs(c, err)
		panic(abort{})
	}
	v.report(c.pos, rAnnotationFault, "in %s annotation: %v", c.kind, err)
	// An annotation of another declaration, read here, is reported at it,
	// which may be a report its own verification makes too. The function
	// being verified stops here, so it gets a report of its own.
	if !v.ownClause(c) {
		at := v.pass.Fset.Position(c.pos)
		v.censusRefused()
		panic(unsupported{pos: v.askAt, class: rUnreadable, msg: fmt.Sprintf("an annotation that it relies on here cannot be read: the %s annotation at %s:%d:%d (%v)",
			c.kind, filepath.Base(at.Filename), at.Line, at.Column, err)})
	}
	panic(abort{})
}

// ownClause reports whether a clause is one of the function being verified,
// or of the contract it is verified against.
func (v *fnVerifier) ownClause(c *clause) bool {
	for _, fn := range []*funcInfo{v.fn, v.fn.spelling()} {
		if slices.Contains(fn.requires, c) || slices.Contains(fn.ensures, c) || slices.Contains(fn.body, c) || fn.measure == c ||
			slices.ContainsFunc(fn.modifies, func(m *modTarget) bool { return m.clause == c }) {
			return true
		}
	}
	return false
}

// fresh returns a new symbolic constant. The @ keeps generated names apart
// from Go identifiers.
func (v *fnVerifier) fresh(base string, sort logic.Sort) *logic.Term {
	if strings.HasPrefix(base, transportMark) {
		panic("vego: internal error: a name is made in the namespace of renamed states")
	}
	// A frame makes its names in a namespace of its own, which nothing
	// outside it sees; see frames.go.
	if f := v.frameNames; f != nil {
		f.count++
		return logic.Const(fmt.Sprintf("%s%s@%d", frameMark, base, f.count), sort)
	}
	v.names[base]++
	name := fmt.Sprintf("%s@%d", base, v.names[base])
	v.made = append(v.made, name)
	return logic.Const(name, sort)
}

// unknown returns a value of the given type about which nothing is known
// beyond what the type guarantees.
func (v *fnVerifier) unknown(base string, t types.Type, st *state) value {
	leaves, _ := layoutOf(t)
	val := make(value, len(leaves))
	for i, lf := range leaves {
		val[i] = v.fresh(base+lf.path, lf.sort)
	}
	st.assume(v.wellFormed(val, t, st.brk))
	return val
}

// formula resolves a parsed annotation against an environment. Errors are
// reported at the annotation and abandon the verification of the function.
func (v *fnVerifier) formula(c *clause, node *logic.Node, env logic.Env) *logic.Term {
	t, err := v.resolverOf(c).Formula(node, env)
	if err != nil {
		v.misread(c, err)
	}
	if spec, ok := env.(*specEnv); ok {
		v.noteIs(spec.sink, t)
	}
	return t
}

func (v *fnVerifier) intTerm(c *clause, env logic.Env) *logic.Term {
	t, err := v.resolverOf(c).IntTerm(c.node, env)
	if err != nil {
		v.misread(c, err)
	}
	return t
}

// check tries to prove a goal on the current path, under an optional guard
// for conditionally evaluated expressions, and reports a diagnostic when the
// proof fails. The goal is assumed afterwards either way so that one failure
// is reported once instead of cascading.
func (v *fnVerifier) check(st *state, guard []*logic.Term, goal *logic.Term, pos token.Pos, format string, args ...any) {
	v.checkOnly(st, guard, goal, true, pos, format, args...)
}

// checkOnly is check, which assumes the goal afterwards only when told to.
func (v *fnVerifier) checkOnly(st *state, guard []*logic.Term, goal *logic.Term, assume bool, pos token.Pos, format string, args ...any) {
	for _, conjunct := range logic.Conjuncts(goal) {
		if conjunct.Op == logic.OpTrue {
			continue
		}
		done := v.at(pos)
		result := v.attempt(st, guard, conjunct)
		done()
		v.answered(st, guard, conjunct, result, assume, pos, format, args...)
	}
}

// answered is what checkOnly does with the answer to one conjunct: it
// reports the conjunct unless it was proved, and assumes it when told to.
func (v *fnVerifier) answered(st *state, guard []*logic.Term, conjunct *logic.Term, result solver.Result, assume bool, pos token.Pos, format string, args ...any) {
	if result != solver.Proved {
		// What the goal rests on may be the contents of a table that a
		// use in the build lets out, which a plain message would not say.
		lost := ""
		for _, note := range v.lostContents {
			lost += "; " + note
		}
		if note := v.stateNote; note != nil {
			v.stateNote = nil
			lost += note(st, guard, conjunct)
			v.stateNote = note
		}
		if f := v.explaining; f != nil {
			v.explaining = nil
			lost += v.explainFrame(f)
		}
		lost += v.memoryNote(st, guard, conjunct)
		v.report(pos, rObligation, "%s%s%s", fmt.Sprintf(format, args...), lost, limitNote(result))
	}
	if assume {
		st.assume(logic.Implies(logic.And(guard...), conjunct))
	}
}

// checkClause checks every conjunct of an annotation separately so that the
// diagnostic can quote the part that failed.
//
// A conjunct that is valid(x) may be proved by a frame (frames.go).
func (v *fnVerifier) checkClause(c *clause, env logic.Env, st *state, guard []*logic.Term, pos token.Pos, what string) {
	v.checkClauseFramed(c, env, st, guard, pos, what, nil)
}

// logging returns a continuation that logs, before it goes on, whether
// memory changed in the statement, for the message of a frame that does
// not hold (frames.go).
func (v *fnVerifier) logging(s ast.Stmt, k func(*state)) func(*state) {
	return func(after *state) {
		after.logWrite(s.Pos(), writeOf(s))
		k(after)
	}
}

// seq executes a statement list. Annotations between two statements are
// handled before the later one: assertions are checked in place and loop
// annotations are handed to the loop that follows them.
func (v *fnVerifier) seq(list []ast.Stmt, from, to token.Pos, st *state, c ctrl, k func(*state)) {
	spec := &loopSpec{}
	until := to
	if len(list) > 0 {
		until = list[0].Pos()
	}
	for _, clause := range v.fn.body {
		if clause.pos < from || clause.pos >= until {
			continue
		}
		switch clause.kind {
		case "Assert":
			v.checkClause(clause, v.bodyEnv(st, clause.pos), st, nil, clause.pos, "assertion may not hold")
		case "Snapshot":
			v.takeSnapshot(clause, st)
		case "Invariant":
			spec.invariants = append(spec.invariants, clause)
		case "Visited":
			// checkVisited reports one that stands anywhere but directly
			// above a range over a map, or a second one.
			spec.visited = clause
		default:
			if spec.variant != nil {
				v.report(clause.pos, rAnnotationFault, "loop already has a Variant; give it exactly one")
				continue
			}
			spec.variant = clause
		}
	}
	var loop ast.Stmt
	if len(list) > 0 {
		switch first := list[0].(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			loop = list[0]
		case *ast.LabeledStmt:
			// The annotations of a labelled loop stand above its label.
			switch first.Stmt.(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				loop = first.Stmt
			}
		}
	}
	if loop == nil && len(spec.invariants) > 0 && len(list) > 0 {
		// Above any other statement, an invariant belongs to the runs of
		// the functions that the one call of the statement hands over.
		if call, why := v.handInvariantCall(list[0]); why != "" {
			for _, clause := range spec.invariants {
				v.report(clause.pos, rAnnotationFault, "%s", why)
			}
		} else {
			if v.handInvariants == nil {
				v.handInvariants = map[*ast.CallExpr][]*clause{}
			}
			v.handInvariants[call] = spec.invariants
		}
		spec.invariants = nil
	}
	if loop == nil {
		for _, clause := range append(slices.Clip(spec.invariants), spec.variant) {
			if clause != nil {
				v.report(clause.pos, rAnnotationFault, "%s annotation must be directly above a for loop", clause.kind)
			}
		}
	}
	if len(list) == 0 {
		k(st)
		return
	}
	defer v.at(list[0].Pos())()
	rest := func(next *state) { v.seq(list[1:], list[0].End(), to, next, c, k) }
	v.censusStmt(list[0], st, c, rest, func(rest func(*state)) {
		switch s := list[0].(type) {
		case *ast.ForStmt:
			v.forStmt(s, spec, nil, st, v.logging(s, rest))
		case *ast.RangeStmt:
			v.rangeStmt(s, spec, st, v.logging(s, rest))
		case *ast.LabeledStmt:
			v.labeled(s, spec, st, c, rest)
		default:
			v.stmt(s, st, c, rest)
		}
	})
}

// stmt executes one statement and passes every resulting state to k.
// Statements that leave the current block (return, break, continue, panic)
// do not call k.
func (v *fnVerifier) stmt(s ast.Stmt, st *state, c ctrl, k func(*state)) {
	// Where memory changed is logged for the message of a frame that does
	// not hold (frames.go).
	if _, block := s.(*ast.BlockStmt); !block {
		k = v.logging(s, k)
	}
	switch s := s.(type) {
	case *ast.EmptyStmt:
	case *ast.BlockStmt:
		v.seq(s.List, s.Lbrace, s.Rbrace, st, c, k)
		return
	case *ast.ExprStmt:
		call, ok := ast.Unparen(s.X).(*ast.CallExpr)
		if !ok {
			v.unsupported(s.Pos(), rStmtExpr, "this expression statement is not supported")
		}
		if isBuiltin(v.info, call, "panic") {
			v.check(st, nil, logic.False(), s.Pos(), "panic may be reachable")
			return
		}
		if isBuiltin(v.info, call, "copy") {
			v.evaluate(st, func() { v.copyInto(call, st, nil) })
			break
		}
		if isBuiltin(v.info, call, "delete") {
			if _, _, multi := multiArgCall(v.info, call); multi || len(call.Args) < 2 {
				v.unsupported(call.Pos(), rCallMultiArgs, "a call with several results as the arguments of delete is not supported yet; bind the results to variables first")
			}
			v.refuseWriteThroughAs(&ast.IndexExpr{X: call.Args[0], Index: call.Args[1]}, types.ExprString(call))
			v.deleteKey(call, st)
			break
		}
		if isBuiltin(v.info, call, "clear") {
			if len(call.Args) != 1 {
				v.unsupported(call.Pos(), withDetail(rBuiltin, "clear"), "clear is only supported with one argument")
			}
			v.refuseWriteThroughAs(&ast.IndexExpr{X: call.Args[0]}, types.ExprString(call))
			switch t := v.info.TypeOf(call.Args[0]); {
			case isMap(t):
				v.clearMap(call, st)
			case isSlice(t):
				v.evaluate(st, func() { v.clearSlice(call, st) })
			default:
				v.unsupported(call.Pos(), withDetail(rBuiltin, "clear"), fmt.Sprintf("clear on a %s is not supported", t))
			}
			break
		}
		v.evaluate(st, func() {
			defer v.begin()()
			v.call(call, st, nil)
		})
		// After a call that never returns nothing runs: the process has
		// ended (exits.go).
		if callee := v.pkgVerifier.calleeAt(call); callee != nil && v.literalOf(call) == nil && neverReturns(v.contractOf(callee)) {
			return
		}
	case *ast.AssignStmt:
		if v.pkgVerifier.closureAssigns[s] != nil {
			// The closure is verified on its own; its variable holds no
			// value, since every use of it is a call.
			break
		}
		v.assign(s, st, k)
		return
	case *ast.IncDecStmt:
		delta := logic.IntLit(1)
		if s.Tok == token.DEC {
			delta = logic.IntLit(-1)
		}
		var target lvalue
		var current *logic.Term
		v.refuseWriteThrough(s.X)
		v.evaluate(st, func() {
			target = v.lvalue(s.X, st, nil)
			current = v.loadRecorded(target, st, nil, exprStart{})[0]
		})
		if current.Sort == logic.Float {
			current = v.opaque(s.Tok, current)
		} else {
			current = logic.Add(current, delta)
			v.checkFits(st, nil, current, v.info.TypeOf(s.X), s.Pos(), operation(s.Tok))
		}
		v.store(target, value{current}, st)
	case *ast.DeclStmt:
		v.declare(s, st)
	case *ast.IfStmt:
		v.ifStmt(s, st, c, k)
		return
	case *ast.SwitchStmt:
		v.switchStmt(s, st, c, k)
		return
	case *ast.ReturnStmt:
		v.returnStmt(s, st)
		return
	case *ast.BranchStmt:
		switch {
		case s.Label == nil && s.Tok == token.BREAK && c.brk != nil:
			c.brk(st)
		case s.Label == nil && s.Tok == token.CONTINUE && c.cont != nil:
			c.cont(st)
		case s.Label != nil && (s.Tok == token.BREAK || s.Tok == token.CONTINUE):
			v.jump(s, st)
		case s.Tok == token.FALLTHROUGH:
			// switchStmt runs the next clause in its place; one that it
			// did not take is not a fallthrough Go allows.
			v.unsupported(s.Pos(), rFallthrough, "fallthrough is supported only as the last statement of a clause of an expression switch")
		default:
			v.unsupported(s.Pos(), rGoto, "goto is not supported")
		}
		return
	case *ast.DeferStmt:
		if v.sourceCallback(s.Call) != nil {
			v.unsupported(s.Pos(), rCallsAnnotation, fmt.Sprintf("a deferred call of %s, a parameter that a Calls annotation of %s gives a contract, is not supported yet; "+
				"call it, or defer a function literal that calls it", types.ExprString(s.Call.Fun), v.fn.obj.Name()))
		}
		v.deferStmt(s, st)
	case *ast.TypeSwitchStmt:
		v.typeSwitch(s, st, c, k)
		return
	default:
		kind := strings.TrimSuffix(strings.TrimPrefix(fmt.Sprintf("%T", s), "*ast."), "Stmt")
		v.unsupported(s.Pos(), stmtClass(s), strings.ToLower(kind)+" statements are not supported yet")
	}
	k(st)
}

// deferStmt executes a defer statement: the function, the receiver, and the
// arguments are settled now, and the call is put off until the function
// returns; see atReturn. Only a call of a named function or method can be
// deferred, and not inside a loop, where the number of calls put off would
// not be known.
func (v *fnVerifier) deferStmt(s *ast.DeferStmt, st *state) {
	callee := v.pkgVerifier.calleeAt(s.Call)
	lit := v.literalOf(s.Call)
	method, viaValue := throughValue(v.info, s.Call)
	switch {
	case v.looped[s]:
		v.unsupported(s.Pos(), rDeferLoop, "defer inside a loop is not supported: how many calls it puts off is not known")
	case func() bool { made, _, _ := v.pkgVerifier.decoderInPlace(s.Call); return made != nil }():
		v.unsupported(s.Pos(), rJSON, "deferring json.NewDecoder(io.LimitReader(r, n)).Decode(&x) is not supported: what it returns would be lost, and what it decodes into is checked where it is called")
	case v.pkgVerifier.encoderInPlace(s.Call) != nil:
		v.unsupported(s.Pos(), rJSON, "deferring json.NewEncoder(w).Encode(v) is not supported: what it returns would be lost, and what it encodes is checked where it is called")
	case lit != nil:
		// A literal is run at each return like any deferred call, with the
		// arguments it is given here; the variables it captures are read
		// when it runs.
		sig := v.info.TypeOf(lit).(*types.Signature)
		var args []value
		v.evaluate(st, func() {
			defer v.begin()()
			args = v.litArgs(s.Call, sig, st, nil)
		})
		st.deferred = append(slices.Clip(st.deferred), deferredCall{call: s.Call, lit: lit, litArgs: args})
		return
	case isBuiltin(v.info, s.Call, "recover"):
		v.unsupported(s.Pos(), rRecover, recoverRefused)
	case viaValue:
		v.deferValue(s, st)
		return
	case method != nil:
		v.deferMethod(s, method, st)
		return
	case callee == nil:
		v.unsupported(s.Pos(), rDeferForm, "only a call of a named function or method, of a function literal, or of a function value can be deferred; "+
			"built-in functions are not supported here")
	case errorConstructor(callee):
		v.unsupported(s.Pos(), rDeferForm, "deferring a call that only makes an error is not supported")
	case isErrorsIs(callee):
		v.unsupported(s.Pos(), rDeferForm, "deferring errors.Is is not supported: its result would be lost")
	case isAsCall(callee):
		v.unsupported(s.Pos(), rDeferForm, "deferring errors.As is not supported: what it finds would be stored after the function's checks")
	}
	fn, cut := v.contractFor(s.Call, callee, st, nil)
	if cut {
		return
	}
	if mayExit(fn) {
		v.unsupported(s.Pos(), rExitContext, fmt.Sprintf("deferring a call of %s, which may end the process, is not supported yet", v.calleeName(callee)))
	}
	if fn.calls.len() > 0 {
		v.unsupported(s.Pos(), rDeferForm, fmt.Sprintf("deferring a call of %s, which calls a function it is given, is not supported yet", callee.Name()))
	}
	if fn.decoded != nil {
		v.unsupported(s.Pos(), rJSON, fmt.Sprintf("deferring a call of %s is not supported: what it returns would be lost, and what it decodes into is checked where it is called", callee.Name()))
	}
	if fn.encoded != nil {
		// What it returns would be lost, and what it encodes is checked
		// where it is called.
		v.unsupported(s.Pos(), rJSON, fmt.Sprintf("deferring a call of %s is not supported: what it returns would be lost, and what it encodes is checked where it is called", callee.Name()))
	}
	// The deferred call itself runs later, so nothing here comes before it.
	var args map[*types.Var]value
	var runs []fmtRun
	var held map[ast.Expr]value
	// A call into a buffer or a Writer formatted into is the Sprint
	// function and the writer's own Write when it runs; see prints.go.
	writer, write := v.printedInto(s.Call, fn)
	v.evaluate(st, func() {
		defer v.begin()()
		if writer != nil {
			args = v.printedArgs(s.Call, fn, st, nil)
		} else {
			args = v.arguments(s.Call, callee, st, nil)
		}
		runs = v.formatRuns(s.Call, fn)
		held = v.heldOperands(s.Call, fn)
	})
	st.deferred = append(slices.Clip(st.deferred), deferredCall{call: s.Call, fn: fn, args: args, runs: runs, held: held, writer: writer, write: write})
}

// branch counts one more fork in the path exploration.
func (v *fnVerifier) branch(pos token.Pos) {
	v.branches++
	if v.branches > maxBranches {
		v.unsupported(pos, rPaths, "the function has too many paths to explore")
	}
	// A census walks a function again in each attempt, so the branches of
	// all its attempts are bounded too.
	if cf := v.census; cf != nil {
		cf.branches++
		if cf.branches > censusBranches {
			v.unsupported(pos, rPaths, fmt.Sprintf("the census followed more than %d branches over the attempts of the function", censusBranches))
		}
	}
}

// switchStmt executes a switch as the chain of tests Go performs: cases are
// tried top to bottom, a case expression is only evaluated when all earlier
// ones failed, and the default clause runs when none matches.
func (v *fnVerifier) switchStmt(s *ast.SwitchStmt, st *state, c ctrl, k func(*state)) {
	if s.Init != nil {
		// The initializer may continue in more than one state.
		init := s.Init
		v.stmt(init, st, c, func(next *state) {
			without := *s
			without.Init = nil
			v.switchStmt(&without, next, c, k)
		})
		return
	}
	var tagVal value
	var tagType types.Type
	if s.Tag != nil && isArray(v.info.TypeOf(s.Tag)) {
		v.unsupported(s.Tag.Pos(), rSwitchArray, fmt.Sprintf("a switch on an array of type %s is not supported yet; compare the array with == in an if", v.info.TypeOf(s.Tag)))
	}
	if s.Tag != nil {
		tagType = v.info.TypeOf(s.Tag)
		// Where the tag or a case is an interface and the other is not,
		// Go converts the other one to compare them. What cannot be
		// compared so is refused before either is evaluated.
		for _, clause := range s.Body.List {
			for _, e := range clause.(*ast.CaseClause).List {
				caseType := v.info.TypeOf(e)
				switch {
				case v.isNil(e) || isRealInterface(tagType) == isRealInterface(caseType):
				case isError(caseType) && !isError(tagType):
					// Go would convert the tag for this case alone.
					v.unsupported(e.Pos(), rSwitchIface, fmt.Sprintf("a switch on a value of type %s with a case that is an error is not supported; "+
						"convert the tag to error, as in switch error(x)", tagType))
				case isError(tagType) || isError(caseType):
					v.bothErrors(s.Tag, e, e.Pos())
				case isIface(caseType):
					v.checkEqSide(tagType, e.Pos())
				default:
					v.checkEqSide(caseType, e.Pos())
				}
			}
		}
		// A concrete tag beside a case that is an interface value is
		// converted for that case; it is evaluated once, as it is.
		var ifaceCase types.Type
		for _, clause := range s.Body.List {
			for _, e := range clause.(*ast.CaseClause).List {
				if t := v.info.TypeOf(e); ifaceCase == nil && !v.isNil(e) && isRealInterface(t) && !isRealInterface(tagType) {
					ifaceCase = t
				}
			}
		}
		v.evaluate(st, func() {
			if ifaceCase != nil {
				tagVal = v.evalCompared(s.Tag, ifaceCase, st, nil)
				return
			}
			tagVal = v.eval(s.Tag, st, nil)
		})
	}
	inner := ctrl{brk: k, cont: c.cont}
	// A clause runs its body, and one that ends in fallthrough goes on to
	// the body of the next clause in the source, default included, without
	// testing it.
	var run func(i int, st *state)
	run = func(i int, st *state) {
		clause := s.Body.List[i].(*ast.CaseClause)
		if n := len(clause.Body); n > 0 {
			if last, ok := clause.Body[n-1].(*ast.BranchStmt); ok && last.Tok == token.FALLTHROUGH {
				v.seq(clause.Body[:n-1], clause.Colon, last.Pos(), st, inner, func(next *state) { run(i+1, next) })
				return
			}
		}
		v.seq(clause.Body, clause.Colon, clauseEnd(s.Body, i), st, inner, k)
	}
	var failed []*logic.Term
	fallback := -1
	for i, clause := range s.Body.List {
		clause := clause.(*ast.CaseClause)
		if clause.List == nil {
			fallback = i
			continue
		}
		var alternatives []*logic.Term
		for _, e := range clause.List {
			guard := append(slices.Clip(failed), logic.Not(logic.Or(alternatives...)))
			var matched *logic.Term
			// Each case expression is evaluated on its own, after the
			// comparisons before it.
			v.evaluateSometimes(st, func() {
				switch {
				case s.Tag == nil:
					matched = v.expr(e, st, guard)
				case v.isNil(e) && isError(tagType):
					matched = logic.IsNil(tagVal[0])
				case v.isNil(e):
					_, isPointer := pointee(tagType)
					if !isPointer && !sliceLike(tagType) && !isMap(tagType) && !holdsCodeRef(tagType) {
						v.unsupported(e.Pos(), withDetail(rOpNil, tagType.String()), fmt.Sprintf("comparing a %s with nil is not supported", tagType))
					}
					matched = isNilRef(tagVal)
				case isIface(tagType) || isIface(v.info.TypeOf(e)):
					caseType := v.info.TypeOf(e)
					tagSide := v.eqSide(st, tagType, tagVal)
					matched = v.ifacesEqual(tagSide, v.eqSide(st, caseType, v.evalCompared(e, tagType, st, guard)), types.ExprString(s.Tag), types.ExprString(e), st, guard, e.Pos())
				case isError(tagType):
					matched = v.errorsEqual(s.Tag, e, tagVal[0], v.errorOperand(e, st, guard), e.Pos(), st, guard)
				default:
					caseVal := v.evalAs(e, tagType, st, guard)
					matched = v.valuesEqual(tagType, tagVal, caseVal, types.ExprString(s.Tag), types.ExprString(e), st, guard, e.Pos())
				}
			})
			alternatives = append(alternatives, matched)
		}
		matched := logic.Or(alternatives...)
		v.branch(clause.Pos())
		taken := st.clone()
		taken.decide(logic.And(append(slices.Clip(failed), matched)...))
		run(i, taken)
		failed = append(failed, logic.Not(matched))
	}
	st.decide(logic.And(failed...))
	if fallback < 0 {
		k(st)
		return
	}
	run(fallback, st)
}

func (v *fnVerifier) ifStmt(s *ast.IfStmt, st *state, c ctrl, k func(*state)) {
	elseIf := v.elseIfs[s.If]
	if s.Init != nil {
		// The initializer may continue in more than one state.
		v.unsplit = elseIf
		v.stmt(s.Init, st, c, func(next *state) {
			v.unsplit = false
			without := *s
			without.Init = nil
			v.ifStmt(&without, next, c, k)
		})
		v.unsplit = false
		return
	}
	v.branch(s.Pos())
	var cond *logic.Term
	evaluate := v.evaluate
	if elseIf {
		// The condition of an else if is evaluated only when the one
		// before it is false.
		evaluate = v.evaluateSometimes
	}
	evaluate(st, func() { cond = v.expr(s.Cond, st, nil) })
	// What the condition wrote is logged as the condition's, before the
	// statements of the branches log their own (frames.go).
	st.logWrite(s.Cond.Pos(), "the condition of the if statement")
	taken, skipped := st.clone(), st.clone()
	taken.decide(cond)
	skipped.decide(logic.Not(cond))
	v.seq(s.Body.List, s.Body.Lbrace, s.Body.Rbrace, taken, c, k)
	if s.Else == nil {
		k(skipped)
		return
	}
	if next, ok := s.Else.(*ast.IfStmt); ok {
		if v.elseIfs == nil {
			v.elseIfs = map[token.Pos]bool{}
		}
		v.elseIfs[next.If] = true
	}
	v.stmt(s.Else, skipped, c, k)
}
