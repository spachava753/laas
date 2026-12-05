// Package h1privaddr tests F6: a local struct whose address is taken is NOT
// private, so writing a function field into it must be flagged.
package h1privaddr

type holder struct {
	fn func() int
}

var alias *holder

func takeAddr(p *holder) { alias = p }

func makeLeaked() int {
	var h holder
	takeAddr(&h)
	h.fn = func() int { return len(table) }
	return 0
}

var _ = makeLeaked()

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: h\.fn is assigned, which another package may read`
}
