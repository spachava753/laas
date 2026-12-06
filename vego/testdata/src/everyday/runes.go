package everyday

// --- string([]rune) ---

// RuneSliceToStringBounds verifies exact length bounds |rs| <= |s| <= 4*|rs|.
//
// @Requires |rs| <= 100
// @Ensures |rs| <= |s| <= 4 * |rs|
func RuneSliceToStringBounds(rs []rune) (s string) {
	return string(rs)
}

// RuneSliceToStringEmpty verifies empty or nil []rune converts to "".
//
// @Requires |rs| = 0
// @Ensures |s| = 0 And s = ""
func RuneSliceToStringEmpty(rs []rune) (s string) {
	return string(rs)
}

// RuneSliceToStringNonEmpty verifies a non-empty rune slice produces a non-empty string.
//
// @Requires 0 < |rs| <= 100
// @Ensures |s| > 0
func RuneSliceToStringNonEmpty(rs []rune) (s string) {
	return string(rs)
}

// RuneSliceToStringGuarded checks guarded conversion on the right of &&.
//
// @Ensures ok -> |rs| <= 100
func RuneSliceToStringGuarded(rs []rune) (ok bool) {
	return len(rs) <= 100 && len(string(rs)) <= 400
}

// mutateRuneSlice modifies rs[0].
//
// @Requires |rs| > 0
// @Modifies rs
// @Ensures r = 1
func mutateRuneSlice(rs []rune) (r int) {
	rs[0] = 'z'
	return 1
}

// takeStrInt takes a string and an int.
//
// @Ensures r = |s|
func takeStrInt(s string, n int) (r int) {
	return len(s)
}

// RuneSliceToStringUnrelatedMutation verifies string(rs) beside a call mutating a disjoint slice.
//
// @Requires |rs| <= 100 And |other| > 0
// @Modifies other
// @Ensures |rs| <= r <= 4 * |rs|
func RuneSliceToStringUnrelatedMutation(rs, other []rune) (r int) {
	return takeStrInt(string(rs), mutateRuneSlice(other))
}

// RuneSliceToStringEvalOrder catches string(rs) beside a call that mutates rs in the same unit.
//
// @Requires 0 < |rs| <= 100
// @Modifies rs
// @Ensures True
func RuneSliceToStringEvalOrder(rs []rune) (r int) {
	return takeStrInt(string(rs), mutateRuneSlice(rs)) // want `the elements of rs may be read before or after the call to mutateRuneSlice`
}

// RuneSliceToStringUnbounded catches missing allocation bound without sizes.
//
// @Ensures True
func RuneSliceToStringUnbounded(rs []rune) (s string) {
	return string(rs) // want `the string made from rs may be larger than one allocation can be`
}

// RuneSliceToStringWrongExact fails when claiming |s| = |rs| (UTF-8 runes can be 2-4 bytes).
//
// @Requires |rs| = 1
// @Ensures |s| = 1
func RuneSliceToStringWrongExact(rs []rune) (s string) {
	return string(rs) // want `vego: postcondition may not hold: \|s\| = 1`
}

// RuneSliceToStringWrongLower fails when claiming |s| < |rs|.
//
// @Requires |rs| = 2
// @Ensures |s| <= 1
func RuneSliceToStringWrongLower(rs []rune) (s string) {
	return string(rs) // want `vego: postcondition may not hold: \|s\| <= 1`
}

// --- []rune(string) ---

// StringToRuneSliceBounds verifies 0 <= |rs| <= |s| <= 4*|rs|.
//
// @Requires |s| <= 100
// @Ensures 0 <= |rs| <= |s| And |s| <= 4 * |rs|
func StringToRuneSliceBounds(s string) (rs []rune) {
	return []rune(s)
}

// StringToRuneSliceNonEmpty proves []rune(s)[0] is in bounds when |s| > 0.
//
// @Requires 0 < |s| <= 100
// @Ensures True
func StringToRuneSliceNonEmpty(s string) (first rune) {
	rs := []rune(s)
	return rs[0]
}

// StringToRuneSliceEmpty verifies []rune("") is empty and non-nil, and round-trips to "".
//
// @Ensures |rs| = 0 And rs != nil And back = ""
func StringToRuneSliceEmpty() (rs []rune, back string) {
	rs = []rune("")
	back = string(rs)
	return rs, back
}

// StringToRuneSliceFresh verifies []rune(s) allocates a fresh array apart from existing slices.
//
// @Requires 0 < |s| <= 100 And |other| > 0 And other[0] = 7
// @Ensures other[0] = 7
func StringToRuneSliceFresh(s string, other []rune) {
	rs := []rune(s)
	rs[0] = 99
}

// StringToRuneSliceGuarded checks guarded conversion on the right of &&.
//
// @Ensures ok -> |s| <= 100
func StringToRuneSliceGuarded(s string) (ok bool) {
	return len(s) <= 100 && len([]rune(s)) <= 100
}

// StringToRuneSliceUnbounded catches missing allocation bound without sizes.
//
// @Ensures True
func StringToRuneSliceUnbounded(s string) (rs []rune) {
	return []rune(s) // want `the rune slice made from s may be larger than one allocation can be`
}

// StringToRuneSliceWrongExact fails when claiming |[]rune(s)| = |s| (multi-byte UTF-8).
//
// @Requires |s| = 4
// @Ensures |rs| = 4
func StringToRuneSliceWrongExact(s string) (rs []rune) {
	return []rune(s) // want `vego: postcondition may not hold: \|rs\| = 4`
}

// StringToRuneSliceWrongByte fails when claiming rs[0] = s[0] (non-ASCII rune != first byte).
//
// @Requires |s| = 2
// @Ensures r = s[0]
func StringToRuneSliceWrongByte(s string) (r rune) {
	rs := []rune(s)
	return rs[0] // want `vego: postcondition may not hold: r = s\[0\]`
}

// StringToRuneSliceWrongNil fails when claiming []rune("") = nil.
//
// @Ensures rs = nil
func StringToRuneSliceWrongNil() (rs []rune) {
	return []rune("") // want `vego: postcondition may not hold: rs = nil`
}
