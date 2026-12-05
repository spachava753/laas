// Package stdentries calls the shipped entries of the standard library:
// for each group, functions that verify through them and defective ones
// that are refused.
package stdentries

import (
	"bytes"
	"fmt"
	"strings"
)

// KeyValue splits a line around its first '='.
//
// @Ensures ok -> |key| + 1 + |value| = |line|
// @Ensures ok -> Forall k in [0, |key|) : key[k] = line[k]
// @Ensures ~ok -> key = line And |value| = 0
func KeyValue(line string) (key, value string, ok bool) {
	return strings.Cut(line, "=")
}

// Unfound claims that what Cut does not find leaves nothing before it.
//
// @Ensures ~ok -> |key| = 0
func Unfound(line string) (key, value string, ok bool) {
	key, value, ok = strings.Cut(line, "=")
	return key, value, ok // want `postcondition may not hold: ~ok -> \|key\| = 0`
}

// BeforeColon returns what comes before the first colon, or all of s.
//
// @Ensures |result| <= |s|
// @Ensures Forall k in [0, |result|) : result[k] != ':'
func BeforeColon(s string) (result string) {
	if i := strings.IndexByte(s, ':'); i >= 0 {
		return s[:i]
	}
	return s
}

// UpToColon forgets that IndexByte may find nothing.
//
// @Ensures True
func UpToColon(s string) (result string) {
	i := strings.IndexByte(s, ':')
	return s[:i] // want `substring bounds may be out of range`
}

// Ext returns the extension of a name, from its last dot.
//
// @Ensures |result| = 0 Or result[0] = '.'
// @Ensures Forall k in [1, |result|) : result[k] != '.'
func Ext(name string) (result string) {
	i := strings.LastIndexByte(name, '.')
	if i < 0 {
		return ""
	}
	return name[i:]
}

// Heading returns a line without the mark of a heading.
//
// @Requires |line| >= 2 And line[0] = '#' And line[1] = ' '
// @Ensures |result| = |line| - 2
func Heading(line string) (result string) {
	return strings.TrimPrefix(line, "# ")
}

// Parts counts the fields of a line separated by commas.
//
// @Requires |s| <= 1000
// @Ensures 1 <= n And n <= |s| + 1
func Parts(s string) (n int) {
	return len(strings.Split(s, ","))
}

// FirstPart writes the slice Split returns, which is new memory.
//
// @Requires |s| <= 1000
// @Ensures |parts| >= 1 And parts[0] = "x"
func FirstPart(s string) (parts []string) {
	parts = strings.Split(s, ",")
	parts[0] = "x"
	return parts
}

// Rejoin puts the fields of a line back together with another separator.
//
// @Requires |s| <= 1000
// @Ensures |result| <= (|s| + 1) * (|s| + 1)
func Rejoin(s string) (result string) {
	parts := strings.Split(s, ",")
	// @Assert Forall i in [0, |parts|) : |parts[i]| <= |s|
	return strings.Join(parts, ";")
}

// JoinAll joins elements of which nothing is known.
//
// @Ensures True
func JoinAll(elems []string) (result string) {
	return strings.Join(elems, ",") // want `precondition of Join may not hold: Forall i in \[0, \|elems\|\) : \|elems\| \* \(\|elems\[i\]\| \+ \|sep\| \+ 1\) <= MaxInt` `precondition of Join may not hold: Forall i in \[0, \|elems\|\) : \|elems\| \* \(\|elems\[i\]\| \+ \|sep\| \+ 1\) <= MaxAlloc`
}

// Words counts the words of a line.
//
// @Requires |s| <= 1000
// @Ensures 0 <= n And n <= |s| / 2 + 1
func Words(s string) (n int) {
	return len(strings.Fields(s))
}

// Dashes replaces the spaces of a short name.
//
// @Requires |name| <= 100
// @Ensures |result| <= 10100
func Dashes(name string) (result string) {
	return strings.ReplaceAll(name, " ", "-")
}

// Tabs replaces the spaces of a name of any length.
//
// @Ensures True
func Tabs(name string) (result string) {
	return strings.ReplaceAll(name, " ", "\t") // want `precondition of ReplaceAll may not hold: \|s\| \+ \(\|s\| \+ 1\) \* \|new\| <= MaxAlloc`
}

