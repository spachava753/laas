package vego

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/spachava753/laas/vego/internal/logic"
)

// A range over a map walks the positions of one order of the keys the map
// has when the loop starts. Go fixes no order, so the order is unknown: a
// sequence order from positions to keys and its inverse pos from keys to
// positions, of which only this is known (Bij):
//
//	Forall k : has0[k] -> 0 <= pos[k] < n0 And order[pos[k]] = k
//
// where has0 is which keys the map has at the start and n0 how many. The
// iteration at position i gets the key order[i], of which, while i < n0,
// has0[order[i]] and pos[order[i]] = i are known; keys of different
// iterations differ since pos is a function. This is true of every map Go
// can build: the keys present at the start are finitely many, n0 of them,
// and Go visits each exactly once in some order, which order is.
//
// A Visited annotation, "// @Visited done", names the keys the loop has
// passed before the current iteration: has(done, k) is has0[k] And
// (pos[k] < i Or n0 <= i), and |done| is i. The disjunct n0 <= i is what
// Bij gives when the loop has passed every position, so after a whole run
// done is exactly the keys of the start without the solver instantiating
// Bij.

// mapRange is what the verifier knows of one range over a map.
type mapRange struct {
	mapType types.Type
	ref     *logic.Term
	// has0 is the row of keys of the map at the start, n0 how many it has,
	// and pos and order the order of the walk.
	has0, n0, pos, order *logic.Term
	// at is where the range stands, for messages.
	at token.Pos
}

// visitedSet is the value of a Visited name in a state: the range and the
// position of the current iteration, a constant or a literal.
type visitedSet struct {
	r       *mapRange
	counter *logic.Term
}

// bijection states Bij, the order being a bijection from the keys the map
// has at the start into the positions of the walk.
func (v *fnVerifier) bijection(r *mapRange) *logic.Term {
	k := v.bound("key")
	at := logic.Select(r.pos, k)
	return logic.Forall(k, logic.Implies(logic.Select(r.has0, k),
		logic.And(logic.Le(logic.IntLit(0), at), logic.Lt(at, r.n0), logic.Eq(logic.Select(r.order, at), k))))
}

// startMapRange sets up the walk of a range over the map ref, once the
// range expression has been evaluated. Every fact the loop later assumes
// about the walk is an instance of Bij or of the surjection, which says
// that every position of the walk has a key the map has at the start,
// whose position it is. So whether
// they contradict what is known here is asked once, here: a state that no
// map can be in, such as one with fewer keys than its count says, would
// otherwise make everything after it provable without a word. Like the
// other contradiction checks, it reports only what Z3 shows: Z3 5.4.1
// finds no model of the order for many states that have one, a map with
// one key among them, since a model must make the keys finite, and an open
// answer reports nothing.
func (v *fnVerifier) startMapRange(st *state, t types.Type, ref *logic.Term, at token.Pos, what string) *mapRange {
	n0 := v.named(st, "keys", v.mapLen(st, st.mem, t, ref))
	r := &mapRange{
		mapType: t, ref: ref, n0: n0, at: at,
		has0:  v.row(st, st.mem, mapOwner(t)+hasLeaf.path, hasLeaf.sort, ref),
		pos:   v.fresh("pos", logic.IntSeq),
		order: v.fresh("order", logic.IntSeq),
	}
	probe := st.clone()
	probe.assume(v.bijection(r))
	i := v.bound("position")
	key := logic.Select(r.order, i)
	probe.assume(logic.Forall(i, logic.Implies(logic.And(logic.Le(logic.IntLit(0), i), logic.Lt(i, r.n0)),
		logic.And(logic.Select(r.has0, key), logic.Eq(logic.Select(r.pos, key), i)))))
	if v.quickly(probe, nil, logic.False()) && !v.quickly(st, nil, logic.False()) {
		v.report(at, rObligation, "what is known here says that %s has a number of keys other than |%s|, which no map can; "+
			"check the clauses that say which keys it has", what, what)
	}
	return r
}

