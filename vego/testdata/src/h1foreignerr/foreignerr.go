// Package h1foreignerr guards pureInitIfaceMethod: calling .Error() during init
// on a foreign error variable that is NOT a homemade sentinel must be refused.
package h1foreignerr

import "h1reliedlib"

var _ = h1reliedlib.ErrCustom.Error()

// @Ensures |t| = 3
func buildTable() (t []int) { return []int{1, 2, 3} }

var table = buildTable()

// @Ensures True
func third() (r int) {
	return table[2] // want `^vego: cannot verify third: table is not known to have its value yet when this runs: a function value or an interface method is called`
}
