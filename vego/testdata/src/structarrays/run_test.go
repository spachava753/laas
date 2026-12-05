package structarrays

import "testing"

// Each attack's false claim is false of a real Go run.
func TestAttacks(t *testing.T) {
	tr := &Tree{Tokens: [3]Token{{}, {Kind: 5}, {}}}
	AliasTreeAndToken(tr, &tr.Tokens[1])
	if tr.Tokens[1].Kind == 5 {
		t.Error("AliasTreeAndToken: aliased token kept Kind 5")
	}

	tr2 := &Tree{Tokens: [3]Token{{}, {Kind: 5}, {}}}
	AliasTokenAndTree(tr2, &tr2.Tokens[1])
	if tr2.Tokens[1].Kind == 5 {
		t.Error("AliasTokenAndTree: aliased tree token kept Kind 5")
	}

	ph := &PairHolder{Items: [3]Pair{{}, {A: 5, B: 11}, {}}}
	RepeatedPlaceAlias(ph, &ph.Items[1])
	if ph.Items[1].A == 5 {
		t.Error("RepeatedPlaceAlias: aliased Pair.A kept 5")
	}
	if ph.Items[1].B != 11 {
		t.Error("RepeatedPlaceAlias: Pair.B was modified")
	}

	tr3 := &Tree{Tokens: [3]Token{{}, {Kind: 5}, {}}}
	SliceModifiesStale(tr3)
	if tr3.Tokens[1].Kind == 5 {
		t.Error("SliceModifiesStale: clearTokens kept Kind 5")
	}

	if got := RangeOne(); got != 1 {
		t.Errorf("RangeOne() = %d, want 1", got)
	}
	if got := RangeOneBad(); got == 10 {
		t.Errorf("RangeOneBad() = %d, expected != 10", got)
	}
}
