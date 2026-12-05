package stdentries

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
)

// Runes counts the runes of s by decoding them one at a time.
//
// @Ensures 0 <= n And n <= |s|
func Runes(s string) (n int) {
	i := 0
	// @Invariant 0 <= i And i <= |s| And 0 <= n And n <= i
	// @Variant |s| - i
	for i < len(s) {
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
		n++
	}
	return n
}

// FirstASCII returns the first byte of s when it is ASCII.
//
// @Requires |s| > 0 And s[0] < 128
// @Ensures r = s[0]
func FirstASCII(s string) (r rune) {
	r, _ = utf8.DecodeRuneInString(s)
	return r
}

// Stuck forgets that DecodeRune of an empty slice reads nothing.
//
// @Ensures True
func Stuck(p []byte) (n int) {
	i := 0
	// @Invariant 0 <= i And i <= |p|
	// @Variant |p| - i
	for i <= len(p) { // want `loop variant may not decrease`
		_, size := utf8.DecodeRune(p[i:])
		i += size
		n = i
	}
	return n
}

// Encode appends the encoding of a rune to new memory.
//
// @Requires 0 <= r And r < 128
// @Ensures |result| = 1 And result[0] = r
func Encode(r rune) (result []byte) {
	return utf8.AppendRune(nil, r)
}

// Width is the number of bytes of a valid rune.
//
// @Requires 0 <= r And r < 55296
// @Ensures 1 <= n And n <= 3
func Width(r rune) (n int) {
	return utf8.RuneLen(r)
}

// Blank reports whether a byte of ASCII is white space.
//
// @Requires c < 128
// @Ensures result <-> (c = ' ' Or c = '\t' Or c = '\n' Or c = '\v' Or c = '\f' Or c = '\r')
func Blank(c byte) (result bool) {
	return unicode.IsSpace(rune(c))
}

// DigitValue returns the value of an ASCII digit.
//
// @Requires c < 128
// @Ensures 0 <= v And v <= 9
func DigitValue(c byte) (v int) {
	if !unicode.IsDigit(rune(c)) {
		return 0
	}
	return int(c - '0')
}

// Shout says nothing of a letter beyond ASCII.
//
// @Ensures result -> r < 128
func Shout(r rune) (result bool) {
	return unicode.IsUpper(r) // want `postcondition may not hold: result -> r < 128`
}

// Port parses a port number, which fits 16 bits.
//
// @Ensures err = nil -> 0 <= p And p <= 65535
func Port(s string) (p int, err error) {
	n, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

// Small parses a number into an int32 without a check.
//
// @Ensures True
func Small(s string) (r int32, err error) {
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, err
	}
	return int32(n), nil
}

// Wide parses a number of 64 bits into an int32.
//
// @Ensures True
func Wide(s string) (r int32, err error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, err
	}
	return int32(n), nil // want `conversion may not fit int32`
}

// Flag parses a boolean.
//
// @Ensures s = "1" -> err = nil And on
func Flag(s string) (on bool, err error) {
	return strconv.ParseBool(s)
}

// Label builds a label from a number, short enough to join with more.
//
// @Ensures |result| <= 26
func Label(n int64) (result string) {
	return "item-" + strconv.FormatInt(n, 10)
}

// Hex writes a number in a base of its caller's choice.
//
// @Ensures True
func Hex(n int64, base int) (result string) {
	return strconv.FormatInt(n, base) // want `precondition of FormatInt may not hold: 2 <= base` `precondition of FormatInt may not hold: base <= 36`
}

// Quoted quotes a short name.
//
// @Requires |name| <= 100
// @Ensures 2 <= |result| And |result| <= 1002
func Quoted(name string) (result string) {
	return strconv.Quote(name)
}

// Literal unquotes a literal, whose error can be wrapped.
//
// @Requires |s| <= 1000
// @Ensures err = nil -> |s| >= 2
func Literal(s string) (value string, err error) {
	return strconv.Unquote(s)
}

