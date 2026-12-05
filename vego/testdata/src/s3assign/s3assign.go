// Package s3assign assigns s3lib.FixedArr (which s3lib left fixed), treating
// it as kind-2 assigned and relying on FixedArr& never being taken in the build.
package s3assign

import "s3lib"

// @Requires |s| > 0
// @Modifies s3lib.FixedArr, s
// @Ensures r
func KeepFixedAcrossSlice(s []int) (r bool) {
	s3lib.FixedArr[0] = 1
	s[0] = 2
	return s3lib.FixedArr[0] == 1
}
