// Package s3slice2 slices s3lib.FixedArr, taking its address.
package s3slice2

import "s3lib"

func SliceFixedArr() []int {
	return s3lib.FixedArr[:]
}
