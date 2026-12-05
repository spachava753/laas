// Package s3slice slices s3lib.Arr, taking its address.
package s3slice

import "s3lib"

func SliceArr() []int {
	return s3lib.Arr[:]
}