// Same reports whether two words are one word in any case.
//
// @Ensures a = b -> result
func Same(a, b string) (result bool) {
	return strings.EqualFold(a, b)
}

// Commas bounds the number of commas in a line.
//
// @Ensures n <= |s|
func Commas(s string) (n int) {
	return strings.Count(s, ",")
}

// HasDot uses what Contains says when it finds something.
//
// @Ensures result -> |s| >= 1
func HasDot(s string) (result bool) {
	return strings.Contains(s, ".")
}

// IndexOf uses what Index says of the place it returns.
//
// @Ensures i >= 0 -> s[i] = 'a' And s[i + 1] = 'b'
func IndexOf(s string) (i int) {
	return strings.Index(s, "ab")
}

// Trimmed trims a slice of bytes, which is a part of the same memory.
//
// @Requires |b| > 0 And b[0] = 'x'
// @Modifies b
// @Ensures |result| <= |b|
func Trimmed(b []byte) (result []byte) {
	result = bytes.TrimSpace(b)
	if len(result) > 0 {
		result[0] = 'y'
	}
	return result
}

// TrimmedQuietly writes the same part without saying so.
//
// @Ensures |result| <= |b|
func TrimmedQuietly(b []byte) (result []byte) {
	result = bytes.TrimSpace(b)
	if len(result) > 0 {
		result[0] = 'y' // want `result\[0\] is assigned, which TrimmedQuietly may not modify; it is memory that TrimSpace returned, which its contract places within s, and TrimmedQuietly passed b as s; list b in a // @Modifies clause`
	}
	return result
}

// FieldQuietly writes the part of a record before a comma without saying
// so.
//
// @Ensures True
func FieldQuietly(b []byte) (before []byte) {
	before, _, _ = bytes.Cut(b, []byte{','})
	if len(before) > 0 {
		before[0] = 'x' // want `before\[0\] is assigned, which FieldQuietly may not modify; it is memory that Cut returned, which its contract places within s, and FieldQuietly passed b as s; list b in a // @Modifies clause`
	}
	return before
}

// SameBytes compares two slices by their contents.
//
// @Ensures result <-> a = b
func SameBytes(a, b []byte) (result bool) {
	return bytes.Equal(a, b)
}

// SelfEqual hands one slice to Equal twice.
//
// @Ensures True
func SelfEqual(a []byte) (result bool) {
	return bytes.Equal(a, a) // want `the slices passed to Equal as a and b may overlap`
}

// Fields of a record, cut from the bytes it is in.
//
// @Ensures found -> |before| + 1 + |after| = |b|
func Field(b []byte) (before, after []byte, found bool) {
	return bytes.Cut(b, []byte{','})
}

// Copies makes count copies of a short slice.
//
// @Requires |b| <= 100 And 0 <= count And count <= 100
// @Ensures |result| = |b| * count
func Copies(b []byte, count int) (result []byte) {
	result = bytes.Repeat(b, count)
	if len(result) > 0 {
		result[0] = 0
	}
	return result
}

// SplitHeader splits a header line into at most two parts without bounding s.
//
// @Ensures 1 <= |parts| And |parts| <= 2
func SplitHeader(line string) (parts []string) {
	return strings.SplitN(line, ":", 2)
}

// SplitTwoOrder splits two strings in both orders and mutates each fresh slice.
//
// @Ensures |a| <= 2 And |b| <= 2
func SplitTwoOrder(s, t string, swap bool) (a, b []string) {
	if swap {
		b = strings.SplitN(t, "=", 2)
		a = strings.SplitAfterN(s, "=", 2)
	} else {
		a = strings.SplitAfterN(s, "=", 2)
		b = strings.SplitN(t, "=", 2)
	}
	if len(a) > 0 {
		a[0] = "k"
	}
	if len(b) > 0 {
		b[0] = "v"
	}
	return a, b
}

// SplitNTooBig asks for an unbounded number of parts without bounding s.
//
// @Requires n > 0
// @Ensures True
func SplitNTooBig(s string, n int) (parts []string) {
	return strings.SplitN(s, ",", n) // want `precondition of SplitN may not hold`
}