// SortNames sorts names, which stay as short as they were.
//
// @Requires Forall i in [0, |names|) : |names[i]| <= 64
// @Modifies names
// @Ensures Forall i in [0, |names|) : |names'[i]| <= 64
func SortNames(names []string) {
	sort.Strings(names)
}

// Root takes a square root, of which nothing is known.
//
// @Ensures True
func Root(n int) (r float64) {
	return math.Sqrt(float64(n))
}

// MonthName names the month of a time.
//
// @Requires |names| = 12
// @Ensures True
func MonthName(t time.Time, names []string) (name string) {
	return names[t.Month()-1]
}

// MonthNameOff indexes past the last month.
//
// @Requires |names| = 12
// @Ensures True
func MonthNameOff(t time.Time, names []string) (name string) {
	return names[t.Month()] // want `index may be out of range`
}

// Elapsed is the time since a start, in milliseconds.
//
// @Ensures True
func Elapsed(start time.Time) (ms int64) {
	return time.Since(start).Milliseconds()
}

// EncodeTwo writes two runes into two buffers in either order.
//
// @Requires |a| >= 4 And |b| >= 4
// @Modifies a, b
// @Ensures 1 <= na And na <= 4 And 1 <= nb And nb <= 4
func EncodeTwo(a, b []byte, r1, r2 rune, swap bool) (na, nb int) {
	if swap {
		nb = utf8.EncodeRune(b, r2)
		na = utf8.EncodeRune(a, r1)
	} else {
		na = utf8.EncodeRune(a, r1)
		nb = utf8.EncodeRune(b, r2)
	}
	return na, nb
}

// EncodeASCII writes an ASCII rune into a 1-byte buffer.
//
// @Requires |p| = 1 And 0 <= r And r < 128
// @Modifies p
// @Ensures n = 1 And p'[0] = r
func EncodeASCII(p []byte, r rune) (n int) {
	return utf8.EncodeRune(p, r)
}

// EncodeTooSmall passes a 2-byte buffer for an arbitrary rune.
//
// @Requires |p| = 2
// @Modifies p
// @Ensures True
func EncodeTooSmall(p []byte, r rune) (n int) {
	return utf8.EncodeRune(p, r) // want `precondition of EncodeRune may not hold`
}

// LastASCII decodes the last rune of a string and validates bytes/runes.
//
// @Requires |s| > 0 And s[|s| - 1] < 128
// @Ensures r = s[|s| - 1] And valid And 0 <= n And n <= |p|
func LastASCII(s string, p []byte) (r rune, valid bool, n int) {
	r, _ = utf8.DecodeLastRuneInString(s)
	_, _ = utf8.DecodeLastRune(p)
	_ = utf8.Valid(p)
	valid = utf8.ValidRune(r)
	return r, valid, utf8.RuneCount(p)
}

// CaseFoldASCII maps ASCII case and checks unicode predicates.
//
// @Requires 'A' <= r And r <= 'Z'
// @Ensures low = r + 32 And up = r
func CaseFoldASCII(r rune) (low, up rune) {
	_ = unicode.IsNumber(r)
	_ = unicode.IsPrint(r)
	low = unicode.ToLower(r)
	up = unicode.ToUpper(low)
	return low, up
}

// InTable checks unicode.Is and unicode.In on caller-supplied valid tables.
//
// @Requires t1 != nil And t2 != nil
// @Requires Forall i in [0, |t1.R16|) : t1.R16[i].Stride > 0
// @Requires Forall i in [0, |t1.R32|) : t1.R32[i].Stride > 0
// @Requires Forall i in [0, |t2.R16|) : t2.R16[i].Stride > 0
// @Requires Forall i in [0, |t2.R32|) : t2.R32[i].Stride > 0
// @Ensures True
func InTable(t1, t2 *unicode.RangeTable, r rune, swap bool) (ok bool) {
	if swap {
		ok = unicode.Is(t2, r) || unicode.In(r, t2, t1)
	} else {
		ok = unicode.Is(t1, r) || unicode.In(r, t1, t2)
	}
	return ok
}

