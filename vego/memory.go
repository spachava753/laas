package vego

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"github.com/spachava753/laas/vego/internal/logic"
	"github.com/spachava753/laas/vego/internal/solver"
	"github.com/spachava753/laas/vego/internal/spans"
)

// memory holds what pointers, slices, and maps refer to. It is divided into
// regions: one for each field of each struct type, one for each kind of
// value a slice can hold that is not a struct, and a few for each map type.
// A region holds, for every allocation, a sequence indexed by position: the
// byte offset of a field, or the number of an element. A region that is
// absent has not changed since the function was entered.
//
// A struct that is part of something larger, as an element of a slice or a
// field of another struct, lies in the allocation of what it is part of, at
// its offset there. Its fields are found in the same regions whichever way
// they are reached, so a write through a pointer into a slice is seen
// through the slice.
type memory map[string]*logic.Term

// entryRegion names the contents of a region when the function is entered.
const entryRegion = "mem "

// region returns the current contents of a region.
func (m memory) region(key string, sort logic.Sort) *logic.Term {
	if current, ok := m[key]; ok {
		return current
	}
	if current := m.inEpoch(key, sort); current != nil {
		return current
	}
	return logic.Const(entryRegion+key, sort)
}

// state is the symbolic state on one execution path: the current value of
// every variable, the contents of memory, and the facts known to hold.
type state struct {
	vals map[*types.Var]value
	mem  memory
	// brk is the number below which every object that exists lies. Objects
	// are numbered in the order they are created, so anything created from
	// here on is at or above it.
	brk  *logic.Term
	hyps []*logic.Term
	// chosen holds the branches taken to get here, whose conditions are
	// among hyps too.
	chosen []choice
	// noted holds the facts about unchanged memory already added to hyps.
	noted map[string]bool
	// deferred holds the calls that defer statements have put off until the
	// function returns, in the order the statements ran.
	deferred []deferredCall
	// snapshots holds the values of the Snapshot annotations taken on the
	// path; see takeSnapshot. A map is never changed once a state holds it.
	snapshots map[*clause]*logic.Term
	// visited holds, for each Visited clause of a range over a map that
	// the path is inside, where the range has come to; see visited.go. A
	// map is never changed once a state holds it.
	visited map[*clause]*visitedSet
	// collecting is set for a state that only gathers the facts of reads
	// under a quantifier, which may mention its variables; the quantifier
	// takes them as premises and states them on their own (see
	// specEnv.OpenBound).
	collecting bool
	// kept holds where the invariants of values held on this path: each
	// entry says that a struct's invariants held of a value in a memory
	// of the path, so that a later goal can be proved by showing that
	// nothing they read has changed since (frames.go).
	kept []*keptEntry
	// writes logs the statements after which memory changed on this path,
	// for the message of a frame that did not hold (frames.go).
	writes []loggedWrite
	// loops holds the heads of the loops this path is inside or has left,
	// where their invariants were assumed (frames.go).
	loops []*loopKept
	// structsSeen holds the distinct structs this path has read or written
	// whose type holds two leaves in one region; outer links a quantifier's
	// collecting state to its enclosing state so bound reads see structs
	// noted after OpenBound (noteStruct).
	structsSeen []structValue
	outer       *state
}

// deferredCall is a call that a defer statement put off: the call, the
// contract of what it calls, and the receiver and arguments as they were
// when the defer statement ran. For a function literal, lit is the literal
// and litArgs its arguments, in order.
type deferredCall struct {
	call *ast.CallExpr
	fn   *funcInfo
	args map[*types.Var]value
	// runs are the methods that formatting what the call is given calls,
	// with the values given at the defer statement; see checkFormatRuns.
	runs []fmtRun
	// held holds the values of what it formats at the defer statement,
	// for the bound on what it builds when it runs.
	held    map[ast.Expr]value
	lit     *ast.FuncLit
	litArgs []value
	// writer and write are set for a call that printedInto names, with the
	// writer evaluated as it is; see prints.go.
	writer ast.Expr
	write  *funcInfo
}

func (st *state) clone() *state {
	return &state{
		vals: maps.Clone(st.vals), mem: maps.Clone(st.mem), brk: st.brk,
		hyps: slices.Clone(st.hyps), chosen: slices.Clone(st.chosen), noted: maps.Clone(st.noted),
		deferred: slices.Clone(st.deferred), snapshots: st.snapshots, visited: st.visited,
		kept: slices.Clip(st.kept), writes: slices.Clip(st.writes), loops: slices.Clip(st.loops),
		structsSeen: slices.Clip(st.structsSeen),
	}
}

// choice is a branch that execution took: its condition, and how many facts
// were known before it was taken.
type choice struct {
	cond   *logic.Term
	before int
}

// decide records that execution took the branch with the given condition.
func (st *state) decide(cond *logic.Term) {
	st.chosen = append(st.chosen, choice{cond, len(st.hyps)})
	st.assume(cond)
}

func (st *state) assume(fact *logic.Term) {
	if fact.Op != logic.OpTrue {
		st.hyps = append(st.hyps, fact)
	}
}

// layer records how a region was forgotten at the head of a loop: the region
// got a new unknown value, of which only this is known: what existed below
// bound and lies in none of the targets is as it was in prev.
type layer struct {
	prev    *logic.Term
	bound   *logic.Term
	targets []target
	// key is the region the layer is of.
	key string
	// flat is set for the region that holds one number for each map: how
	// many keys it has. Every other region holds a sequence per reference.
	flat bool
	// keepFreshOnly is set for a cross-region type-parameter overlap havoc
	// layer: only allocations in [v.entryBrk, bound) keep their previous
	// value; every entry allocation (< v.entryBrk) is forgotten (D1).
	keepFreshOnly bool
	// allocRef, when non-nil, marks a conditional zero-initialised slice
	// allocation for a mayBeZeroSized element (S1-4): when allocSz > 0,
	// allocRef holds allocZero everywhere; when allocSz == 0, every ref keeps
	// its previous row so aliasing an existing zero-sized slice cannot clobber it.
	allocRef  *logic.Term
	allocSz   *logic.Term
	allocZero *logic.Term
	// growth is set for a layer of the footprint region: every allocation
	// below bound keeps its cells, unless skipped holds, and every cell lies
	// below after, once that is known; see grow.
	growth  bool
	skipped *logic.Term
	after   *logic.Term
	// apart, when not nil, is set for the growth layer of a call that
	// writes no footprint (GR, frames.go): the row of a home that existed
	// before the call keeps its cells, new allocations' included, unless a
	// cell of one of these targets lay in it before the call.
	apart []target
	// emptied is set for a layer of the footprint region that defines the
	// row of one new home, as a conversion makes it, and keeps every other
	// row. defines says which cells the row holds, with the facts that
	// reading other rows needs; nil, the row is empty, as for a value whose
	// methods write nothing behind their receiver.
	emptied *logic.Term
	defines func(w *rowWalk, alloc *logic.Term, pos spans.Byte) *logic.Term
	// follows is set for a layer of the footprint region that a store into
	// an owned field leaves (step 4 of ownership in source): a row that
	// holds the owned field's cell now holds what the stored value's
	// structural footprint holds too, and every row keeps its cells.
	follows *followLayer
}

// followLayer is what a store into an owned field adds to the rows that
// hold the field's cell.
type followLayer struct {
	ref    *logic.Term
	pos    spans.Byte
	stored func(w *rowWalk, alloc *logic.Term, pos spans.Byte) *logic.Term
}

// target is a piece of memory that may be written: a stretch of positions in
// one allocation, in some regions, or one map.
type target struct {
	// cells are the regions the target reaches into. For a single struct
	// they give the position of each leaf from at; for the elements of a
	// slice the positions repeat with every element.
	cells []cell
	ref   *logic.Term
	// span is the stretch of the allocation the target covers: of bytes,
	// or of the elements of an array (internal/spans); none for a map or
	// a row.
	span spans.Span
	// single is set when the target is one struct value at lo, whose leaves
	// can be named one by one. base, when set, is the struct value the
	// target lies in, for the fact between struct values: the struct a
	// pointer points to, or the one a path to some of its fields went
	// through.
	single bool
	base   *structValue
	// elem is set for the elements of a slice, and mapType for a map. key
	// is set for one entry of a map: the number of its key.
	elem    types.Type
	mapType types.Type
	key     *logic.Term
	text    string // how the Modifies clause spells it
	clause  *clause
	// param is set when the object or array is the very one that this
	// parameter holds.
	param *types.Var
	// row is set when the target is every state of an interface value:
	// the whole row of its key in the region of states, which ref is.
	// lo and hi are nil, as for a map. holder is set to the cells of the
	// interface value when it lies in memory, which the target does not
	// cover; see checkWriteOr.
	row    bool
	holder []cell
	// fp is set when the target is the footprint of an interface value:
	// every cell that rows holds at the home ref, in every region; see
	// footprint.go. skipped, when not nil, is when the call that writes it
	// did not run.
	fp      bool
	rows    *logic.Term
	skipped *logic.Term
	// except is set, beside fp, for what a call of a parameter under Calls
	// writes: every cell but those it keeps; see sourcecalls.go.
	except *exceptCalls
	// skey is, for the footprint of an interface value, the key of the
	// value's states, whose row the footprint's epoch keeps; and, for an
	// entry that covers both, the row of states that targets spreads into
	// a target of its own (S0b of F34).
	skey *logic.Term
	// besideFootprint is set for the states of an entry whose footprint is
	// a target of its own, the one before it in the list.
	besideFootprint bool
	// besideStruct is set for the states of what a pointer points to, of
	// an entry whose struct is the target before it (A5 of S0b of F34).
	besideStruct bool
	// owned holds, for a struct that owns some of its fields, a target for
	// what each owned field refers to; targets spreads them into the list.
	// owner and ownerType are the pointer to that struct and its type.
	owned     []target
	owner     value
	ownerType types.Type
	// part is set for a target that an owner's clause gives for what one
	// of its owned fields refers to, and ownerParam is then the parameter
	// the clause names, when it names one.
	part       bool
	ownerParam *types.Var
	// sourcePart is set for a part an owned field of a declaration in
	// source gives, which C3 separates (owns.go, separateParts); what a
	// shipped owner owns keeps part 1's separation.
	sourcePart bool
	// also holds, for an entry that names an assigned package-level
	// variable, the target of what its value refers to, beside its
	// storage, which targets spreads into the list.
	also []target
	// fromVar is set on the footprint of what an interface variable that
	// an entry names by itself holds: the variable whose value it is. A
	// declared function assumes what its parameters reach apart from it
	// (enterReaches), and a caller proves it (checkReachedApart).
	fromVar *types.Var
	// reached is set for a target that code of the package a call may run
	// writes, which no Modifies clause of the callee lists (F7).
	reached bool
	// mod is the index of the Modifies clause the target comes from: a
	// clause that names an owner gives a target for the struct and one
	// for what each owned field refers to.
	mod int
}

// regions calls visit for every region the target reaches into, with the
// sort of what the region holds at one position.
func (t target) regions(visit func(key string, sort logic.Sort)) {
	if t.mapType != nil {
		_, elem := mapParts(t.mapType)
		leaves, _ := layoutOf(elem)
		visit(mapOwner(t.mapType)+countLeaf.path, countLeaf.sort)
		visit(mapOwner(t.mapType)+hasLeaf.path, hasLeaf.sort)
		for _, lf := range leaves {
			visit(mapOwner(t.mapType)+"#val"+lf.path, lf.sort)
		}
		return
	}
	seen := map[string]bool{}
	for _, c := range bothCells(t.cells) {
		if !seen[c.key] {
			seen[c.key] = true
			visit(c.key, c.sort)
		}
	}
}

// bothCells returns cells with the elem cell of each box cell beside it: a
// target that holds the cell of a box covers it in both regions, which in
// step 1 of F42 no allocation holds at one position, so that covering both
// keeps nothing that either could change (F5 of the design review).
func bothCells(cells []cell) []cell {
	if !slices.ContainsFunc(cells, func(c cell) bool { return c.either != nil }) {
		return cells
	}
	var out []cell
	for _, c := range cells {
		if c.either != nil {
			e := *c.either
			e.off = c.off
			c.either, c.arr = nil, nil
			out = append(out, c, e)
			continue
		}
		out = append(out, c)
	}
	return out
}

