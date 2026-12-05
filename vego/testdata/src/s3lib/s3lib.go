// Package s3lib exports a kind-2 assigned array and a fixed array for
// cross-package addressKey soundness tests (s3slice, s3main, s3assign, s3main2).
package s3lib

// Arr is assigned in this package without taking its address (kind 2).
var Arr [4]int

// FixedArr is not changed in this package (fixed).
var FixedArr = [4]int{1, 2, 3, 4}

// @Modifies Arr
// @Ensures Arr'[0] = v
func SetArr(v int) {
	Arr[0] = v
}

// KeepArrAcrossSlice relies on Arr never having its address taken in the build.
//
// @Requires |s| > 0
// @Modifies Arr, s
// @Ensures r
func KeepArrAcrossSlice(s []int) (r bool) {
	Arr[0] = 1
	s[0] = 2
	return Arr[0] == 1
}