// enterPosition binds the key of the iteration at position counter, and
// returns it with its number in the map and the position as a term
// without operands that repeat. Every fact about the key holds only while
// the position is one the map has a key for: bind also runs at entry and
// after the last iteration, where there is none.
func (v *fnVerifier) enterPosition(st *state, r *mapRange, counter *logic.Term) (key, number, position *logic.Term) {
	position = v.named(st, "position", counter)
	keyType, _ := mapParts(r.mapType)
	number = logic.Select(r.order, position)
	key = number
	inside := logic.Lt(position, r.n0)
	switch {
	case isOpaqueTypeParam(keyType):
		key = v.fresh("key", logic.Param)
		st.assume(logic.Implies(inside, logic.Eq(logic.Key(key), number)))
	case isString(keyType):
		key = v.fresh("key", logic.IntSeq)
		st.assume(logic.Implies(inside, logic.Eq(logic.Key(key), number)))
	case isBool(keyType):
		// The number of a boolean is 0 or 1.
		key = logic.Eq(number, logic.IntLit(1))
		st.assume(logic.Implies(inside, logic.Or(logic.Eq(number, logic.IntLit(0)), key)))
	}
	st.assume(logic.Implies(inside, logic.And(
		logic.Select(r.has0, number),
		logic.Eq(logic.Select(r.pos, number), position),
		v.wellFormed(value{key}, keyType, st.brk))))
	return key, number, position
}

// visitedAt returns the Visited clause of the function that a name in an
// annotation at a position refers to, or nil. Inside a body the
// annotations of a loop are read at the start of its body, so the scope is
// the loop itself.
func (v *fnVerifier) visitedAt(name string, pos token.Pos) *clause {
	if v.fn.decl == nil || v.fn.decl.Body == nil {
		return nil
	}
	for _, c := range v.fn.body {
		if c.kind != "Visited" || c.node == nil || c.node.Name != name {
			continue
		}
		if loop, ok := v.pkgVerifier.statementAfter(v.fn, c).(*ast.RangeStmt); ok && loop.Pos() <= pos && pos < loop.End() {
			return c
		}
	}
	return nil
}

// visitedPath resolves a path that starts at a Visited name: |done| and
// has(done, k) are all a formula can ask of one, and a quantifier can range
// over it.
func (e *specEnv) visitedPath(c *clause, steps []logic.Step, when logic.When) (*logic.Term, error) {
	name := c.node.Name
	set := e.st.visited[c]
	switch {
	case when != logic.Now:
		return nil, fmt.Errorf("%s is the set of keys that the loop has visited, which has one value at each iteration; it cannot be primed or put in old()", name)
	case set == nil:
		panic(fmt.Sprintf("vego: internal error: the visited set %s is read outside its loop", name))
	case len(steps) == 1 && steps[0].Len:
		return set.counter, nil
	case len(steps) == 1 && steps[0].Has:
		return e.v.visitedHas(e.sink, set, steps[0].Index)
	case len(steps) == 1 && steps[0].Keys:
		return keyPlaceholder(set.r.mapType), nil
	}
	return nil, fmt.Errorf("%s is the set of keys that the loop has visited; a formula reads it only as |%s|, has(%s, k), and in Forall k in %s", name, name, name, name)
}

// visitedHas states that the loop has passed a key. For a key without a
// bound variable it adds the instance of Bij at the key, and otherwise Bij
// itself, so that what has(done, k) says about the order is known.
func (v *fnVerifier) visitedHas(sink *state, set *visitedSet, key *logic.Term) (*logic.Term, error) {
	r := set.r
	if key.Sort != keyPlaceholder(r.mapType).Sort {
		return nil, fmt.Errorf("has(...): the key has type %s, which is not what the map the loop ranges over is indexed by", key.Sort)
	}
	number := mapKey(key)
	if sink != nil && !hasBound(number) {
		// The key goes into the formula more than once.
		number = v.named(sink, "visited", number)
	}
	at := logic.Select(r.pos, number)
	if sink != nil {
		// Bij holds a bound variable of its own each time it is built, so
		// it is noted by the walk it is of.
		fact, note := v.bijection(r), "visited order "+r.pos.Name
		if !hasBound(number) {
			fact = logic.Implies(logic.Select(r.has0, number),
				logic.And(logic.Le(logic.IntLit(0), at), logic.Lt(at, r.n0), logic.Eq(logic.Select(r.order, at), number)))
			note = "visited " + fact.String()
		}
		if !sink.noted[note] {
			sink.noted[note] = true
			sink.assume(fact)
		}
	}
	return logic.And(logic.Select(r.has0, number), logic.Or(logic.Lt(at, set.counter), logic.Le(r.n0, set.counter))), nil
}