// reaches reports whether the target reaches into every one of the regions.
func (t target) reaches(keys []string) bool {
	found := map[string]bool{}
	t.regions(func(key string, _ logic.Sort) { found[key] = true })
	return !slices.ContainsFunc(keys, func(key string) bool { return !found[key] })
}

// same states that two values of one leaf are equal.
func (v *fnVerifier) same(a, b *logic.Term) *logic.Term {
	if a.Sort.IsSeq() {
		return logic.SeqEq(a, b, v.bound("k"))
	}
	return logic.Eq(a, b)
}

// bound returns a bound variable with a name not used before.
func (v *fnVerifier) bound(base string) *logic.Term {
	return logic.Bound(v.fresh(base+"#", logic.Int).Name, logic.Int)
}

// table returns the contents of a region for reading at ref. On the way it
// tells the state what is known to be unchanged about ref in every layer the
// region has; that is only stated for the references actually read. A fact
// about all references at once would be a quantifier in every problem that
// reads memory, which Z3 decides less often and slows Z3 down, while facts
// about the references read keep such problems free of quantifiers.
func (v *fnVerifier) table(sink *state, mem memory, key string, sort logic.Sort, ref *logic.Term) *logic.Term {
	return v.tableAt(sink, mem, key, sort, ref, nil)
}

// tableAt is table for a read of one position of the row at ref, when
// position is not nil: what a layer keeps is then stated of that cell
// alone, with no quantifier.
func (v *fnVerifier) tableAt(sink *state, mem memory, key string, sort logic.Sort, ref, position *logic.Term) *logic.Term {
	// While an evaluation unit is open, every read of memory must be a
	// recorded read or a quiet one, whether or not it tells a state what
	// it learns; a read made any other way is one whose order has not been
	// looked at.
	if u := v.unit; u != nil && u.recording == 0 && u.quiet == 0 {
		panic("vego: internal error: memory is read without being recorded in the evaluation unit")
	}
	// What a package-level variable refers to that nothing writes and no
	// other reference reaches is the same in every state; see readOnlyHere.
	if ref != nil && ref.Op == logic.OpConst {
		if variable, ok := v.readOnlyRefs[ref.Name]; ok {
			return readOnlyRegion(variable, key, sort)
		}
	}
	current := mem.region(key, sort)
	if sink == nil {
		return current
	}
	// A region is a chain of writes on a region a loop forgot or a join
	// made, or on the region on entry. Every such region on the way is
	// looked at once: what a layer keeps, and what a join chose, are true
	// at the reference read.
	seen := map[string]bool{}
	for pending := []*logic.Term{current}; len(pending) > 0; {
		at := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for at.Op == logic.OpStore || at.Op == logic.OpWrite || at.Op == logic.OpSpliceAt {
			at = at.Args[0]
		}
		if seen[at.Name] {
			continue
		}
		seen[at.Name] = true
		v.materialize(at.Name, at.Sort)
		note := at.Name + "|" + ref.String()
		// What gathers the facts of reads under a quantifier wants only
		// what a write through a footprint keeps; the other layers and
		// joins were never stated under a quantifier and are not now.
		if sink.collecting {
			if known := v.layers[at.Name]; known != nil {
				if hasFootprintTarget(known.targets) || hasSourcePart(known.targets) {
					v.distinctStructs(sink, known, key, ref, position)
				}
				if (hasFootprintTarget(known.targets) || hasSourcePart(known.targets) || known.keepFreshOnly || known.allocRef != nil) && !sink.noted[note] {
					sink.noted[note] = true
					sink.assume(v.unchanged(sink, at, known, ref, nil))
				}
				pending = append(pending, known.prev)
			}
			if joined := v.joins[at.Name]; joined != nil {
				pending = append(pending, joined.alternatives...)
			}
			continue
		}
		if known := v.layers[at.Name]; known != nil {
			// A position under a quantifier, of a read in a formula that no
			// gatherer collects, is stated nothing of: a fact with its bound
			// variable on the path would be out of the quantifier's scope
			// (found by step 5 of F38, after a buffer was converted).
			placed := position
			if placed != nil && hasBound(placed) {
				placed = nil
			}
			v.distinctStructs(sink, known, key, ref, placed)
			cellNote := note
			if position != nil && !known.flat && !hasBound(position) {
				cellNote = note + "@" + position.String()
			} else {
				position = nil
			}
			if !sink.noted[note] && !sink.noted[cellNote] {
				sink.noted[cellNote] = true
				sink.assume(v.unchanged(sink, at, known, ref, position))
			}
			pending = append(pending, known.prev)
		}
		if joined := v.joins[at.Name]; joined != nil {
			if !sink.noted[note] {
				sink.noted[note] = true
				fact := v.joinedAt(at, joined, ref)
				sink.assume(fact)
				// What a frame reads is a premise of its own question
				// only, and no failure is tied through it.
				if v.frameNames == nil {
					v.forwards[joined.forward].facts = append(v.forwards[joined.forward].facts, fact)
				}
			}
			pending = append(pending, joined.alternatives...)
		}
	}
	return current
}

// unchanged states what a layer preserves at one reference.
func (v *fnVerifier) unchanged(sink *state, now *logic.Term, known *layer, ref, position *logic.Term) *logic.Term {
	if known.growth {
		panic("vego: internal error: the footprint region is read through table")
	}
	if known.allocRef != nil {
		index := position
		if index == nil {
			index = v.bound("k")
		}
		sized := logic.Lt(logic.IntLit(0), known.allocSz)
		hit := logic.And(sized, logic.Eq(ref, known.allocRef))
		zeroed := logic.Implies(hit, v.same(logic.Select(logic.Select(now, ref), index), known.allocZero))
		kept := logic.Implies(logic.Not(hit), v.same(logic.Select(logic.Select(now, ref), index), logic.Select(logic.Select(known.prev, ref), index)))
		body := logic.And(zeroed, kept)
		if index == position {
			return body
		}
		return logic.Forall(index, body)
	}
	existed := logic.Lt(ref, known.bound)
	if known.keepFreshOnly {
		if v.entryBrk == nil {
			return logic.True()
		}
		existed = logic.And(logic.Le(v.entryBrk, ref), logic.Lt(ref, known.bound))
	}
	var instances []*logic.Term
	if known.flat {
		conditions := []*logic.Term{existed}
		for _, t := range known.targets {
			if t.fp {
				outside, facts := v.outsideFootprint(t, known.key, ref, logic.IntLit(0))
				conditions = append(conditions, outside)
				instances = append(instances, facts...)
				continue
			}
			if t.row && !inRowRegions(t.cells, known.key) {
				// A row of states lies in the regions of its cells alone.
				continue
			}
			conditions = append(conditions, logic.Ne(ref, t.ref))
		}
		fact := logic.Implies(logic.And(conditions...), v.same(logic.Select(now, ref), logic.Select(known.prev, ref)))
		if hasFootprintTarget(known.targets) || hasSourcePart(known.targets) {
			fact = logic.And(fact, logic.And(instances...), v.reachApart(ref, mapCell))
		}
		return fact
	}
	index := position
	if index == nil {
		index = v.bound("k")
	}
	var untouched []*logic.Term
	for _, t := range known.targets {
		switch {
		case t.fp:
			position := index
			if isMapRegion(known.key) {
				position = logic.IntLit(0)
			}
			outside, facts := v.outsideFootprint(t, known.key, ref, position)
			untouched = append(untouched, outside)
			instances = append(instances, facts...)
		case t.row && !inRowRegions(t.cells, known.key):
			// A row of states lies in the region of states alone (S0b of
			// F34, where a row's key stopped being a home).
		case !t.span.Set():
			// A map is written as a whole.
			untouched = append(untouched, logic.Ne(ref, t.ref))
		case t.single:
			// One struct value, or some of its fields: what may change is
			// the position of each of its cells in this region, and each
			// position of the run of an array, as havoc writes them, and
			// nothing between them.
			for _, c := range bothCells(t.cells) {
				if c.key != known.key {
					continue
				}
				// The cell of a box through a pointer whose #arr is known
				// changes only in the region it points into.
				var when *logic.Term
				for _, o := range t.cells {
					if o.either != nil && o.arr != nil && o.off == c.off {
						if c.key == o.key {
							when = logic.Not(o.arr)
						} else if c.key == o.either.key {
							when = o.arr
						}
					}
				}
				lo, hi := c.start(t.span.Base()), c.end(t.span.Base())
				if !c.isRun() {
					hi = logic.Add(lo, logic.IntLit(1))
				}
				touched := []*logic.Term{logic.Eq(ref, t.ref), logic.Le(lo, index), logic.Lt(index, hi)}
				if when != nil {
					touched = append(touched, when)
				}
				untouched = append(untouched, logic.Not(logic.And(touched...)))
			}
		default:
			touched := []*logic.Term{logic.Eq(ref, t.ref), t.span.Holds(v.regionOfKey(known.key), index)}
			if t.skipped != nil {
				touched = append(touched, logic.Not(t.skipped))
			}
			untouched = append(untouched, logic.Not(logic.And(touched...)))
		}
	}
	kept := v.same(logic.Select(logic.Select(now, ref), index), logic.Select(logic.Select(known.prev, ref), index))
	body := logic.Implies(logic.And(untouched...), kept)
	if hasFootprintTarget(known.targets) || hasSourcePart(known.targets) {
		position := index
		if isMapRegion(known.key) {
			position = logic.IntLit(0)
		}
		// What the footprints and the separation say of the cell is true
		// of every cell, so it stands beside the implication.
		body = logic.And(logic.And(instances...), v.reachApart(ref, spans.ByteOf(v.regionOfKey(known.key), position)), body)
	}
	if index == position {
		return logic.Implies(existed, body)
	}
	return logic.Implies(existed, logic.Forall(index, body))
}

// cell reads the one number a flat region has for a reference.
func (v *fnVerifier) cell(sink *state, mem memory, key string, lf leaf, ref *logic.Term) *logic.Term {
	return logic.Select(v.table(sink, mem, key, logic.SeqOf(lf.sort), ref), ref)
}

// row reads the sequence a region has for a reference.
func (v *fnVerifier) row(sink *state, mem memory, key string, sort logic.Sort, ref *logic.Term) *logic.Term {
	return logic.Select(v.table(sink, mem, key, logic.SeqOf(logic.SeqOf(sort)), ref), ref)
}

// fetch reads the leaves with the given cells of a value stored at a
// position of an allocation.
func (v *fnVerifier) fetch(sink *state, mem memory, cells []cell, ref, at *logic.Term) value {
	return v.fetchIn(sink, mem, cells, ref, at, nil)
}

// fetchIn is fetch for cells of a struct of type base at ref and at, when
// base is not nil: each read then also states, against the struct targets
// of the layers it meets and the structs the function converted, that two
// struct values of one type are one or lie apart (distinctStructs).
func (v *fnVerifier) fetchIn(sink *state, mem memory, cells []cell, ref, at *logic.Term, base types.Type) value {
	if base != nil {
		saved := v.readBase
		v.readBase = ptrTo(v.structAt(base, ref, at))
		defer func() { v.readBase = saved }()
		v.noteStruct(sink, *v.readBase)
	}
	val := make(value, len(cells))
	for i, c := range cells {
		if c.isRun() {
			// An array is the cut of the row its run lies in.
			row := logic.Select(v.table(sink, mem, c.key, logic.SeqOf(logic.SeqOf(c.sort)), ref), ref)
			val[i] = logic.Subseq(row, c.start(at), c.end(at))
			continue
		}
		position := c.start(at)
		region := v.skipApart(v.tableAt(sink, mem, c.key, logic.SeqOf(logic.SeqOf(c.sort)), ref, position), base, c)
		val[i] = logic.Select(logic.Select(region, ref), position)
		if c.either != nil {
			// The cell of a box through a pointer whose #arr is not known:
			// the element at the position when it is set, and the place
			// cell when it is not (R1).
			if c.arr == nil {
				panic("vego: internal error: the cell of a box is read for no pointer")
			}
			elem := logic.Select(logic.Select(v.tableAt(sink, mem, c.either.key, logic.SeqOf(logic.SeqOf(c.sort)), ref, position), ref), position)
			val[i] = logic.Ite(c.arr, elem, val[i])
		}
	}
	return val
}

