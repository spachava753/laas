// Package s3main2 links s3assign (which assigns s3lib.FixedArr as kind-2) with
// s3slice2 (which slices s3lib.FixedArr[:]), verifying that globals.go publishes
// addressKey even for foreign fixed variables.
package s3main2 // want `^vego: s3lib\.FixedArr is changed at s3slice2\.go:\d+ in package s3slice2, which this package is built with, but proofs in package s3assign rely on its address never being taken and no directive naming it$`

import (
	"s3assign"
	"s3slice2"
)

func Run() bool {
	return s3assign.KeepFixedAcrossSlice(s3slice2.SliceFixedArr())
}