// InTableNil passes a possibly nil table to unicode.Is.
//
// @Ensures True
func InTableNil(t *unicode.RangeTable, r rune) (ok bool) {
	return unicode.Is(t, r) // want `precondition of Is may not hold: rangeTab != nil` `precondition of Is may not hold: Forall i in \[0, \|rangeTab\.R16\|\) : rangeTab\.R16\[i\]\.Stride > 0` `precondition of Is may not hold: Forall i in \[0, \|rangeTab\.R32\|\) : rangeTab\.R32\[i\]\.Stride > 0`
}

// FormatNumbers exercises FormatFloat, AppendFloat, FormatUint, AppendUint, FormatBool, CanBackquote, UnquoteChar, AppendQuote, ParseFloat.
//
// @Requires |dst| <= 100 And |s| <= 100
// @Modifies dst
// @Ensures |out| >= |dst| + 1
func FormatNumbers(dst []byte, s string, f float64, u uint64, b bool) (out []byte) {
	_, _ = strconv.ParseFloat(s, 64)
	_ = strconv.FormatFloat(f, 'f', 2, 64)
	_ = strconv.FormatUint(u, 10)
	_ = strconv.FormatBool(b)
	_ = strconv.CanBackquote(s)
	_, _, tail, err := strconv.UnquoteChar(s, '"')
	if err == nil {
		// @Assert |tail| < |s|
		_ = tail
	}
	out = strconv.AppendFloat(dst, f, 'g', -1, 64)
	out = strconv.AppendUint(out, u, 16)
	out = strconv.AppendQuote(out, s)
	return out
}

// FormatFloatBadBits passes an invalid bitSize to FormatFloat.
//
// @Ensures True
func FormatFloatBadBits(f float64, bits int) (s string) {
	return strconv.FormatFloat(f, 'f', 2, bits) // want `precondition of FormatFloat may not hold: bitSize = 32 Or bitSize = 64`
}

// AppendFloatBadPrec passes an unbounded precision to AppendFloat.
//
// @Requires |dst| <= 100
// @Modifies dst
// @Ensures True
func AppendFloatBadPrec(dst []byte, f float64, prec int) (out []byte) {
	return strconv.AppendFloat(dst, f, 'f', prec, 64) // want `precondition of AppendFloat may not hold`
}

// TrigAndRand exercises math and math/rand entries.
//
// @Requires n > 0 And m > 0
// @Ensures 0 <= a And a < n And 0 <= b And b < m
func TrigAndRand(x, y float64, n int64, m int32) (a int64, b int32) {
	_ = math.Cos(x)
	_ = math.Sin(x)
	_ = math.Atan2(y, x)
	_ = math.Cbrt(x)
	_, _ = math.Modf(x)
	_ = math.Log10(x)
	_ = math.Copysign(x, y)
	_ = math.Signbit(x)
	_ = math.Float64frombits(math.Float64bits(x))
	_ = math.Float32frombits(math.Float32bits(float32(x)))
	_ = rand.Float64()
	_ = rand.Float32()
	_ = rand.Uint32()
	_ = rand.Uint64()
	_ = rand.Int63()
	_ = rand.Int31()
	a = rand.Int63n(n)
	b = rand.Int31n(m)
	return a, b
}

// RandNonPositive calls Int63n without n > 0.
//
// @Ensures True
func RandNonPositive(n int64) (a int64) {
	return rand.Int63n(n) // want `precondition of Int63n may not hold: n > 0`
}

// BinaryPutGet calls encoding/binary.LittleEndian and BigEndian Put/Uint
// methods directly through the package-level globals in both orders.
//
// @Requires |a| >= 8 And |b| >= 8
// @Modifies a, b
// @Ensures |a'| = |a| And |b'| = |b|
func BinaryPutGet(a, b []byte, v16 uint16, v32 uint32, v64 uint64, swap bool) (u16 uint16, u32 uint32, u64 uint64) {
	if swap {
		binary.BigEndian.PutUint16(b, v16)
		binary.LittleEndian.PutUint16(a, v16)
		binary.BigEndian.PutUint32(b, v32)
		binary.LittleEndian.PutUint32(a, v32)
		binary.BigEndian.PutUint64(b, v64)
		binary.LittleEndian.PutUint64(a, v64)
	} else {
		binary.LittleEndian.PutUint16(a, v16)
		binary.BigEndian.PutUint16(b, v16)
		binary.LittleEndian.PutUint32(a, v32)
		binary.BigEndian.PutUint32(b, v32)
		binary.LittleEndian.PutUint64(a, v64)
		binary.BigEndian.PutUint64(b, v64)
	}
	u16 = binary.LittleEndian.Uint16(a) ^ binary.BigEndian.Uint16(b)
	u32 = binary.LittleEndian.Uint32(a) ^ binary.BigEndian.Uint32(b)
	u64 = binary.LittleEndian.Uint64(a) ^ binary.BigEndian.Uint64(b)
	return u16, u32, u64
}