// StripBoth trims leading prefix and trailing suffix using CutPrefix/CutSuffix.
//
// @Ensures |result| <= |s|
func StripBoth(s string) (result string) {
	s, _ = strings.CutPrefix(s, "http://")
	s, _ = strings.CutSuffix(s, "/")
	return strings.Trim(s, " \t")
}

// CutPrefixWrong claims after is always shorter even when prefix was not found.
//
// @Ensures |after| < |s|
func CutPrefixWrong(s string) (after string) {
	after, _ = strings.CutPrefix(s, "x")
	return after // want `postcondition may not hold: \|after\| < \|s\|`
}

// FindRune checks ContainsRune, IndexRune, ContainsAny, and IndexAny.
//
// @Ensures i >= 0 -> s[i] = ':'
func FindRune(s string) (i int) {
	if !strings.ContainsRune(s, ':') {
		return -1
	}
	if !strings.ContainsAny(s, ":/") {
		return -1
	}
	_ = strings.IndexAny(s, ":/")
	return strings.IndexRune(s, ':')
}

// TitleShort converts a short string to title case.
//
// @Requires |s| <= 100
// @Ensures True
func TitleShort(s string) (result string) {
	return strings.ToTitle(s)
}

// TitleUnbounded forgets the length bound of ToTitle.
//
// @Ensures True
func TitleUnbounded(s string) (result string) {
	return strings.ToTitle(s) // want `precondition of ToTitle may not hold`
}

// BufferReadOps exercises NewBufferString, Cap, Available, Next, ReadString,
// and ReadBytes on two fresh buffers in both orders.
//
// @Requires |s| <= 100 And |t| <= 100
// @Ensures |line| <= |s|
func BufferReadOps(s, t string, swap bool) (line []byte) {
	var b1, b2 *bytes.Buffer
	if swap {
		b2 = bytes.NewBufferString(t)
		b1 = bytes.NewBufferString(s)
	} else {
		b1 = bytes.NewBufferString(s)
		b2 = bytes.NewBufferString(t)
	}
	_ = b1.Cap()
	_ = b1.Available()
	_ = b2.Next(1)
	_, _ = b2.ReadString('\n')
	line, _ = b1.ReadBytes('\n')
	if len(line) > 0 {
		line[0] = 'z'
	}
	return line
}

// BufferUnreadOps exercises ReadRune, UnreadRune, ReadByte, and UnreadByte.
// ReadRune decreases |b| by at least 1 and UnreadRune increases it by at most 4.
//
// @Requires |s| <= 100
// @Ensures n <= |s| + 3
func BufferUnreadOps(s string) (n int) {
	b := bytes.NewBufferString(s)
	_, _, err := b.ReadRune()
	if err == nil {
		_ = b.UnreadRune()
	}
	_, err = b.ReadByte()
	if err == nil {
		_ = b.UnreadByte()
	}
	return b.Len()
}

// BufferNextNeg passes a possibly negative count to Buffer.Next.
//
// @Requires b != nil
// @Modifies b
// @Ensures True
func BufferNextNeg(b *bytes.Buffer, n int) (out []byte) {
	return b.Next(n) // want `precondition of Next may not hold: 0 <= n`
}

// BufferReadBytesUnbounded forgets the length bound of Buffer.ReadBytes.
//
// @Requires b != nil
// @Modifies b
// @Ensures True
func BufferReadBytesUnbounded(b *bytes.Buffer) (line []byte) {
	line, _ = b.ReadBytes('\n') // want `precondition of ReadBytes may not hold`
	return line
}

// StringReaderOps exercises strings.NewReader and (*strings.Reader).* on two
// fresh readers in both orders.
//
// @Requires |buf| >= 1
// @Modifies buf
// @Ensures 0 <= n And n <= |buf|
func StringReaderOps(s, t string, buf []byte, swap bool) (n int) {
	var r1, r2 *strings.Reader
	if swap {
		r2 = strings.NewReader(t)
		r1 = strings.NewReader(s)
	} else {
		r1 = strings.NewReader(s)
		r2 = strings.NewReader(t)
	}
	_ = r1.Len()
	_ = r1.Size()
	_, _, _ = r1.ReadRune()
	_ = r1.UnreadRune()
	_, _ = r2.ReadByte()
	_ = r2.UnreadByte()
	n, err := r1.Read(buf)
	if err != nil {
		_ = fmt.Errorf("read string: %w", err)
	}
	return n
}