// put writes the leaves with the given cells of a value stored at a position
// of an allocation.
func (v *fnVerifier) put(st *state, cells []cell, ref, at *logic.Term, val value) {
	v.putIn(st, nil, cells, ref, at, val)
}

// putIn is put for cells of a struct value of type base at ref and at, when
// base is not nil: each write of a cell of a place region records the type
// and the cell's offset in it, for R6 (skipApart). Only a write whose cells
// are counted from the start of a struct value of that type may give one.
func (v *fnVerifier) putIn(st *state, base types.Type, cells []cell, ref, at *logic.Term, val value) {
	checkGrowth(val)
	var writtenKeys []string
	for i, c := range cells {
		if c.isRun() {
			v.writeRun(st, c, ref, at, val[i])
			writtenKeys = append(writtenKeys, c.key)
			continue
		}
		if c.either != nil {
			v.writeEither(st, c, ref, at, val[i])
			writtenKeys = append(writtenKeys, c.key, c.either.key)
			continue
		}
		if base != nil && isPlaceKey(c.key) {
			v.nextBase = &storeBase{t: base, off: c.off}
		}
		v.writeAt(st, c.key, c.sort, ref, c.start(at), val[i])
		writtenKeys = append(writtenKeys, c.key)
		v.nextBase = nil
	}
	v.havocOverlapping(st, writtenKeys, ref)
}

// writeEither writes the cell of a box through a pointer whose #arr is not
// known (R2): each of the two regions gets, at the position, the value
// under the condition that the pointer points into it, and keeps what it
// held otherwise. The value is named once, so that it is not put into the
// term twice.
func (v *fnVerifier) writeEither(st *state, c cell, ref, at, written *logic.Term) {
	if c.arr == nil {
		panic("vego: internal error: the cell of a box is written for no pointer")
	}
	table := logic.SeqOf(logic.SeqOf(c.sort))
	written = v.named(st, "written", written)
	position := c.start(at)
	for _, side := range []struct {
		key  string
		when *logic.Term
	}{{c.key, logic.Not(c.arr)}, {c.either.key, c.arr}} {
		old := logic.Select(logic.Select(st.mem.region(side.key, table), ref), position)
		v.writeAt(st, side.key, c.sort, ref, position, logic.Ite(side.when, written, old))
	}
}

// storeBase is the struct value a write of a cell was made through: its
// type and the cell's offset in it.
type storeBase struct {
	t   types.Type
	off int64
}

// skipKey names a chain as one read through a struct value sees it.
type skipKey struct {
	chain *logic.Term
	key   string
	off   int64
}

// skipApart is R6. A read of a cell of a place region through a struct
// value q of type A at offset off sees the region's chain without the
// stores made through a struct value p of type B where
//
//   - S1 separates A and B (typesApart): the two values do not overlap; or
//   - B is A and the store's cell lies at another offset: by the fact of
//     F26 p and q are one value, whose cells at two offsets differ, or at
//     least the size of A apart, so that each cell lies inside its own.
//
// Either way the cell written is not the cell read, so the read over the
// store equals the read under it. The store's reference is not nil, since
// the write's own nil obligation is proved or reported, and on every
// execution that reaches it a nil p would have panicked there; the read's
// is not nil for the same reason. S1 and F26 are facts about types, true of
// every state Go makes without unsafe, so no fact that is only assumed of a
// path enters. Layers are never dropped: a layer keeps a cell only when its
// allocation is below the layer's bound and the cell lies outside its
// targets, and its targets need not be what was written (F8 of the design
// review). A write through a pointer to a single value records no base and
// is never dropped, nor is an element of an array (a run).
func (v *fnVerifier) skipApart(chain *logic.Term, base types.Type, c cell) *logic.Term {
	if base == nil || c.isRun() || !isPlaceKey(c.key) || len(v.storeBases) == 0 {
		return chain
	}
	name := skipKey{chain: chain, key: typeKey(base), off: c.off}
	if known, ok := v.skips[name]; ok {
		return known
	}
	readKey := typeKey(base)
	var kept []*logic.Term
	dropped := false
	at := chain
	for at.Op == logic.OpWrite {
		if b, ok := v.storeBases[at]; ok && (v.typesApart(b.t, base) || typeKey(b.t) == readKey && b.off != c.off && !mayBeZeroSized(base)) {
			dropped = true
		} else {
			kept = append(kept, at)
		}
		at = at.Args[0]
	}
	result := chain
	if dropped {
		result = at
		for i := len(kept) - 1; i >= 0; i-- {
			w := kept[i]
			result = logic.Write(result, w.Args[1], w.Args[2], w.Args[3])
			if b, ok := v.storeBases[w]; ok && v.frameNames == nil {
				v.storeBases[result] = b
			}
		}
	}
	// A frame changes no table of the verifier (asFrame).
	if v.frameNames == nil {
		if v.skips == nil {
			v.skips = map[skipKey]*logic.Term{}
		}
		v.skips[name] = result
	}
	return result
}

// writeRun writes an array into the run of cells it lies in: position
// start + k of the row at ref gets element k. The array is moved to the
// positions of the run by a concatenation after a fill as long as the
// start, so that the splice reads it at the same positions it writes.
func (v *fnVerifier) writeRun(st *state, c cell, ref, at, array *logic.Term) {
	table := logic.SeqOf(logic.SeqOf(c.sort))
	start := c.start(at)
	inside := array
	if start.Op != logic.OpIntLit || start.Value().Sign() != 0 {
		inside = logic.Concat(logic.Fill(start, zeroLeaf(leaf{sort: c.sort})), array)
	}
	ref, start = v.apart(st, ref, table), v.apart(st, start, table)
	if !holdsSort(inside, table) {
		st.mem[c.key] = logic.SpliceAt(st.mem.region(c.key, table), ref, inside, start, logic.Add(start, logic.IntLit(c.run)))
		return
	}
	// An array read from the region it is written to, as a copy from one
	// array in memory to another is. A splice would read the region twice
	// at every copy, and a name for the array would restate every earlier
	// copy in its fact, so the region gets a new value of which a layer
	// says that everything outside the run is as it was, and one fact
	// says what the run holds.
	prev := st.mem.region(c.key, table)
	now := v.fresh("copied "+c.key, table)
	v.layers[now.Name] = &layer{prev: prev, bound: st.brk, key: c.key,
		targets: []target{{cells: []cell{c}, ref: ref, span: spans.Bytes(at, logic.Add(at, logic.IntLit(c.off+c.run*c.unit))), single: true}}}
	k := v.bound("k")
	inRun := logic.And(logic.Le(logic.IntLit(0), k), logic.Lt(k, logic.IntLit(c.run)))
	st.assume(logic.Forall(k, logic.Implies(inRun, logic.Eq(logic.Select(logic.Select(now, ref), logic.Add(start, k)), logic.Select(array, k)))))
	st.mem[c.key] = now
}

// member reads field index of a struct value, or of the struct a pointer
// points to. It reports false for a field of a type that is not modelled.
func (v *fnVerifier) member(sink *state, mem memory, cur value, t types.Type, index int) (value, types.Type, bool) {
	object, viaPointer := pointee(t)
	if !viaPointer {
		object = t
	}
	field := object.Underlying().(*types.Struct).Field(index)
	lo, hi, ok := fieldLeaves(object, index)
	if !ok {
		return nil, field.Type(), false
	}
	if !viaPointer {
		return cur[lo:hi], field.Type(), true
	}
	cells := resolveCells(v.cellsOf(object)[lo:hi], cur)
	result := v.fetchIn(sink, mem, cells, cur[0], cur[1], object)
	v.noteTyped(sink, result, field.Type())
	v.noteEntryRefs(mem, entryCells(cells, cur[1]), cur[0], field.Type())
	v.noteReached(sink, cells, cur[0], cur[1], field.Type(), object)
	return result, field.Type(), true
}

// elementAt returns the position of the element at index of a slice.
func (v *fnVerifier) elementAt(header value, t types.Type, index *logic.Term) *logic.Term {
	return logic.Add(header[1], logic.Mul(index, logic.IntLit(v.span(elemType(t)))))
}

// element reads the element at index of a slice. It reports false when the
// element type is not modelled.
func (v *fnVerifier) element(sink *state, mem memory, header value, t types.Type, index *logic.Term) (value, bool) {
	noArrayElements(t)
	elem := elemType(t)
	_, ok := elemLayout(elem)
	var base types.Type
	if _, isStruct := elem.Underlying().(*types.Struct); isStruct {
		base = elem
	}
	result := v.fetchIn(sink, mem, v.cellsOf(elem), header[0], v.elementAt(header, t, index), base)
	// What the types say of the element, and what the other parameters
	// reach from it, are stated of one element; under a quantifier they
	// go to what gathers its facts.
	notes := sink
	if hasBound(index) && (sink == nil || !sink.collecting) {
		notes = v.boundSink
	}
	if notes != nil {
		v.noteTyped(notes, result, elem)
		v.noteReached(notes, v.cellsOf(elem), header[0], v.elementAt(header, t, index), elem, t)
	}
	if ok {
		v.noteEntryRefs(mem, entryCells(v.cellsOf(elem), v.elementAt(header, t, index)), header[0], elem)
	}
	return result, ok
}

// noArrayElements panics for a slice type whose elements are arrays. An
// element of one would lie in a region of its own while a slice of it
// reaches the same bytes through the region of the array's elements, two
// views of one memory; every operation that reaches an element of such a
// slice is refused before it gets here.
func noArrayElements(t types.Type) {
	if isArray(elemType(t)) {
		panic("vego: internal error: an element of a slice of arrays is reached")
	}
}

// typedRead is a value read from memory with its type; see canBeMet.
type typedRead struct {
	val value
	t   types.Type
}

// noteTyped records, once, what the type of a value read from memory
// guarantees. Everything in memory is a value of its type, whether or not
// the read that found it was a sensible one, so this holds unconditionally.
func (v *fnVerifier) noteTyped(sink *state, val value, t types.Type) {
	// Under a quantifier only what a value that refers to memory is
	// matters to what a write through a footprint keeps; the range of a
	// number read there is what quantified facts said before.
	if sink == nil || len(val) == 0 || sink.collecting && !holdsMemory(t) {
		return
	}
	fact := v.wellFormed(val, t, sink.brk)
	if note := "typed " + fact.String(); !sink.noted[note] {
		sink.noted[note] = true
		sink.assume(fact)
		// A read under a quantifier is restated nowhere else: its value
		// mentions the quantifier's variable.
		if v.typedReads != nil && !sink.collecting {
			*v.typedReads = append(*v.typedReads, typedRead{val: val, t: t})
		}
	}
}

// view returns the elements of a slice as a sequence, which is how an
// annotation sees a slice whose elements are single values.
func (v *fnVerifier) view(sink *state, mem memory, header value, t types.Type) (*logic.Term, bool) {
	// A struct with one field is not a single value: its field has a
	// position of its own.
	elem := elemType(t)
	if _, single := sortOf(elem); !single {
		return nil, false
	}
	only := v.cellsOf(elem)[0]
	row := v.row(sink, mem, only.key, only.sort, header[0])
	return logic.Subseq(row, header[1], logic.Add(header[1], header[2])), true
}

// storeCell writes the one number a flat region has for a reference.
func (st *state) storeCell(key string, lf leaf, ref, written *logic.Term) {
	st.mem[key] = logic.Store(st.mem.region(key, logic.SeqOf(lf.sort)), ref, written)
}

// writeAt replaces one position of the sequence a region has for a
// reference. What is written, and where, may have been read from the same
// region; see apart.
func (v *fnVerifier) writeAt(st *state, key string, sort logic.Sort, ref, at, written *logic.Term) {
	table := logic.SeqOf(logic.SeqOf(sort))
	ref, at, written = v.apart(st, ref, table), v.apart(st, at, table), v.apart(st, written, table)
	st.mem[key] = logic.Write(st.mem.region(key, table), ref, at, written)
	if v.nextBase != nil {
		if v.storeBases == nil {
			v.storeBases = map[*logic.Term]storeBase{}
		}
		v.storeBases[st.mem[key]] = *v.nextBase
	}
}

// apart returns a term that stands for t and holds no region of the given
// sort: t itself, or t named. A write puts what it writes, and where, into
// the region it writes; if those held the region, as A[0] = A[1] does, a
// run of such writes would double the region at every step.
func (v *fnVerifier) apart(st *state, t *logic.Term, region logic.Sort) *logic.Term {
	if !holdsSort(t, region) {
		return t
	}
	return v.named(st, "written", t)
}

