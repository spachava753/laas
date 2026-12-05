package structarrays

// AliasTreeAndToken tests S1/R6: *Tree holds [3]Token, so writing
// t.Tokens[1].Kind may alias tok.Kind and must NOT be assumed apart.
//
// @Requires t != nil And tok != nil And tok.Kind = 5
// @Modifies t.Tokens
// @Ensures tok.Kind' = 5
func AliasTreeAndToken(t *Tree, tok *Token) {
	t.Tokens[1].Kind = 9
} // want `vego: postcondition may not hold: tok\.Kind' = 5`

// AliasTokenAndTree tests the reverse direction: writing tok.Kind may alias
// t.Tokens[1].Kind.
//
// @Requires t != nil And tok != nil And t.Tokens[1].Kind = 5
// @Modifies tok
// @Ensures t.Tokens'[1].Kind = 5
func AliasTokenAndTree(t *Tree, tok *Token) {
	tok.Kind = 9
} // want `vego: postcondition may not hold: t\.Tokens'\[1\]\.Kind = 5`

// RepeatedPlaceAlias checks that PairWriteAKeepsB did not over-assume:
// p.A CAN still alias h.Items[1].A.
//
// @Requires h != nil And p != nil And h.Items[1].A = 5
// @Modifies p.A
// @Ensures h.Items'[1].A = 5
func RepeatedPlaceAlias(h *PairHolder, p *Pair) {
	p.A = 9
} // want `vego: postcondition may not hold: h\.Items'\[1\]\.A = 5`

// Bucket holds an unowned slice.
type Bucket struct {
	Items []int
}

// BucketHolder holds [2]Bucket.
type BucketHolder struct {
	B [2]Bucket
}

// touchBag modifies b's owned slice.
//
// @Requires b != nil And |b.items| > 0
// @Modifies b
// @Ensures b.items'[0] = 0
func (b *Bag) touchBag(arr [2]Bucket) {
	b.items[0] = 0
}

// touchBagHolder modifies b's owned slice beside a BucketHolder.
//
// @Requires b != nil And |b.items| > 0
// @Modifies b
// @Ensures b.items'[0] = 0
func (b *Bag) touchBagHolder(h BucketHolder) {
	b.items[0] = 0
}

// PassOwnedInArray passes [2]Bucket holding b.items beside b (D9 E/R6).
//
// @Requires b != nil And |b.items| > 0
// @Modifies b
// @Ensures True
func PassOwnedInArray(b *Bag) {
	b.touchBag([2]Bucket{{Items: b.items}}) // want `is memory that b owns, and touchBag is handed what reaches a Bag`
}

// PassOwnedInArrayStruct passes BucketHolder holding [2]Bucket{{b.items}}
// beside b (D9 E/R6).
//
// @Requires b != nil And |b.items| > 0
// @Modifies b
// @Ensures True
func PassOwnedInArrayStruct(b *Bag) {
	b.touchBagHolder(BucketHolder{B: [2]Bucket{{Items: b.items}}}) // want `is memory that b owns, and touchBagHolder is handed what reaches a Bag`
}

// LeakOwnedInArray returns [2]Bucket holding b's owned slice (R5).
//
// @Requires b != nil And |b.items| > 0
// @Ensures True
func LeakOwnedInArray(b *Bag) (r [2]Bucket) {
	return [2]Bucket{{Items: b.items}} // want `LeakOwnedInArray returns memory that b owns`
}