// BinaryAppend calls encoding/binary AppendUint* on LittleEndian and BigEndian.
//
// @Requires |out| <= 100
// @Modifies out
// @Ensures |r| = |out| + 28
func BinaryAppend(out []byte, v16 uint16, v32 uint32, v64 uint64) (r []byte) {
	r = binary.LittleEndian.AppendUint16(out, v16)
	r = binary.LittleEndian.AppendUint32(r, v32)
	r = binary.LittleEndian.AppendUint64(r, v64)
	r = binary.BigEndian.AppendUint16(r, v16)
	r = binary.BigEndian.AppendUint32(r, v32)
	r = binary.BigEndian.AppendUint64(r, v64)
	return r
}

// BinaryTooShort passes a 3-byte slice to Uint32.
//
// @Requires |b| = 3
// @Ensures True
func BinaryTooShort(b []byte) (v uint32) {
	return binary.BigEndian.Uint32(b) // want `precondition of Uint32 may not hold: \|b\| >= 4`
}

// Base64EncodeOps exercises EncodedLen, DecodedLen, Encode, EncodeToString, and AppendEncode.
//
// @Requires enc != nil And |src| <= 100 And |dst| >= 4 * ((|src| + 2) / 3) And |out| <= 100
// @Modifies dst, out
// @Ensures |r| >= |out|
func Base64EncodeOps(enc *base64.Encoding, dst, src, out []byte) (s string, r []byte) {
	_ = enc.EncodedLen(len(src))
	_ = enc.DecodedLen(len(dst))
	enc.Encode(dst, src)
	s = enc.EncodeToString(src)
	r = enc.AppendEncode(out, src)
	return s, r
}

// Base64DecodeTwo decodes two strings in both orders and mutates each fresh slice.
//
// @Requires enc != nil
// @Ensures |s| = 0 And |t| = 0 -> err = nil
// @Ensures err = nil -> |a| <= |s| And |b| <= |t|
func Base64DecodeTwo(enc *base64.Encoding, s, t string, swap bool) (a, b []byte, err error) {
	if swap {
		b, err = enc.DecodeString(t)
		if err != nil {
			return nil, nil, fmt.Errorf("decode b: %w", err)
		}
		a, err = enc.DecodeString(s)
		if err != nil {
			return nil, nil, fmt.Errorf("decode a: %w", err)
		}
	} else {
		a, err = enc.DecodeString(s)
		if err != nil {
			return nil, nil, fmt.Errorf("decode a: %w", err)
		}
		b, err = enc.DecodeString(t)
		if err != nil {
			return nil, nil, fmt.Errorf("decode b: %w", err)
		}
	}
	if len(a) > 0 {
		a[0] = 1
	}
	if len(b) > 0 {
		b[0] = 2
	}
	return a, b, nil
}

// Base64DecodeBuf exercises (*Encoding).Decode into a caller-supplied buffer.
//
// @Requires enc != nil And |dst| >= |src|
// @Modifies dst
// @Ensures |src| = 0 -> n = 0 And err = nil
func Base64DecodeBuf(enc *base64.Encoding, dst, src []byte) (n int, err error) {
	return enc.Decode(dst, src)
}

// Base64NilEnc forgets enc != nil.
//
// @Requires |src| <= 100
// @Ensures True
func Base64NilEnc(enc *base64.Encoding, src []byte) (s string) {
	return enc.EncodeToString(src) // want `precondition of EncodeToString may not hold: enc != nil`
}