// holdsSort reports whether a term has a part of the given sort.
func holdsSort(t *logic.Term, sort logic.Sort) bool {
	seen := map[*logic.Term]bool{}
	var holds func(t *logic.Term) bool
	holds = func(t *logic.Term) bool {
		if seen[t] {
			return false
		}
		seen[t] = true
		if t.Sort == sort {
			return true
		}
		return slices.ContainsFunc(t.Args, holds)
	}
	return holds(t)
}

// storeRow replaces the sequence a region has for a reference.
func (st *state) storeRow(key string, sort logic.Sort, ref, written *logic.Term) {
	st.mem[key] = logic.Store(st.mem.region(key, logic.SeqOf(logic.SeqOf(sort))), ref, written)
}

// alloc creates a new allocation and returns its reference. One of size zero
// need not be distinct from every other one, so of it only this is known: it
// is not nil.
func (v *fnVerifier) alloc(st *state, sized bool) *logic.Term {
	ref := v.fresh("new", logic.Ref)
	if sized {
		st.assume(logic.Le(st.brk, ref))
		st.brk = logic.Add(ref, logic.IntLit(1))
		if v.entryBrk != nil {
			if v.freshAllocRefs == nil {
				v.freshAllocRefs = map[*logic.Term]bool{}
			}
			v.freshAllocRefs[ref] = true
		}
		return ref
	}
	later := v.fresh("brk", logic.Ref)
	st.assume(logic.And(logic.Lt(logic.IntLit(0), ref), logic.Lt(ref, later), logic.Le(st.brk, later)))
	st.brk = later
	return ref
}

// allocForType creates an allocation for a value of type elem (with zeroCap
// set for a zero-capacity slice). For a type whose size may be zero or
// positive depending on a type argument (D2), it asserts 0 < ref < later,
// st.brk <= later, and $sizeof(elem) > 0 -> st.brk <= ref so the semantics
// match concrete allocations in both polarities.
func (v *fnVerifier) allocForType(st *state, elem types.Type, zeroCap bool) *logic.Term {
	if zeroCap {
		return v.alloc(st, false)
	}
	if sz, ok := v.knownSize(elem); ok {
		return v.alloc(st, sz > 0)
	}
	if !mayBeZeroSized(elem) {
		return v.alloc(st, true)
	}
	ref := v.fresh("new", logic.Ref)
	later := v.fresh("brk", logic.Ref)
	sz := v.noteSizeTerm(st, elem)
	st.assume(logic.And(
		logic.Lt(logic.IntLit(0), ref),
		logic.Lt(ref, later),
		logic.Le(st.brk, later),
		logic.Implies(logic.Lt(logic.IntLit(0), sz), logic.Le(st.brk, ref)),
	))
	st.brk = later
	return ref
}

// allocSlice creates an array of the given element type whose every position
// holds zero values, puts the given elements at its start, and returns a
// slice of the array with the given length and capacity.
func (v *fnVerifier) allocSlice(st *state, elem types.Type, elements []value, length, capacity *logic.Term) value {
	noArrayElements(types.NewSlice(elem))
	// An array of elements without size, or of length zero, takes no memory
	// and need not be apart from any other. A zero-capacity array holds no
	// elements, so its allocation writes no row in memory (which could
	// otherwise alias an existing allocation's reference).
	zeroCap := capacity.Op == logic.OpIntLit && capacity.Big == nil && capacity.Val == 0
	ref := v.allocForType(st, elem, zeroCap)
	if !zeroCap {
		cells, leaves := v.cellsOf(elem), mustLayout(elem)
		zeroed := map[string]bool{}
		var symSz *logic.Term
		if mayBeZeroSized(elem) {
			if sz := v.noteSizeTerm(st, elem); sz.Op == logic.OpConst {
				symSz = sz
			}
		}
		for i, c := range cells {
			if !zeroed[c.key] {
				zeroed[c.key] = true
				// The run of an array of a struct lies in the region of its
				// elements, one position per element, whose zero is the
				// element's and not the array's.
				zero := zeroLeaf(leaves[i])
				if c.isRun() {
					zero = zeroLeaf(leaf{sort: c.sort})
				}
				if symSz != nil {
					table := logic.SeqOf(logic.SeqOf(c.sort))
					now := v.fresh("alloc "+c.key, table)
					v.layers[now.Name] = &layer{
						prev:      st.mem.region(c.key, table),
						bound:     st.brk,
						key:       c.key,
						allocRef:  ref,
						allocSz:   symSz,
						allocZero: zero,
					}
					st.mem[c.key] = now
				} else {
					st.storeRow(c.key, c.sort, ref, logic.Fill(logic.IntLit(0), zero))
				}
			}
		}
		for i, element := range elements {
			v.put(st, cells, ref, logic.IntLit(int64(i)*v.span(elem)), element)
		}
		v.noteBorn(st, ref, rowKeys(cells))
	}
	return value{ref, logic.IntLit(0), length, capacity}
}

// rowKeys returns the regions that the cells lie in, with the sort of each.
func rowKeys(cells []cell) map[string]logic.Sort {
	keys := map[string]logic.Sort{}
	for _, c := range cells {
		keys[c.key] = logic.SeqOf(logic.SeqOf(c.sort))
	}
	return keys
}

// mustLayout returns the leaves of a type that is known to be modelled.
func mustLayout(t types.Type) []leaf {
	leaves, _ := layoutOf(t)
	return leaves
}

// stretch is the part of a write, or of a target, that lies in one region:
// the positions from lo up to hi, which are nil for a map.
type stretch struct {
	key    string
	lo, hi *logic.Term
	// one is set when the stretch is the single position lo.
	one bool
	// entry is set for one entry of a map, which lo and hi are nil for: the
	// number of its key.
	entry *logic.Term
	// when, if set, is the condition under which a write writes the
	// stretch: one of the two cells of a box written through a pointer
	// whose #arr is not known (F42).
	when *logic.Term
}

// written describes a write for the check against the frame: the allocation
// or the map, and what it writes in each region.
type written struct {
	ref   *logic.Term
	parts []stretch
}

// stretches returns what a target covers in each region it reaches into.
// For a single struct value that is exactly the positions of its leaves,
// one stretch for each.
func (t target) stretches(pv *pkgVerifier) []stretch {
	if !t.single {
		var parts []stretch
		t.regions(func(key string, _ logic.Sort) {
			if !t.span.Set() {
				parts = append(parts, stretch{key: key, entry: t.key})
				return
			}
			if lo, hi, ok := t.span.In(pv.regionOfKey(key)); ok {
				parts = append(parts, stretch{key: key, lo: lo, hi: hi, entry: t.key})
			}
		})
		return parts
	}
	return stretchesOf(t.cells, t.span.Base())
}

// stretchesOf returns what the cells of a value stored at a position cover:
// one position for each cell. Two cells in one region, such as the same
// field of two structs that lie side by side, stay two stretches, since
// what lies between them is not part of the value.
func stretchesOf(cells []cell, at *logic.Term) []stretch {
	var guards []*logic.Term
	for _, c := range cells {
		if c.either != nil && c.arr != nil {
			guards = append(guards, logic.Not(c.arr), c.arr)
		} else {
			guards = append(guards, nil)
			if c.either != nil {
				guards = append(guards, nil)
			}
		}
	}
	cells = bothCells(cells)
	parts := make([]stretch, len(cells))
	defer func() {
		for i := range parts {
			parts[i].when = guards[i]
		}
	}()
	for i, c := range cells {
		parts[i] = stretch{key: c.key, lo: c.start(at), hi: c.end(at), one: !c.isRun()}
	}
	return parts
}

// returned is a result of a call: the contract called and which result.
type returned struct {
	fn     *funcInfo
	result int
	// call is how the call is written, for one through a function value
	// or an interface value.
	call string
	// within is, when the contract says that the result lies within a
	// parameter, as within(result, s), the argument passed there as the
	// caller wrote it, and param that parameter's name.
	within, param string
	// unlessNew is set when the contract places it there only when it is
	// not new, as in fresh(result) Or within(result, s).
	unlessNew bool
	// freshIn holds the arguments, as the caller wrote them, in whose
	// footprints the contract says what the result refers to may lie, as
	// fresh(result, w) does, and at is where the call is. spread is the
	// slice of such values the caller handed whole, as rs in
	// io.MultiReader(rs...), whose elements no clause can list.
	freshIn []string
	spread  string
	at      token.Pos
}

// freshArguments returns the arguments, as the call wrote them, that a
// conjunct fresh(result, w...) of the ensures of a callee names after the
// result, each argument a call packed into a variadic slice among them, and
// the slice a call handed whole in place of them.
func freshArguments(fn *funcInfo, result int, args []passedArg) (found []string, spread string) {
	name := spelledResult(fn, result)
	for _, c := range fn.ensures {
		if c.node == nil {
			continue
		}
		for _, conjunct := range c.node.Conjuncts() {
			if conjunct.Kind != logic.NCall || conjunct.Name != "fresh" || len(conjunct.Kids) < 2 ||
				conjunct.Kids[0].Kind != logic.NIdent || conjunct.Kids[0].Name != name {
				continue
			}
			for _, kid := range conjunct.Kids[1:] {
				for _, arg := range args {
					switch {
					case kid.Kind != logic.NIdent || arg.param.Name() != kid.Name:
					case arg.packed:
						for _, e := range arg.pack {
							found = append(found, types.ExprString(e))
						}
					case arg.spread:
						spread = types.ExprString(arg.expr)
					case arg.expr != nil:
						found = append(found, types.ExprString(arg.expr))
					}
				}
			}
		}
	}
	return found, spread
}

// withinArgument finds, in the ensures of a callee, a conjunct that places
// one of its results within a parameter, and returns the parameter and
// the argument the call passed for it, when that argument is a variable or
// a path of fields from one; otherwise it returns "".
func withinArgument(fn *funcInfo, result int, args []passedArg) (param, argument string, unlessNew bool) {
	name := spelledResult(fn, result)
	for _, c := range fn.ensures {
		if c.node == nil {
			continue
		}
		for _, conjunct := range c.node.Conjuncts() {
			unlessNew = false
			// A result that is new or within a parameter, as what
			// slices.Grow returns, lies within it whenever it is not new.
			if conjunct.Kind == logic.NBinary && conjunct.Op == "Or" {
				fresh, within := conjunct.Kids[0], conjunct.Kids[1]
				if within.Kind == logic.NCall && within.Name == "fresh" {
					fresh, within = within, fresh
				}
				if fresh.Kind == logic.NCall && fresh.Name == "fresh" && len(fresh.Kids) == 1 && fresh.Kids[0].Kind == logic.NIdent && fresh.Kids[0].Name == name {
					conjunct, unlessNew = within, true
				}
			}
			if conjunct.Kind != logic.NCall || conjunct.Name != "within" || len(conjunct.Kids) != 2 ||
				conjunct.Kids[0].Kind != logic.NIdent || conjunct.Kids[0].Name != name || conjunct.Kids[1].Kind != logic.NIdent {
				continue
			}
			for _, arg := range args {
				if arg.param.Name() != conjunct.Kids[1].Name || arg.expr == nil {
					continue
				}
				switch e := ast.Unparen(arg.expr).(type) {
				case *ast.Ident, *ast.SelectorExpr:
					return arg.param.Name(), types.ExprString(e), unlessNew
				}
			}
		}
	}
	return "", "", false
}

// contractTitle names the contract of a function type or of an interface
// method, or returns "" for any other contract.
func (v *fnVerifier) contractTitle(fn *funcInfo) string {
	switch {
	case fn.methodOf != nil:
		return methodTitle(fn.methodOf)
	case fn.valueOf != nil:
		return fn.valueOf.Name()
	}
	return ""
}