// BytesReaderOps exercises (*bytes.Reader).*.
//
// @Requires br != nil And |buf| >= 1
// @Modifies br, buf
// @Ensures 0 <= n And n <= |buf|
func BytesReaderOps(br *bytes.Reader, buf []byte) (n int) {
	_ = br.Len()
	_ = br.Size()
	_, _, _ = br.ReadRune()
	_ = br.UnreadRune()
	_, _ = br.ReadByte()
	_ = br.UnreadByte()
	n, err := br.Read(buf)
	if err != nil {
		_ = fmt.Errorf("read bytes: %w", err)
	}
	return n
}

// ReaderNilRead calls ReadByte on a possibly nil *bytes.Reader.
//
// @Modifies r
// @Ensures True
func ReaderNilRead(r *bytes.Reader) (c byte) {
	c, _ = r.ReadByte() // want `precondition of ReadByte may not hold: r != nil`
	return c
}

// BytesSearchTrimOps exercises Compare, ContainsRune, IndexRune, ContainsAny,
// IndexAny, Trim, TrimLeft, TrimRight, CutPrefix, and CutSuffix.
//
// @Ensures |out| <= |a|
func BytesSearchTrimOps(a, b []byte) (out []byte) {
	_ = bytes.Compare(a, b)
	_ = bytes.ContainsRune(a, ':')
	_ = bytes.IndexRune(a, ':')
	_ = bytes.ContainsAny(a, ":/")
	_ = bytes.IndexAny(a, ":/")
	out = bytes.Trim(a, " ")
	out = bytes.TrimLeft(out, " ")
	out = bytes.TrimRight(out, " ")
	out, _ = bytes.CutPrefix(out, b)
	out, _ = bytes.CutSuffix(out, b)
	return out
}

// BytesCopySplitOps exercises Fields, Split, SplitAfter, SplitN, SplitAfterN,
// ToLower, ToUpper, ToTitle, and Clone.
//
// @Requires |a| <= 100 And |b| <= 100
// @Ensures |cloned| = |a|
func BytesCopySplitOps(a, b []byte, swap bool) (cloned []byte) {
	_ = bytes.Fields(a)
	_ = bytes.Split(a, b)
	_ = bytes.SplitAfter(a, b)
	_ = bytes.SplitN(a, b, 2)
	_ = bytes.SplitAfterN(a, b, 2)
	var low, up, title []byte
	if swap {
		up = bytes.ToUpper(b)
		low = bytes.ToLower(a)
		title = bytes.ToTitle(a)
		cloned = bytes.Clone(a)
	} else {
		cloned = bytes.Clone(a)
		low = bytes.ToLower(a)
		up = bytes.ToUpper(b)
		title = bytes.ToTitle(a)
	}
	if len(low) > 0 {
		low[0] = 'a'
	}
	if len(up) > 0 {
		up[0] = 'A'
	}
	if len(title) > 0 {
		title[0] = 'T'
	}
	if len(cloned) > 0 {
		cloned[0] = 'c'
	}
	return cloned
}

// BytesTrimQuietWrite writes to the slice returned by Trim without listing b in Modifies.
//
// @Ensures True
func BytesTrimQuietWrite(b []byte) (out []byte) {
	out = bytes.Trim(b, " ")
	if len(out) > 0 {
		out[0] = 'x' // want `out\[0\] is assigned, which BytesTrimQuietWrite may not modify`
	}
	return out
}

// BytesSplitNUnbounded passes an arbitrary positive n without bounding s.
//
// @Requires n > 0
// @Ensures True
func BytesSplitNUnbounded(s, sep []byte, n int) (parts [][]byte) {
	return bytes.SplitN(s, sep, n) // want `precondition of SplitN may not hold`
}