// Base64EncodeShort passes a dst that is too short for Encode.
//
// @Requires enc != nil And |src| = 3 And |dst| = 3
// @Modifies dst
// @Ensures True
func Base64EncodeShort(enc *base64.Encoding, dst, src []byte) {
	enc.Encode(dst, src) // want `precondition of Encode may not hold`
}

// JSONNumberUse exercises (json.Number).String, Int64, and Float64.
//
// @Ensures |text| = |n|
func JSONNumberUse(n json.Number) (text string, iv int64, fv float64, err error) {
	text = n.String()
	iv, err = n.Int64()
	if err != nil {
		return text, 0, 0, fmt.Errorf("int64: %w", err)
	}
	fv, err = n.Float64()
	if err != nil {
		return text, iv, 0, fmt.Errorf("float64: %w", err)
	}
	return text, iv, fv, nil
}

// JSONNumberBadLen claims String changes the length of Number.
//
// @Ensures |text| > |n|
func JSONNumberBadLen(n json.Number) (text string) {
	return n.String() // want `postcondition may not hold: \|text\| > \|n\|`
}

// JoinTwo joins two errors, preserving nil when both are nil.
//
// @Ensures e1 = nil And e2 = nil <-> err = nil
func JoinTwo(e1, e2 error) (err error) {
	return errors.Join(e1, e2)
}

// JoinBadNil claims Join returns nil even when e1 may be non-nil.
//
// @Ensures err = nil
func JoinBadNil(e1, e2 error) (err error) {
	return errors.Join(e1, e2) // want `postcondition may not hold: err = nil`
}

// TimeParseAndMethods exercises time.Parse, ParseInLocation, ParseDuration,
// Sleep, Duration methods, and Time methods.
//
// @Requires loc != nil And |layout| <= 100 And |value| <= 100 And |durStr| <= 100
// @Ensures 2 <= |formatted| And |formatted| <= 25
func TimeParseAndMethods(layout, value, durStr string, loc *time.Location, d time.Duration) (formatted string) {
	tm, err := time.Parse(layout, value)
	if err != nil {
		_ = fmt.Errorf("parse: %w", err)
	}
	tm2, err := time.ParseInLocation(layout, value, loc)
	if err != nil {
		_ = fmt.Errorf("parse loc: %w", err)
	}
	parsed, err := time.ParseDuration(durStr)
	if err != nil {
		_ = fmt.Errorf("parse dur: %w", err)
	}
	time.Sleep(0)
	_ = d.Microseconds()
	_ = d.Hours()
	_ = d.Minutes()
	abs := d.Abs()
	// @Assert abs >= 0
	_ = abs
	_ = d.Round(time.Second)
	_ = d.Truncate(time.Second)
	formatted = parsed.String()
	_ = tm.UTC()
	_ = tm.Local()
	gotLoc := tm.Location()
	// @Assert gotLoc != nil
	_ = gotLoc
	_, _ = tm.Zone()
	_ = tm.UnixNano()
	_ = tm.UnixMicro()
	_ = tm.Truncate(time.Second)
	_ = tm.Round(time.Second)
	_ = tm2.In(loc)
	return formatted
}

// TimeInNilLoc passes a possibly nil location to Time.In.
//
// @Ensures True
func TimeInNilLoc(tm time.Time, loc *time.Location) (out time.Time) {
	return tm.In(loc) // want `precondition of In may not hold: loc != nil`
}

// TimeParseInNilLoc passes a possibly nil location to ParseInLocation.
//
// @Requires |layout| <= 100 And |value| <= 100
// @Ensures True
func TimeParseInNilLoc(layout, value string, loc *time.Location) (tm time.Time) {
	tm, _ = time.ParseInLocation(layout, value, loc) // want `precondition of ParseInLocation may not hold: loc != nil`
	return tm
}

