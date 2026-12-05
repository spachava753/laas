// Package h1reliedp relies on h1reliedlib.ErrSample.Error() during init (F4).
package h1reliedp

import "h1reliedlib"

func record() int {
	_ = h1reliedlib.ErrSample.Error()
	return 0
}

var _ = record()

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// Third reads table[2], relying on h1reliedp's settledness and therefore on
// h1reliedlib.ErrSample not being reassigned in the build.
//
// @Ensures True
func Third() (r int) {
	return table[2]
}
