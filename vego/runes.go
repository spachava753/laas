package vego

import (
	"go/ast"
	"go/types"

	"github.com/spachava753/laas/vego/internal/logic"
)

// isRuneSlice reports whether t is a slice whose element type is rune (int32).
func isRuneSlice(t types.Type) bool {
	return isSlice(t) && types.Identical(elemType(t), types.Typ[types.Int32])
}

// runeConvBound returns the allocation obligation for string([]rune)
// (toString = true, where runtime.slicerunetostring sums size1 <= 4*|rs| in
// int and allocates size1 + 3 bytes) or []rune(string) (toString = false,
// where runtime.stringtoslicerune allocates roundupsize(uintptr(n)*4, true)).
func (v *fnVerifier) runeConvBound(toString bool, length *logic.Term) *logic.Term {
	if toString {
		maxBytes := logic.Add(logic.Mul(logic.IntLit(4), length), logic.IntLit(3))
		return logic.And(
			v.typeFact(maxBytes, types.Typ[types.Int]),
			logic.Le(logic.Add(maxBytes, logic.IntLit(sizesSlack)), logic.BigLit(v.maxAlloc())),
		)
	}
	return logic.And(
		v.typeFact(length, types.Typ[types.Int]),
		logic.Le(logic.Add(logic.Mul(logic.IntLit(4), length), logic.IntLit(sizesSlack)), logic.BigLit(v.maxAlloc())),
	)
}

// runeSliceToString evaluates string(rs) for a []rune slice: reads its
// elements through readAt, checks that the worst-case UTF-8 encoding fits
// in int and MaxAlloc, and states exact length bounds |rs| <= |s| <= 4*|rs|
// under guard.
func (v *fnVerifier) runeSliceToString(e *ast.CallExpr, from, to types.Type, st *state, guard []*logic.Term) value {
	start := v.unit.start()
	header := v.eval(e.Args[0], st, guard)
	n := v.named(st, "rlen", header[2])
	v.checkSized(st, guard, v.runeConvBound(true, n), e.Pos(), "the string made from %s may be larger than one allocation can be", types.ExprString(e.Args[0]))
	v.readAt(st, guard, start, "the elements of "+types.ExprString(e.Args[0]), e.Pos(), func(sink *state, mem memory) value {
		elems, _ := v.view(sink, mem, header, from)
		return value{elems}
	})
	text := v.fresh("runestr", logic.IntSeq)
	bounds := logic.And(logic.Le(n, logic.Len(text)), logic.Le(logic.Len(text), logic.Mul(logic.IntLit(4), n)))
	fact := logic.Implies(logic.And(guard...), bounds)
	st.assume(fact)
	v.forwards = append(v.forwards, forward{given: []*logic.Term{n}, produced: []string{text.Name}, facts: []*logic.Term{fact}})
	v.noteTyped(st, value{text}, to)
	return value{text}
}

// stringToRuneSlice evaluates []rune(s) for a string s: checks that 4*|s|
// fits with slack in MaxAlloc, allocates a fresh []rune slice apart from
// existing arrays, and states 0 <= |rs| <= |s| <= 4*|rs| under guard.
func (v *fnVerifier) stringToRuneSlice(e *ast.CallExpr, from, to types.Type, st *state, guard []*logic.Term) value {
	text := v.settled(st, guard, value{v.expr(e.Args[0], st, guard)}, from)[0]
	n := v.named(st, "slen", logic.Len(text))
	v.checkSized(st, guard, v.runeConvBound(false, n), e.Pos(), "the rune slice made from %s may be larger than one allocation can be", types.ExprString(e.Args[0]))
	only := v.cellsOf(elemType(to))[0]
	rlen := v.fresh("rlen", logic.Int)
	rcap := v.fresh("rcap", logic.Int)
	copied := value{v.alloc(st, true), logic.IntLit(0), rlen, rcap}
	st.storeRow(only.key, only.sort, copied[0], v.apart(st, v.fresh("runes", logic.IntSeq), logic.SeqOf(logic.SeqOf(only.sort))))
	v.noteBorn(st, copied[0], rowKeys([]cell{only}))
	st.assume(v.wellFormed(copied, to, st.brk))
	bounds := logic.And(logic.Le(logic.IntLit(0), rlen), logic.Le(rlen, n), logic.Le(n, logic.Mul(logic.IntLit(4), rlen)))
	fact := logic.Implies(logic.And(guard...), bounds)
	st.assume(fact)
	v.forwards = append(v.forwards, forward{given: []*logic.Term{n}, produced: []string{rlen.Name}, facts: []*logic.Term{fact}})
	return copied
}

// runeString gives string(x) for an integer x: the UTF-8 encoding of the
// code point x, as Go writes it. A value that is no code point, being
// negative, above 0x10FFFF, or a surrogate, gives the encoding of U+FFFD.
// The integer is named once, so that the facts, which mention it in every
// case, hold it once.
func (v *fnVerifier) runeString(st *state, x *logic.Term, to types.Type) value {
	x = v.named(st, "rune", x)
	s := v.fresh("runes", logic.IntSeq)
	st.assume(utf8Facts(x, s))
	result := value{s}
	v.noteTyped(st, result, to)
	return result
}

// utf8Facts states that the string s is the UTF-8 encoding of the integer
// r, as string(r) gives it in Go: one byte below 0x80, two below 0x800,
// three below 0x10000, four up to 0x10FFFF, and the three bytes of U+FFFD
// for a negative number, one above 0x10FFFF, or a surrogate (0xD800 to
// 0xDFFF). TestRuneString checks it against Go.
func utf8Facts(r, s *logic.Term) *logic.Term {
	n := logic.IntLit
	in := func(lo, hi int64) *logic.Term { return logic.And(logic.Le(n(lo), r), logic.Le(r, n(hi))) }
	bytes := func(parts ...*logic.Term) *logic.Term {
		facts := []*logic.Term{logic.Eq(logic.Len(s), n(int64(len(parts))))}
		for i, part := range parts {
			facts = append(facts, logic.Eq(logic.Select(s, n(int64(i))), part))
		}
		return logic.And(facts...)
	}
	// In every case below r is at least 0, where Go's division is the
	// mathematical one.
	shifted := func(d int64) *logic.Term { return logic.Div(r, n(d)) }
	low := func(t *logic.Term) *logic.Term { return logic.Add(n(0x80), logic.Mod(t, n(64))) }
	surrogate := in(0xD800, 0xDFFF)
	return logic.And(
		logic.Implies(logic.Or(logic.Lt(r, n(0)), logic.Lt(n(0x10FFFF), r), surrogate), bytes(n(0xEF), n(0xBF), n(0xBD))),
		logic.Implies(in(0, 0x7F), bytes(r)),
		logic.Implies(in(0x80, 0x7FF), bytes(logic.Add(n(0xC0), shifted(64)), low(r))),
		logic.Implies(logic.And(in(0x800, 0xFFFF), logic.Not(surrogate)),
			bytes(logic.Add(n(0xE0), shifted(4096)), low(shifted(64)), low(r))),
		logic.Implies(in(0x10000, 0x10FFFF),
			bytes(logic.Add(n(0xF0), shifted(262144)), low(shifted(4096)), low(shifted(64)), low(r))),
	)
}
