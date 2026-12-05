package s3main2

import "testing"

func TestClaims(t *testing.T) {
	if Run() {
		t.Fatal("Run() returned true, expected false (s3lib.FixedArr aliased by s3slice.SliceFixedArr)")
	}
}
