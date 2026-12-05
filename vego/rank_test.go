package vego

import (
	"testing"
)

func TestRankAlgebra(t *testing.T) {
	t.Parallel()

	// 1. Join dominance and deduplication.
	r0 := paramRankSet(0)
	r1 := paramRankSet(1)
	joined := rankSetJoin(r0, r1)
	if len(joined) != 2 {
		t.Fatalf("rankSetJoin(r0, r1) = %d terms, want 2", len(joined))
	}
	if !rankSetJoin(joined, r0).equal(joined) {
		t.Fatalf("rankSetJoin(r0|r1, r0) should be idempotent")
	}
	c1r0 := rankSet{{constPart: 1, params: map[int]int{0: 1}}}
	dom := rankSetJoin(r0, c1r0)
	if len(dom) != 1 || !dom.equal(c1r0) {
		t.Fatalf("1+r0 should dominate r0; got %+v", dom)
	}

	// 2. Cartesian sum detects parameter duplication (2*r0).
	sum := rankSetAdd(r0, r0)
	if len(sum) != 1 || sum[0].params[0] != 2 {
		t.Fatalf("rankSetAdd(r0, r0) = %+v, want 2*r0", sum)
	}
	// Adding zeroRankSet preserves terms (leaf has rank 0).
	withLeaf := rankSetAdd(r0, zeroRankSet())
	if !withLeaf.equal(r0) {
		t.Fatalf("rankSetAdd(r0, 0) = %+v, want r0", withLeaf)
	}

	// 3. Widening detects constant and coefficient growth (WrapAndRun).
	w1, changed := rankSetWiden(r0, c1r0, "grew")
	if !changed {
		t.Fatalf("expected changed=true on constant growth")
	}
	if ok, _ := w1.isUnbounded(); !ok {
		t.Fatalf("expected unbounded after constant growth, got %+v", w1)
	}
	w2, changed := rankSetWiden(r0, sum, "doubled")
	if !changed {
		t.Fatalf("expected changed=true on coefficient growth")
	}
	if ok, _ := w2.isUnbounded(); !ok {
		t.Fatalf("expected unbounded after coefficient growth, got %+v", w2)
	}
	// Identical sets do not widen.
	w3, changed := rankSetWiden(r0, r0, "same")
	if changed {
		t.Fatalf("expected changed=false on identical sets")
	}
	if ok, _ := w3.isUnbounded(); ok {
		t.Fatalf("identical set must not widen to unbounded")
	}

	// 4. Unbounded propagation.
	u := unboundedRankSet("boom")
	if ok, why := rankSetJoin(r0, u).isUnbounded(); !ok || why != "boom" {
		t.Fatalf("rankSetJoin with unbounded failed: ok=%v why=%q", ok, why)
	}
	if ok, why := rankSetAdd(r0, u).isUnbounded(); !ok || why != "boom" {
		t.Fatalf("rankSetAdd with unbounded failed: ok=%v why=%q", ok, why)
	}

	// 5. Leaf (empty demand) vs non-empty zero demand ({0}).
	var leafDemand rankSet
	nonLeafZero := zeroRankSet()
	if len(leafDemand) != 0 || len(nonLeafZero) != 1 {
		t.Fatalf("leafDemand len=%d, nonLeafZero len=%d", len(leafDemand), len(nonLeafZero))
	}
}
