package refarrays

import "testing"

// Each attack's false claim is false of a real Go run.
func TestAttacks(t *testing.T) {
	child := &Node{Key: 5}
	n := &Node{Children: [2]*Node{nil, child}}
	AliasChildSlotPtr(n, &n.Children[0], child)
	if n.Children[0] != child {
		t.Error("AliasChildSlotPtr: aliased slot did not become child")
	}

	n2 := &Node{Children: [2]*Node{nil, child}}
	p2 := AliasSliceClearPtr(n2)
	if *p2 != nil {
		t.Error("AliasSliceClearPtr: aliased slot stayed non-nil")
	}

	other := &Node{Key: 5}
	n3 := &Node{Children: [2]*Node{other, nil}}
	AliasChildNode(n3, other)
	if other.Key == 5 {
		t.Error("AliasChildNode: aliased child kept Key 5")
	}

	n4 := &Node{Children: [2]*Node{nil, child}}
	SliceModifiesStale(n4)
	if n4.Children[1] != nil {
		t.Error("SliceModifiesStale: clearNodes left Children[1] non-nil")
	}
}
