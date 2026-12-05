package refarrays

// AliasChildSlotPtr checks that writing n.Children[0] = c may alias *p when p
// is **Node pointing to &n.Children[0].
//
// @Requires n != nil And p != nil And *p != c
// @Modifies n.Children
// @Ensures *p' != c
func AliasChildSlotPtr(n *Node, p **Node, c *Node) {
	n.Children[0] = c
} // want `vego: postcondition may not hold: \*p' != c`

// AliasSliceClearPtr checks that clearNodes(n.Children[:]) clears *p when
// p points to &n.Children[1].
//
// @Requires n != nil And n.Children[1] != nil
// @Modifies n.Children
// @Ensures *p != nil
func AliasSliceClearPtr(n *Node) (p **Node) {
	p = &n.Children[1]
	clearNodes(n.Children[:])
	return p // want `vego: postcondition may not hold: \*p != nil`
}

// AliasChildNode checks that writing n.Children[0].Key may alias other.Key
// when n.Children[0] == other.
//
// @Requires n != nil And n.Children[0] != nil And other != nil And other.Key = 5
// @Modifies n.Children[0]
// @Ensures other.Key' = 5
func AliasChildNode(n, other *Node) {
	n.Children[0].Key = 9
} // want `vego: postcondition may not hold: other\.Key' = 5`

// Bag owns its slice.
//
// @Owns items
type Bag struct {
	items []int
}

// SliceArrHolder holds [2][]int.
type SliceArrHolder struct {
	S [2][]int
}

// touchBag modifies b's owned slice beside a [2][]int.
//
// @Requires b != nil And |b.items| > 0
// @Modifies b
// @Ensures b.items'[0] = 0
func (b *Bag) touchBag(arr [2][]int) {
	b.items[0] = 0
}

// touchBagHolder modifies b's owned slice beside a SliceArrHolder.
//
// @Requires b != nil And |b.items| > 0
// @Modifies b
// @Ensures b.items'[0] = 0
func (b *Bag) touchBagHolder(h SliceArrHolder) {
	b.items[0] = 0
}

// PassOwnedRefArray passes [2][]int{b.items, nil} beside b (D9 E/R6).
//
// @Requires b != nil And |b.items| > 0
// @Modifies b
// @Ensures True
func PassOwnedRefArray(b *Bag) {
	b.touchBag([2][]int{b.items, nil}) // want `is memory that b owns, and touchBag is handed what reaches a Bag`
}

// PassOwnedRefArrayStruct passes SliceArrHolder holding b.items beside b.
//
// @Requires b != nil And |b.items| > 0
// @Modifies b
// @Ensures True
func PassOwnedRefArrayStruct(b *Bag) {
	b.touchBagHolder(SliceArrHolder{S: [2][]int{b.items, nil}}) // want `is memory that b owns, and touchBagHolder is handed what reaches a Bag`
}

// LeakOwnedRefArray returns [2][]int holding b's owned slice (R5).
//
// @Requires b != nil And |b.items| > 0
// @Ensures True
func LeakOwnedRefArray(b *Bag) (r [2][]int) {
	return [2][]int{b.items, nil} // want `LeakOwnedRefArray returns memory that b owns, held in a \[2\]\[\]int`
}

// StoreOwnedIntoRefArray stores b.items into a local [2][]int slot (R2).
//
// @Requires b != nil And |b.items| > 0
// @Ensures True
func StoreOwnedIntoRefArray(b *Bag) {
	var a [2][]int
	a[0] = b.items // want `b\.items is memory that b owns, stored into memory`
	_ = a
}