// parameterPath names, after the advice to list a write, the path from a
// parameter that reaches the memory written, as in ", as s.From.X": the
// first field of a struct a pointer parameter points to, or the elements
// of a slice parameter, that the write is quickly shown to be. It returns
// "" when none is.
func (v *fnVerifier) parameterPath(st *state, guard []*logic.Term, w written) string {
	if len(w.parts) == 0 || v.fn.decl == nil {
		return ""
	}
	part := w.parts[0]
	// A package-level variable that lives in a box of its own (kind 3).
	if w.ref.Op == logic.OpConst && strings.HasPrefix(w.ref.Name, boxName) {
		if variable := v.boxedMet[strings.TrimPrefix(w.ref.Name, boxName)]; variable != nil && (boxable(variable.Type()) || isArray(variable.Type())) {
			return ", as " + v.spelling(variable)
		}
	}
	for _, param := range v.fn.params {
		entry := v.entry[param]
		if entry == nil || param.Name() == "" || param.Name() == "_" {
			continue
		}
		t := param.Type()
		if sliceLike(t) {
			if v.quickly(st, guard, logic.Eq(w.ref, entry[0])) {
				return ", as " + param.Name()
			}
			continue
		}
		object, isPointer := pointee(t)
		if !isPointer {
			continue
		}
		leaves, _ := layoutOf(object)
		for i, c := range v.cellsOf(object) {
			if c.key != part.key || part.lo == nil {
				continue
			}
			at := logic.And(logic.Eq(w.ref, entry[0]), logic.Eq(part.lo, c.start(entry[1])))
			if c.isRun() {
				at = logic.And(logic.Eq(w.ref, entry[0]), logic.Le(c.start(entry[1]), part.lo), logic.Lt(part.lo, c.end(entry[1])))
			}
			if v.quickly(st, guard, at) {
				path, _, _ := strings.Cut(leaves[i].path, "#")
				return ", as " + param.Name() + v.nameablePrefix(object, path)
			}
		}
	}
	return ""
}

// nameablePrefix returns the part of a path of fields, as ".From.X", into a
// struct of type t that a formula of this package can name: it stops before
// the first unexported field of a struct of another package, as
// ".file" of os.File, so that the advice it ends names memory that a
// Modifies clause can list.
func (v *fnVerifier) nameablePrefix(t types.Type, path string) string {
	kept := ""
	for _, name := range strings.Split(strings.TrimPrefix(path, "."), ".") {
		st, ok := t.Underlying().(*types.Struct)
		if !ok || name == "" {
			return kept
		}
		var field *types.Var
		for f := range st.Fields() {
			if f.Name() == name {
				field = f
			}
		}
		if field == nil || (!field.Exported() && field.Pkg() != v.pass.Pkg) {
			return kept
		}
		kept += "." + name
		t = field.Type()
	}
	return kept
}

// notListable returns what a report of a write that nothing covers says to
// do, in place of the advice to list the write, when the written memory is
// reached through a local variable or a result: a Modifies clause names
// memory by a path from a parameter, so that advice could not be followed.
// It returns "" when the path starts at a parameter or cannot be told.
func (v *fnVerifier) notListable(e ast.Expr, pos token.Pos) string {
	root := e
	for {
		switch x := ast.Unparen(root).(type) {
		case *ast.SelectorExpr:
			root = x.X
			continue
		case *ast.IndexExpr:
			root = x.X
			continue
		case *ast.SliceExpr:
			root = x.X
			continue
		case *ast.StarExpr:
			root = x.X
			continue
		}
		break
	}
	id, ok := ast.Unparen(root).(*ast.Ident)
	if !ok {
		return ""
	}
	variable, ok := v.info.Uses[id].(*types.Var)
	if !ok || variable.Pkg() == nil || variable.Parent() == variable.Pkg().Scope() || slices.Contains(v.fn.params, variable) || v.fn.decl == nil {
		return ""
	}
	// A local variable that a loop around the write assigns may hold
	// memory the loop forgot the origin of; one that is not still holds
	// what it was given, which is the caller's through a parameter or the
	// function's own, and the advice to list it can be followed.
	what, looped := "a local variable", v.assignedInLoopAround(variable, pos)
	switch {
	case slices.Contains(v.fn.results, variable):
		what = "a result"
	case !looped:
		return ""
	}
	remedy := fmt.Sprintf("%s is %s, and a // @Modifies clause names memory only by a path from a parameter: if what %s refers to may be memory of the caller, "+
		"list it by the parameter it comes from; if it is memory that %s made, nothing here shows that", id.Name, what, id.Name, v.fn.obj.Name())
	if looped {
		remedy += fmt.Sprintf(", since a loop that assigns %s forgets where its memory came from", id.Name)
		if through := v.writtenThrough(e); through != "" {
			remedy += fmt.Sprintf(": say so with // @Invariant fresh(%s) on the loop", through)
		}
	}
	return remedy
}

// writtenThrough spells the pointer, slice, map, or interface value through
// which an expression writes memory, the one a fresh clause would be about:
// p for p.next, s.items for s.items[i], and the expression itself when it
// is such a value. It returns "" when there is none.
func (v *fnVerifier) writtenThrough(e ast.Expr) string {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			if _, isPointer := pointee(v.info.TypeOf(x.X)); isPointer {
				return types.ExprString(x.X)
			}
			e = x.X
			continue
		case *ast.IndexExpr:
			if sliceLike(v.info.TypeOf(x.X)) {
				return types.ExprString(x.X)
			}
			e = x.X
			continue
		case *ast.StarExpr:
			return types.ExprString(x.X)
		}
		t := v.info.TypeOf(e)
		if _, isPointer := pointee(t); isPointer || sliceLike(t) || isMap(t) || isIface(t) {
			return types.ExprString(e)
		}
		return ""
	}
}

// assignedInLoopAround reports whether a loop of the function around a
// position assigns a variable.
func (v *fnVerifier) assignedInLoopAround(variable *types.Var, pos token.Pos) bool {
	found := false
	ast.Inspect(v.fn.decl.Body, func(n ast.Node) bool {
		if found || n == nil || pos < n.Pos() || pos >= n.End() {
			return !found && n != nil && (pos >= n.Pos() && pos < n.End())
		}
		var body ast.Node
		switch loop := n.(type) {
		case *ast.ForStmt:
			body = loop
		case *ast.RangeStmt:
			body = loop
		}
		if body != nil {
			ast.Inspect(body, func(m ast.Node) bool {
				if assign, ok := m.(*ast.AssignStmt); ok {
					for _, lhs := range assign.Lhs {
						if id, ok := ast.Unparen(lhs).(*ast.Ident); ok && v.info.ObjectOf(id) == variable {
							found = true
						}
					}
				}
				return !found
			})
		}
		return !found
	})
	return found
}