// statementAfter returns the statement directly below an annotation of a
// body, in the list of statements that holds it, or nil.
func (pv *pkgVerifier) statementAfter(fn *funcInfo, c *clause) ast.Stmt {
	if found, ok := pv.below[c]; ok {
		return found
	}
	var found ast.Stmt
	look := func(from token.Pos, list []ast.Stmt) {
		for i, stmt := range list {
			start := from
			if i > 0 {
				start = list[i-1].End()
			}
			if start <= c.pos && c.pos < stmt.Pos() {
				found = stmt
			}
		}
	}
	ast.Inspect(fn.decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BlockStmt:
			look(n.Lbrace, n.List)
		case *ast.CaseClause:
			look(n.Colon, n.Body)
		case *ast.CommClause:
			look(n.Colon, n.Body)
		}
		return n != nil && found == nil
	})
	// A label stands in front of the statement it labels (F37, step 3).
	for labelled, ok := found.(*ast.LabeledStmt); ok; labelled, ok = found.(*ast.LabeledStmt) {
		found = labelled.Stmt
	}
	if pv.below == nil {
		pv.below = map[*clause]ast.Stmt{}
	}
	pv.below[c] = found
	return found
}

// checkVisited reports a Visited clause that is not directly above a range
// over a map, a second one on a loop, a name that could mean something
// else, one that nothing names, and one named where it has no value.
func (pv *pkgVerifier) checkVisited(fn *funcInfo) {
	onLoop := map[*ast.RangeStmt]*clause{}
	for _, c := range fn.body {
		if c.kind != "Visited" || c.node == nil {
			continue
		}
		name := c.node.Name
		fail := func(format string, args ...any) {
			pv.report(c.pos, rAnnotationFault, "Visited %s: "+format, append([]any{name}, args...)...)
			fn.broken = true
		}
		stmt := pv.statementAfter(fn, c)
		loop, _ := stmt.(*ast.RangeStmt)
		_, isFor := stmt.(*ast.ForStmt)
		switch {
		case stmt == nil:
			fail("a Visited annotation names the keys that a range over a map has visited, and stands directly above one; there is no statement below it")
			continue
		case isFor:
			fail("a Visited annotation names the keys that a range over a map has visited; the loop below it is a for statement, which has no keys to visit")
			continue
		case loop == nil:
			fail("a Visited annotation names the keys that a range over a map has visited, and stands directly above one; the statement below it is no range")
			continue
		case !isMap(pv.info.TypeOf(loop.X)):
			fail("a Visited annotation names the keys that a range over a map has visited; this loop ranges over %s, which has no keys to visit",
				pv.info.TypeOf(loop.X))
			continue
		case onLoop[loop] != nil:
			fail("the loop already has the Visited annotation %s; give it at most one", onLoop[loop].node.Name)
			continue
		}
		onLoop[loop] = c
		if _, limit := pv.namedLimit(name); limit || slices.Contains(reservedStateNames, name) || name == "Z" {
			fail("%s is a word of the annotation language; choose another name", name)
			continue
		}
		if _, obj := pv.scopeAt(c.pos).LookupParent(name, c.pos); obj != nil {
			fail("%s already names %s here; choose a name that names nothing, so that a formula reads it one way", name, describeObject(obj))
			continue
		}
		// The loop's own annotations stand between the statement before it
		// and the loop, and are read in the loop.
		gap := c.pos
		for _, other := range fn.body {
			if other.pos < c.pos && pv.statementAfter(fn, other) == loop {
				gap = min(gap, other.pos)
			}
		}
		inside := func(pos token.Pos) bool { return loop.Pos() <= pos && pos < loop.End() }
		var again token.Pos
		ast.Inspect(loop, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == name && pv.info.Defs[id] != nil && again == token.NoPos {
				again = id.Pos()
			}
			return n != nil
		})
		for _, other := range fn.body {
			declares := (other.kind == "Snapshot" && other.snapshot == name) || (other.kind == "Visited" && other != c && other.node != nil && other.node.Name == name)
			if declares && (inside(other.pos) || (gap <= other.pos && other.pos < loop.Pos())) && again == token.NoPos {
				again = other.pos
			}
		}
		if again != token.NoPos {
			fail("%s is declared again at %s, inside the loop of the Visited annotation; choose another name", name, pv.pass.Fset.Position(again))
			continue
		}
		used := false
		for _, other := range fn.body {
			if other == c || other.node == nil {
				continue
			}
			ofLoop := gap <= other.pos && other.pos < loop.Pos() && (other.kind == "Invariant" || other.kind == "Variant")
			names, bound := false, false
			other.node.Walk(func(n *logic.Node) {
				switch {
				case n.Kind == logic.NIdent && n.Name == name:
					names = true
				case n.Kind == logic.NQuant && slices.Contains(n.Vars, name):
					bound = true
				}
			})
			switch {
			case !inside(other.pos) && !ofLoop:
				if names && gap <= other.pos && other.pos < loop.Pos() {
					pv.report(other.pos, rAnnotationFault, "%s annotation names %s, the keys that the loop below has visited, which have no value above the loop; "+
						"name it in the loop's Invariant or inside the loop", other.kind, name)
					fn.broken = true
				}
				continue
			case bound:
				pv.report(other.pos, rAnnotationFault, "%s annotation binds %s, which is the name of the Visited annotation at %s; name the bound variable otherwise",
					other.kind, name, pv.pass.Fset.Position(c.pos))
				fn.broken = true
			case names && pv.inOtherLiteral(fn, loop.Pos(), other.pos):
				pv.report(other.pos, rAnnotationFault, "%s annotation names %s, the keys that the loop at %s has visited, from inside a function literal; "+
					"a literal can name only what it declares or the function's own variables", other.kind, name, pv.pass.Fset.Position(loop.Pos()))
				fn.broken = true
			}
			used = used || names
		}
		if !used {
			fail("no annotation of the loop names %s, so it says nothing; remove it, or name it in an Invariant", name)
		}
	}
}

