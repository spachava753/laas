// Package s3main links s3lib (which relies on Arr being kind-2) with s3slice
// (which slices s3lib.Arr[:]), triggering reportSentinelWrites.
package s3main // want `^vego: s3lib\.Arr is changed at s3slice\.go:\d+ in package s3slice, which this package is built with, but proofs in package s3lib rely on its address never being taken and no directive naming it$`

import (
	"s3lib"
	"s3slice"
)

func Run() bool {
	return s3lib.KeepArrAcrossSlice(s3slice.SliceArr())
}