// checkWriteOr requires that a write is one the function may make: to an
// allocation or a map created since the function was entered, or to
// something a Modifies clause lists. A listed target that no write ever
// needs is reported when the function has been verified, so each write
// records the targets it could not do without.
//
// Every position a write reaches must be covered by some listed target,
// which need not be the same for all of them: a write of a whole struct is
// allowed when each of its fields is listed, and a write of a run of
// elements when each element is. Nothing can be written through a nil
// pointer, a nil slice, or a nil map, so a call that may modify what one of
// them refers to changes nothing there and needs no permission for it.
//
// remedy, when not empty, is what a report says to do in place of the
// advice to list the write: for a write that no clause could list.
//
// unlisted, when not empty, takes the place of the advice to list the
// write in a Modifies clause, and only of that; see notListable.
func (v *fnVerifier) checkWriteOr(st *state, guard []*logic.Term, w written, pos token.Pos, what, remedy, unlisted string) {
	if len(w.parts) == 0 {
		return
	}
	v.checkNotForbidden(st, guard, w, pos, what)
	created := logic.Or(logic.Le(v.entryBrk, w.ref), logic.Eq(w.ref, logic.RefLit(0)))
	if v.inGeneric() {
		// Writing zero bytes writes no memory (D2): when every part of the
		// write is of a type whose symbolic size can be zero, $sizeof = 0
		// discharges the write-frame obligation alongside entryBrk <= ref.
		allZeroable := true
		var zeroChecks []*logic.Term
		for _, part := range w.parts {
			rm, ok := lookupRegion(part.key)
			if !ok || rm.isMap || rm.isState || !mayBeZeroSized(rm.cellType) {
				allZeroable = false
				break
			}
			zeroChecks = append(zeroChecks, logic.Eq(v.noteSizeTerm(st, rm.cellType), logic.IntLit(0)))
		}
		if allZeroable && len(zeroChecks) > 0 {
			created = logic.Or(created, logic.And(zeroChecks...))
		}
	}
	covers := make([][]stretch, len(v.frame))
	var candidates []int
	for i, t := range v.frame {
		covers[i] = t.stretches(v.pkgVerifier)
		// A footprint may hold a cell of any region but the storage of an
		// assigned package-level variable (V1).
		if t.fp && slices.ContainsFunc(w.parts, func(part stretch) bool { return isVarRegion(part.key) }) {
			continue
		}
		if t.fp {
			candidates = append(candidates, i)
			continue
		}
		if slices.ContainsFunc(covers[i], func(c stretch) bool {
			return slices.ContainsFunc(w.parts, func(part stretch) bool { return part.key == c.key && !v.cannotCover(t, c, w, part) })
		}) {
			candidates = append(candidates, i)
		}
	}
	// allowed states that the write is covered without the targets of the
	// clause left out, whose index without is, or with every target for -1.
	allowed := func(without int) *logic.Term {
		whole := []*logic.Term{}
		for _, part := range w.parts {
			// A part of one position is covered when that position is; a
			// longer one when every position in it is.
			position, ranged := part.lo, part.lo != nil && !part.one
			if ranged {
				position = v.bound("k")
			}
			var by, premises []*logic.Term
			for _, i := range candidates {
				if t := v.frame[i]; t.fp && t.mod != without {
					// The cell at its byte, as the rows count it.
					at := mapCell
					if part.lo != nil && !isMapRegion(part.key) {
						at = spans.ByteOf(v.regionOfKey(part.key), position)
					}
					cell, facts := v.rowAt(t.rows, t.ref, w.ref, at)
					by = append(by, logic.And(append(facts, cell)...))
					// What the row holds now, as a call may have grown it
					// (F34 of the review of step 4): a cell in it lies in
					// the row on entry or in memory made since, which the
					// layers of the region say of the cell.
					_, grown := v.rowAt(st.mem.region(footprintRegion, footprintSort), t.ref, w.ref, at)
					premises = append(premises, grown...)
				}
				for _, c := range covers[i] {
					switch {
					case v.frame[i].mod == without || c.key != part.key || (c.lo == nil) != (part.lo == nil):
					case c.lo == nil && c.entry != nil && part.entry == nil:
						// One entry covers no write of the whole map.
					case c.lo == nil && c.entry != nil:
						by = append(by, logic.And(logic.Eq(w.ref, v.frame[i].ref), logic.Eq(part.entry, c.entry)))
					case c.lo == nil:
						by = append(by, logic.Eq(w.ref, v.frame[i].ref))
					default:
						by = append(by, logic.And(logic.Eq(w.ref, v.frame[i].ref), logic.Le(c.lo, position), logic.Lt(position, c.hi)))
					}
				}
				if t := v.frame[i]; ranged && t.mod != without && t.single && t.span.Set() &&
					slices.ContainsFunc(covers[i], func(c stretch) bool { return c.key == part.key }) {
					// A ranged write (such as a callee modifying s.A[:] of
					// an unrolled [N]S array field) is covered by the whole
					// contiguous span of a struct or array target in Modifies.
					if lo, hi, ok := t.span.In(v.regionOfKey(part.key)); ok {
						by = append(by, logic.And(logic.Eq(w.ref, t.ref), logic.Le(lo, position), logic.Lt(position, hi)))
					}
				}
			}
			covered := logic.Or(by...)
			if len(premises) > 0 {
				covered = logic.Implies(logic.And(premises...), covered)
			}
			if part.when != nil {
				// One of the two cells of a box, written only when the
				// pointer points into its region.
				covered = logic.Implies(part.when, covered)
			}
			if ranged {
				inside := logic.And(logic.Le(part.lo, position), logic.Lt(position, part.hi))
				covered = logic.Forall(position, logic.Implies(inside, covered))
			}
			whole = append(whole, covered)
		}
		return logic.Or(created, logic.And(whole...))
	}
	goal := allowed(-1)
	if result := v.attempt(st, guard, goal); result != solver.Proved {
		for _, i := range candidates {
			v.markClause(i)
		}
		// A Modifies entry that ends in an interface value covers the
		// states of what it holds, and not where the value lies.
		// The message is chosen by what Modifies lists other than
		// footprints, which may hold any cell and so are candidates for
		// every write.
		var listed []int
		for _, i := range candidates {
			// The states of an entry whose footprint is listed count as
			// the footprint does (S0b of F34).
			if !v.frame[i].fp && !v.frame[i].besideFootprint {
				listed = append(listed, i)
			}
		}
		var stated *target
		for i, t := range v.frame {
			if t.row && slices.ContainsFunc(t.holder, func(c cell) bool {
				return slices.ContainsFunc(w.parts, func(part stretch) bool { return part.key == c.key })
			}) {
				stated = &v.frame[i]
			}
		}
		// Memory that a package-level variable refers to cannot be
		// listed, so telling the reader to list it would mislead.
		if variable := v.fixedRefs[w.ref.Name]; remedy == "" && w.ref.Op == logic.OpConst && variable != "" {
			remedy = fmt.Sprintf("it is memory that the package-level variable %s refers to; list %s in a // @Modifies clause", variable, variable)
		}
		// Memory that a pointer taken out of an interface value points to
		// cannot be named by a Modifies clause (F21 of the review of the
		// guide step of F34).
		if from := heldPointer(w.ref); remedy == "" && len(listed) == 0 && from != "" {
			remedy = fmt.Sprintf("it is memory that a pointer taken out of %s points to, and a // @Modifies clause cannot name memory reached through an assertion; "+
				"such a pointer can be written only where it points to memory %s made; to write memory of the caller, take the pointer as a parameter of its own type and list it", from, v.fn.obj.Name())
		}
		// Memory that a function returned without saying that it is new
		// may have existed when the function was called, as what
		// bufio.NewWriter returns when it is given a large enough Writer.
		if from, ok := v.returnedBy[w.ref.Name]; remedy == "" && len(listed) == 0 && w.ref.Op == logic.OpConst && ok {
			callee := from.fn.obj.Name()
			remedy = fmt.Sprintf("it is memory that %s returned, and its contract does not say that this is new memory, so it may have existed when %s "+
				"was called; take it as a parameter and list it in a // @Modifies clause", callee, v.fn.obj.Name())
			if len(from.freshIn) > 0 {
				remedy = fmt.Sprintf("it is memory that %s returned, which its contract places in the footprint of %s when it is not new; list %s in a // @Modifies clause",
					callee, strings.Join(from.freshIn, " or "), strings.Join(from.freshIn, " and "))
			}
			if from.within != "" {
				unless := ""
				if from.unlessNew {
					unless = " when it is not new"
				}
				remedy = fmt.Sprintf("it is memory that %s returned, which its contract places within %s%s, and %s passed %s as %s; list %s in a // @Modifies clause",
					callee, from.param, unless, v.fn.obj.Name(), from.within, from.param, from.within)
				if from.within == from.param {
					remedy = fmt.Sprintf("it is memory that %s returned, which its contract places within %s%s; list %s in a // @Modifies clause",
						callee, from.param, unless, from.within)
				}
			}
			switch contract := v.contractTitle(from.fn); {
			case from.fn.trust != nil || len(from.freshIn) > 0:
			case contract != "":
				remedy = fmt.Sprintf("it is memory that a call of %s returned, and the contract of %s does not say that this is new memory, so it may have existed when %s "+
					"was called; if it is new, say so in the contract of %s, with // @Ensures fresh(%s), or take it as a parameter and list it in a // @Modifies clause",
					from.call, contract, v.fn.obj.Name(), contract, spelledResult(from.fn, from.result))
			default:
				remedy = fmt.Sprintf("it is memory that %s returned, and its contract does not say that this is new memory, so it may have existed when %s "+
					"was called; if it is new, say so in the contract of %s, with // @Ensures fresh(%s), or take it as a parameter and list it in a // @Modifies clause",
					callee, v.fn.obj.Name(), callee, from.fn.results[from.result].Name())
			}
		}
		switch {
		case remedy != "":
			v.report(pos, rObligation, "%s, which %s may not modify; %s%s", what, v.fn.obj.Name(), remedy, limitNote(result))
		case len(listed) == 0 && stated != nil:
			v.report(pos, rObligation, "%s, which %s may not modify: // @Modifies %s covers the states of what the interface value %s holds, not the place that holds it; "+
				"to assign it, list the struct that holds it%s", what, v.fn.obj.Name(), stated.text, stated.text, limitNote(result))
		case len(listed) == 0 && (v.fn.spelling().valueOf != nil || v.fn.spelling().methodOf != nil):
			// What is checked against the contract of a type cannot add to
			// it: the clause it would need is in the contract.
			contract := "the contract of " + v.fn.obj.Name()
			if entry := v.fn.spelling().trust; entry != nil {
				contract = "the entry " + entry.key + " in the trust file"
			}
			v.report(pos, rObligation, "%s, which %s may not modify; %s does not list it, so code that writes it cannot be used there%s",
				what, v.fn.obj.Name(), contract, limitNote(result))
		case len(listed) == 0 && unlisted != "":
			v.report(pos, rObligation, "%s, which %s may not modify; %s%s", what, v.fn.obj.Name(), unlisted, limitNote(result))
		case len(listed) == 0:
			v.report(pos, rObligation, "%s, which %s may not modify; list it in a // @Modifies clause%s%s", what, v.fn.obj.Name(), v.parameterPath(st, guard, w), limitNote(result))
		default:
			// Something of the kind is listed, so telling the reader to
			// list it would send them in a circle. A listed variable that
			// refers to memory may have been assigned since entry, by the
			// function or by a call that lists it (F19 of the review of
			// step 2 of package-level variables).
			hint := ""
			for _, t := range v.frame {
				variable := v.variableOfCells(t.cells)
				if variable == nil || !t.single || !holdsMemory(variable.Type()) || isStructType(variable.Type()) {
					continue
				}
				if _, written := st.mem[t.cells[0].key]; written {
					name := v.spelling(variable)
					hint = fmt.Sprintf("; %s may have been assigned since, by a statement or by a call that lists it, so it may no longer refer to that; "+
						"a call that keeps it can say so in its contract with %s' = %s", name, name, name)
					break
				}
			}
			v.report(pos, rObligation, "%s, which %s may not modify: nothing its // @Modifies clauses list is known to cover it; "+
				"a clause covers what its path referred to when %s was called%s%s", what, v.fn.obj.Name(), v.fn.obj.Name(), hint, limitNote(result))
		}
		st.assume(logic.Implies(logic.And(guard...), goal))
		return
	}
	// An entry counts as needed unless the write is quickly shown to be
	// allowed without it.
	defer v.asking(modifiesCheck)()
	// Whether the write is to memory made since entry matters only for a
	// clause not yet known to be needed.
	// A write through a parameter's reference on entry is to memory that
	// existed then, which a question would answer only with a model.
	existed := v.existedOnEntry(w.ref)
	if !slices.ContainsFunc(candidates, func(i int) bool { return !v.used[i] }) || !existed && v.quickly(st, guard, created) {
		return
	}
	v.markNeeded(candidates, func(mod int) bool {
		// Without the clause no target is left that could cover the
		// write, and the memory existed on entry: the write is not
		// allowed without it, which is known without asking.
		if existed && !slices.ContainsFunc(candidates, func(i int) bool { return v.frame[i].mod != mod }) {
			return false
		}
		return v.quickly(st, guard, allowed(mod))
	})
}

// existedOnEntry reports whether a reference is what a parameter held on
// entry, which is below the bound of entry or nil; a write through it
// follows its nil check, so it is to memory that existed on entry.
func (v *fnVerifier) existedOnEntry(ref *logic.Term) bool {
	for _, param := range v.fn.params {
		if val := v.entry[param]; len(val) > 0 && (val[0] == ref || val[0].String() == ref.String()) {
			return true
		}
	}
	return false
}

// cannotCover reports whether a stretch of a Modifies target is known by
// its terms not to cover a part of a write, so that the target is no
// candidate for it:
//
//   - both are one position, in one allocation by the same term, at one
//     term plus two different constants: two different positions, as two
//     fields of one struct value, or one field of two struct values that
//     lie in a third one at two offsets, are; or
//   - the target lies in a struct value and the write is made through one
//     of a type that S1 separates from it (typesApart), whose cells lie
//     outside it.
//
// Leaving out a target that cannot cover the write makes no write allowed
// that was not, and it keeps the message from saying that a listed clause
// might cover it.
func (v *fnVerifier) cannotCover(t target, c stretch, w written, part stretch) bool {
	if c.one && part.one && t.ref != nil && (w.ref == t.ref || w.ref.String() == t.ref.String()) {
		b1, k1 := splitOffset(c.lo)
		b2, k2 := splitOffset(part.lo)
		if k1 != k2 && (b1 == b2 || b1.String() == b2.String()) {
			return true
		}
	}
	return v.writeBase != nil && t.base != nil && v.typesApart(t.base.t, v.writeBase)
}

// splitOffset returns a term as a base and a constant added to it.
func splitOffset(t *logic.Term) (*logic.Term, int64) {
	if t.Op == logic.OpAdd && len(t.Args) == 2 && t.Args[1].Op == logic.OpIntLit && t.Args[1].Big == nil {
		b, k := splitOffset(t.Args[0])
		return b, k + t.Args[1].Val
	}
	if t.Op == logic.OpIntLit && t.Big == nil {
		return logic.IntLit(0), t.Val
	}
	return t, 0
}

// markNeeded records which clauses among the targets that may cover a
// write it could not do without: once a clause, with all of its targets
// left out together, since what is reported is whether a clause is needed
// (an owner gives several targets, and an interface value its footprint and
// its states), and not at all a clause already known to be needed.
func (v *fnVerifier) markNeeded(candidates []int, coveredWithout func(mod int) bool) {
	asked := map[int]bool{}
	for _, i := range candidates {
		mod := v.frame[i].mod
		if asked[mod] {
			continue
		}
		asked[mod] = true
		// A clause already known to be needed need not be asked of again.
		if v.used[i] {
			continue
		}
		if !coveredWithout(mod) {
			v.markClause(i)
		}
	}
}

// markClause records that the clause of a target of the frame is needed:
// every target it gives, the footprint of an interface value and its states
// alike, which since S0b of F34 are two targets of one clause.
func (v *fnVerifier) markClause(i int) {
	mod := v.frame[i].mod
	for j, t := range v.frame {
		if j == i || mod >= 0 && t.mod == mod {
			v.used[j] = true
		}
	}
}

// reach describes a target as a write of everything it covers.
func (t target) reach(pv *pkgVerifier) written {
	return written{ref: t.ref, parts: t.stretches(pv)}
}