// What a loop may change of the map it ranges over. Go's specification
// gives a change one meaning when it adds no key: an entry not yet reached
// that is removed is not produced, and every other entry present at the
// start is produced once, with its value read when it is produced, which
// is m[k] in the table of range clauses. So a walk of one order fixed at
// the start is every run of a loop that deletes but never adds: the keys
// in the order produced, each key deleted before it was reached placed
// right after the iteration that deleted it, where it is absent and runs
// no body. A key added while the loop runs may or may not be produced, so
// that has no one meaning, and a loop that adds one key in each iteration
// may never end; it is reported.
//
// A loop whose deletes of a map of the ranged type all delete the key of
// the current iteration, through the loop's own key variable that it does
// not assign, never deletes a key it has not reached, so the key of every
// position is in the map when the position comes: fact mode. Any other
// delete puts the loop in skip mode, in which a position whose key is gone
// runs no body. In fact mode every delete is still proved to be of the
// current key, a key the loop has passed, a key the map lacks, or another
// map, so a delete the syntax does not show cannot leave the fact assumed.
// Before Go 1.22 the iterations share the key variable, which still holds
// the key of the current iteration when a delete through it runs.

// activeRange is a range over a map whose body is being verified.
type activeRange struct {
	walk *mapRange
	// number and position are the key of the iteration whose body is
	// verified, as a number of the map, and its position in the walk.
	number, position *logic.Term
	// skips is set in skip mode.
	skips bool
	at    token.Pos
	text  string
	// frame is the function literal whose body holds the loop, or nil for
	// the function itself: the range ends when the frame returns.
	frame *litFrame
}

// mapsMayAlias reports whether two map types may refer to the same runtime map
// under some instantiation of type parameters.
func mapsMayAlias(a, b types.Type) bool {
	if mapOwner(a) == mapOwner(b) {
		return true
	}
	if !hasTypeParam(a) && !hasTypeParam(b) {
		return false
	}
	ka, ea := mapParts(a)
	kb, eb := mapParts(b)
	return typesCanUnify(ka, kb) && typesCanUnify(ea, eb)
}

