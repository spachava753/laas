package s3main

import "testing"

func TestClaims(t *testing.T) {
	if Run() {
		t.Fatal("Run() returned true, expected false (s3lib.Arr aliased by s3slice.SliceArr)")
	}
}