// TimerTwoOrder creates two timers in both orders, resets and stops them.
//
// @Ensures True
func TimerTwoOrder(d1, d2 time.Duration, swap bool) (stopped bool) {
	var t1, t2 *time.Timer
	if swap {
		t2 = time.NewTimer(d2)
		t1 = time.NewTimer(d1)
	} else {
		t1 = time.NewTimer(d1)
		t2 = time.NewTimer(d2)
	}
	_ = t1.Reset(d2)
	_ = t2.Reset(d1)
	stopped = t1.Stop() || t2.Stop()
	return stopped
}

// TimerUninitialized calls Stop on a zero-value Timer without ready(t).
//
// @Ensures True
func TimerUninitialized() (stopped bool) {
	var t time.Timer
	return t.Stop() // want `precondition of Stop may not hold: ready\(t\)`
}

// BigIntOps creates two *big.Int values in both orders and calls all read-only methods.
//
// @Ensures sign = -1 Or sign = 0 Or sign = 1
func BigIntOps(x, y int64, swap bool) (sign int) {
	var a, b *big.Int
	if swap {
		b = big.NewInt(y)
		a = big.NewInt(x)
	} else {
		a = big.NewInt(x)
		b = big.NewInt(y)
	}
	_ = a.Int64()
	_ = a.Uint64()
	_ = a.IsInt64()
	_ = a.IsUint64()
	sign = a.Sign()
	_ = a.BitLen()
	cmp := a.Cmp(b)
	// @Assert cmp = -1 Or cmp = 0 Or cmp = 1
	_ = cmp
	cmpAbs := b.CmpAbs(a)
	// @Assert cmpAbs = -1 Or cmpAbs = 0 Or cmpAbs = 1
	_ = cmpAbs
	return sign
}

// BigIntNilSign calls Sign on a possibly nil *big.Int.
//
// @Ensures True
func BigIntNilSign(x *big.Int) (sign int) {
	return x.Sign() // want `precondition of Sign may not hold: x != nil`
}

// CondTwoOrder creates two sync.Cond values in both orders and calls Broadcast and Signal.
//
// @Ensures True
func CondTwoOrder(swap bool) {
	var m1, m2 sync.Mutex
	var c1, c2 *sync.Cond
	if swap {
		c2 = sync.NewCond(&m2)
		c1 = sync.NewCond(&m1)
	} else {
		c1 = sync.NewCond(&m1)
		c2 = sync.NewCond(&m2)
	}
	c1.Signal()
	c2.Broadcast()
}

// CondCopyRefused attempts to copy a sync.Cond by value, which the state copy rule forbids.
//
// @Ensures True
func CondCopyRefused() {
	var m sync.Mutex
	c := sync.NewCond(&m)
	c.Broadcast()
	copied := *c // want `cannot verify CondCopyRefused:.*sync\.Cond`
	copied.Signal()
}

// AtomicTypedOps exercises all methods of sync/atomic.Bool, Int32, Int64, Uint32, and Uint64.
//
// @Ensures True
func AtomicTypedOps() (ok bool) {
	var b atomic.Bool
	b.Store(true)
	_ = b.Swap(false)
	ok = b.CompareAndSwap(false, true) && b.Load()

	var i32 atomic.Int32
	i32.Store(1)
	_ = i32.Add(2)
	_ = i32.Swap(3)
	_ = i32.CompareAndSwap(3, 4)
	_ = i32.Load()

	var i64 atomic.Int64
	i64.Store(1)
	_ = i64.Add(2)
	_ = i64.Swap(3)
	_ = i64.CompareAndSwap(3, 4)
	_ = i64.Load()

	var u32 atomic.Uint32
	u32.Store(1)
	_ = u32.Add(2)
	_ = u32.Swap(3)
	_ = u32.CompareAndSwap(3, 4)
	_ = u32.Load()

	var u64 atomic.Uint64
	u64.Store(1)
	_ = u64.Add(2)
	_ = u64.Swap(3)
	_ = u64.CompareAndSwap(3, 4)
	_ = u64.Load()
	return ok
}

// AtomicNilLoad calls Load on a possibly nil *atomic.Int64.
//
// @Ensures True
func AtomicNilLoad(x *atomic.Int64) (v int64) {
	return x.Load() // want `precondition of Load may not hold: x != nil`
}