// deletesOtherKeys reports whether a loop over a map of type t with key
// variable key may delete a key of a map of that type other than the key
// of the current iteration, which puts it in skip mode.
func (v *fnVerifier) deletesOtherKeys(eff *effects, t types.Type, key *types.Var) bool {
	for _, call := range eff.deletes {
		if len(call.Args) == 0 {
			continue
		}
		if !mapsMayAlias(v.info.TypeOf(call.Args[0]), t) {
			continue
		}
		if isBuiltin(v.info, call, "clear") || len(call.Args) < 2 {
			return true
		}
		id, ok := ast.Unparen(call.Args[1]).(*ast.Ident)
		if key == nil || !ok || v.info.Uses[id] != key || eff.whole[key] || v.boxed[key] {
			return true
		}
	}
	return false
}

// checkRangedStore checks a write or a delete of a key of a map of a type
// that a loop ranges over: it must be another map, or a change with one
// meaning.
func (v *fnVerifier) checkRangedStore(st *state, t types.Type, ref, key *logic.Term, present bool, pos token.Pos) {
	for _, r := range v.ranges {
		if !mapsMayAlias(r.walk.mapType, t) {
			continue
		}
		other := logic.Ne(ref, r.walk.ref)
		switch {
		case present:
			v.check(st, nil, logic.Or(other, v.mapHas(st, st.mem, t, ref, key)), pos,
				"this may add a key to %s, the map that the loop at %s ranges over, and Go may or may not visit a key added during the loop; "+
					"collect the new entries in another map and add them after the loop", r.text, v.placeOf(r.at))
		case !r.skips:
			ok := logic.Or(other, logic.Not(v.mapHas(st, st.mem, t, ref, key)))
			if key.Sort == keyPlaceholder(r.walk.mapType).Sort {
				passed, err := v.visitedHas(st, &visitedSet{r: r.walk, counter: r.position}, key)
				if err != nil {
					panic("vego: internal error: " + err.Error())
				}
				ok = logic.Or(ok, logic.Eq(mapKey(key), r.number), passed)
			}
			v.check(st, nil, ok, pos,
				"this may delete from %s, the map that the loop at %s ranges over, a key that the loop has not reached, which the loop takes to delete only the key of the current iteration; "+
					"delete the key of the iteration through the loop's own key variable, or write the delete in the loop's body", r.text, v.placeOf(r.at))
		}
	}
}

// checkRangedClear checks clear(m) on a map of a type that a loop ranges
// over: when the loop is not in skip mode, m must be another map or empty,
// since clear deletes every key the loop has not reached.
func (v *fnVerifier) checkRangedClear(st *state, t types.Type, ref *logic.Term, pos token.Pos) {
	for _, r := range v.ranges {
		if !mapsMayAlias(r.walk.mapType, t) || r.skips {
			continue
		}
		other := logic.Ne(ref, r.walk.ref)
		empty := logic.Eq(v.mapLen(st, st.mem, t, ref), logic.IntLit(0))
		v.check(st, nil, logic.Or(other, empty), pos,
			"this may clear %s, the map that the loop at %s ranges over, removing keys that the loop has not reached; "+
				"clear the map in the loop's body, or after the loop", r.text, v.placeOf(r.at))
	}
}

// checkRangedCall checks a call that may modify a map of a type that a
// loop ranges over: it must be another map, since what the call does to
// the keys is not known.
func (v *fnVerifier) checkRangedCall(st *state, guard []*logic.Term, written []target, pos token.Pos, name string) {
	for _, t := range written {
		for _, r := range v.ranges {
			if t.mapType == nil || !mapsMayAlias(r.walk.mapType, t.mapType) {
				continue
			}
			v.check(st, guard, logic.Ne(t.ref, r.walk.ref), pos,
				"%s may modify %s while the loop at %s ranges over it, and may add a key, which Go may or may not visit during the loop; "+
					"change the map in the loop's body, or after the loop", name, r.text, v.placeOf(r.at))
		}
	}
}