// havoc forgets what a target holds: a call that may write it has run.
// Everything else stays as it was, which is what makes a Modifies clause
// useful to the caller.
//
// guard holds the conditions under which the call runs at all, as on the
// right of && or ||. Where they do not hold, the call did not run, and what
// the target holds is what it held before.
func (v *fnVerifier) havoc(st *state, t target, guard []*logic.Term) {
	skipped := logic.False()
	if len(guard) > 0 {
		skipped = logic.Not(logic.And(guard...))
	}
	// kept states that a sequence holds what another held, everywhere or
	// where the call did not run.
	kept := func(now, before *logic.Term) {
		if len(guard) == 0 {
			return
		}
		index := v.bound("k")
		st.assume(logic.Implies(skipped, logic.Forall(index, v.same(logic.Select(now, index), logic.Select(before, index)))))
	}
	switch {
	case t.fp:
		if len(guard) > 0 {
			t.skipped = skipped
		}
		v.startEpoch(st, st.brk, []target{t})
		var notRun *logic.Term
		if len(guard) > 0 {
			notRun = skipped
		}
		v.growing = append(v.growing, v.grow(st, st.brk, notRun))
		if t.row {
			panic("internal error: a footprint target that covers states too; targets gives them a target of their own")
		}
	case t.mapType != nil && t.key != nil:
		v.havocEntry(st, t, skipped, len(guard) > 0)
	case t.mapType != nil:
		v.registerMapRegions(t.mapType)
		owner := mapOwner(t.mapType)
		var writtenKeys []string
		t.regions(func(key string, sort logic.Sort) {
			writtenKeys = append(writtenKeys, key)
			if key == owner+countLeaf.path {
				before := logic.Select(st.mem.region(key, logic.SeqOf(sort)), t.ref)
				written := v.fresh("written", sort)
				if len(guard) > 0 {
					st.assume(logic.Implies(skipped, logic.Eq(written, before)))
				}
				st.storeCell(key, countLeaf, t.ref, written)
				return
			}
			before := logic.Select(st.mem.region(key, logic.SeqOf(logic.SeqOf(sort))), t.ref)
			written := v.fresh("written", logic.SeqOf(sort))
			kept(written, before)
			st.storeRow(key, sort, t.ref, written)
		})
		v.havocOverlapping(st, writtenKeys, t.ref)
		// Nothing can be put into the nil map, so if that is what the
		// target is, it is as empty afterwards as it was.
		index := v.bound("k")
		has := logic.Select(st.mem.region(owner+hasLeaf.path, logic.SeqOf(logic.SeqOf(logic.Bool))), t.ref)
		count := logic.Select(st.mem.region(owner+countLeaf.path, logic.SeqOf(logic.Int)), t.ref)
		empty := logic.And(logic.Eq(count, logic.IntLit(0)), logic.Forall(index, logic.Not(logic.Select(has, index))))
		st.assume(logic.Implies(logic.And(append(slices.Clip(guard), logic.Eq(t.ref, logic.RefLit(0)))...), empty))
	case t.row:
		// Every state of the value, whoever declared it, may change, and
		// so may what else lies in its row (inputs.go).
		for _, c := range rowRegions(t.cells) {
			before := v.row(nil, st.mem, c.key, c.sort, t.ref)
			unknown := v.fresh("written", logic.SeqOf(c.sort))
			kept(unknown, before)
			st.storeRow(c.key, c.sort, t.ref, unknown)
		}
	case t.single:
		if t.base != nil {
			v.noteStruct(st, *t.base)
		}
		// What the types guarantee of the new values is noted where they
		// are read. The cell of a box through a pointer whose #arr is not
		// known is written in each region under its condition (putIn), and
		// one that is not resolved in both.
		cells := t.cells
		if slices.ContainsFunc(cells, func(c cell) bool { return c.either != nil && c.arr == nil }) {
			cells = bothCells(cells)
		}
		before := v.fetch(nil, st.mem, cells, t.ref, t.span.Base())
		unknown := make(value, len(cells))
		for i, c := range cells {
			// The run of an array is one leaf, a sequence, which put
			// splices over the run.
			sort := c.sort
			if c.isRun() {
				sort = logic.SeqOf(sort)
			}
			unknown[i] = v.fresh("written", sort)
			if len(guard) > 0 {
				st.assume(logic.Implies(skipped, v.same(unknown[i], before[i])))
			}
		}
		v.put(st, cells, t.ref, t.span.Base(), unknown)
	default:
		var writtenKeys []string
		t.regions(func(key string, sort logic.Sort) {
			writtenKeys = append(writtenKeys, key)
			// What the target holds in this region, counted as the region
			// counts its positions.
			lo, hi, ok := t.span.In(v.regionOfKey(key))
			if !ok {
				return
			}
			before := logic.Select(st.mem.region(key, logic.SeqOf(logic.SeqOf(sort))), t.ref)
			unknown := v.fresh("written", logic.SeqOf(sort))
			if t.part && !sort.IsSeq() {
				// What an owner owns is written as a row that holds unknown
				// values in the stretch and what it held everywhere else: a
				// term, where the fact below is a quantifier, of which Z3
				// cannot build a model in the questions of the always-fails
				// check after a call. The row is a definition that Z3
				// expands, so a quantified fact whose pattern reads it loses
				// its pattern; a part is memory nothing in the caller names,
				// so few facts read it, while a slice of the caller has
				// facts over its elements that would.
				if len(guard) > 0 {
					hi = logic.Ite(skipped, lo, hi)
				}
				table := logic.SeqOf(logic.SeqOf(sort))
				ref, lo := v.apart(st, t.ref, table), v.apart(st, lo, table)
				hi = v.apart(st, hi, table)
				st.mem[key] = logic.SpliceAt(st.mem.region(key, table), ref, unknown, lo, hi)
				return
			}
			index := v.bound("k")
			outside := logic.Or(skipped, logic.Lt(index, lo), logic.Le(hi, index))
			st.assume(logic.Forall(index, logic.Implies(outside, v.same(logic.Select(unknown, index), logic.Select(before, index)))))
			st.storeRow(key, sort, t.ref, unknown)
		})
		v.havocOverlapping(st, writtenKeys, t.ref)
	}
}

// extent returns the stretch a slice may reach, from its start up to the
// end of its capacity, or that of what a pointer points to: the bytes of a
// struct, of the elements of an array of other elements, and the one cell
// of a box in the region its pointer points into (internal/spans).
func (pv *pkgVerifier) extent(val value, t types.Type) spans.Span {
	if object, isPointer := pointee(t); isPointer {
		if _, box := isBox(object); box {
			arr := logic.False()
			if len(val) > 2 {
				arr = val[2]
			}
			return spans.Box(val[1], arr, pv.slotSpan(object))
		}
		return spans.Bytes(val[1], logic.Add(val[1], logic.IntLit(pv.span(object))))
	}
	elem := elemType(t)
	if isStructType(elem) {
		return spans.Bytes(val[1], logic.Add(val[1], logic.Mul(val[3], logic.IntLit(pv.span(elem)))))
	}
	return spans.Elements(val[1], logic.Add(val[1], logic.Mul(val[3], logic.IntLit(pv.span(elem)))), pv.slotSpan(elem))
}

// separate states that two slices of one type share no element, counting
// the capacity beyond their lengths: they lie in different arrays, or in
// stretches of one array that do not meet, or one of them has no capacity.
// Zero-sized elements (such as struct{}) have span 0 so spans.Apart would
// always be true on [0, 0); two non-empty zero-sized slices are separate
// only when they have distinct allocation references.
func (pv *pkgVerifier) separate(a, b value, t types.Type) *logic.Term {
	zero := logic.IntLit(0)
	if zeroSized(elemType(t)) {
		return logic.Or(
			logic.Lt(a[0], b[0]), logic.Lt(b[0], a[0]),
			logic.Le(a[3], zero), logic.Le(b[3], zero),
		)
	}
	return logic.Or(
		logic.Lt(a[0], b[0]), logic.Lt(b[0], a[0]),
		spans.Apart(pv.extent(a, t), pv.extent(b, t)),
		logic.Le(a[3], zero), logic.Le(b[3], zero),
	)
}

// overlapping lists the pairs of slice parameters with the same element type,
// which a function may assume, and its callers must show, to be separate.
// For an instantiation of a verified generic function, only pairs that shared
// an element type in the generic signature were assumed separate on entry.
func overlapping(fn *funcInfo) [][2]*types.Var {
	var pairs [][2]*types.Var
	elemOf := func(v *types.Var) types.Type {
		if fn.genericTypes != nil && fn.trust == nil {
			if orig := fn.genericTypes[v]; orig != nil && isSlice(orig) {
				return elemType(orig)
			}
		}
		return elemType(v.Type())
	}
	for i, first := range fn.params {
		for _, second := range fn.params[i+1:] {
			if isSlice(first.Type()) && isSlice(second.Type()) && typeKey(elemOf(first)) == typeKey(elemOf(second)) {
				pairs = append(pairs, [2]*types.Var{first, second})
			}
		}
	}
	return pairs
}

// describe names a parameter in a diagnostic.
func describe(param *types.Var) string {
	if param.Name() == "" || param.Name() == "_" {
		return fmt.Sprintf("an unnamed %s", param.Type())
	}
	return param.Name()
}

// isStructType reports whether t is a struct type.
func isStructType(t types.Type) bool {
	_, isStruct := repType(t).(*types.Struct)
	return isStruct
}

// structValue is a struct value in memory: its type, its allocation, and
// its position.
// structAt returns the struct value of type t that lies at the byte at of
// the allocation ref.
func (pv *pkgVerifier) structAt(t types.Type, ref, at *logic.Term) structValue {
	return structValue{t: t, ref: ref, at: spans.Bytes(at, logic.Add(at, logic.IntLit(pv.slotSpan(t))))}
}

// ptrTo returns a pointer to a copy of a struct value.
func ptrTo(s structValue) *structValue { return &s }

type structValue struct {
	t   types.Type
	ref *logic.Term
	// at is where the struct lies in its allocation, as a stretch of its
	// bytes: cells are counted from its base, and a position of a region
	// is in it by its In (internal/spans).
	at spans.Span
}

// structAt is a struct value of non-zero size that a value of a type holds:
// the key of its type, which types that share regions share, its offset in
// the value, and its size.
type structAt struct {
	key       string
	off, size int64
}

// cachedTypeKey caches typeKey per package by type pointer.
func (pv *pkgVerifier) cachedTypeKey(t types.Type) string {
	if pv.typeKeys == nil {
		pv.typeKeys = map[types.Type]string{}
	}
	if key, ok := pv.typeKeys[t]; ok {
		return key
	}
	key := typeKey(t)
	pv.typeKeys[t] = key
	return key
}

// structsWithin returns the struct values of non-zero size that a value of
// type t holds in itself: t, when it is a struct, at offset 0, and every
// field of struct type at any depth at its offset.
func (pv *pkgVerifier) structsWithin(t types.Type) []structAt {
	if pv.within == nil {
		pv.within = map[types.Type][]structAt{}
	}
	if cached, ok := pv.within[t]; ok {
		return cached
	}
	if arr, isArr := t.Underlying().(*types.Array); isArr && structArray(t) {
		size := pv.slotSpan(arr.Elem())
		var found []structAt
		for k := range arr.Len() {
			for _, inner := range pv.structsWithin(arr.Elem()) {
				inner.off += k * size
				found = append(found, inner)
			}
		}
		pv.within[t] = found
		return found
	}
	u, isStruct := repType(t).(*types.Struct)
	if !isStruct {
		pv.within[t] = nil
		return nil
	}
	var found []structAt
	// Exclude zero-sized and mayBeZeroSized structs (D1): a Box[T] has size 0
	// at T = struct{} so two adjacent Box[T] fields can sit at the same offset.
	if !mayBeZeroSized(t) {
		if size := pv.slotSpan(t); size > 0 {
			found = append(found, structAt{key: pv.cachedTypeKey(u), size: size})
		}
	}
	fields := slices.Collect(u.Fields())
	offsets := pv.structOffsets(u)
	for i, field := range fields {
		for _, inner := range pv.structsWithin(field.Type()) {
			inner.off += offsets[i]
			found = append(found, inner)
		}
	}
	pv.within[t] = found
	return found
}

// statePairs states, for the struct values x and y and each pair of
// structs they hold of one type, of every type when all is set and
// otherwise of the types that hold two leaves in one region, that the two
// are one value or lie apart: in one allocation, at one position or at
// least the size of the type apart. That is true of every state Go makes
// without unsafe: a pointer to a struct points to a value of its type, a
// variable, a field at any depth, or an element of a slice, and two values
// of one struct type never overlap otherwise, since one would have to hold
// the other, and a struct type cannot hold itself; fields of one struct,
// and elements of one array, are disjoint. Types that share regions
// (identical underlying structs, tags ignored) have one key, so they count
// as one type, as a conversion between them needs. A struct of size zero
// has no identity and is never given one (structsWithin). A nil pointer
// points to no value, so the fact holds only of an allocation other than
// 0.
//
// Only a type that holds two leaves in one region, as struct{ A, B Inner }
// does, needs it where a write of a struct target, a store, or a loop's
// layer compares cells region by region: only then can a cell of one value
// of the type be taken, position by position, for another cell of another.
// The stretch of a conversion's footprint compares positions in every
// region, so there every type needs it.
func (v *fnVerifier) statePairs(sink *state, x, y structValue, all bool) {
	// No fact of byte layout holds of a box, which may be one element of
	// an array (F13 of the review of step 1 of F42).
	if isBoxType(x.t) || isBoxType(y.t) {
		return
	}
	if !all && (!v.holdsRepeated(x.t) || !v.holdsRepeated(y.t)) {
		return
	}
	for _, a := range v.structsWithin(x.t) {
		if !all && !v.repeats[a.key] {
			continue
		}
		for _, b := range v.structsWithin(y.t) {
			if a.key != b.key {
				continue
			}
			pa, pb := logic.Add(x.at.Base(), logic.IntLit(a.off)), logic.Add(y.at.Base(), logic.IntLit(b.off))
			size := logic.IntLit(a.size)
			fact := logic.Or(logic.Eq(x.ref, logic.RefLit(0)), logic.Ne(x.ref, y.ref), logic.Eq(pa, pb),
				logic.Le(logic.Add(pa, size), pb), logic.Le(logic.Add(pb, size), pa))
			if note := "distinct|" + fact.String(); !sink.noted[note] {
				sink.noted[note] = true
				sink.assume(fact)
			}
		}
	}
}

// noteStruct records a struct value the path reads or writes, whose type
// holds two leaves in one region, and states the fact between struct values
// of it and each distinct one recorded before on the path, so that a read
// of one keeps what a write of the other did not write.
func (v *fnVerifier) noteStruct(sink *state, s structValue) {
	if sink == nil || !v.holdsRepeated(s.t) {
		return
	}
	// A struct read under a quantifier, at a position that names its
	// variable, is paired with what was seen before by what gathers the
	// quantifier's facts, and is not remembered: a fact about it stated
	// on the path would name the variable out of its scope (F42; it was
	// reached once two fields of one type shared a region).
	bound := hasBound(s.ref) || hasBound(s.at.Base())
	if sink = v.boundFacts(sink, bound); sink == nil {
		return
	}
	note := "struct|" + v.cachedTypeKey(s.t.Underlying()) + "|" + s.ref.String() + "|" + s.at.Base().String()
	if sink.noted[note] {
		return
	}
	sink.noted[note] = true
	for cur := sink; cur != nil; cur = cur.outer {
		for _, other := range cur.structsSeen {
			v.statePairs(sink, s, other, false)
		}
	}
	if !bound {
		sink.structsSeen = append(sink.structsSeen, s)
	}
}

// boundFacts returns where a fact about a read goes: the state itself, or,
// when the fact names a quantifier's variable and the state is not what
// gathers the quantifier's facts, that gatherer, which may be nil.
func (v *fnVerifier) boundFacts(sink *state, bound bool) *state {
	if !bound || sink.collecting {
		return sink
	}
	return v.boundSink
}

// holdsRepeated reports whether a value of type t holds, at any depth, a
// struct whose type holds two leaves in one region, and records which
// struct types do.
func (pv *pkgVerifier) holdsRepeated(t types.Type) bool {
	if pv.holdsRep == nil {
		pv.holdsRep = map[types.Type]bool{}
		pv.repeats = map[string]bool{}
	}
	if known, ok := pv.holdsRep[t]; ok {
		return known
	}
	if arr, isArr := t.Underlying().(*types.Array); isArr {
		res := pv.holdsRepeated(arr.Elem())
		pv.holdsRep[t] = res
		return res
	}
	u, isStruct := t.Underlying().(*types.Struct)
	if !isStruct {
		pv.holdsRep[t] = false
		return false
	}
	found := false
	for field := range u.Fields() {
		found = pv.holdsRepeated(field.Type()) || found
	}
	key := pv.cachedTypeKey(u)
	repeated, ok := pv.repeats[key]
	if !ok {
		seen := map[string]bool{}
		for _, c := range pv.cellsOf(t) {
			// The run of an array is many cells of one region.
			repeated = repeated || seen[c.key] || c.run > 1
			seen[c.key] = true
		}
		pv.repeats[key] = repeated
	}
	res := repeated || found
	pv.holdsRep[t] = res
	return res
}

// leafOnly states, of a cell of a region read at ref and position, that
// it lies in the stretch of the struct value s only where the type of s
// has a leaf in that region: a cell Go holds lies in a struct value only as
// one of its leaves, since what lies in the bytes of a value is its fields
// and what they hold, and a value that holds the struct has its own leaves
// elsewhere. So the stretch a conversion's footprint is, which counts
// positions in every region, holds of another region only its own leaves:
// the slot of a slice of pointers, read beside the struct one of them
// points to, never lies in it. It is a fact about where the cells of a
// region can be, not about the row, which keeps its definition.
func (v *fnVerifier) leafOnly(sink *state, s structValue, key string, ref, position *logic.Term) {
	if mayBeZeroSized(s.t) || isBoxType(s.t) || mentionsTypeParam(s.t, map[types.Type]bool{}) {
		return
	}
	size := v.slotSpan(s.t)
	if size == 0 {
		return
	}
	// The position counts as the region counts: the elements of an array
	// in the struct lie at their floors, each element of the run a leaf.
	options := []*logic.Term{logic.Ne(ref, s.ref), s.at.Outside(v.regionOfKey(key), position)}
	for _, c := range v.cellsOf(s.t) {
		switch {
		case c.key != key:
		case c.isRun():
			options = append(options, logic.And(logic.Le(c.start(s.at.Base()), position), logic.Lt(position, c.end(s.at.Base()))))
		default:
			options = append(options, logic.Eq(position, c.start(s.at.Base())))
		}
	}
	fact := logic.Or(options...)
	if note := "leaf|" + fact.String(); !sink.noted[note] {
		sink.noted[note] = true
		sink.assume(fact)
	}
}

// distinctStructs states, for the struct the read under way reads a cell
// of, the fact between struct values against each struct target of a layer
// it meets, for the types that hold two leaves in one region, and, when
// the layer writes a footprint, against each struct the function converted,
// for every type, since the footprint of a conversion is the struct's
// stretch of positions in every region.
func (v *fnVerifier) distinctStructs(sink *state, known *layer, key string, ref, position *logic.Term) {
	if sink == nil {
		return
	}
	if hasFootprintTarget(known.targets) && position != nil {
		for _, converted := range v.convertedStructs {
			v.leafOnly(sink, converted, key, ref, position)
		}
	}
	if v.readBase == nil {
		return
	}
	if sink = v.boundFacts(sink, hasBound(v.readBase.ref) || hasBound(v.readBase.at.Base())); sink == nil {
		return
	}
	for _, t := range known.targets {
		if t.base != nil {
			v.statePairs(sink, *v.readBase, *t.base, false)
			v.typesApartFact(sink, *v.readBase, *t.base)
		}
	}
	if hasFootprintTarget(known.targets) {
		for _, converted := range v.convertedStructs {
			v.statePairs(sink, *v.readBase, converted, true)
		}
	}
}

// typesApartFact states S1 of two struct values whose types it separates
// (typesApart): they do not overlap. It is stated of the struct a read
// reads a cell of and the struct a layer it meets wrote, where the layer
// keeps the cell only if it lies outside what was written.
func (v *fnVerifier) typesApartFact(sink *state, x, y structValue) {
	if !v.typesApart(x.t, y.t) {
		return
	}
	fact := logic.Or(logic.Eq(x.ref, logic.RefLit(0)), logic.Eq(y.ref, logic.RefLit(0)), logic.Ne(x.ref, y.ref), spans.Apart(x.at, y.at))
	if note := "apart|" + fact.String(); !sink.noted[note] {
		sink.noted[note] = true
		sink.assume(fact)
	}
}

// typesApart reports whether S1 separates struct values of two types: in
// every state Go makes without unsafe, two values of them do not overlap.
// That holds when the types differ by typeKey (the untagged underlying
// type, which conversion between struct types keeps), neither holds the
// other at any depth through its fields, and both have a size. A box holds
// a single value that may be a field of any struct with an addressable
// field of its type, so a box is apart from nothing.
func (v *fnVerifier) typesApart(a, b types.Type) bool {
	if mentionsTypeParam(a, map[types.Type]bool{}) || mentionsTypeParam(b, map[types.Type]bool{}) {
		return false
	}
	if _, box := isBox(a.Underlying()); box {
		return false
	}
	if _, box := isBox(b.Underlying()); box {
		return false
	}
	wa, wb := v.structsWithin(a), v.structsWithin(b)
	if len(wa) == 0 || len(wb) == 0 || wa[0].key == wb[0].key {
		return false
	}
	for _, x := range wa {
		if x.key == wb[0].key {
			return false
		}
	}
	for _, y := range wb {
		if y.key == wa[0].key {
			return false
		}
	}
	return true
}

// heldPointer says whether a reference is read from what an interface
// value or an error holds, directly or in a branch of a choice, as the
// form with two results gives it: "an error", "an interface value", or "".
func heldPointer(t *logic.Term) string {
	switch {
	case t.Op == logic.OpSelect && t.Args[0].Op == logic.OpConst && strings.HasPrefix(t.Args[0].Name, "held "):
		if t.Args[1].Op == logic.OpErrRef {
			return "an error"
		}
		return "an interface value"
	case t.Op == logic.OpIte:
		if from := heldPointer(t.Args[1]); from != "" {
			return from
		}
		return heldPointer(t.Args[2])
	}
	return ""
}

// noteEntryRefs states what memory held on entry refers to: a value read at
// an allocation below the entry bound, from regions whose contents are all
// still those of entry, refers only to allocations below the entry bound.
// It is true of every cell of those regions, whatever was read there, so
// under a quantifier it is stated quantified over the variables it names.
// It is stated only of the reads of a goal that checkClause proves, as a
// premise of that goal, so no other problem changes. See the decision
// under Maps in the ROADMAP.
func (v *fnVerifier) noteEntryRefs(mem memory, cells []entryCell, ref *logic.Term, t types.Type) {
	if v.entryGoal == nil || v.entryBrk == nil || !holdsMemory(t) || ref.Op == logic.OpConst && v.readOnlyRefs[ref.Name] != "" {
		return
	}
	leaves, _ := layoutOf(t)
	if len(leaves) != len(cells) {
		return
	}
	var below []*logic.Term
	for i, lf := range leaves {
		if !(lf.part == partRef || lf.part == partPtr || lf.part == partValue && lf.sort == logic.Ref && !isIface(lf.typ) && !holdsCodeRef(lf.typ)) {
			continue
		}
		c := cells[i]
		table := logic.SeqOf(logic.SeqOf(c.sort))
		// The fact is of the region on entry; it tells the read something
		// only where its region is that region under writes elsewhere and
		// what loops forgot elsewhere.
		if !v.overEntry(mem.region(c.key, table), c.key) {
			continue
		}
		onEntry := logic.Select(logic.Select(logic.Const(entryRegion+c.key, table), ref), c.pos)
		below = append(below, logic.Lt(onEntry, v.entryBrk))
	}
	if len(below) == 0 {
		return
	}
	fact := logic.Implies(logic.Lt(ref, v.entryBrk), logic.And(below...))
	for _, b := range slices.Backward(freeBound(fact)) {
		fact = logic.Forall(b, fact)
	}
	if note := fact.String(); !v.entryNoted[note] {
		v.entryNoted[note] = true
		*v.entryGoal = append(*v.entryGoal, fact)
	}
}

// entryCell is a leaf of a value read from memory: its region, the sort
// of what the region holds, and the position in the row of the reference.
type entryCell struct {
	key  string
	sort logic.Sort
	pos  *logic.Term
}

// overEntry reports whether a region is the region on entry under writes,
// and under layers of what loops and calls forgot.
func (v *fnVerifier) overEntry(region *logic.Term, key string) bool {
	for {
		for region.Op == logic.OpStore || region.Op == logic.OpWrite || region.Op == logic.OpSpliceAt {
			region = region.Args[0]
		}
		if region.Op != logic.OpConst {
			return false
		}
		if region.Name == entryRegion+key {
			return true
		}
		known := v.layers[region.Name]
		if known == nil || known.keepFreshOnly {
			return false
		}
		region = known.prev
	}
}

// entryCells gives the leaves of a value stored at a position of an
// allocation, for noteEntryRefs.
func entryCells(cells []cell, at *logic.Term) []entryCell {
	out := make([]entryCell, len(cells))
	for i, c := range cells {
		out[i] = entryCell{key: c.key, sort: c.sort, pos: c.start(at)}
	}
	return out
}

// freeBound returns the bound variables a term mentions that it does not
// bind itself, each once, in the order met.
func freeBound(t *logic.Term) []*logic.Term {
	var found []*logic.Term
	seen := map[string]bool{}
	var walk func(t *logic.Term, inside map[string]bool)
	walk = func(t *logic.Term, inside map[string]bool) {
		if t.Op == logic.OpBound && !inside[t.Name] && !seen[t.Name] {
			seen[t.Name] = true
			found = append(found, t)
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
	return found
}
