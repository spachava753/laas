package vego

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"log"
	"maps"
	"math"
	"math/big"
	"math/rand"
	"mime"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/spachava753/laas/vego/internal/logic"
	"golang.org/x/tools/go/analysis"
)

// sample is one call of a function with a shipped contract: the arguments
// before the call, the same arguments after it, and the results.
type sample struct {
	before  []any
	after   []any
	results []any
	// calls holds, for each function parameter with a contract under calls,
	// the arguments of every call the function made of it, and answers, for
	// one that the contract applies, what it returns for each argument.
	calls   map[string][][]any
	answers map[string]func(int64) int64
	// during holds, for each function parameter with a contract under
	// calls, the arguments of the call of the function as they were at
	// every call of it in calls, in the order of its parameters, taken by
	// snapshot: what a requires under calls reads of them in the state of
	// that call, where old reads them as before holds them.
	during map[string][][]any
	// unwritten holds, where a function the call was handed writes the
	// arguments, what they would be had only that function written them,
	// to the capacity of each slice.
	unwritten []any
	// ghost answers what the harness knows of a state of a parameter or a
	// result, before the call or after it, as the states of a file it
	// opened or closed itself (S0b of F34); known is false where it knows
	// nothing, and an entry that reads such a state fails.
	ghost func(name, state string, primed bool) (holds, known bool)
	// panicked holds the recovered panic value when a call panicked; if the
	// sample's inputs met requires, checkContract fails.
	panicked any
}

// table returns a function that answers what a random table says, the
// same for the same argument, and the table as an answer to an
// application. Half the time the table is false and then true, or
// positive, then zero, then negative.
func table[R int | bool](rng *rand.Rand, calls map[string][][]any, name string) (func(int) R, func(int64) int64) {
	values := make([]int64, 12)
	monotone := rng.Intn(2) == 0
	for i := range values {
		values[i] = int64(rng.Intn(3) - 1)
	}
	if monotone {
		slices.Sort(values)
		slices.Reverse(values)
	}
	answer := func(i int64) int64 {
		if i < 0 || i >= int64(len(values)) {
			return 0
		}
		var zero R
		if _, isBool := any(zero).(bool); isBool && monotone {
			// False, then true: true where the sorted value is not positive.
			if values[i] <= 0 {
				return 1
			}
			return 0
		}
		if _, isBool := any(zero).(bool); isBool {
			return values[i] & 1
		}
		return values[i]
	}
	return func(i int) R {
		calls[name] = append(calls[name], []any{i})
		var result R
		switch r := any(&result).(type) {
		case *bool:
			*r = answer(int64(i)) != 0
		case *int:
			*r = int(answer(int64(i)))
		}
		return result
	}, answer
}

// fixedRunes returns a predicate on code points that answers what a random
// table says, the same for the same code point, as FieldsFunc assumes.
func fixedRunes(rng *rand.Rand, calls map[string][][]any) func(rune) bool {
	seed := rng.Int63()
	return func(r rune) bool {
		calls["f"] = append(calls["f"], []any{r})
		return rand.New(rand.NewSource(seed+int64(r))).Intn(2) == 0
	}
}

// recorder returns a function that answers at random and records the
// arguments of each call in calls under name.
func recorder[A, R any](rng *rand.Rand, calls map[string][][]any, name string, answer func(rng *rand.Rand, a A) R) func(A) R {
	return func(a A) R {
		calls[name] = append(calls[name], []any{a})
		return answer(rng, a)
	}
}

// randomBool answers true or false at random, whatever it is asked.
func randomBool[A any](rng *rand.Rand, _ A) bool { return rng.Intn(2) == 0 }

// runeHarness calls a function of package strings that is handed a
// predicate on code points, with one that answers at random.
func runeHarness[R any](call func(s string, f func(rune) bool) R) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		s, calls := randomText(rng), map[string][][]any{}
		f := recorder(rng, calls, "f", randomBool[rune])
		return sample{before: []any{s, f}, results: []any{call(s, f)}, calls: calls}
	}
}

// bytesHarness calls a function of package bytes that is handed a
// predicate on code points, with one that answers at random and, at times,
// writes the slice the function is reading.
func bytesHarness[R any](call func(s []byte, f func(rune) bool) R) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		s, calls := []byte(randomText(rng)), map[string][][]any{}
		before := snapshot(s)
		// What s would hold had only f written it, to its capacity.
		unwritten := make([]byte, len(s), cap(s))
		copy(unwritten[:cap(s)], s[:cap(s)])
		f := recorder(rng, calls, "f", func(rng *rand.Rand, r rune) bool {
			if len(s) > 0 && rng.Intn(4) == 0 {
				at, b := rng.Intn(len(s)), "a\xff "[rng.Intn(3)]
				s[at], unwritten[at] = b, b
			}
			return rng.Intn(2) == 0
		})
		result := call(s, f)
		return sample{before: []any{before[0], f}, after: []any{s, f}, unwritten: []any{unwritten, f}, results: []any{result}, calls: calls}
	}
}

// randomRune answers with what mapping may return: the code point it is
// given, one of another length, an invalid one, or a negative number.
func randomRune(rng *rand.Rand, r rune) rune {
	return []rune{r, 'é', '世', -1, 0x110000, 0xD800}[rng.Intn(6)]
}

// harnesses call each function that vego ships a contract for on random
// arguments. A shipped contract without a harness fails the test, so a new
// contract cannot be added without being exercised against the real function.
var harnesses = map[string]func(rng *rand.Rand) sample{
	"sort.Ints": func(rng *rand.Rand) sample {
		x := randomInts(rng)
		before := slices.Clone(x)
		sort.Ints(x)
		return sample{before: []any{before}, after: []any{x}}
	},
	"sort.IntsAreSorted": func(rng *rand.Rand) sample {
		x := randomInts(rng)
		if rng.Intn(2) == 0 {
			sort.Ints(x)
		}
		before := snapshot(x)
		return sample{before: before, after: []any{x}, results: []any{sort.IntsAreSorted(x)}}
	},
	"sort.SearchInts": func(rng *rand.Rand) sample {
		a, x := randomInts(rng), rng.Intn(9)-4
		sort.Ints(a)
		before := snapshot(a, x)
		return sample{before: before, after: []any{a, x}, results: []any{sort.SearchInts(a, x)}}
	},
	"math/rand.Intn": func(rng *rand.Rand) sample {
		n := rng.Intn(50) + 1
		return sample{before: []any{n}, results: []any{rand.Intn(n)}}
	},
	"math/rand.Int": func(*rand.Rand) sample {
		return sample{results: []any{rand.Int()}}
	},
	"math/rand.Float64": func(*rand.Rand) sample {
		return sample{results: []any{rand.Float64()}}
	},
	"math/rand.Float32": func(*rand.Rand) sample {
		return sample{results: []any{rand.Float32()}}
	},
	"math/rand.Uint32": func(*rand.Rand) sample {
		return sample{results: []any{rand.Uint32()}}
	},
	"math/rand.Uint64": func(*rand.Rand) sample {
		return sample{results: []any{rand.Uint64()}}
	},
	"math/rand.Int63": func(*rand.Rand) sample {
		return sample{results: []any{rand.Int63()}}
	},
	"math/rand.Int63n": func(rng *rand.Rand) sample {
		n := []int64{-1, 0, 1, 2, 100, math.MaxInt64}[rng.Intn(6)]
		if n <= 0 {
			return sample{before: []any{n}}
		}
		return sample{before: []any{n}, results: []any{rand.Int63n(n)}}
	},
	"math/rand.Int31": func(*rand.Rand) sample {
		return sample{results: []any{rand.Int31()}}
	},
	"math/rand.Int31n": func(rng *rand.Rand) sample {
		n := []int32{-1, 0, 1, 2, 100, math.MaxInt32}[rng.Intn(6)]
		if n <= 0 {
			return sample{before: []any{n}}
		}
		return sample{before: []any{n}, results: []any{rand.Int31n(n)}}
	},
	"strings.Contains": func(rng *rand.Rand) sample {
		s, substr := randomText(rng), randomText(rng)
		return sample{before: []any{s, substr}, results: []any{strings.Contains(s, substr)}}
	},
	"strings.HasPrefix": func(rng *rand.Rand) sample {
		s := randomText(rng)
		prefix := []string{randomText(rng), s[:rng.Intn(len(s)+1)]}[rng.Intn(2)]
		return sample{before: []any{s, prefix}, results: []any{strings.HasPrefix(s, prefix)}}
	},
	"strings.HasSuffix": func(rng *rand.Rand) sample {
		s := randomText(rng)
		suffix := []string{randomText(rng), s[rng.Intn(len(s)+1):]}[rng.Intn(2)]
		return sample{before: []any{s, suffix}, results: []any{strings.HasSuffix(s, suffix)}}
	},
	"strings.Index": func(rng *rand.Rand) sample {
		s, substr := randomText(rng), randomText(rng)
		if rng.Intn(2) == 0 && len(s) > 0 {
			start := rng.Intn(len(s))
			substr = s[start : start+rng.Intn(len(s)-start+1)]
		}
		return sample{before: []any{s, substr}, results: []any{strings.Index(s, substr)}}
	},
	"strings.TrimSpace": func(rng *rand.Rand) sample {
		s := randomText(rng)
		return sample{before: []any{s}, results: []any{strings.TrimSpace(s)}}
	},
	"strings.Repeat": func(rng *rand.Rand) sample {
		s, count := randomText(rng), rng.Intn(4)
		return sample{before: []any{s, count}, results: []any{strings.Repeat(s, count)}}
	},
	"strings.ToUpper": func(rng *rand.Rand) sample {
		s := randomText(rng)
		return sample{before: []any{s}, results: []any{strings.ToUpper(s)}}
	},
	"strings.ToLower": func(rng *rand.Rand) sample {
		s := randomText(rng)
		return sample{before: []any{s}, results: []any{strings.ToLower(s)}}
	},
	"crypto/sha256.Sum256": func(rng *rand.Rand) sample {
		data := []byte(randomText(rng))
		before := snapshot(data)
		return sample{before: before, after: []any{data}, results: []any{sha256.Sum256(data)}}
	},
	"crypto/md5.Sum": func(rng *rand.Rand) sample {
		data := []byte(randomText(rng))
		before := snapshot(data)
		return sample{before: before, after: []any{data}, results: []any{md5.Sum(data)}}
	},
	"encoding/hex.EncodeToString": func(rng *rand.Rand) sample {
		src := []byte(randomText(rng))
		before := snapshot(src)
		return sample{before: before, after: []any{src}, results: []any{hex.EncodeToString(src)}}
	},
	"(encoding/binary.littleEndian).Uint16":       binaryReadHarness(binary.LittleEndian, 2, func(b []byte) any { return binary.LittleEndian.Uint16(b) }),
	"(encoding/binary.littleEndian).Uint32":       binaryReadHarness(binary.LittleEndian, 4, func(b []byte) any { return binary.LittleEndian.Uint32(b) }),
	"(encoding/binary.littleEndian).Uint64":       binaryReadHarness(binary.LittleEndian, 8, func(b []byte) any { return binary.LittleEndian.Uint64(b) }),
	"(encoding/binary.littleEndian).PutUint16":    binaryPutHarness(binary.LittleEndian, 2, func(rng *rand.Rand) any { return uint16(rng.Uint32()) }, func(b []byte, v any) { binary.LittleEndian.PutUint16(b, v.(uint16)) }),
	"(encoding/binary.littleEndian).PutUint32":    binaryPutHarness(binary.LittleEndian, 4, func(rng *rand.Rand) any { return rng.Uint32() }, func(b []byte, v any) { binary.LittleEndian.PutUint32(b, v.(uint32)) }),
	"(encoding/binary.littleEndian).PutUint64":    binaryPutHarness(binary.LittleEndian, 8, func(rng *rand.Rand) any { return rng.Uint64() }, func(b []byte, v any) { binary.LittleEndian.PutUint64(b, v.(uint64)) }),
	"(encoding/binary.littleEndian).AppendUint16": binaryAppendHarness(binary.LittleEndian, func(rng *rand.Rand) any { return uint16(rng.Uint32()) }, func(b []byte, v any) []byte { return binary.LittleEndian.AppendUint16(b, v.(uint16)) }),
	"(encoding/binary.littleEndian).AppendUint32": binaryAppendHarness(binary.LittleEndian, func(rng *rand.Rand) any { return rng.Uint32() }, func(b []byte, v any) []byte { return binary.LittleEndian.AppendUint32(b, v.(uint32)) }),
	"(encoding/binary.littleEndian).AppendUint64": binaryAppendHarness(binary.LittleEndian, func(rng *rand.Rand) any { return rng.Uint64() }, func(b []byte, v any) []byte { return binary.LittleEndian.AppendUint64(b, v.(uint64)) }),
	"(encoding/binary.bigEndian).Uint16":          binaryReadHarness(binary.BigEndian, 2, func(b []byte) any { return binary.BigEndian.Uint16(b) }),
	"(encoding/binary.bigEndian).Uint32":          binaryReadHarness(binary.BigEndian, 4, func(b []byte) any { return binary.BigEndian.Uint32(b) }),
	"(encoding/binary.bigEndian).Uint64":          binaryReadHarness(binary.BigEndian, 8, func(b []byte) any { return binary.BigEndian.Uint64(b) }),
	"(encoding/binary.bigEndian).PutUint16":       binaryPutHarness(binary.BigEndian, 2, func(rng *rand.Rand) any { return uint16(rng.Uint32()) }, func(b []byte, v any) { binary.BigEndian.PutUint16(b, v.(uint16)) }),
	"(encoding/binary.bigEndian).PutUint32":       binaryPutHarness(binary.BigEndian, 4, func(rng *rand.Rand) any { return rng.Uint32() }, func(b []byte, v any) { binary.BigEndian.PutUint32(b, v.(uint32)) }),
	"(encoding/binary.bigEndian).PutUint64":       binaryPutHarness(binary.BigEndian, 8, func(rng *rand.Rand) any { return rng.Uint64() }, func(b []byte, v any) { binary.BigEndian.PutUint64(b, v.(uint64)) }),
	"(encoding/binary.bigEndian).AppendUint16":    binaryAppendHarness(binary.BigEndian, func(rng *rand.Rand) any { return uint16(rng.Uint32()) }, func(b []byte, v any) []byte { return binary.BigEndian.AppendUint16(b, v.(uint16)) }),
	"(encoding/binary.bigEndian).AppendUint32":    binaryAppendHarness(binary.BigEndian, func(rng *rand.Rand) any { return rng.Uint32() }, func(b []byte, v any) []byte { return binary.BigEndian.AppendUint32(b, v.(uint32)) }),
	"(encoding/binary.bigEndian).AppendUint64":    binaryAppendHarness(binary.BigEndian, func(rng *rand.Rand) any { return rng.Uint64() }, func(b []byte, v any) []byte { return binary.BigEndian.AppendUint64(b, v.(uint64)) }),
	"(*encoding/base64.Encoding).EncodedLen": func(rng *rand.Rand) sample {
		enc := randomBase64Encoding(rng)
		n := []int{-2, -1, 0, 1, 2, 3, 4, 5, 10, 100}[rng.Intn(10)]
		before := snapshot(enc, n)
		if enc == nil || n < 0 {
			return sample{before: before, after: []any{enc, n}}
		}
		return sample{before: before, after: []any{enc, n}, results: []any{enc.EncodedLen(n)}}
	},
	"(*encoding/base64.Encoding).DecodedLen": func(rng *rand.Rand) sample {
		enc := randomBase64Encoding(rng)
		n := []int{-2, -1, 0, 1, 2, 3, 4, 5, 10, 100}[rng.Intn(10)]
		before := snapshot(enc, n)
		if enc == nil || n < 0 {
			return sample{before: before, after: []any{enc, n}}
		}
		return sample{before: before, after: []any{enc, n}, results: []any{enc.DecodedLen(n)}}
	},
	"(*encoding/base64.Encoding).Encode": func(rng *rand.Rand) sample {
		enc := randomBase64Encoding(rng)
		src := []byte(randomText(rng))
		need := 4 * ((len(src) + 2) / 3)
		dlen := need + rng.Intn(5) - 1
		if dlen < 0 {
			dlen = 0
		}
		dst := make([]byte, dlen)
		before := snapshot(enc, dst, src)
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			enc.Encode(dst, src)
		}()
		return sample{before: before, after: []any{enc, dst, src}, panicked: panicked}
	},
	"(*encoding/base64.Encoding).EncodeToString": func(rng *rand.Rand) sample {
		enc := randomBase64Encoding(rng)
		src := []byte(randomText(rng))
		before := snapshot(enc, src)
		if enc == nil {
			return sample{before: before, after: []any{enc, src}}
		}
		return sample{before: before, after: []any{enc, src}, results: []any{enc.EncodeToString(src)}}
	},
	"(*encoding/base64.Encoding).AppendEncode": func(rng *rand.Rand) sample {
		enc := randomBase64Encoding(rng)
		dst, src := roomyBytes(rng), []byte(randomText(rng))
		before := snapshot(enc, dst, src)
		if enc == nil {
			return sample{before: before, after: []any{enc, dst, src}}
		}
		return sample{before: before, after: []any{enc, dst, src}, results: []any{enc.AppendEncode(dst, src)}}
	},
	"(*encoding/base64.Encoding).Decode": func(rng *rand.Rand) sample {
		enc := randomBase64Encoding(rng)
		var src []byte
		if enc != nil && rng.Intn(2) == 0 {
			src = []byte(enc.EncodeToString([]byte(randomText(rng))))
		} else {
			src = []byte([]string{"", "A", "AA", "AAA", "AAAA", "AA==", "AAA=", "!!!", "AB\nCD", "AAAAAAAA", randomText(rng)}[rng.Intn(11)])
		}
		need := (len(src)/4)*3 + ((len(src)%4)*6)/8
		dlen := need + rng.Intn(5) - 1
		if dlen < 0 {
			dlen = 0
		}
		dst := make([]byte, dlen)
		before := snapshot(enc, dst, src)
		var n int
		var err error
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			n, err = enc.Decode(dst, src)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{enc, dst, src}, panicked: panicked}
		}
		return sample{before: before, after: []any{enc, dst, src}, results: []any{n, err}}
	},
	"(*encoding/base64.Encoding).DecodeString": func(rng *rand.Rand) sample {
		enc := randomBase64Encoding(rng)
		var s string
		if enc != nil && rng.Intn(2) == 0 {
			s = enc.EncodeToString([]byte(randomText(rng)))
		} else {
			s = []string{"", "A", "AA", "AAA", "AAAA", "AA==", "AAA=", "!!!", "AB\nCD", randomText(rng)}[rng.Intn(10)]
		}
		before := snapshot(enc, s)
		if enc == nil {
			return sample{before: before, after: []any{enc, s}}
		}
		out, err := enc.DecodeString(s)
		return sample{before: before, after: []any{enc, s}, results: []any{out, err}}
	},
	"(encoding/json.Number).String": func(rng *rand.Rand) sample {
		n := json.Number([]string{"", "0", "-42", "3.14", "9223372036854775807", "bad", randomText(rng)}[rng.Intn(7)])
		return sample{before: []any{n}, results: []any{n.String()}}
	},
	"(encoding/json.Number).Int64": func(rng *rand.Rand) sample {
		n := json.Number([]string{"", "0", "-42", "3.14", "9223372036854775807", "-9223372036854775808", "99999999999999999999", "bad", randomText(rng)}[rng.Intn(9)])
		v, err := n.Int64()
		return sample{before: []any{n}, results: []any{v, err}}
	},
	"(encoding/json.Number).Float64": func(rng *rand.Rand) sample {
		n := json.Number([]string{"", "0", "-42", "3.14", "1e500", "-1e-324", "NaN", "bad", randomText(rng)}[rng.Intn(9)])
		v, err := n.Float64()
		return sample{before: []any{n}, results: []any{v, err}}
	},
	"errors.Join": joinErrorHarness,
	"strconv.Itoa": func(rng *rand.Rand) sample {
		i := rng.Intn(2001) - 1000
		return sample{before: []any{i}, results: []any{strconv.Itoa(i)}}
	},
	"strconv.Atoi": func(rng *rand.Rand) sample {
		big := strings.Repeat("9", 19+rng.Intn(3))
		s := []string{randomText(rng), strconv.Itoa(rng.Intn(100)), big, "-" + big, "+" + big}[rng.Intn(5)]
		n, err := strconv.Atoi(s)
		return sample{before: []any{s}, results: []any{n, err}}
	},
	"fmt.Sprintf": func(rng *rand.Rand) sample {
		format, a := randomFormat(rng), randomOperands(rng)
		before := snapshot(format, a)
		return sample{before: before, after: []any{format, a}, results: []any{fmt.Sprintf(format, a...)}}
	},
	"fmt.Sprint": func(rng *rand.Rand) sample {
		a := randomOperands(rng)
		before := snapshot(a)
		return sample{before: before, after: []any{a}, results: []any{fmt.Sprint(a...)}}
	},
	"fmt.Sprintln": func(rng *rand.Rand) sample {
		a := randomOperands(rng)
		before := snapshot(a)
		return sample{before: before, after: []any{a}, results: []any{fmt.Sprintln(a...)}}
	},
	"fmt.Printf": func(rng *rand.Rand) sample {
		format, a := randomFormat(rng), randomOperands(rng)
		var n int
		var err error
		toScratch(func() { n, err = fmt.Printf(format, a...) })
		before := snapshot(format, a)
		return sample{before: before, after: []any{format, a}, results: []any{n, err}}
	},
	"fmt.Print": func(rng *rand.Rand) sample {
		a := randomOperands(rng)
		var n int
		var err error
		toScratch(func() { n, err = fmt.Print(a...) })
		before := snapshot(a)
		return sample{before: before, after: []any{a}, results: []any{n, err}}
	},
	"fmt.Println": func(rng *rand.Rand) sample {
		a := randomOperands(rng)
		var n int
		var err error
		toScratch(func() { n, err = fmt.Println(a...) })
		before := snapshot(a)
		return sample{before: before, after: []any{a}, results: []any{n, err}}
	},
	"fmt.Fprintf": func(rng *rand.Rand) sample {
		format, a := randomFormat(rng), randomOperands(rng)
		var n int
		var err error
		w := keptFormatting(rng, func(w io.Writer) { n, err = fmt.Fprintf(w, format, a...) })
		before := snapshot(w, format, a)
		return sample{before: before, after: []any{w, format, a}, results: []any{n, err}}
	},
	"fmt.Fprint": func(rng *rand.Rand) sample {
		a := randomOperands(rng)
		var n int
		var err error
		w := keptFormatting(rng, func(w io.Writer) { n, err = fmt.Fprint(w, a...) })
		before := snapshot(w, a)
		return sample{before: before, after: []any{w, a}, results: []any{n, err}}
	},
	"fmt.Fprintln": func(rng *rand.Rand) sample {
		a := randomOperands(rng)
		var n int
		var err error
		w := keptFormatting(rng, func(w io.Writer) { n, err = fmt.Fprintln(w, a...) })
		before := snapshot(w, a)
		return sample{before: before, after: []any{w, a}, results: []any{n, err}}
	},
	"log.Printf": func(rng *rand.Rand) sample {
		format, v := randomFormat(rng), randomOperands(rng)
		toLogBuffer(func() { log.Printf(format, v...) })
		before := snapshot(format, v)
		return sample{before: before, after: []any{format, v}}
	},
	"log.Print": func(rng *rand.Rand) sample {
		v := randomOperands(rng)
		toLogBuffer(func() { log.Print(v...) })
		before := snapshot(v)
		return sample{before: before, after: []any{v}}
	},
	"log.Println": func(rng *rand.Rand) sample {
		v := randomOperands(rng)
		toLogBuffer(func() { log.Println(v...) })
		before := snapshot(v)
		return sample{before: before, after: []any{v}}
	},
	"path.Join": func(rng *rand.Rand) sample {
		elem := randomElements(rng)
		before := snapshot(elem)
		return sample{before: before, after: []any{elem}, results: []any{path.Join(elem...)}}
	},
	"path/filepath.Join": func(rng *rand.Rand) sample {
		elem := randomElements(rng)
		before := snapshot(elem)
		return sample{before: before, after: []any{elem}, results: []any{filepath.Join(elem...)}}
	},
	"os.IsExist":      osPredicate(os.IsExist, false),
	"os.IsNotExist":   osPredicate(os.IsNotExist, false),
	"os.IsPermission": osPredicate(os.IsPermission, false),
	"os.IsTimeout":    osPredicate(os.IsTimeout, true),
	"os.Remove": func(rng *rand.Rand) sample {
		// Only inside a directory of its own, made for each call: a file,
		// a missing name, a directory that is not empty, a path through a
		// file, and a name with a NUL byte in it.
		dir, err := os.MkdirTemp(scratch, "remove")
		if err != nil {
			panic(err)
		}
		file := filepath.Join(dir, "file")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			panic(err)
		}
		full := filepath.Join(dir, "full")
		if err := os.Mkdir(full, 0o700); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(full, "inside"), nil, 0o600); err != nil {
			panic(err)
		}
		name := []string{file, filepath.Join(dir, "missing"), full, filepath.Join(file, "below"), filepath.Join(dir, "a\x00b")}[rng.Intn(5)]
		return sample{before: []any{name}, results: []any{os.Remove(name)}}
	},
	"sort.Search": func(rng *rand.Rand) sample {
		n, calls := rng.Intn(14)-2, map[string][][]any{}
		f, answers := table[bool](rng, calls, "f")
		return sample{before: []any{n, f}, results: []any{sort.Search(n, f)}, calls: calls, answers: map[string]func(int64) int64{"f": answers}}
	},
	"sort.Find": func(rng *rand.Rand) sample {
		n, calls := rng.Intn(14)-2, map[string][][]any{}
		cmp, answers := table[int](rng, calls, "cmp")
		i, found := sort.Find(n, cmp)
		return sample{before: []any{n, cmp}, results: []any{i, found}, calls: calls, answers: map[string]func(int64) int64{"cmp": answers}}
	},
	"strings.FieldsFunc": func(rng *rand.Rand) sample {
		s, calls := randomText(rng), map[string][][]any{}
		f := fixedRunes(rng, calls)
		return sample{before: []any{s, f}, results: []any{strings.FieldsFunc(s, f)}, calls: calls}
	},
	"bytes.FieldsFunc": func(rng *rand.Rand) sample {
		s, calls := []byte(randomText(rng)), map[string][][]any{}
		f := fixedRunes(rng, calls)
		before := snapshot(s, f)
		return sample{before: before, after: []any{s, f}, results: []any{bytes.FieldsFunc(s, f)}, calls: calls}
	},
	"strings.IndexFunc":     runeHarness(strings.IndexFunc),
	"strings.LastIndexFunc": runeHarness(strings.LastIndexFunc),
	"strings.ContainsFunc":  runeHarness(strings.ContainsFunc),
	"strings.TrimFunc":      runeHarness(strings.TrimFunc),
	"strings.TrimLeftFunc":  runeHarness(strings.TrimLeftFunc),
	"strings.TrimRightFunc": runeHarness(strings.TrimRightFunc),
	"strings.Map": func(rng *rand.Rand) sample {
		s, calls := randomText(rng), map[string][][]any{}
		mapping := recorder(rng, calls, "mapping", randomRune)
		return sample{before: []any{mapping, s}, results: []any{strings.Map(mapping, s)}, calls: calls}
	},
	"bytes.IndexFunc":     bytesHarness(bytes.IndexFunc),
	"bytes.LastIndexFunc": bytesHarness(bytes.LastIndexFunc),
	"bytes.ContainsFunc":  bytesHarness(bytes.ContainsFunc),
	"bytes.TrimFunc":      bytesHarness(bytes.TrimFunc),
	"bytes.TrimLeftFunc":  bytesHarness(bytes.TrimLeftFunc),
	"bytes.TrimRightFunc": bytesHarness(bytes.TrimRightFunc),
	"bytes.Map": func(rng *rand.Rand) sample {
		s, calls := []byte(randomText(rng)), map[string][][]any{}
		mapping := recorder(rng, calls, "mapping", randomRune)
		before := snapshot(mapping, s)
		return sample{before: before, after: []any{mapping, s}, results: []any{bytes.Map(mapping, s)}, calls: calls}
	},
	"strings.IndexByte": func(rng *rand.Rand) sample {
		s, c := randomText(rng), randomByte(rng)
		return sample{before: []any{s, c}, results: []any{strings.IndexByte(s, c)}}
	},
	"strings.LastIndexByte": func(rng *rand.Rand) sample {
		s, c := randomText(rng), randomByte(rng)
		return sample{before: []any{s, c}, results: []any{strings.LastIndexByte(s, c)}}
	},
	"strings.LastIndex":  textHarness(func(s, t string) []any { return []any{strings.LastIndex(s, t)} }),
	"strings.Cut":        textHarness(func(s, t string) []any { before, after, found := strings.Cut(s, t); return []any{before, after, found} }),
	"strings.TrimPrefix": textHarness(func(s, t string) []any { return []any{strings.TrimPrefix(s, t)} }),
	"strings.TrimSuffix": textHarness(func(s, t string) []any { return []any{strings.TrimSuffix(s, t)} }),
	"strings.Split":      textHarness(func(s, t string) []any { return []any{strings.Split(s, t)} }),
	"strings.EqualFold": func(rng *rand.Rand) sample {
		s, t := foldPair(rng)
		return sample{before: []any{s, t}, results: []any{strings.EqualFold(s, t)}}
	},
	"strings.Count": textHarness(func(s, t string) []any { return []any{strings.Count(s, t)} }),
	"strings.Fields": func(rng *rand.Rand) sample {
		s := randomText(rng)
		return sample{before: []any{s}, results: []any{strings.Fields(s)}}
	},
	"strings.Join": func(rng *rand.Rand) sample {
		elems, sep := randomElements(rng), []string{"", ",", ", ", randomText(rng)}[rng.Intn(4)]
		before := snapshot(elems, sep)
		return sample{before: before, after: []any{elems, sep}, results: []any{strings.Join(elems, sep)}}
	},
	"strings.Replace": func(rng *rand.Rand) sample {
		s, old := randomPair(rng)
		replacement, n := randomReplacement(rng, old), rng.Intn(5)-2
		return sample{before: []any{s, old, replacement, n}, results: []any{strings.Replace(s, old, replacement, n)}}
	},
	"strings.ReplaceAll": func(rng *rand.Rand) sample {
		s, old := randomPair(rng)
		replacement := randomReplacement(rng, old)
		return sample{before: []any{s, old, replacement}, results: []any{strings.ReplaceAll(s, old, replacement)}}
	},
	"bytes.IndexByte": func(rng *rand.Rand) sample {
		b, c := []byte(randomText(rng)), randomByte(rng)
		before := snapshot(b, c)
		return sample{before: before, after: []any{b, c}, results: []any{bytes.IndexByte(b, c)}}
	},
	"bytes.LastIndexByte": func(rng *rand.Rand) sample {
		b, c := []byte(randomText(rng)), randomByte(rng)
		before := snapshot(b, c)
		return sample{before: before, after: []any{b, c}, results: []any{bytes.LastIndexByte(b, c)}}
	},
	"bytes.Index":     bytesPairHarness(func(s, t []byte) []any { return []any{bytes.Index(s, t)} }),
	"bytes.LastIndex": bytesPairHarness(func(s, t []byte) []any { return []any{bytes.LastIndex(s, t)} }),
	"bytes.Contains":  bytesPairHarness(func(s, t []byte) []any { return []any{bytes.Contains(s, t)} }),
	"bytes.HasPrefix": bytesPairHarness(func(s, t []byte) []any { return []any{bytes.HasPrefix(s, t)} }),
	"bytes.HasSuffix": bytesPairHarness(func(s, t []byte) []any { return []any{bytes.HasSuffix(s, t)} }),
	"bytes.Equal":     bytesPairHarness(func(s, t []byte) []any { return []any{bytes.Equal(s, t)} }),
	"bytes.Count":     bytesPairHarness(func(s, t []byte) []any { return []any{bytes.Count(s, t)} }),
	"bytes.EqualFold": func(rng *rand.Rand) sample {
		text, other := foldPair(rng)
		s, t := []byte(text), []byte(other)
		before := snapshot(s, t)
		return sample{before: before, after: []any{s, t}, results: []any{bytes.EqualFold(s, t)}}
	},
	"bytes.Cut": bytesPairHarness(func(s, t []byte) []any {
		before, after, found := bytes.Cut(s, t)
		return []any{before, after, found}
	}),
	"bytes.TrimPrefix": bytesPairHarness(func(s, t []byte) []any { return []any{bytes.TrimPrefix(s, t)} }),
	"bytes.TrimSuffix": bytesPairHarness(func(s, t []byte) []any { return []any{bytes.TrimSuffix(s, t)} }),
	"bytes.TrimSpace": func(rng *rand.Rand) sample {
		s := []byte(randomText(rng))
		before := snapshot(s)
		return sample{before: before, after: []any{s}, results: []any{bytes.TrimSpace(s)}}
	},
	"bytes.Repeat": func(rng *rand.Rand) sample {
		b, count := []byte(randomText(rng)), rng.Intn(4)
		before := snapshot(b, count)
		return sample{before: before, after: []any{b, count}, results: []any{bytes.Repeat(b, count)}}
	},
	"bytes.Join": func(rng *rand.Rand) sample {
		var s [][]byte
		for _, elem := range randomElements(rng) {
			s = append(s, []byte(elem))
		}
		sep := []byte([]string{"", ",", ", ", randomText(rng)}[rng.Intn(4)])
		before := snapshot(s, sep)
		return sample{before: before, after: []any{s, sep}, results: []any{bytes.Join(s, sep)}}
	},
	"bytes.Replace": func(rng *rand.Rand) sample {
		text, oldText := randomPair(rng)
		s, old, replacement, n := []byte(text), []byte(oldText), []byte(randomReplacement(rng, oldText)), rng.Intn(5)-2
		before := snapshot(s, old, replacement, n)
		return sample{before: before, after: []any{s, old, replacement, n}, results: []any{bytes.Replace(s, old, replacement, n)}}
	},
	"bytes.ReplaceAll": func(rng *rand.Rand) sample {
		text, oldText := randomPair(rng)
		s, old, replacement := []byte(text), []byte(oldText), []byte(randomReplacement(rng, oldText))
		before := snapshot(s, old, replacement)
		return sample{before: before, after: []any{s, old, replacement}, results: []any{bytes.ReplaceAll(s, old, replacement)}}
	},
	"unicode/utf8.DecodeRuneInString": func(rng *rand.Rand) sample {
		s := utf8Text(rng)
		r, size := utf8.DecodeRuneInString(s)
		return sample{before: []any{s}, results: []any{r, size}}
	},
	"unicode/utf8.DecodeRune": func(rng *rand.Rand) sample {
		p := []byte(utf8Text(rng))
		before := snapshot(p)
		r, size := utf8.DecodeRune(p)
		return sample{before: before, after: []any{p}, results: []any{r, size}}
	},
	"unicode/utf8.AppendRune": func(rng *rand.Rand) sample {
		p, r := roomyBytes(rng), randomCodePoint(rng)
		before := snapshot(p, r)
		return sample{before: before, after: []any{p, r}, results: []any{utf8.AppendRune(p, r)}}
	},
	"unicode/utf8.RuneLen": func(rng *rand.Rand) sample {
		r := randomCodePoint(rng)
		return sample{before: []any{r}, results: []any{utf8.RuneLen(r)}}
	},
	"unicode/utf8.ValidString": func(rng *rand.Rand) sample {
		s := utf8Text(rng)
		return sample{before: []any{s}, results: []any{utf8.ValidString(s)}}
	},
	"unicode/utf8.Valid": func(rng *rand.Rand) sample {
		p := []byte(utf8Text(rng))
		before := snapshot(p)
		return sample{before: before, after: []any{p}, results: []any{utf8.Valid(p)}}
	},
	"unicode/utf8.ValidRune": func(rng *rand.Rand) sample {
		r := randomCodePoint(rng)
		return sample{before: []any{r}, results: []any{utf8.ValidRune(r)}}
	},
	"unicode/utf8.RuneCount": func(rng *rand.Rand) sample {
		p := []byte(utf8Text(rng))
		before := snapshot(p)
		return sample{before: before, after: []any{p}, results: []any{utf8.RuneCount(p)}}
	},
	"unicode/utf8.DecodeLastRuneInString": func(rng *rand.Rand) sample {
		s := utf8Text(rng)
		r, size := utf8.DecodeLastRuneInString(s)
		return sample{before: []any{s}, results: []any{r, size}}
	},
	"unicode/utf8.DecodeLastRune": func(rng *rand.Rand) sample {
		p := []byte(utf8Text(rng))
		before := snapshot(p)
		r, size := utf8.DecodeLastRune(p)
		return sample{before: before, after: []any{p}, results: []any{r, size}}
	},
	"unicode/utf8.EncodeRune": func(rng *rand.Rand) sample {
		r := randomCodePoint(rng)
		need := utf8.RuneLen(r)
		if need < 0 {
			need = 3 // RuneError
		}
		n := []int{0, 1, 2, 3, 4, 5, 8}[rng.Intn(7)]
		p := make([]byte, n)
		for i := range p {
			p[i] = byte(rng.Intn(256))
		}
		before := snapshot(p, r)
		if len(p) < need {
			return sample{before: before, after: []any{p, r}}
		}
		return sample{before: before, after: []any{p, r}, results: []any{utf8.EncodeRune(p, r)}}
	},
	"unicode.IsSpace":  runePredicate(unicode.IsSpace),
	"unicode.IsDigit":  runePredicate(unicode.IsDigit),
	"unicode.IsLetter": runePredicate(unicode.IsLetter),
	"unicode.IsUpper":  runePredicate(unicode.IsUpper),
	"unicode.IsLower":  runePredicate(unicode.IsLower),
	"unicode.IsNumber": runePredicate(unicode.IsNumber),
	"unicode.IsPrint":  runePredicate(unicode.IsPrint),
	"unicode.ToLower":  runeTransform(unicode.ToLower),
	"unicode.ToUpper":  runeTransform(unicode.ToUpper),
	"strconv.Quote": func(rng *rand.Rand) sample {
		s := utf8Text(rng) + []string{"", "\x01", "\n", "\"", "\\", "\u0085", "\U0001F600", "\u00ff"}[rng.Intn(8)]
		return sample{before: []any{s}, results: []any{strconv.Quote(s)}}
	},
	"strconv.Unquote": func(rng *rand.Rand) sample {
		s := randomLiteral(rng)
		value, err := strconv.Unquote(s)
		return sample{before: []any{s}, results: []any{value, err}}
	},
	"strconv.ParseInt": numeralHarness(func(s string, base, bitSize int) []any {
		i, err := strconv.ParseInt(s, base, bitSize)
		return []any{i, err}
	}),
	"strconv.ParseUint": numeralHarness(func(s string, base, bitSize int) []any {
		u, err := strconv.ParseUint(s, base, bitSize)
		return []any{u, err}
	}),
	"strconv.ParseBool": func(rng *rand.Rand) sample {
		str := []string{"1", "t", "T", "TRUE", "true", "True", "0", "f", "F", "FALSE", "false", "False", "", "yes", "tRUE", "2", " true", randomText(rng)}[rng.Intn(18)]
		value, err := strconv.ParseBool(str)
		return sample{before: []any{str}, results: []any{value, err}}
	},
	"strconv.FormatInt": func(rng *rand.Rand) sample {
		i, base := randomInt64(rng), []int{2, 10, 10, 16, 36, rng.Intn(40)}[rng.Intn(6)]
		if base < 2 || base > 36 {
			return sample{before: []any{i, base}}
		}
		return sample{before: []any{i, base}, results: []any{strconv.FormatInt(i, base)}}
	},
	"strconv.AppendInt": func(rng *rand.Rand) sample {
		dst, i, base := roomyBytes(rng), randomInt64(rng), []int{2, 10, 10, 16, 36, rng.Intn(40)}[rng.Intn(6)]
		before := snapshot(dst, i, base)
		if base < 2 || base > 36 {
			return sample{before: before, after: []any{dst, i, base}}
		}
		return sample{before: before, after: []any{dst, i, base}, results: []any{strconv.AppendInt(dst, i, base)}}
	},
	"strconv.FormatUint": func(rng *rand.Rand) sample {
		edges := []uint64{0, 1, 9, 10, 35, 36, math.MaxUint32, math.MaxInt64, math.MaxUint64}
		var i uint64
		if rng.Intn(2) == 0 {
			i = edges[rng.Intn(len(edges))]
		} else {
			i = rng.Uint64()
		}
		base := []int{2, 10, 10, 16, 36, rng.Intn(40)}[rng.Intn(6)]
		if base < 2 || base > 36 {
			return sample{before: []any{i, base}}
		}
		return sample{before: []any{i, base}, results: []any{strconv.FormatUint(i, base)}}
	},
	"strconv.AppendUint": func(rng *rand.Rand) sample {
		edges := []uint64{0, 1, 9, 10, 35, 36, math.MaxUint32, math.MaxInt64, math.MaxUint64}
		var i uint64
		if rng.Intn(2) == 0 {
			i = edges[rng.Intn(len(edges))]
		} else {
			i = rng.Uint64()
		}
		dst, base := roomyBytes(rng), []int{2, 10, 10, 16, 36, rng.Intn(40)}[rng.Intn(6)]
		before := snapshot(dst, i, base)
		if base < 2 || base > 36 {
			return sample{before: before, after: []any{dst, i, base}}
		}
		return sample{before: before, after: []any{dst, i, base}, results: []any{strconv.AppendUint(dst, i, base)}}
	},
	"strconv.FormatBool": func(rng *rand.Rand) sample {
		b := rng.Intn(2) == 0
		return sample{before: []any{b}, results: []any{strconv.FormatBool(b)}}
	},
	"strconv.CanBackquote": func(rng *rand.Rand) sample {
		s := utf8Text(rng) + []string{"", "`", "\t", "\n", "\r", "\x00", "\x1f", "\x7f", "\ufeff", "abc"}[rng.Intn(10)]
		return sample{before: []any{s}, results: []any{strconv.CanBackquote(s)}}
	},
	"strconv.UnquoteChar": func(rng *rand.Rand) sample {
		s := []string{"", `"`, `'`, `\`, `\n`, `\x41`, `\u00e9`, `\U0001F600`, `\007`, `\q`, "a", "é", "世", randomLiteral(rng)}[rng.Intn(14)]
		q := []byte{'"', '\'', 0, 'x'}[rng.Intn(4)]
		v, mb, tail, err := strconv.UnquoteChar(s, q)
		return sample{before: []any{s, q}, results: []any{v, mb, tail, err}}
	},
	"strconv.AppendQuote": func(rng *rand.Rand) sample {
		dst := roomyBytes(rng)
		s := utf8Text(rng) + []string{"", "\x01", "\n", "\"", "\\", "\u0085", "\U0001F600", "\u00ff"}[rng.Intn(8)]
		before := snapshot(dst, s)
		return sample{before: before, after: []any{dst, s}, results: []any{strconv.AppendQuote(dst, s)}}
	},
	"strconv.ParseFloat": func(rng *rand.Rand) sample {
		s := []string{"", "0", "-0", "3.14", "-1e-324", "1e500", "-1e500", "NaN", "+Inf", "-Inf", "0x1.fp3", "1_000.5", "bad", "1.2x", randomText(rng)}[rng.Intn(15)]
		bitSize := []int{32, 64, 0, -1, 128}[rng.Intn(5)]
		f, err := strconv.ParseFloat(s, bitSize)
		return sample{before: []any{s, bitSize}, results: []any{f, err}}
	},
	"strconv.FormatFloat": func() func(rng *rand.Rand) sample {
		edges := []struct {
			f       float64
			fm      byte
			prec    int
			bitSize int
		}{
			{-math.SmallestNonzeroFloat64, 'f', -1, 64},
			{-math.SmallestNonzeroFloat64, 'f', math.MinInt, 64},
			{-math.MaxFloat64, 'f', 0, 64},
			{-math.MaxFloat64, 'f', 10, 64},
			{math.NaN(), 'f', -1, 64},
			{math.Inf(-1), 'e', math.MinInt, 64},
			{0, 'z', math.MinInt, 64},
			{1.5, 'f', 2, 0},
		}
		next := 0
		return func(rng *rand.Rand) sample {
			var f float64
			var fm byte
			var prec, bitSize int
			if next < len(edges) {
				e := edges[next]
				next++
				f, fm, prec, bitSize = e.f, e.fm, e.prec, e.bitSize
			} else {
				f = randomFormatFloat(rng)
				fm = []byte{'f', 'e', 'E', 'g', 'G', 'b', 'x', 'X', 'z', '%'}[rng.Intn(10)]
				prec = []int{math.MinInt, -2, -1, 0, 1, 2, 10, 50}[rng.Intn(8)]
				bitSize = []int{32, 64, 64, 0, 16, 128}[rng.Intn(6)]
			}
			if bitSize != 32 && bitSize != 64 {
				return sample{before: []any{f, fm, prec, bitSize}}
			}
			return sample{before: []any{f, fm, prec, bitSize}, results: []any{strconv.FormatFloat(f, fm, prec, bitSize)}}
		}
	}(),
	"strconv.AppendFloat": func() func(rng *rand.Rand) sample {
		edges := []struct {
			f       float64
			fm      byte
			prec    int
			bitSize int
		}{
			{-math.SmallestNonzeroFloat64, 'f', -1, 64},
			{-math.SmallestNonzeroFloat64, 'f', math.MinInt, 64},
			{-math.MaxFloat64, 'f', 0, 64},
			{-math.MaxFloat64, 'f', 10, 64},
			{math.NaN(), 'f', -1, 64},
			{math.Inf(-1), 'e', math.MinInt, 64},
			{0, 'z', math.MinInt, 64},
			{1.5, 'f', 2, 0},
		}
		next := 0
		return func(rng *rand.Rand) sample {
			dst := roomyBytes(rng)
			var f float64
			var fm byte
			var prec, bitSize int
			if next < len(edges) {
				e := edges[next]
				next++
				f, fm, prec, bitSize = e.f, e.fm, e.prec, e.bitSize
			} else {
				f = randomFormatFloat(rng)
				fm = []byte{'f', 'e', 'E', 'g', 'G', 'b', 'x', 'X', 'z', '%'}[rng.Intn(10)]
				prec = []int{math.MinInt, -2, -1, 0, 1, 2, 10, 50}[rng.Intn(8)]
				bitSize = []int{32, 64, 64, 0, 16, 128}[rng.Intn(6)]
			}
			before := snapshot(dst, f, fm, prec, bitSize)
			if bitSize != 32 && bitSize != 64 {
				return sample{before: before, after: []any{dst, f, fm, prec, bitSize}}
			}
			return sample{before: before, after: []any{dst, f, fm, prec, bitSize}, results: []any{strconv.AppendFloat(dst, f, fm, prec, bitSize)}}
		}
	}(),
	"sort.Strings": func(rng *rand.Rand) sample {
		x := randomElements(rng)
		before := snapshot(x)
		sort.Strings(x)
		return sample{before: before, after: []any{x}}
	},
	"math.Sqrt":  floatHarness(math.Sqrt),
	"math.Abs":   floatHarness(math.Abs),
	"math.Floor": floatHarness(math.Floor),
	"math.Ceil":  floatHarness(math.Ceil),
	"math.Trunc": floatHarness(math.Trunc),
	"math.Round": floatHarness(math.Round),
	"math.Log":   floatHarness(math.Log),
	"math.Exp":   floatHarness(math.Exp),
	"math.Min":   floatPairHarness(math.Min),
	"math.Max":   floatPairHarness(math.Max),
	"math.Pow":   floatPairHarness(math.Pow),
	"math.Mod":   floatPairHarness(math.Mod),
	"math.Inf": func(rng *rand.Rand) sample {
		sign := rng.Intn(5) - 2
		return sample{before: []any{sign}, results: []any{math.Inf(sign)}}
	},
	"math.NaN": func(*rand.Rand) sample {
		return sample{results: []any{math.NaN()}}
	},
	"math.IsNaN": func(rng *rand.Rand) sample {
		f := randomFloat(rng)
		return sample{before: []any{f}, results: []any{math.IsNaN(f)}}
	},
	"math.IsInf": func(rng *rand.Rand) sample {
		f, sign := randomFloat(rng), rng.Intn(5)-2
		return sample{before: []any{f, sign}, results: []any{math.IsInf(f, sign)}}
	},
	"math.Cos":   floatHarness(math.Cos),
	"math.Sin":   floatHarness(math.Sin),
	"math.Atan2": floatPairHarness(math.Atan2),
	"math.Cbrt":  floatHarness(math.Cbrt),
	"math.Modf": func(rng *rand.Rand) sample {
		f := randomFloat(rng)
		i, frac := math.Modf(f)
		return sample{before: []any{f}, results: []any{i, frac}}
	},
	"math.Log10":    floatHarness(math.Log10),
	"math.Copysign": floatPairHarness(math.Copysign),
	"math.Signbit": func(rng *rand.Rand) sample {
		x := randomFloat(rng)
		return sample{before: []any{x}, results: []any{math.Signbit(x)}}
	},
	"math.Float64bits": func(rng *rand.Rand) sample {
		f := randomFloat(rng)
		return sample{before: []any{f}, results: []any{math.Float64bits(f)}}
	},
	"math.Float64frombits": func(rng *rand.Rand) sample {
		b := rng.Uint64()
		return sample{before: []any{b}, results: []any{math.Float64frombits(b)}}
	},
	"math.Float32bits": func(rng *rand.Rand) sample {
		f := float32(randomFloat(rng))
		return sample{before: []any{f}, results: []any{math.Float32bits(f)}}
	},
	"math.Float32frombits": func(rng *rand.Rand) sample {
		b := rng.Uint32()
		return sample{before: []any{b}, results: []any{math.Float32frombits(b)}}
	},
	"(time.Time).Date": func(rng *rand.Rand) sample {
		t := randomTime(rng)
		before := snapshot(t)
		year, month, day := t.Date()
		return sample{before: before, after: []any{t}, results: []any{year, month, day}}
	},
	"(time.Time).Year":             timeHarness(time.Time.Year),
	"(time.Time).Month":            timeHarness(time.Time.Month),
	"(time.Time).Day":              timeHarness(time.Time.Day),
	"(time.Time).Hour":             timeHarness(time.Time.Hour),
	"(time.Time).Minute":           timeHarness(time.Time.Minute),
	"(time.Time).Second":           timeHarness(time.Time.Second),
	"(time.Time).Nanosecond":       timeHarness(time.Time.Nanosecond),
	"(time.Time).Weekday":          timeHarness(time.Time.Weekday),
	"(time.Time).YearDay":          timeHarness(time.Time.YearDay),
	"(time.Time).Unix":             timeHarness(time.Time.Unix),
	"(time.Time).UnixMilli":        timeHarness(time.Time.UnixMilli),
	"(time.Time).IsZero":           timeHarness(time.Time.IsZero),
	"(time.Time).Sub":              timePairHarness(time.Time.Sub),
	"(time.Time).Before":           timePairHarness(time.Time.Before),
	"(time.Time).After":            timePairHarness(time.Time.After),
	"(time.Time).Equal":            timePairHarness(time.Time.Equal),
	"time.Since":                   timeHarness(time.Since),
	"time.Until":                   timeHarness(time.Until),
	"time.Now":                     func(*rand.Rand) sample { return sample{results: []any{time.Now()}} },
	"(time.Duration).Seconds":      durationHarness(time.Duration.Seconds),
	"(time.Duration).Milliseconds": durationHarness(time.Duration.Milliseconds),
	"(time.Duration).Nanoseconds":  durationHarness(time.Duration.Nanoseconds),
	"(time.Time).Add": func(rng *rand.Rand) sample {
		t, d := randomTime(rng), randomDuration(rng)
		before := snapshot(t, d)
		return sample{before: before, after: []any{t, d}, results: []any{t.Add(d)}}
	},
	"(time.Time).AddDate": func(rng *rand.Rand) sample {
		t, years, months, days := randomTime(rng), randomCalendarInt(rng), randomCalendarInt(rng), randomCalendarInt(rng)
		before := snapshot(t, years, months, days)
		return sample{before: before, after: []any{t, years, months, days}, results: []any{t.AddDate(years, months, days)}}
	},
	"time.Unix": func(rng *rand.Rand) sample {
		sec, nsec := randomInt64(rng), randomInt64(rng)
		return sample{before: []any{sec, nsec}, results: []any{time.Unix(sec, nsec)}}
	},
	"time.Date": func(rng *rand.Rand) sample {
		year, month, day := randomCalendarInt(rng), time.Month(randomCalendarInt(rng)), randomCalendarInt(rng)
		hour, minute, sec, nsec := randomCalendarInt(rng), randomCalendarInt(rng), randomCalendarInt(rng), randomCalendarInt(rng)
		loc := randomLocation(rng)
		if rng.Intn(8) == 0 {
			return sample{before: []any{year, month, day, hour, minute, sec, nsec, (*time.Location)(nil)}}
		}
		before := snapshot(year, month, day, hour, minute, sec, nsec, loc)
		return sample{before: before, after: []any{year, month, day, hour, minute, sec, nsec, loc}, results: []any{time.Date(year, month, day, hour, minute, sec, nsec, loc)}}
	},
	"os.Open": func(rng *rand.Rand) sample {
		name := randomPath(rng)
		f, err := os.Open(name)
		return sample{before: []any{name}, results: []any{f, err}, ghost: openFile}
	},
	"os.Create": func(rng *rand.Rand) sample {
		name := randomPath(rng)
		f, err := os.Create(name)
		return sample{before: []any{name}, results: []any{f, err}, ghost: openFile}
	},
	"os.WriteFile": func(rng *rand.Rand) sample {
		name, data, perm := randomPath(rng), roomyBytes(rng), []os.FileMode{0o600, 0o644, 0o400, 0}[rng.Intn(4)]
		before := snapshot(name, data, perm)
		return sample{before: before, after: []any{name, data, perm}, results: []any{os.WriteFile(name, data, perm)}}
	},
	"os.MkdirAll": func(rng *rand.Rand) sample {
		path := randomPath(rng)
		if rng.Intn(2) == 0 {
			path = filepath.Join(path, "a", "b")
		}
		return sample{before: []any{path, os.FileMode(0o700)}, results: []any{os.MkdirAll(path, 0o700)}}
	},
	"(*os.File).Close": func(rng *rand.Rand) sample {
		f := randomFile(rng)
		before := snapshot(f)
		// closed is true of a file the harness closed, and true after Close
		// whatever it returned.
		wasClosed := closedFiles[f]
		ghost := func(name, state string, primed bool) (bool, bool) {
			if name != "f" || state != "closed" {
				return false, false
			}
			return primed || wasClosed, true
		}
		return sample{before: before, after: []any{f}, results: []any{f.Close()}, ghost: ghost}
	},
	"(*os.File).Read": func(rng *rand.Rand) sample {
		f, b := randomFile(rng), roomyBytes(rng)
		before := snapshot(f, b)
		n, err := f.Read(b)
		return sample{before: before, after: []any{f, b}, results: []any{n, err}}
	},
	"(*os.File).Write": func(rng *rand.Rand) sample {
		f, b := randomFile(rng), roomyBytes(rng)
		before := snapshot(f, b)
		n, err := f.Write(b)
		return sample{before: before, after: []any{f, b}, results: []any{n, err}}
	},
	"(*os.File).WriteString": func(rng *rand.Rand) sample {
		f, s := randomFile(rng), string(roomyBytes(rng))
		before := snapshot(f, s)
		n, err := f.WriteString(s)
		return sample{before: before, after: []any{f, s}, results: []any{n, err}}
	},
	"os.Getenv": func(rng *rand.Rand) sample {
		key := randomEnvKey(rng)
		return sample{before: []any{key}, results: []any{os.Getenv(key)}}
	},
	"os.LookupEnv": func(rng *rand.Rand) sample {
		key := randomEnvKey(rng)
		value, found := os.LookupEnv(key)
		return sample{before: []any{key}, results: []any{value, found}}
	},
	"os.Getwd": func(rng *rand.Rand) sample {
		dir, err := inWorkingDirectory(rng, os.Getwd)
		return sample{results: []any{dir, err}}
	},
	"os.Stat": func(rng *rand.Rand) sample {
		name := randomPath(rng)
		info, err := os.Stat(name)
		return sample{before: []any{name}, results: []any{info, err}}
	},
	"os.Lstat": func(rng *rand.Rand) sample {
		name := randomPath(rng)
		info, err := os.Lstat(name)
		return sample{before: []any{name}, results: []any{info, err}}
	},
	"(*os.File).Name": func(rng *rand.Rand) sample {
		f := randomFile(rng)
		before := snapshot(f)
		var out string
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			out = f.Name()
		}()
		if panicked != nil {
			return sample{before: before, after: []any{f}, panicked: panicked}
		}
		return sample{before: before, after: []any{f}, results: []any{out}}
	},
	"(*os.File).Stat": func(rng *rand.Rand) sample {
		f := randomFile(rng)
		before := snapshot(f)
		info, err := f.Stat()
		return sample{before: before, after: []any{f}, results: []any{info, err}}
	},
	"context.Background": func(rng *rand.Rand) sample {
		ctx := context.Background()
		return sample{results: []any{ctx}}
	},
	"context.TODO": func(rng *rand.Rand) sample {
		ctx := context.TODO()
		return sample{results: []any{ctx}}
	},
	"(*net/http.Request).Context": func(rng *rand.Rand) sample {
		var r *http.Request
		k := &keptLog{}
		switch rng.Intn(6) {
		case 0:
			r = nil
		case 1:
			r = &http.Request{}
		default:
			r, _ = randomRequest(rng)
			if rng.Intn(2) == 0 {
				r = probedRequest(r, k)
			}
		}
		before := snapshot(r)
		var ctx context.Context
		var panicked any
		done := k.enter()
		func() {
			defer func() { panicked = recover() }()
			ctx = r.Context()
		}()
		done()
		k.check()
		if panicked != nil {
			return sample{before: before, after: []any{r}, panicked: panicked}
		}
		return sample{before: before, after: []any{r}, results: []any{ctx}}
	},
	"net/url.Parse": func(rng *rand.Rand) sample {
		raw := randomURLText(rng)
		u, err := url.Parse(raw)
		return sample{before: []any{raw}, results: []any{u, err}}
	},
	"net/url.ParseRequestURI": func(rng *rand.Rand) sample {
		raw := randomURLText(rng)
		u, err := url.ParseRequestURI(raw)
		return sample{before: []any{raw}, results: []any{u, err}}
	},
	"net/url.QueryEscape": func(rng *rand.Rand) sample {
		s := utf8Text(rng)
		return sample{before: []any{s}, results: []any{url.QueryEscape(s)}}
	},
	"net/url.PathEscape": func(rng *rand.Rand) sample {
		s := utf8Text(rng)
		return sample{before: []any{s}, results: []any{url.PathEscape(s)}}
	},
	"net/url.QueryUnescape": func(rng *rand.Rand) sample {
		s := randomEscapedURL(rng)
		out, err := url.QueryUnescape(s)
		return sample{before: []any{s}, results: []any{out, err}}
	},
	"net/url.PathUnescape": func(rng *rand.Rand) sample {
		s := randomEscapedURL(rng)
		out, err := url.PathUnescape(s)
		return sample{before: []any{s}, results: []any{out, err}}
	},
	"net.SplitHostPort": func(rng *rand.Rand) sample {
		hp := []string{"", "localhost:8080", "[::1]:443", "[fe80::1%eth0]:80", "example.com", "a:b:c", "[::1]", "[bad", "host:", ":80", ":"}[rng.Intn(11)]
		host, port, err := net.SplitHostPort(hp)
		return sample{before: []any{hp}, results: []any{host, port, err}}
	},
	"net.JoinHostPort": func(rng *rand.Rand) sample {
		host := []string{"", "localhost", "127.0.0.1", "::1", "fe80::1%eth0", utf8Text(rng)}[rng.Intn(6)]
		port := []string{"", "80", "443", "http", utf8Text(rng)}[rng.Intn(5)]
		return sample{before: []any{host, port}, results: []any{net.JoinHostPort(host, port)}}
	},
	"(*sync/atomic.Bool).Load": atomicUnaryHarness(randomAtomicBool, func(x *atomic.Bool) any { return x.Load() }),
	"(*sync/atomic.Bool).Store": func(rng *rand.Rand) sample {
		x, val := randomAtomicBool(rng), rng.Intn(2) == 0
		before := snapshot(x, val)
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			x.Store(val)
		}()
		return sample{before: before, after: []any{x, val}, panicked: panicked}
	},
	"(*sync/atomic.Bool).Swap": func(rng *rand.Rand) sample {
		x, val := randomAtomicBool(rng), rng.Intn(2) == 0
		before := snapshot(x, val)
		var old bool
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			old = x.Swap(val)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{x, val}, panicked: panicked}
		}
		return sample{before: before, after: []any{x, val}, results: []any{old}}
	},
	"(*sync/atomic.Bool).CompareAndSwap": func(rng *rand.Rand) sample {
		x, oldVal, newVal := randomAtomicBool(rng), rng.Intn(2) == 0, rng.Intn(2) == 0
		before := snapshot(x, oldVal, newVal)
		var swapped bool
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			swapped = x.CompareAndSwap(oldVal, newVal)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{x, oldVal, newVal}, panicked: panicked}
		}
		return sample{before: before, after: []any{x, oldVal, newVal}, results: []any{swapped}}
	},
	"(*sync/atomic.Int32).Load":           atomicUnaryHarness(randomAtomicInt32, func(x *atomic.Int32) any { return x.Load() }),
	"(*sync/atomic.Int32).Store":          atomicStoreHarness(randomAtomicInt32, randomInt32, (*atomic.Int32).Store),
	"(*sync/atomic.Int32).Swap":           atomicSwapHarness(randomAtomicInt32, randomInt32, (*atomic.Int32).Swap),
	"(*sync/atomic.Int32).CompareAndSwap": atomicCASHarness(randomAtomicInt32, randomInt32, (*atomic.Int32).CompareAndSwap),
	"(*sync/atomic.Int32).Add":            atomicSwapHarness(randomAtomicInt32, randomInt32, (*atomic.Int32).Add),
	"(*sync/atomic.Int64).Load":           atomicUnaryHarness(randomAtomicInt64, func(x *atomic.Int64) any { return x.Load() }),
	"(*sync/atomic.Int64).Store":          atomicStoreHarness(randomAtomicInt64, randomInt64, (*atomic.Int64).Store),
	"(*sync/atomic.Int64).Swap":           atomicSwapHarness(randomAtomicInt64, randomInt64, (*atomic.Int64).Swap),
	"(*sync/atomic.Int64).CompareAndSwap": atomicCASHarness(randomAtomicInt64, randomInt64, (*atomic.Int64).CompareAndSwap),
	"(*sync/atomic.Int64).Add":            atomicSwapHarness(randomAtomicInt64, randomInt64, (*atomic.Int64).Add),
	"(*sync/atomic.Uint32).Load":          atomicUnaryHarness(randomAtomicUint32, func(x *atomic.Uint32) any { return x.Load() }),
	"(*sync/atomic.Uint32).Store":         atomicStoreHarness(randomAtomicUint32, randomUint32, (*atomic.Uint32).Store),
	"(*sync/atomic.Uint32).Swap":          atomicSwapHarness(randomAtomicUint32, randomUint32, (*atomic.Uint32).Swap),
	"(*sync/atomic.Uint32).CompareAndSwap": atomicCASHarness(randomAtomicUint32, randomUint32, (*atomic.Uint32).CompareAndSwap),
	"(*sync/atomic.Uint32).Add":           atomicSwapHarness(randomAtomicUint32, randomUint32, (*atomic.Uint32).Add),
	"(*sync/atomic.Uint64).Load":          atomicUnaryHarness(randomAtomicUint64, func(x *atomic.Uint64) any { return x.Load() }),
	"(*sync/atomic.Uint64).Store":         atomicStoreHarness(randomAtomicUint64, randomUint64, (*atomic.Uint64).Store),
	"(*sync/atomic.Uint64).Swap":          atomicSwapHarness(randomAtomicUint64, randomUint64, (*atomic.Uint64).Swap),
	"(*sync/atomic.Uint64).CompareAndSwap": atomicCASHarness(randomAtomicUint64, randomUint64, (*atomic.Uint64).CompareAndSwap),
	"(*sync/atomic.Uint64).Add":           atomicSwapHarness(randomAtomicUint64, randomUint64, (*atomic.Uint64).Add),
	"(*net/http.Request).PathValue": func(rng *rand.Rand) sample {
		r, name := randomRequest(rng)
		// The entry lists r under runs with nothing under asserts: what
		// the request holds is called while the call lasts only through
		// the methods of the interfaces its type reaches, and PathValue
		// calls none of them (probes_test.go).
		k := &keptLog{}
		if rng.Intn(2) == 0 {
			r = probedRequest(r, k)
		}
		before := snapshot(r, name)
		done := k.enter()
		value := r.PathValue(name)
		done()
		k.check()
		return sample{before: before, after: []any{r, name}, results: []any{value}}
	},
	"(net/http.Header).Get": func(rng *rand.Rand) sample {
		h, key := randomHeader(rng)
		before := snapshot(h, key)
		return sample{before: before, after: []any{h, key}, results: []any{h.Get(key)}}
	},
	"(net/http.Header).Set": func(rng *rand.Rand) sample {
		h, key := randomHeader(rng)
		value := []string{"", "text/plain", "a, b"}[rng.Intn(3)]
		if h == nil {
			return sample{before: []any{h, key, value}}
		}
		before := snapshot(h, key, value)
		h.Set(key, value)
		return sample{before: before, after: []any{h, key, value}}
	},
	"(net/http.Header).Del": func(rng *rand.Rand) sample {
		h, key := randomHeader(rng)
		before := snapshot(h, key)
		h.Del(key)
		return sample{before: before, after: []any{h, key}}
	},
	"net/http.StatusText": func(rng *rand.Rand) sample {
		code := rng.Intn(3001) - 1000
		return sample{before: []any{code}, after: []any{code}, results: []any{http.StatusText(code)}}
	},
	"(net/url.Values).Get": func(rng *rand.Rand) sample {
		v := url.Values{"a": {"1", "2"}, "b": {}, "%": {""}}
		if rng.Intn(3) == 0 {
			v = nil
		}
		key := []string{"a", "b", "c", "", "%"}[rng.Intn(5)]
		before := snapshot(v, key)
		return sample{before: before, after: []any{v, key}, results: []any{v.Get(key)}}
	},
	"mime.ParseMediaType": func(rng *rand.Rand) sample {
		v := []string{
			"application/json", "text/html; charset=UTF-8", "", "text", "text/", "text/plain extra",
			"form-data; name=a; name=b", "a/b; c", "a/b; c=d;", "A/B; X*0=a; X*1=b", "a/b; x*=utf-8''%41",
			randomText(rng), "a/b; " + randomText(rng),
		}[rng.Intn(13)]
		mediatype, params, err := mime.ParseMediaType(v)
		return sample{before: []any{v}, after: []any{v}, results: []any{mediatype, params, err}}
	},
	"net/http.NewServeMux": func(*rand.Rand) sample {
		return sample{results: []any{http.NewServeMux()}}
	},
	"path.Clean": pathHarness(path.Clean),
	"path.Dir":   pathHarness(path.Dir),
	"path.Base":  pathHarness(path.Base),
	"path.Ext":   pathHarness(path.Ext),
	"path.IsAbs": pathHarness(path.IsAbs),
	"path.Split": func(rng *rand.Rand) sample {
		p := randomPathText(rng)
		dir, file := path.Split(p)
		return sample{before: []any{p}, results: []any{dir, file}}
	},
	"path/filepath.Split": func(rng *rand.Rand) sample {
		p := randomPathText(rng)
		dir, file := filepath.Split(p)
		return sample{before: []any{p}, results: []any{dir, file}}
	},
	"path/filepath.Clean": pathHarness(filepath.Clean),
	"path/filepath.Dir":   pathHarness(filepath.Dir),
	"path/filepath.Base":  pathHarness(filepath.Base),
	"path/filepath.Ext":   pathHarness(filepath.Ext),
	"path/filepath.Rel": func(rng *rand.Rand) sample {
		base, targ := randomPathText(rng), randomPathText(rng)
		rel, err := filepath.Rel(base, targ)
		return sample{before: []any{base, targ}, results: []any{rel, err}}
	},
	"path/filepath.IsAbs":     pathHarness(filepath.IsAbs),
	"path/filepath.FromSlash": pathHarness(filepath.FromSlash),
	"path/filepath.ToSlash":   pathHarness(filepath.ToSlash),
	"path/filepath.IsLocal":   pathHarness(filepath.IsLocal),
	"path/filepath.Match": func(rng *rand.Rand) sample {
		pattern := []string{"*", "*.go", "a?c", "[a-z]*", "[", "[z-a]", "\\", "", randomPathText(rng)}[rng.Intn(9)]
		name := randomPathText(rng)
		matched, err := filepath.Match(pattern, name)
		return sample{before: []any{pattern, name}, results: []any{matched, err}}
	},
	"strings.TrimLeft":   textHarness(func(s, t string) []any { return []any{strings.TrimLeft(s, t)} }),
	"strings.TrimRight":  textHarness(func(s, t string) []any { return []any{strings.TrimRight(s, t)} }),
	"strings.SplitAfter": textHarness(func(s, t string) []any { return []any{strings.SplitAfter(s, t)} }),
	"strings.SplitN": func(rng *rand.Rand) sample {
		s, sep := randomPair(rng)
		n := []int{-2, -1, 0, 1, 2, 3, 10}[rng.Intn(7)]
		return sample{before: []any{s, sep, n}, results: []any{strings.SplitN(s, sep, n)}}
	},
	"strings.SplitAfterN": func(rng *rand.Rand) sample {
		s, sep := randomPair(rng)
		n := []int{-2, -1, 0, 1, 2, 3, 10}[rng.Intn(7)]
		return sample{before: []any{s, sep, n}, results: []any{strings.SplitAfterN(s, sep, n)}}
	},
	"strings.ContainsRune": func(rng *rand.Rand) sample {
		s := []string{utf8Text(rng), "a", ":", "é"}[rng.Intn(4)]
		r := randomCodePoint(rng)
		if rng.Intn(2) == 0 && len(s) > 0 {
			runes := []rune(s)
			r = runes[rng.Intn(len(runes))]
		}
		return sample{before: []any{s, r}, results: []any{strings.ContainsRune(s, r)}}
	},
	"strings.IndexRune": func(rng *rand.Rand) sample {
		s := []string{utf8Text(rng), "a", ":", "é"}[rng.Intn(4)]
		r := randomCodePoint(rng)
		if rng.Intn(2) == 0 && len(s) > 0 {
			runes := []rune(s)
			r = runes[rng.Intn(len(runes))]
		}
		return sample{before: []any{s, r}, results: []any{strings.IndexRune(s, r)}}
	},
	"strings.Trim":        textHarness(func(s, t string) []any { return []any{strings.Trim(s, t)} }),
	"strings.IndexAny":    textHarness(func(s, t string) []any { return []any{strings.IndexAny(s, t)} }),
	"strings.ContainsAny": textHarness(func(s, t string) []any { return []any{strings.ContainsAny(s, t)} }),
	"strings.CutPrefix": textHarness(func(s, t string) []any {
		after, found := strings.CutPrefix(s, t)
		return []any{after, found}
	}),
	"strings.CutSuffix": textHarness(func(s, t string) []any {
		before, found := strings.CutSuffix(s, t)
		return []any{before, found}
	}),
	"strings.ToTitle": func(rng *rand.Rand) sample {
		s := utf8Text(rng)
		return sample{before: []any{s}, results: []any{strings.ToTitle(s)}}
	},
	"strings.NewReader": func(rng *rand.Rand) sample {
		s := utf8Text(rng)
		return sample{before: []any{s}, results: []any{strings.NewReader(s)}}
	},
	"(*strings.Reader).Read": func(rng *rand.Rand) sample {
		r := randomStringsReader(rng)
		b := make([]byte, rng.Intn(8))
		before := snapshot(r, b)
		var n int
		var err error
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			n, err = r.Read(b)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{r, b}, panicked: panicked}
		}
		return sample{before: before, after: []any{r, b}, results: []any{n, err}}
	},
	"(*strings.Reader).Len":        stringsReaderHarness(func(r *strings.Reader) []any { return []any{r.Len()} }),
	"(*strings.Reader).Size":       stringsReaderHarness(func(r *strings.Reader) []any { return []any{r.Size()} }),
	"(*strings.Reader).ReadByte":   stringsReaderHarness(func(r *strings.Reader) []any { c, err := r.ReadByte(); return []any{c, err} }),
	"(*strings.Reader).ReadRune":   stringsReaderHarness(func(r *strings.Reader) []any { ch, sz, err := r.ReadRune(); return []any{ch, sz, err} }),
	"(*strings.Reader).UnreadByte": stringsReaderHarness(func(r *strings.Reader) []any { return []any{r.UnreadByte()} }),
	"(*strings.Reader).UnreadRune": stringsReaderHarness(func(r *strings.Reader) []any { return []any{r.UnreadRune()} }),
	"(*bytes.Reader).Read": func(rng *rand.Rand) sample {
		r := randomBytesReader(rng)
		b := make([]byte, rng.Intn(8))
		before := snapshot(r, b)
		var n int
		var err error
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			n, err = r.Read(b)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{r, b}, panicked: panicked}
		}
		return sample{before: before, after: []any{r, b}, results: []any{n, err}}
	},
	"(*bytes.Reader).Len":        bytesReaderHarness(func(r *bytes.Reader) []any { return []any{r.Len()} }),
	"(*bytes.Reader).Size":       bytesReaderHarness(func(r *bytes.Reader) []any { return []any{r.Size()} }),
	"(*bytes.Reader).ReadByte":   bytesReaderHarness(func(r *bytes.Reader) []any { c, err := r.ReadByte(); return []any{c, err} }),
	"(*bytes.Reader).ReadRune":   bytesReaderHarness(func(r *bytes.Reader) []any { ch, sz, err := r.ReadRune(); return []any{ch, sz, err} }),
	"(*bytes.Reader).UnreadByte": bytesReaderHarness(func(r *bytes.Reader) []any { return []any{r.UnreadByte()} }),
	"(*bytes.Reader).UnreadRune": bytesReaderHarness(func(r *bytes.Reader) []any { return []any{r.UnreadRune()} }),
	"bytes.Compare": bytesPairHarness(func(a, b []byte) []any { return []any{bytes.Compare(a, b)} }),
	"bytes.ContainsRune": func(rng *rand.Rand) sample {
		s := []string{utf8Text(rng), "a", ":", "é"}[rng.Intn(4)]
		b := []byte(s)
		r := randomCodePoint(rng)
		if rng.Intn(2) == 0 && len(s) > 0 {
			runes := []rune(s)
			r = runes[rng.Intn(len(runes))]
		}
		before := snapshot(b, r)
		return sample{before: before, after: []any{b, r}, results: []any{bytes.ContainsRune(b, r)}}
	},
	"bytes.IndexRune": func(rng *rand.Rand) sample {
		s := []string{utf8Text(rng), "a", ":", "é"}[rng.Intn(4)]
		b := []byte(s)
		r := randomCodePoint(rng)
		if rng.Intn(2) == 0 && len(s) > 0 {
			runes := []rune(s)
			r = runes[rng.Intn(len(runes))]
		}
		before := snapshot(b, r)
		return sample{before: before, after: []any{b, r}, results: []any{bytes.IndexRune(b, r)}}
	},
	"bytes.ContainsAny": func(rng *rand.Rand) sample {
		s, chars := randomPair(rng)
		b := []byte(s)
		before := snapshot(b, chars)
		return sample{before: before, after: []any{b, chars}, results: []any{bytes.ContainsAny(b, chars)}}
	},
	"bytes.IndexAny": func(rng *rand.Rand) sample {
		s, chars := randomPair(rng)
		b := []byte(s)
		before := snapshot(b, chars)
		return sample{before: before, after: []any{b, chars}, results: []any{bytes.IndexAny(b, chars)}}
	},
	"bytes.Trim": func(rng *rand.Rand) sample {
		s, cutset := randomPair(rng)
		b := []byte(s)
		before := snapshot(b, cutset)
		return sample{before: before, after: []any{b, cutset}, results: []any{bytes.Trim(b, cutset)}}
	},
	"bytes.TrimLeft": func(rng *rand.Rand) sample {
		s, cutset := randomPair(rng)
		b := []byte(s)
		before := snapshot(b, cutset)
		return sample{before: before, after: []any{b, cutset}, results: []any{bytes.TrimLeft(b, cutset)}}
	},
	"bytes.TrimRight": func(rng *rand.Rand) sample {
		s, cutset := randomPair(rng)
		b := []byte(s)
		before := snapshot(b, cutset)
		return sample{before: before, after: []any{b, cutset}, results: []any{bytes.TrimRight(b, cutset)}}
	},
	"bytes.CutPrefix": bytesPairHarness(func(s, prefix []byte) []any {
		after, found := bytes.CutPrefix(s, prefix)
		return []any{after, found}
	}),
	"bytes.CutSuffix": bytesPairHarness(func(s, suffix []byte) []any {
		b, found := bytes.CutSuffix(s, suffix)
		return []any{b, found}
	}),
	"bytes.ToLower": func(rng *rand.Rand) sample {
		s := []byte(utf8Text(rng))
		before := snapshot(s)
		return sample{before: before, after: []any{s}, results: []any{bytes.ToLower(s)}}
	},
	"bytes.ToUpper": func(rng *rand.Rand) sample {
		s := []byte(utf8Text(rng))
		before := snapshot(s)
		return sample{before: before, after: []any{s}, results: []any{bytes.ToUpper(s)}}
	},
	"bytes.ToTitle": func(rng *rand.Rand) sample {
		s := []byte(utf8Text(rng))
		before := snapshot(s)
		return sample{before: before, after: []any{s}, results: []any{bytes.ToTitle(s)}}
	},
	"bytes.Fields": func(rng *rand.Rand) sample {
		s := []byte(utf8Text(rng))
		before := snapshot(s)
		return sample{before: before, after: []any{s}, results: []any{bytes.Fields(s)}}
	},
	"bytes.Split":      bytesPairHarness(func(s, sep []byte) []any { return []any{bytes.Split(s, sep)} }),
	"bytes.SplitAfter": bytesPairHarness(func(s, sep []byte) []any { return []any{bytes.SplitAfter(s, sep)} }),
	"bytes.SplitN": func(rng *rand.Rand) sample {
		st, sept := randomPair(rng)
		s, sep := []byte(st), []byte(sept)
		n := []int{-2, -1, 0, 1, 2, 3, 10}[rng.Intn(7)]
		before := snapshot(s, sep, n)
		return sample{before: before, after: []any{s, sep, n}, results: []any{bytes.SplitN(s, sep, n)}}
	},
	"bytes.SplitAfterN": func(rng *rand.Rand) sample {
		st, sept := randomPair(rng)
		s, sep := []byte(st), []byte(sept)
		n := []int{-2, -1, 0, 1, 2, 3, 10}[rng.Intn(7)]
		before := snapshot(s, sep, n)
		return sample{before: before, after: []any{s, sep, n}, results: []any{bytes.SplitAfterN(s, sep, n)}}
	},
	"bytes.Clone": func(rng *rand.Rand) sample {
		var b []byte
		if rng.Intn(4) != 0 {
			b = []byte(randomText(rng))
		}
		before := snapshot(b)
		return sample{before: before, after: []any{b}, results: []any{bytes.Clone(b)}}
	},
	"(time.Duration).Microseconds": durationHarness(time.Duration.Microseconds),
	"(time.Duration).Hours":        durationHarness(time.Duration.Hours),
	"(time.Duration).Minutes":      durationHarness(time.Duration.Minutes),
	"(time.Duration).Abs":          durationHarness(time.Duration.Abs),
	"(time.Duration).String":       durationHarness(time.Duration.String),
	"(time.Duration).Round": func(rng *rand.Rand) sample {
		d, m := randomDuration(rng), randomDuration(rng)
		return sample{before: []any{d, m}, results: []any{d.Round(m)}}
	},
	"(time.Duration).Truncate": func(rng *rand.Rand) sample {
		d, m := randomDuration(rng), randomDuration(rng)
		return sample{before: []any{d, m}, results: []any{d.Truncate(m)}}
	},
	"(time.Time).UTC":      timeHarness(time.Time.UTC),
	"(time.Time).Local":    timeHarness(time.Time.Local),
	"(time.Time).Location": timeHarness(time.Time.Location),
	"(time.Time).Zone": func(rng *rand.Rand) sample {
		tm := randomTime(rng)
		before := snapshot(tm)
		name, off := tm.Zone()
		return sample{before: before, after: []any{tm}, results: []any{name, off}}
	},
	"(time.Time).UnixNano":  timeHarness(time.Time.UnixNano),
	"(time.Time).UnixMicro": timeHarness(time.Time.UnixMicro),
	"(time.Time).Truncate": func(rng *rand.Rand) sample {
		tm, d := randomTime(rng), randomDuration(rng)
		before := snapshot(tm, d)
		return sample{before: before, after: []any{tm, d}, results: []any{tm.Truncate(d)}}
	},
	"(time.Time).Round": func(rng *rand.Rand) sample {
		tm, d := randomTime(rng), randomDuration(rng)
		before := snapshot(tm, d)
		return sample{before: before, after: []any{tm, d}, results: []any{tm.Round(d)}}
	},
	"(time.Time).In": func(rng *rand.Rand) sample {
		tm, loc := randomTime(rng), randomLocation(rng)
		if rng.Intn(5) == 0 {
			loc = nil
		}
		before := snapshot(tm, loc)
		var out time.Time
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			out = tm.In(loc)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{tm, loc}, panicked: panicked}
		}
		return sample{before: before, after: []any{tm, loc}, results: []any{out}}
	},
	"time.Parse": func(rng *rand.Rand) sample {
		layout := []string{time.RFC3339, time.RFC3339Nano, "2006-01-02", "15:04:05", "", randomText(rng)}[rng.Intn(6)]
		value := []string{"2026-12-05T15:04:05Z", "2026-12-05", "15:04:05", "bad", "", utf8Text(rng)}[rng.Intn(6)]
		tm, err := time.Parse(layout, value)
		return sample{before: []any{layout, value}, results: []any{tm, err}}
	},
	"time.ParseInLocation": func(rng *rand.Rand) sample {
		layout := []string{time.RFC3339, "2006-01-02", "15:04:05", "", randomText(rng)}[rng.Intn(5)]
		value := []string{"2026-12-05T15:04:05Z", "2026-12-05", "15:04:05", "bad", "", utf8Text(rng)}[rng.Intn(6)]
		loc := randomLocation(rng)
		if rng.Intn(5) == 0 {
			loc = nil
		}
		before := snapshot(layout, value, loc)
		var tm time.Time
		var err error
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			tm, err = time.ParseInLocation(layout, value, loc)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{layout, value, loc}, panicked: panicked}
		}
		return sample{before: before, after: []any{layout, value, loc}, results: []any{tm, err}}
	},
	"time.ParseDuration": func(rng *rand.Rand) sample {
		s := []string{"0", "1s", "-500ms", "2h45m", "1.5us", "1µs", "9999999999999999h", "", "bad", utf8Text(rng)}[rng.Intn(10)]
		d, err := time.ParseDuration(s)
		return sample{before: []any{s}, results: []any{d, err}}
	},
	"time.Sleep": func(rng *rand.Rand) sample {
		d := []time.Duration{-time.Second, -1, 0, time.Nanosecond}[rng.Intn(4)]
		time.Sleep(d)
		return sample{before: []any{d}}
	},
	"math/big.NewInt": func(rng *rand.Rand) sample {
		x := randomInt64(rng)
		return sample{before: []any{x}, results: []any{big.NewInt(x)}}
	},
	"(*math/big.Int).Int64":    bigIntUnaryHarness(func(x *big.Int) any { return x.Int64() }),
	"(*math/big.Int).Uint64":   bigIntUnaryHarness(func(x *big.Int) any { return x.Uint64() }),
	"(*math/big.Int).IsInt64":  bigIntUnaryHarness(func(x *big.Int) any { return x.IsInt64() }),
	"(*math/big.Int).IsUint64": bigIntUnaryHarness(func(x *big.Int) any { return x.IsUint64() }),
	"(*math/big.Int).Sign":     bigIntUnaryHarness(func(x *big.Int) any { return x.Sign() }),
	"(*math/big.Int).BitLen":   bigIntUnaryHarness(func(x *big.Int) any { return x.BitLen() }),
	"(*math/big.Int).Cmp":      bigIntBinaryHarness(func(x, y *big.Int) any { return x.Cmp(y) }),
	"(*math/big.Int).CmpAbs":   bigIntBinaryHarness(func(x, y *big.Int) any { return x.CmpAbs(y) }),
	"regexp.Compile": func(rng *rand.Rand) sample {
		// A pattern that compiles, one that does not parse, one with a
		// repeat past the limit, and one nested too deep.
		expr := []string{"a+b", "^x$", "(a)(b)?", "[a-z]+", "", ".*", "é|世", "(", "a{1001}", "[z-a]", "\\q", "x**",
			strings.Repeat("(", 1001) + strings.Repeat(")", 1001), "(?P<n>a)"}[rng.Intn(14)]
		re, err := regexp.Compile(expr)
		return sample{before: []any{expr}, results: []any{re, err}}
	},
	// The entries of MustCompile claim only what holds when it returns;
	// TestMustCompilePanics holds that it does not return on a pattern
	// that does not compile.
	"regexp.MustCompile": func(rng *rand.Rand) sample {
		expr := []string{"a+b", "^x$", "(a)(b)?", "[a-z]+", "", ".*", "é|世", "(?P<n>a)"}[rng.Intn(8)]
		return sample{before: []any{expr}, results: []any{regexp.MustCompile(expr)}}
	},
	"regexp.MustCompilePOSIX": func(rng *rand.Rand) sample {
		expr := []string{"a+b", "^x$", "(a)(b)?", "[a-z]+", "", ".*", "é|世"}[rng.Intn(7)]
		return sample{before: []any{expr}, results: []any{regexp.MustCompilePOSIX(expr)}}
	},
	"(*regexp.Regexp).MatchString": func(rng *rand.Rand) sample {
		re, s := randomRegexp(rng), utf8Text(rng)
		before := snapshot(re, s)
		if re == nil {
			return sample{before: before, after: []any{re, s}}
		}
		return sample{before: before, after: []any{re, s}, results: []any{re.MatchString(s)}}
	},
	"(*regexp.Regexp).Match": func(rng *rand.Rand) sample {
		re, b := randomRegexp(rng), roomyBytes(rng)
		before := snapshot(re, b)
		if re == nil {
			return sample{before: before, after: []any{re, b}}
		}
		return sample{before: before, after: []any{re, b}, results: []any{re.Match(b)}}
	},
	"(*regexp.Regexp).FindString": func(rng *rand.Rand) sample {
		re, s := randomRegexp(rng), utf8Text(rng)
		before := snapshot(re, s)
		if re == nil {
			return sample{before: before, after: []any{re, s}}
		}
		return sample{before: before, after: []any{re, s}, results: []any{re.FindString(s)}}
	},
	"(*regexp.Regexp).FindStringSubmatch": func(rng *rand.Rand) sample {
		re, s := randomRegexp(rng), utf8Text(rng)
		before := snapshot(re, s)
		if re == nil {
			return sample{before: before, after: []any{re, s}}
		}
		return sample{before: before, after: []any{re, s}, results: []any{re.FindStringSubmatch(s)}}
	},
	"unicode/utf8.RuneCountInString": func(rng *rand.Rand) sample {
		s := randomText(rng)
		return sample{before: []any{s}, results: []any{utf8.RuneCountInString(s)}}
	},
}

// utf8Text returns text whose bytes are each kind UTF-8 has: ASCII, valid
// encodings of two, three, and four bytes, U+FFFD itself, and invalid
// ones: a lone continuation byte, an overlong encoding, an encoded
// surrogate, one past MaxRune, a truncated encoding, and 0xC0, 0xC1, and
// 0xF5 to 0xFF.
func utf8Text(rng *rand.Rand) string {
	pieces := []string{"a", " ", "\x7f", "é", "世", "\U0001F600", "\U0010FFFF", "\uFFFD", "\x80", "\xc0\x80", "\xc1\xbf",
		"\xed\xa0\x80", "\xf4\x90\x80\x80", "\xe4\xb8", "\xf5", "\xff", "\u0085", "\u00a0"}
	var text strings.Builder
	for range rng.Intn(5) {
		text.WriteString(pieces[rng.Intn(len(pieces))])
	}
	return text.String()
}

// roomyBytes returns random text as a slice that has spare capacity half
// the time, so that an append writes in place or into new memory.
func roomyBytes(rng *rand.Rand) []byte {
	text := randomText(rng)
	p := make([]byte, len(text), len(text)+rng.Intn(2)*rng.Intn(70))
	copy(p, text)
	return p
}

// randomCodePoint returns a value of a rune at the edges of what UTF-8
// encodes, or at random.
func randomCodePoint(rng *rand.Rand) rune {
	edges := []rune{-1 << 31, -2, -1, 0, 0x7f, 0x80, 0x7ff, 0x800, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff, 0x110000, 1<<31 - 1}
	if rng.Intn(2) == 0 {
		return edges[rng.Intn(len(edges))]
	}
	return rune(rng.Intn(0x110010)) - 8
}

// runePredicate returns a harness that calls a predicate of package unicode
// on every value from -2 to 300 in turn, and then on random code points.
func runePredicate(predicate func(rune) bool) func(rng *rand.Rand) sample {
	next := rune(-2)
	return func(rng *rand.Rand) sample {
		r := next
		if next <= 300 {
			next++
		} else {
			r = randomCodePoint(rng)
		}
		return sample{before: []any{r}, results: []any{predicate(r)}}
	}
}

// runeTransform returns a harness that calls a rune-to-rune mapping of
// package unicode on every value from -2 to 300 in turn, and then on random
// code points.
func runeTransform(transform func(rune) rune) func(rng *rand.Rand) sample {
	next := rune(-2)
	return func(rng *rand.Rand) sample {
		r := next
		if next <= 300 {
			next++
		} else {
			r = randomCodePoint(rng)
		}
		return sample{before: []any{r}, results: []any{transform(r)}}
	}
}

// randomLiteral returns a quoted literal of each form, with escapes,
// invalid bytes, and carriage returns, or text that is no literal.
func randomLiteral(rng *rand.Rand) string {
	body := utf8Text(rng) + []string{"", "\\n", "\\x41", "\\u00e9", "\\U0001F600", "\\'", "\\q", "\r"}[rng.Intn(8)]
	switch rng.Intn(6) {
	case 0:
		return "`" + body + "`"
	case 1:
		return "'" + body + "'"
	case 2:
		return []string{"", "\"", "'", "`", "\"\"x", "'ab'", "''"}[rng.Intn(7)]
	case 3:
		return strconv.Quote(body)
	}
	return "\"" + body + "\""
}

// numeralEdges are the edges of each bit size, signed and unsigned, and a
// number past each by one.
var numeralEdges = []string{"-128", "127", "-129", "128", "255", "256", "-32768", "32767", "-32769", "32768", "65535", "65536",
	"-2147483648", "2147483647", "-2147483649", "2147483648", "4294967295", "4294967296",
	"-9223372036854775808", "9223372036854775807", "-9223372036854775809", "9223372036854775808",
	"18446744073709551615", "18446744073709551616"}

// numeralHarness returns a harness for ParseInt or ParseUint that parses
// each edge in base 10 at each bit size the documentation names in turn,
// and then random numerals in random bases and bit sizes.
func numeralHarness(parse func(s string, base, bitSize int) []any) func(rng *rand.Rand) sample {
	next := 0
	return func(rng *rand.Rand) sample {
		// Digits of each base, with signs, prefixes, and underscores,
		// numbers past every bit size, and text that is no number, in a
		// base that ParseInt accepts, mostly 10, or one it does not, and a
		// bit size it names, mostly, or another.
		sign := []string{"", "", "-", "+"}[rng.Intn(4)]
		digits := []string{"0", "7", "127", "128", "255", "256", "32767", "32768", "65535", "65536", "2147483647", "2147483648",
			"4294967295", "4294967296", "9223372036854775807", "9223372036854775808", "18446744073709551615", "18446744073709551616",
			"99999999999999999999999", "0x7f", "0b101", "0o17", "017", "1_000", "z", "ff", ""}[rng.Intn(27)]
		s, base, bitSize := sign+digits, []int{10, 10, 10, 0, 0, 2, 8, 16, 36, 1, 37, -1}[rng.Intn(12)], []int{0, 8, 16, 32, 64, 0, 8, 16, 32, 64, 7, -1, 65}[rng.Intn(13)]
		if next < 5*len(numeralEdges) {
			s, base, bitSize = numeralEdges[next/5], 10, []int{0, 8, 16, 32, 64}[next%5]
			next++
		}
		return sample{before: []any{s, base, bitSize}, results: parse(s, base, bitSize)}
	}
}

// randomInt64 returns an int64 at an edge or at random.
func randomInt64(rng *rand.Rand) int64 {
	edges := []int64{math.MinInt64, math.MinInt64 + 1, -1, 0, 1, 9, 10, 35, 36, math.MaxInt64}
	if rng.Intn(2) == 0 {
		return edges[rng.Intn(len(edges))]
	}
	return int64(rng.Uint64())
}

// randomFloat returns a float at an edge or at random.
func randomFloat(rng *rand.Rand) float64 {
	edges := []float64{0, math.Copysign(0, -1), 1, -1, 0.5, -2.5, math.Inf(1), math.Inf(-1), math.NaN(), math.MaxFloat64, math.SmallestNonzeroFloat64}
	if rng.Intn(2) == 0 {
		return edges[rng.Intn(len(edges))]
	}
	return math.Float64frombits(rng.Uint64())
}

// randomFormatFloat includes the signed extremes (-SmallestNonzeroFloat64 and
// -MaxFloat64) that produce the longest outputs of FormatFloat and AppendFloat.
func randomFormatFloat(rng *rand.Rand) float64 {
	edges := []float64{0, math.Copysign(0, -1), 1, -1, math.Inf(1), math.Inf(-1), math.NaN(),
		math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64,
		math.MaxFloat32, -math.MaxFloat32, math.SmallestNonzeroFloat32, -math.SmallestNonzeroFloat32}
	if rng.Intn(2) == 0 {
		return edges[rng.Intn(len(edges))]
	}
	return randomFloat(rng)
}

// floatHarness calls a function of package math of one float.
func floatHarness(f func(float64) float64) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		x := randomFloat(rng)
		return sample{before: []any{x}, results: []any{f(x)}}
	}
}

// floatPairHarness calls a function of package math of two floats.
func floatPairHarness(f func(float64, float64) float64) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		x, y := randomFloat(rng), randomFloat(rng)
		return sample{before: []any{x, y}, results: []any{f(x, y)}}
	}
}

// randomLocation returns UTC, Local, a zone loaded from the system's
// database, or a fixed zone at an edge of its offset.
func randomLocation(rng *rand.Rand) *time.Location {
	switch rng.Intn(5) {
	case 0:
		return time.UTC
	case 1:
		return time.Local
	case 2:
		if loc, err := time.LoadLocation("America/New_York"); err == nil {
			return loc
		}
		return time.UTC
	}
	return time.FixedZone("edge", []int{math.MinInt32, math.MaxInt32, -1, 0, 3600 * 14}[rng.Intn(5)])
}

// randomCalendarInt returns a field of a date at an edge, outside its
// usual range, or at random.
func randomCalendarInt(rng *rand.Rand) int {
	edges := []int{math.MinInt, math.MinInt / 2, -1 << 40, -400, -1, 0, 1, 12, 13, 28, 31, 32, 59, 60, 366, 1e9, 1 << 40, math.MaxInt / 2, math.MaxInt}
	if rng.Intn(2) == 0 {
		return edges[rng.Intn(len(edges))]
	}
	return rng.Intn(4000) - 2000
}

// randomDuration returns a duration at an edge or at random.
func randomDuration(rng *rand.Rand) time.Duration {
	return time.Duration(randomInt64(rng))
}

// randomTime returns the zero Time, the time now, a time from time.Unix
// over all of int64 or from time.Date with fields outside their ranges,
// in a random location.
func randomTime(rng *rand.Rand) time.Time {
	loc := randomLocation(rng)
	switch rng.Intn(6) {
	case 0:
		return time.Time{}
	case 5:
		// The last instant of a year, leap or not, and of a month of 31
		// days, in a zone that may move it to another day.
		year := []int{2024, 2023, 2000, 1900, 1, 0, -4}[rng.Intn(7)]
		return time.Date(year, time.Month([]int{12, 1, 2, 3}[rng.Intn(4)]), []int{31, 29, 28, 1}[rng.Intn(4)], 23, 59, 59, 999999999, loc)
	case 1:
		return time.Now().In(loc)
	case 2:
		return time.Date(randomCalendarInt(rng), time.Month(randomCalendarInt(rng)), randomCalendarInt(rng),
			randomCalendarInt(rng), randomCalendarInt(rng), randomCalendarInt(rng), randomCalendarInt(rng), loc)
	}
	return time.Unix(randomInt64(rng), randomInt64(rng)).In(loc)
}

// timeHarness calls a method of time.Time that takes nothing.
func timeHarness[R any](method func(time.Time) R) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		t := randomTime(rng)
		before := snapshot(t)
		return sample{before: before, after: []any{t}, results: []any{method(t)}}
	}
}

// timePairHarness calls a method of time.Time that takes another time.
func timePairHarness[R any](method func(time.Time, time.Time) R) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		t, u := randomTime(rng), randomTime(rng)
		if rng.Intn(4) == 0 {
			u = t
		}
		before := snapshot(t, u)
		return sample{before: before, after: []any{t, u}, results: []any{method(t, u)}}
	}
}

// durationHarness calls a method of time.Duration.
func durationHarness[R any](method func(time.Duration) R) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		d := randomDuration(rng)
		return sample{before: []any{d}, results: []any{method(d)}}
	}
}

// randomPath returns a name in a directory of its own in scratch, made
// for each call: a file with data, an empty file, one nobody may read or
// write, a directory, one nobody may write in, a missing name, a name
// below a file, a name with a NUL byte, a component too long for the
// system, and a FIFO with a reader and a writer kept open, so that
// opening it does not wait.
func randomPath(rng *rand.Rand) string {
	dir, err := os.MkdirTemp(scratch, "path")
	if err != nil {
		panic(err)
	}
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	data, empty, locked := filepath.Join(dir, "data"), filepath.Join(dir, "empty"), filepath.Join(dir, "locked")
	must(os.WriteFile(data, []byte("some data\n"), 0o600))
	must(os.WriteFile(empty, nil, 0o600))
	must(os.WriteFile(locked, []byte("x"), 0o000))
	sub, closed := filepath.Join(dir, "sub"), filepath.Join(dir, "closed")
	must(os.Mkdir(sub, 0o700))
	must(os.Mkdir(closed, 0o500))
	fifo := filepath.Join(dir, "fifo")
	must(syscall.Mkfifo(fifo, 0o600))
	reader, err := os.OpenFile(fifo, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	must(err)
	writer, err := os.OpenFile(fifo, os.O_WRONLY, 0)
	must(err)
	keptOpen = append(keptOpen, reader, writer)
	return []string{data, empty, locked, sub, filepath.Join(closed, "new"), filepath.Join(dir, "missing"),
		filepath.Join(data, "below"), filepath.Join(dir, "a\x00b"), filepath.Join(dir, strings.Repeat("n", 300)), fifo,
		filepath.Join(dir, "new")}[rng.Intn(11)]
}

// keptOpen holds files the harnesses keep open for the rest of a run.
var keptOpen []*os.File

// randomFile returns a file of each kind a caller may hand over: opened
// for reading, for writing, or both, at its end, closed, nil, a directory,
// the ends of a pipe, a pipe whose reader is closed, and a pipe with a
// deadline that has passed.
// closedFiles holds the files randomFile closed itself.
var closedFiles = map[*os.File]bool{}

// openFile is the ghost of the states of a file that os.Open or os.Create
// returned: Close has not been called on it.
func openFile(name, state string, primed bool) (bool, bool) {
	return false, name == "result1" && state == "closed"
}

func randomFile(rng *rand.Rand) *os.File {
	name := filepath.Join(scratch, fmt.Sprintf("file%d", rng.Int63()))
	if err := os.WriteFile(name, []byte("contents of a file\n"), 0o600); err != nil {
		panic(err)
	}
	open := func(flag int) *os.File {
		f, err := os.OpenFile(name, flag, 0)
		if err != nil {
			panic(err)
		}
		keptOpen = append(keptOpen, f)
		return f
	}
	pipe := func() (*os.File, *os.File) {
		r, w, err := os.Pipe()
		if err != nil {
			panic(err)
		}
		keptOpen = append(keptOpen, r, w)
		return r, w
	}
	switch rng.Intn(11) {
	case 0:
		return open(os.O_RDONLY)
	case 1:
		return open(os.O_WRONLY)
	case 2:
		return open(os.O_RDWR | os.O_APPEND)
	case 3:
		f := open(os.O_RDONLY)
		if _, err := f.Seek(0, io.SeekEnd); err != nil {
			panic(err)
		}
		return f
	case 4:
		f := open(os.O_RDWR)
		f.Close()
		closedFiles[f] = true
		return f
	case 5:
		return nil
	case 6:
		f, err := os.Open(scratch)
		if err != nil {
			panic(err)
		}
		keptOpen = append(keptOpen, f)
		return f
	case 7:
		r, w := pipe()
		if _, err := w.Write([]byte("piped")); err != nil {
			panic(err)
		}
		return r
	case 8:
		r, w := pipe()
		r.Close()
		return w
	case 9:
		r, w := pipe()
		if rng.Intn(2) == 0 {
			r.SetDeadline(time.Now().Add(-time.Second))
			return r
		}
		w.SetDeadline(time.Now().Add(-time.Second))
		return w
	}
	_, w := pipe()
	return w
}

// randomEnvKey returns the name of an environment variable that the
// harness has set, to something or to nothing, that it has not, or one
// that cannot be a name.
func randomEnvKey(rng *rand.Rand) string {
	os.Setenv("VEGO_HARNESS_SET", "a value")
	os.Setenv("VEGO_HARNESS_EMPTY", "")
	return []string{"VEGO_HARNESS_SET", "VEGO_HARNESS_EMPTY", "VEGO_HARNESS_UNSET", "", "A=B", "a\x00b", "PATH"}[rng.Intn(7)]
}

// inWorkingDirectory runs a call in a working directory of its own, with
// $PWD naming it, naming another directory, or not set, and at times a
// directory that has been removed, and then goes back.
func inWorkingDirectory[R any](rng *rand.Rand, call func() (R, error)) (R, error) {
	saved, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	savedPWD, hadPWD := os.LookupEnv("PWD")
	defer func() {
		if err := os.Chdir(saved); err != nil {
			panic(err)
		}
		if hadPWD {
			os.Setenv("PWD", savedPWD)
		} else {
			os.Unsetenv("PWD")
		}
	}()
	dir, err := os.MkdirTemp(scratch, "wd")
	if err != nil {
		panic(err)
	}
	if err := os.Chdir(dir); err != nil {
		panic(err)
	}
	switch rng.Intn(4) {
	case 0:
		os.Setenv("PWD", dir)
	case 1:
		os.Setenv("PWD", scratch)
	case 2:
		os.Unsetenv("PWD")
	case 3:
		os.Remove(dir)
	}
	return call()
}

// randomRequest returns a request that a ServeMux matched against a
// pattern with wildcards, one that it matched against a pattern without,
// one that no pattern matched, and one with a path value set by
// SetPathValue, with the name of a wildcard of its pattern, of none, or
// empty. Its Body, GetBody, and context hold code of their own.
func randomRequest(rng *rand.Rand) (*http.Request, string) {
	name := []string{"id", "rest", "missing", ""}[rng.Intn(4)]
	target := []string{"/items/7/a/b", "/items/x/", "/plain", "/nowhere"}[rng.Intn(4)]
	request := httptest.NewRequest("POST", target, strings.NewReader("a body"))
	request.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("a body")), nil }
	if rng.Intn(4) == 0 {
		request.SetPathValue("other", "set")
		return request, []string{"other", name}[rng.Intn(2)]
	}
	var matched *http.Request
	mux := http.NewServeMux()
	keep := func(_ http.ResponseWriter, r *http.Request) { matched = r }
	mux.HandleFunc("/items/{id}/{rest...}", keep)
	mux.HandleFunc("/plain", keep)
	mux.ServeHTTP(httptest.NewRecorder(), request)
	if matched == nil {
		return request, name
	}
	return matched, name
}

// randomQuery returns the query of a URL: empty, keys with values and
// without, repeated keys, escapes valid and not, a semicolon, and the worst
// shape for the slice of one key, "a&a&a...".
func randomQuery(rng *rand.Rand) string {
	switch rng.Intn(6) {
	case 0:
		return ""
	case 1:
		return "a=1&b=2&a=3"
	case 2:
		return "x=%41%42&y=%zz&z=1;2&=&&k"
	case 3:
		return strings.Repeat("a&", rng.Intn(3000)) + "a"
	case 4:
		return "tag=" + strings.Repeat("t", rng.Intn(100))
	}
	return "q=" + url.QueryEscape(randomPathText(rng)) + "&p=%2F"
}

// randomHeader returns a header with canonical keys, one that is empty,
// or nil, and a key in another case, a key it lacks, or an empty key.
func randomHeader(rng *rand.Rand) (http.Header, string) {
	key := []string{"Content-Type", "content-type", "X-Missing", "", "x-many"}[rng.Intn(5)]
	switch rng.Intn(4) {
	case 0:
		return nil, key
	case 1:
		return http.Header{}, key
	}
	return http.Header{"Content-Type": {"text/html", "text/plain"}, "X-Many": {"1", "2", "3"}, "Empty": {}}, key
}

// randomPathText returns a path of the kinds code cleans and splits:
// empty, rooted, relative, with dots, doubled and trailing slashes, a
// colon in its first element, a volume of Windows, and an extension.
func randomPathText(rng *rand.Rand) string {
	pieces := []string{"", "/", "a", "b.go", "..", ".", "/", "//", "c:", "a:b", "C:\\", ".tar.gz", "\\", "é"}
	var b strings.Builder
	for range rng.Intn(6) {
		b.WriteString(pieces[rng.Intn(len(pieces))])
	}
	return b.String()
}

// pathHarness calls a function of package path or path/filepath of one
// path.
func pathHarness[R any](f func(string) R) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		p := randomPathText(rng)
		return sample{before: []any{p}, results: []any{f(p)}}
	}
}

// randomRegexp returns a compiled expression, or nil.
func randomRegexp(rng *rand.Rand) *regexp.Regexp {
	if rng.Intn(8) == 0 {
		return nil
	}
	return regexp.MustCompile([]string{"a+b", "^x$", "(a)(b)?", "[a-z]+", "", ".*", "é|世", "(?P<n>a)|(b)"}[rng.Intn(8)])
}

// randomByte returns a byte that random text holds at times: a letter, a
// space, the lead byte of a multi-byte character, or an invalid one.
func randomByte(rng *rand.Rand) byte {
	return "aB \t\xc3\xe4\xff,"[rng.Intn(8)]
}

// randomPair returns a text and a second one that is, at random, a piece,
// a prefix, or a suffix of it, the text itself, empty, other text, or
// longer than it.
func randomPair(rng *rand.Rand) (string, string) {
	s := randomText(rng)
	i := rng.Intn(len(s) + 1)
	j := i + rng.Intn(len(s)-i+1)
	return s, []string{s[i:j], s[:j], s[i:], s, "", randomText(rng), s + "a"}[rng.Intn(7)]
}

// randomReplacement returns what a replacement puts in place of old: old
// itself, nothing, or other text.
func randomReplacement(rng *rand.Rand, old string) string {
	return []string{old, "", "x", randomText(rng)}[rng.Intn(4)]
}

// foldPair returns a text and one that is, at random, the same, the same
// in another case, with the Kelvin sign that folds to k, or another pair.
func foldPair(rng *rand.Rand) (string, string) {
	s, t := randomPair(rng)
	switch rng.Intn(4) {
	case 0:
		t = strings.ToUpper(s)
	case 1:
		t = strings.ToLower(s)
	case 2:
		s, t = s+"k", s+"\u212a"
	}
	return s, t
}

// textHarness calls a function of package strings on a pair of texts.
func textHarness(call func(s, t string) []any) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		s, t := randomPair(rng)
		return sample{before: []any{s, t}, results: call(s, t)}
	}
}

// bytesPairHarness calls a function of package bytes on a pair of slices
// that share no memory, as verified code passes them.
func bytesPairHarness(call func(s, t []byte) []any) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		text, other := randomPair(rng)
		s, t := []byte(text), []byte(other)
		before := snapshot(s, t)
		return sample{before: before, after: []any{s, t}, results: call(s, t)}
	}
}

// snapped is an argument as a harness saw it before a call: a copy that
// the formulas read, and a print of all the memory it reaches, which the
// check of what an entry's modifies leaves out compares with the print of
// the argument after the call.
type snapped struct {
	value any
	print string
	// codePrint is the print with every interface value and function
	// value inside left opaque, which is what a parameter under runs is
	// compared by: what its code writes is that code's own.
	codePrint string
}

// snapshot returns the arguments of a call as they are before it: each a
// copy, of the elements of a slice up to its length and of the entries of
// readsWritten reports whether a requires under calls names a parameter of
// the function that its modifies lists, or uses old: what it reads of it
// differs between the call of the function and the calls of what it was
// handed.
func readsWritten(fn *funcInfo, cb *callback) bool {
	written := map[string]bool{}
	for _, m := range fn.modifies {
		written[m.name] = true
	}
	found := false
	for _, c := range cb.requires {
		c.node.Walk(func(n *logic.Node) {
			found = found || (n.Kind == logic.NIdent && written[n.Name]) || (n.Kind == logic.NCall && n.Name == "old")
		})
	}
	return found
}

// a map, with a print of everything it reaches.
func snapshot(args ...any) []any {
	before := make([]any, len(args))
	for i, arg := range args {
		value := arg
		switch v := reflect.ValueOf(arg); {
		case v.Kind() == reflect.Slice && !v.IsNil():
			copied := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
			reflect.Copy(copied, v)
			value = copied.Interface()
		case v.Kind() == reflect.Map && !v.IsNil():
			copied := reflect.MakeMapWithSize(v.Type(), v.Len())
			for iter := v.MapRange(); iter.Next(); {
				copied.SetMapIndex(iter.Key(), iter.Value())
			}
			value = copied.Interface()
		}
		before[i] = snapped{value: value, print: fingerprint(arg), codePrint: printOf(arg, true, true)}
	}
	return before
}

// fingerprint prints a value and all the memory it reaches: the elements
// of a slice up to its capacity, the entries of a map, what a pointer or an
// interface value refers to, and the fields of a struct, exported or not,
// with the address of each array and object, so that a write anywhere in
// it, or a pointer that now refers elsewhere, changes the print.
func fingerprint(arg any) string { return printOf(arg, true, false) }

// printOf is fingerprint, with the addresses of arrays and objects left out
// unless addresses is set, so that two copies of a value print the same,
// and with each interface value and function value inside printed as its
// dynamic type and address alone when opaqueCode is set.
func printOf(arg any, addresses, opaqueCode bool) string {
	var b strings.Builder
	address := func(format string, p uintptr) {
		if addresses {
			fmt.Fprintf(&b, format, p)
		}
	}
	// An object is known by its address and its type: a struct and its
	// first field share an address.
	type object struct {
		at  uintptr
		typ reflect.Type
	}
	seen := map[object]bool{}
	var walk func(v reflect.Value, depth int)
	walk = func(v reflect.Value, depth int) {
		if depth > 20 {
			panic(fmt.Sprintf("%T reaches memory deeper than a print follows", arg))
		}
		switch v.Kind() {
		case reflect.Invalid:
			b.WriteString("nil ")
		case reflect.Bool:
			fmt.Fprintf(&b, "%v ", v.Bool())
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			fmt.Fprintf(&b, "%d ", v.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			fmt.Fprintf(&b, "%d ", v.Uint())
		case reflect.Float32, reflect.Float64:
			fmt.Fprintf(&b, "%x ", math.Float64bits(v.Float()))
		case reflect.Complex64, reflect.Complex128:
			fmt.Fprintf(&b, "%v ", v.Complex())
		case reflect.String:
			fmt.Fprintf(&b, "%q ", v.String())
		case reflect.Pointer:
			if v.IsNil() {
				b.WriteString("nil ")
				return
			}
			address("*%x ", v.Pointer())
			if at := (object{v.Pointer(), v.Type()}); !seen[at] {
				seen[at] = true
				walk(v.Elem(), depth+1)
			}
		case reflect.UnsafePointer, reflect.Func, reflect.Chan:
			b.WriteString(v.Kind().String())
			address(" %x ", v.Pointer())
		case reflect.Slice:
			if v.IsNil() {
				b.WriteString("nil[] ")
				return
			}
			address("[%x ", v.Pointer())
			fmt.Fprintf(&b, "[%d %d: ", v.Len(), v.Cap())
			whole := v.Slice3(0, v.Cap(), v.Cap())
			for k := range whole.Len() {
				walk(whole.Index(k), depth+1)
			}
			b.WriteString("] ")
		case reflect.Array:
			for k := range v.Len() {
				walk(v.Index(k), depth+1)
			}
		case reflect.Map:
			if v.IsNil() {
				b.WriteString("nil{} ")
				return
			}
			address("{%x ", v.Pointer())
			b.WriteString("{ ")
			keys := v.MapKeys()
			// The keys are ordered by their prints, which call none of
			// their methods.
			slices.SortFunc(keys, func(x, y reflect.Value) int {
				return strings.Compare(printOf(x.Interface(), false, false), printOf(y.Interface(), false, false))
			})
			for _, key := range keys {
				walk(key, depth+1)
				walk(v.MapIndex(key), depth+1)
			}
			b.WriteString("} ")
		case reflect.Struct:
			for k := range v.NumField() {
				walk(v.Field(k), depth+1)
			}
		case reflect.Interface:
			if opaqueCode && depth > 0 {
				// The code an interface value holds is its dynamic type
				// and, for a pointer, the address; a value of another
				// kind is printed with the code inside it opaque.
				if v.IsNil() {
					b.WriteString("nil ")
					return
				}
				fmt.Fprintf(&b, "%v ", v.Elem().Type())
				if v.Elem().Kind() == reflect.Pointer {
					address("%x ", v.Elem().Pointer())
					return
				}
			}
			walk(v.Elem(), depth+1)
		}
	}
	walk(reflect.ValueOf(arg), 0)
	return b.String()
}

// reach returns where the memory that values reach lies, as extents from
// start up to end: the array of every slice up to its capacity and every
// object a pointer refers to, at any depth. A slice of capacity zero
// reaches no memory.
func reach(values ...any) [][2]uintptr {
	var extents [][2]uintptr
	seen := map[[2]uintptr]bool{}
	var walk func(v reflect.Value, depth int)
	walk = func(v reflect.Value, depth int) {
		if depth > 20 {
			panic("a value reaches memory deeper than reach follows")
		}
		switch v.Kind() {
		case reflect.Pointer:
			if v.IsNil() {
				return
			}
			extent := [2]uintptr{v.Pointer(), v.Pointer() + max(v.Type().Elem().Size(), 1)}
			if !seen[extent] {
				seen[extent] = true
				extents = append(extents, extent)
				walk(v.Elem(), depth+1)
			}
		case reflect.Slice:
			if v.Cap() == 0 {
				return
			}
			extent := [2]uintptr{v.Pointer(), v.Pointer() + uintptr(v.Cap())*v.Type().Elem().Size()}
			if !seen[extent] {
				seen[extent] = true
				extents = append(extents, extent)
				whole := v.Slice3(0, v.Cap(), v.Cap())
				for k := range whole.Len() {
					walk(whole.Index(k), depth+1)
				}
			}
		case reflect.Array:
			for k := range v.Len() {
				walk(v.Index(k), depth+1)
			}
		case reflect.Map:
			if v.IsNil() {
				return
			}
			extent := [2]uintptr{v.Pointer(), v.Pointer() + 1}
			if !seen[extent] {
				seen[extent] = true
				extents = append(extents, extent)
				for iter := v.MapRange(); iter.Next(); {
					walk(iter.Key(), depth+1)
					walk(iter.Value(), depth+1)
				}
			}
		case reflect.Struct:
			for k := range v.NumField() {
				walk(v.Field(k), depth+1)
			}
		case reflect.Interface:
			walk(v.Elem(), depth+1)
		}
	}
	for _, value := range values {
		walk(reflect.ValueOf(value), 0)
	}
	return extents
}

func randomInts(rng *rand.Rand) []int {
	values := make([]int, rng.Intn(6))
	for i := range values {
		values[i] = rng.Intn(9) - 4
	}
	return values
}

// randomText returns a short string that may contain spaces, upper and lower
// case letters, multi-byte characters, and invalid UTF-8.
func randomText(rng *rand.Rand) string {
	pieces := []string{"a", "B", " ", "ab", "é", "ß", "\xff", "\t", "世"}
	var text strings.Builder
	for range rng.Intn(5) {
		text.WriteString(pieces[rng.Intn(len(pieces))])
	}
	return text.String()
}

// randomFormat returns a format of the kinds code passes to Printf: verbs
// with flags, widths, precisions, and indices, too few or too many for the
// operands, and bad verbs.
func randomFormat(rng *rand.Rand) string {
	parts := []string{"x", " ", "%v", "%+v", "%#v", "%s", "%q", "%x", "% #x", "%d", "%5.2f", "%T", "%p", "%[1]v", "%[2]d", "%*d", "%-8q", "%z", "%w", "%%", "%!"}
	var b strings.Builder
	for range rng.Intn(6) {
		b.WriteString(parts[rng.Intn(len(parts))])
	}
	return b.String()
}

// randomOperands returns values that vego lets code format: numbers,
// booleans, strings, slices of them, plain structs, nil, and errors of
// known origin.
func randomOperands(rng *rand.Rand) []any {
	type pair struct {
		A int
		b string
	}
	values := []any{0, -1, 1 << 62, uint8(200), true, "", "text", "\xff\x00", 2.5, []int{1, 2}, []string{"a", ""}, []byte("hi"),
		pair{3, "x"}, []pair{{1, "y"}}, nil, errors.New("made"), fmt.Errorf("wrapped: %w", io.EOF)}
	operands := make([]any, rng.Intn(5))
	for i := range operands {
		operands[i] = values[rng.Intn(len(values))]
	}
	return operands
}

// randomWriter returns a writer from the standard library: a buffer, a
// writer that discards, or a file in scratch.
func randomWriter(rng *rand.Rand) io.Writer {
	switch rng.Intn(3) {
	case 0:
		return &bytes.Buffer{}
	case 1:
		return io.Discard
	}
	file, err := os.CreateTemp(scratch, "out")
	if err != nil {
		panic(err)
	}
	return file
}

// toScratch runs a call that writes to standard output with standard
// output set to a file in scratch.
func toScratch(call func()) {
	file, err := os.CreateTemp(scratch, "stdout")
	if err != nil {
		panic(err)
	}
	defer func() { _ = file.Close() }()
	saved := os.Stdout
	os.Stdout = file
	defer func() { os.Stdout = saved }()
	call()
}

// toLogBuffer runs a call that writes to the standard logger with its
// output set to a buffer.
func toLogBuffer(call func()) {
	saved := log.Writer()
	log.SetOutput(&bytes.Buffer{})
	defer log.SetOutput(saved)
	call()
}

// randomElements returns elements of a path, all empty about a fifth of
// the time.
func randomElements(rng *rand.Rand) []string {
	parts := []string{"", "a", "b/c", "..", "/", "./d"}
	elem := make([]string, rng.Intn(4))
	for i := range elem {
		elem[i] = parts[rng.Intn(len(parts))]
		if rng.Intn(5) == 0 {
			elem[i] = ""
		}
	}
	return elem
}

// scratch is the directory the harnesses that touch files work in, made
// afresh for each run of the test.
var scratch string

// shippedVariables are the error variables the shipped contracts may name,
// by key, with their values. A contract that names another fails the test
// until it is added here.
var shippedVariables = map[string]error{
	"strconv.ErrSyntax":           strconv.ErrSyntax,
	"strconv.ErrRange":            strconv.ErrRange,
	"io.EOF":                      io.EOF,
	"io/fs.ErrNotExist":           fs.ErrNotExist,
	"context.Canceled":            context.Canceled,
	"context.DeadlineExceeded":    context.DeadlineExceeded,
	"path/filepath.ErrBadPattern": filepath.ErrBadPattern,
}

// reviewedErrorTypes are the dynamic types that may occur in the tree of an
// error a shipped contract vouches for. Each was read against what vouches
// claims: its methods return, write nothing a caller can see, and call no
// method of their arguments; == on it is identity; and what errors.Is
// reports for it does not change. A type not listed fails the test until
// someone has read its methods and added it.
var reviewedErrorTypes = map[string]bool{
	"*strconv.NumError":   true,
	"*errors.errorString": true,
	"*fs.PathError":       true,
	"*os.SyscallError":    true,
	// The errors of regexp.Compile, whose methods Error reads its fields.
	"*syntax.Error": true,
	// poll.ErrDeadlineExceeded, an empty struct whose methods Error,
	// Timeout, and Temporary return constants.
	"*poll.DeadlineExceededError": true,
	"syscall.Errno":               true,
	// The type of context.DeadlineExceeded, an empty struct whose methods
	// Error, Timeout, and Temporary return constants.
	"context.deadlineExceededError": true,
	// base64.CorruptInputError is an int64 whose Error formats its integer.
	"base64.CorruptInputError": true,
	// time.ParseError and time.parseDurationError format only their string fields via quote.
	"*time.ParseError":         true,
	"*time.parseDurationError": true,
	// net/url.Parse / ParseRequestURI / Unescape errors and net.SplitHostPort AddrError:
	// each Error() formats only its own string fields (and Unwrap for *url.Error / *fmt.wrapError).
	"*url.Error":           true,
	"url.EscapeError":      true,
	"url.InvalidHostError": true,
	"*fmt.wrapError":       true,
	"netip.parseAddrError": true,
	"*net.AddrError":       true,
}

// grounder converts Go values to the terms that denote them. Each error that
// is not nil gets a constant of its own, which stands for that value.
type grounder struct {
	errs []error
	// pointers numbers the addresses of the pointers grounded; see
	// pointerRef.
	pointers map[uintptr]int64
}

// errorName begins the names of the constants that stand for errors.
const errorName = "error #"

func (g *grounder) error(t *logic.Term) error {
	switch {
	case t == logic.NilErr():
		return nil
	case strings.HasPrefix(t.Name, errorName):
		i, _ := strconv.Atoi(strings.TrimPrefix(t.Name, errorName))
		return g.errs[i]
	case strings.HasPrefix(t.Name, sentinelName):
		if value, ok := shippedVariables[strings.TrimPrefix(t.Name, sentinelName)]; ok {
			return value
		}
	}
	panic("no Go error for " + t.String() + "; add the variable to shippedVariables")
}

// groundTerm converts a Go value to the term that denotes it.
func (g *grounder) groundTerm(value any) *logic.Term {
	// The types of the harness of generic entries have an Error method,
	// and are not errors to a formula.
	switch value := value.(type) {
	case harnessLevel:
		return logic.IntLit(int64(value))
	case harnessPoint:
		return logic.Const("unreadable", logic.IntSeq)
	case *harnessPoint:
		if value == nil {
			return logic.RefLit(0)
		}
		return g.pointerRef(reflect.ValueOf(value).Pointer())
	}
	switch value := value.(type) {
	case int:
		return logic.IntLit(int64(value))
	case bool:
		return logic.BoolLit(value)
	case string:
		return logic.Bytes(value)
	case int32:
		return logic.IntLit(int64(value))
	case []int:
		seq := logic.Fill(logic.IntLit(0), logic.IntLit(0))
		for _, element := range value {
			seq = logic.Push(seq, logic.IntLit(int64(element)))
		}
		return seq
	case []byte:
		seq := logic.Fill(logic.IntLit(0), logic.IntLit(0))
		for _, element := range value {
			seq = logic.Push(seq, logic.IntLit(int64(element)))
		}
		return seq
	case []string:
		seq := logic.Fill(logic.IntLit(0), logic.Bytes(""))
		for _, element := range value {
			seq = logic.Push(seq, logic.Bytes(element))
		}
		return seq
	case []error:
		seq := logic.Fill(logic.IntLit(0), logic.NilErr())
		for _, element := range value {
			seq = logic.Push(seq, g.groundTerm(element))
		}
		return seq
	case uint8:
		return logic.IntLit(int64(value))
	case int64:
		return logic.IntLit(value)
	case uint64:
		return logic.BigLit(new(big.Int).SetUint64(value))
	case [32]byte:
		return g.groundTerm(value[:])
	case [16]byte:
		return g.groundTerm(value[:])
	case [][]byte:
		seq := logic.Fill(logic.IntLit(0), logic.Fill(logic.IntLit(0), logic.IntLit(0)))
		for _, element := range value {
			seq = logic.Push(seq, g.groundTerm(element))
		}
		return seq
	case []any:
		// No shipped contract reads the values a function formats; a
		// formula that did would fail on this constant, which the
		// evaluator cannot read.
		return logic.Const("unreadable", logic.IntSeq)
	case io.Writer, *log.Logger, context.Context, fs.FileInfo:
		// A writer, logger, context, or FileInfo is one reference, which no
		// formula of an entry reads but to compare it with nil.
		if v := reflect.ValueOf(value); v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return logic.RefLit(0)
			}
			return g.pointerRef(v.Pointer())
		}
		return logic.RefLit(1)
	case error:
		if value != nil {
			g.errs = append(g.errs, value)
			return logic.Const(fmt.Sprintf("%s%d", errorName, len(g.errs)-1), logic.Err)
		}
	case nil:
	default:
		// Integers of named types, as time.Month, are numbers; floats and
		// values of which no formula of an entry reads anything, a
		// time.Time or a *time.Location, are constants the evaluator
		// cannot read, so a formula that read one would fail.
		v := reflect.ValueOf(value)
		switch {
		case v.CanInt():
			return logic.IntLit(v.Int())
		case v.CanUint():
			return logic.BigLit(new(big.Int).SetUint64(v.Uint()))
		case v.CanFloat():
			return logic.Const("unreadable float", logic.Float)
		case v.Kind() == reflect.String:
			return logic.Bytes(v.String())
		case (v.Kind() == reflect.Pointer || v.Kind() == reflect.Map) && v.IsNil():
			return logic.RefLit(0)
		case v.Kind() == reflect.Map:
			// A map is a reference, which no formula of an entry reads but
			// to compare it with nil.
			return logic.RefLit(1)
		case v.Kind() == reflect.Pointer:
			// A pointer is a reference, which a formula of an entry
			// compares with nil or another pointer, as Go does, by its
			// address; fresh and within are told from the real memory.
			return g.pointerRef(v.Pointer())
		case v.Kind() == reflect.Slice:
			return g.groundSlice(v)
		case v.Kind() == reflect.Struct:
			return logic.Const("unreadable", logic.IntSeq)
		}
		panic(fmt.Sprintf("no term for %T", value))
	}
	return logic.NilErr()
}

// TestShippedContracts runs every contract shipped with vego against the
// function it describes. For each random call whose arguments satisfy the
// contract's requires, every ensures must be true of what the function did.
// This does not prove a contract, but a wrong one is caught before it ships.
// shippedVerifier returns a verifier of no package that reads the shipped
// contracts, with the packages of the error variables they name in its
// build, and an importer of the standard library from source.
func shippedVerifier(t *testing.T) (*pkgVerifier, types.Importer) {
	t.Helper()
	heavyFor(t)
	pv := &pkgVerifier{
		pass: &analysis.Pass{
			Fset:       token.NewFileSet(),
			Pkg:        types.NewPackage("shipped", "shipped"),
			TypesSizes: types.SizesFor("gc", "amd64"),
			// The error variables the contracts name hold their values in
			// the evaluation below, whatever kind of stable variable they
			// are; nothing in the build writes them.
			ImportPackageFact: func(pkg *types.Package, fact analysis.Fact) bool {
				published, ok := fact.(*sentinelsFact)
				if !ok {
					return false
				}
				published.Vars = map[string]sentinelInfo{}
				for key := range shippedVariables {
					if path, name := key[:strings.LastIndex(key, ".")], key[strings.LastIndex(key, ".")+1:]; path == pkg.Path() {
						published.Vars[name] = sentinelInfo{Kind: stableMade}
					}
				}
				return true
			},
			AllPackageFacts: func() []analysis.PackageFact { return nil },
			// No type of a shipped contract has an invariant.
			ImportObjectFact: func(types.Object, analysis.Fact) bool { return false },
		},
		res:          logic.NewResolver(),
		cacheDir:     testCache,
		trusted:      map[*types.Func]*funcInfo{},
		trustSources: map[*trustFile]*token.File{},
		reported:     map[string]bool{},
		usage:        &Usage{},
		reliedKeys:   map[string]bool{},
		typeEntries:  map[string]*funcInfo{},
		// What the entries under formats run is looked up by method.
		importedMethods: map[*types.Func]*funcInfo{},
		pendingMethods:  map[*types.Func]bool{},
		ifaceMethods:    map[*types.Func]*funcInfo{},
		importedTypes:   map[*types.TypeName]*funcInfo{},
		funcTypes:       map[*types.TypeName]*funcInfo{},
		unentered:       map[string]bool{},
		ownStates:       map[*types.TypeName][]ifaceState{},
		foreignBroken:   map[*types.Package]bool{},
		imported:        map[*types.Func]*funcInfo{},
		foreign:         map[*types.Package]*logic.Resolver{},
		// The types of the methods of sync are structs, whose invariants
		// are looked up.
		invariants: map[*types.TypeName]*invariantSet{},
	}
	imports := importer.ForCompiler(pv.pass.Fset, "source", nil)
	// A contract names the variables of a package by its path, which must
	// be in the build.
	var built []*types.Package
	for key := range shippedVariables {
		pkg, err := imports.Import(key[:strings.LastIndex(key, ".")])
		if err != nil {
			t.Fatalf("import %s: %v", key, err)
		}
		built = append(built, pkg)
	}
	pv.pass.Pkg.SetImports(built)
	return pv, imports
}

func TestShippedContracts(t *testing.T) {
	parallel(t)
	// Warm time.Local once so isolated -run invocations do not observe its
	// lazy sync.Once initialization changing snapshot(t)'s fingerprint.
	_, _ = time.Now().Zone()
	// No other parallel test reads scratch, which only harnesses of shipped
	// entries do; one that did would have to run alone.
	scratch = t.TempDir()
	checkShipped(t, true, func(key string) bool { return !processWide[key] })
}

// processWide holds the shipped entries whose harnesses change what the
// whole process shares: standard output, the standard logger, or the
// working directory. TestProcessWideEntries runs them while no other
// test runs, and TestShippedContracts runs every other entry beside other
// tests.
var processWide = map[string]bool{
	"fmt.Printf": true, "fmt.Print": true, "fmt.Println": true,
	"log.Printf": true, "log.Print": true, "log.Println": true,
	"os.Getwd": true,
}

// TestProcessWideEntries runs the shipped entries of processWide, as
// TestShippedContracts runs the others.
func TestProcessWideEntries(t *testing.T) {
	alone(t)
	scratch = t.TempDir()
	found := map[string]bool{}
	checkShipped(t, false, func(key string) bool {
		found[key] = processWide[key]
		return processWide[key]
	})
	for key := range processWide {
		if !found[key] {
			t.Errorf("%s is not a shipped entry", key)
		}
	}
}

// checkShipped runs the shipped entries that run says to run, and, when
// files is set, reports the problems of the shipped files.
func checkShipped(t *testing.T, files bool, run func(key string) bool) {
	pv, imports := shippedVerifier(t)
	for _, file := range shippedContracts() {
		if files {
			for _, problem := range file.problems {
				t.Errorf("%s:%d: %s", file.path, problem.line, problem.msg)
			}
		}
		for key := range file.entries {
			if !run(key) {
				continue
			}
			t.Run(key, func(t *testing.T) {
				path, name, _ := splitFuncName(key)
				pkg, err := imports.Import(path)
				if err != nil {
					t.Fatalf("import %s: %v", path, err)
				}
				// A claim under asserts must be one that can be read, and
				// every entry that makes one runs through a harness whose
				// kept values have the methods of the optional interfaces
				// and return errors that record their calls; see
				// wrappers_test.go.
				if entry := file.entries[key]; len(entry.asserts) > 0 {
					callee, ok := pkg.Scope().Lookup(name).(*types.Func)
					if receiver, method, isMethod := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(name, "("), "*"), ")."); isMethod {
						baseRecv, _, _ := strings.Cut(receiver, "[")
						typeName := pkg.Scope().Lookup(baseRecv).(*types.TypeName)
						found, _, _ := types.LookupFieldOrMethod(types.NewPointer(typeName.Type()), true, pkg, method)
						callee, ok = found.(*types.Func)
					}
					if !ok {
						t.Fatalf("package %s has no function %s", path, name)
					}
					if _, problem := pv.assertsClaim(entry, callee.Type().(*types.Signature), callee.Pkg()); problem != "" {
						t.Errorf("the claim under asserts cannot be read: %s", problem)
					}
				}
				if slices.Contains(httpKeys, key) {
					checkHTTPEntries(t, pv, pkg, key)
					return
				}
				if fn := shippedTypeContract(pv, pkg, name); fn != nil && key == "(io.Closer).Close" {
					checkCloseEntry(t, pv, fn)
					return
				}
				if fn := shippedTypeContract(pv, pkg, name); fn != nil {
					checkTypeContract(t, pv, key, fn)
					return
				}
				if key == "(*net/url.URL).Query" {
					checkQueryEntry(t, pv, contractOfKey(t, pv, pkg, key))
					return
				}
				if key == "(*net/url.URL).Hostname" || key == "(*net/url.URL).Port" {
					checkURLHostPortEntry(t, pv, key, contractOfKey(t, pv, pkg, key))
					return
				}
				if key == "unicode.Is" || key == "unicode.In" {
					checkUnicodeRangeEntry(t, pv, key, contractOfKey(t, pv, pkg, key))
					return
				}
				if key == "bytes.NewBufferString" {
					checkNewBufferString(t, pv, contractOfKey(t, pv, pkg, key))
					return
				}
				if key == "time.NewTimer" || key == "(*time.Timer).Stop" || key == "(*time.Timer).Reset" {
					checkTimerEntries(t, pv, pkg, key)
					return
				}
				if key == "(*sync/atomic.Value).Load" {
					checkValueLoad(t, pv, pkg, key)
					return
				}
				if key == "(*sync/atomic.Pointer[T]).Load" {
					checkPointerLoad(t, pv, pkg, key)
					return
				}
				if key == "context.WithoutCancel" {
					checkContextWithoutCancel(t, pv, pkg, key)
					return
				}
				if key == "(*sync.Once).Do" {
					checkOnceEntry(t, pv, pkg, key)
					return
				}
				if key == "sync.NewCond" || strings.HasPrefix(key, "(*sync.Cond).") {
					checkCondEntries(t, pv, pkg, key)
					return
				}
				if strings.HasPrefix(key, "(*sync.") {
					checkLockEntry(t, pv, pkg, key)
					return
				}
				if key == "log.New" || strings.HasPrefix(key, "(*log.Logger).") {
					checkLoggerEntries(t, pv, pkg, key)
					return
				}
				switch {
				case inputsEntries[key] != "":
					checkInputsEntry(t, pv, pkg, key)
					return
				case heldElsewhere[key] != "":
					checkHeldEntry(t, pv, pkg, key)
					return
				case key == "bufio.NewScanner" || strings.HasPrefix(key, "(*bufio.Scanner)."):
					checkScannerEntries(t, pv, pkg, key)
					return
				case key == "bufio.NewReader" || strings.HasPrefix(key, "(*bufio.Reader)."):
					checkReaderEntries(t, pv, pkg, key)
					return
				case key == "bufio.NewWriter" || strings.HasPrefix(key, "(*bufio.Writer)."):
					checkWriterEntries(t, pv, pkg, key)
					return
				case strings.HasPrefix(key, "(*strings.Builder)."):
					checkBuilderEntries(t, pv, pkg, key)
					return
				case strings.HasPrefix(key, "(*bytes.Buffer)."):
					checkBufferEntries(t, pv, pkg, key)
					return
				case slices.Contains([]string{"io.NopCloser", "io.LimitReader", "io.TeeReader", "io.MultiReader", "io.MultiWriter"}, key):
					checkIOEntries(t, pv, pkg, key)
					return
				case slices.Contains(exitKeys, key):
					checkExitEntry(t, pv, pkg, key)
					return
				case slices.Contains(jsonEntries, key):
					// Held against every build of encoding/json by
					// TestJSONEntries and TestJSON386; here the entry is read
					// as vego reads it at a call.
					checkJSONEntry(t, pv, pkg, key)
					return
				}
				callee, ok := pkg.Scope().Lookup(name).(*types.Func)
				if receiver, method, isMethod := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(name, "("), "*"), ")."); isMethod {
					baseRecv, _, _ := strings.Cut(receiver, "[")
					typeName := pkg.Scope().Lookup(baseRecv).(*types.TypeName)
					found, _, _ := types.LookupFieldOrMethod(types.NewPointer(typeName.Type()), true, pkg, method)
					callee, ok = found.(*types.Func)
				}
				if !ok {
					t.Fatalf("package %s has no function %s", path, name)
				}
				if sortSliceViews[key] {
					// Read through the typed view; see sortslice.go.
					callee = newSliceView(callee)
				}
				if isGeneric(callee) {
					checkGenericEntry(t, pv, key, callee)
					return
				}
				harness, ok := harnesses[key]
				if !ok {
					t.Fatalf("no harness calls %s; add one to harnesses", key)
				}
				fn := pv.trustedContract(callee)
				for _, defect := range fn.defects {
					t.Errorf("contract cannot be used: %s", defect)
				}
				met := coverage{}
				checkContract(t, pv, key, fn, harness, met)
				met.require(t, fn)
			})
		}
	}
	if files {
		t.Run("the 32-bit edges of the buffer entries", func(t *testing.T) { checkBufferEdges386(t, pv, imports) })
	}
}

// coverage counts, by clause of an ensures and condition of it, the calls
// whose condition held.
type coverage map[*clause][]int

// require fails the test for each condition of an ensures that no call met.
func (met coverage) require(t *testing.T, fn *funcInfo) {
	t.Helper()
	for _, c := range fn.ensures {
		for j, count := range met[c] {
			if count == 0 {
				t.Errorf("no call met condition %d of ensures %q, so the samples do not check it; give the harness inputs that meet it", j+1, c.text)
			}
		}
	}
}

// checkContract runs a harness 400 times and checks every call whose
// arguments satisfy the requires of the contract fn: what the function
// called through calls was given, the vouched errors, that the parameters
// its modifies does not list are as they were before the call, what fresh
// and within say of the results, and every ensures. A clause of an ensures
// whose condition no call met is not checked by the samples; checkContract
// counts in met the calls that meet each condition, which met.require then
// demands: each condition of an implication, of a conjunction of them, or
// both sides of an iff, must hold in some call.
func checkContract(t *testing.T, pv *pkgVerifier, key string, fn *funcInfo, harness func(*rand.Rand) sample, met coverage) {
	t.Helper()
	rng := rand.New(rand.NewSource(1))
	checked := 0
	// earlier holds every result so far, which fresh is checked against;
	// keeping them keeps their memory from being used again.
	var earlier []any
	for range 400 {
		call := harness(rng)
		// What the formulas read of an argument before the call, and the
		// print of what it reached then, where the harness took one.
		before, prints := make([]any, len(call.before)), make([]string, len(call.before))
		for i, value := range call.before {
			before[i] = value
			if snap, ok := value.(snapped); ok {
				before[i], prints[i] = snap.value, snap.print
			}
		}
		if call.after == nil {
			for i, value := range call.before {
				if _, ok := value.(snapped); ok || len(reach(value)) > 0 {
					t.Fatalf("the harness of %s gives no after for %s, a %T that reaches memory, so a change to it would not be seen", key, fn.params[i].Name(), before[i])
				}
			}
			call.after = before
		}
		env := &specEnv{
			v: &fnVerifier{pkgVerifier: pv, fn: fn}, fn: fn,
			given: map[*types.Var]*logic.Term{}, givenPost: map[*types.Var]*logic.Term{},
		}
		g := &grounder{}
		eval := &evaluator{bindings: map[string]*big.Int{}, errors: g, callbacks: map[string]func(int64) int64{}}
		// What a function the contract applies returns is what
		// the harness answers.
		env.applied = map[*types.Var]*logic.Term{}
		for _, param := range fn.params {
			if cb := fn.calls.get(param); cb != nil && cb.applied {
				sort, _ := sortOf(cb.sig.Results().At(0).Type())
				name := "callback " + param.Name()
				env.applied[param] = logic.Const(name, logic.SeqOf(sort))
				eval.callbacks[name] = call.answers[param.Name()]
			}
		}
		for i, param := range fn.params {
			// A function is one reference, which no formula of an
			// entry reads.
			if _, isFunc := param.Type().Underlying().(*types.Signature); isFunc {
				env.given[param], env.givenPost[param] = logic.RefLit(1), logic.RefLit(1)
				continue
			}
			env.given[param], env.givenPost[param] = g.groundTerm(before[i]), g.groundTerm(call.after[i])
		}
		env.givenRelation = func(name string, paths []logic.Path) (*logic.Term, error) {
			return logic.BoolLit(relation(t, fn, call, earlier, name, paths)), nil
		}
		env.givenState = func(v *types.Var, state string, when logic.When) *logic.Term {
			name := v.Name()
			for i, result := range fn.results {
				if result == v {
					name = spelledResult(fn, i)
				}
			}
			if call.ghost != nil {
				if holds, known := call.ghost(name, state, when == logic.Primed); known {
					return logic.BoolLit(holds)
				}
			}
			t.Fatalf("the harness of %s says nothing of the state %s of %s", key, state, v.Name())
			return nil
		}
		env.givenSlice = givenSliceOf(t, fn, call, eval)
		satisfied := true
		for _, c := range fn.requires {
			formula, err := pv.res.Formula(c.node, env)
			if err != nil {
				t.Fatalf("requires %q: %v", c.text, err)
			}
			satisfied = satisfied && eval.judge(t, fmt.Sprintf("requires %q", c.text), formula)
		}
		if !satisfied {
			continue
		}
		if call.panicked != nil {
			t.Fatalf("%s panicked on inputs that met its requires: %v", key, call.panicked)
		}
		checked++
		for i, param := range fn.params {
			if _, isFunc := param.Type().Underlying().(*types.Signature); isFunc {
				continue
			}
			// What code that a parameter under runs holds writes is that
			// code's own write, as is what a function the call was
			// handed writes.
			listed := slices.ContainsFunc(fn.modifies, func(m *modTarget) bool { return m.name == param.Name() })
			_, isInterface := param.Type().Underlying().(*types.Interface)
			snap, snapshotted := call.before[i].(snapped)
			switch {
			case listed:
			case fn.runs.get(param) && isInterface:
				// An interface value under runs is code, and what it
				// reaches is its code's own memory.
			case fn.runs.get(param) && snapshotted:
				if snap.codePrint != printOf(call.after[i], true, true) {
					t.Fatalf("%s changed %s, or memory it reaches outside the code it holds, which its modifies does not list", key, param.Name())
				}
			case fn.runs.get(param):
				t.Fatalf("the harness of %s does not snapshot %s, which is under runs and reaches memory outside the code it holds", key, param.Name())
			case call.unwritten != nil:
				if printOf(call.unwritten[i], false, false) != printOf(call.after[i], false, false) {
					t.Fatalf("%s changed %s, which its modifies does not list: %v became %v", key, param.Name(), call.unwritten[i], call.after[i])
				}
			case prints[i] != "":
				if prints[i] != fingerprint(call.after[i]) {
					t.Fatalf("%s changed %s, or memory it reaches, which its modifies does not list: before it, the print of %s was\n%s\nand after it\n%s",
						key, param.Name(), param.Name(), prints[i], fingerprint(call.after[i]))
				}
			case len(reach(before[i])) > 0:
				t.Fatalf("the harness of %s does not snapshot %s, a %T that reaches memory, so a change to it would not be seen", key, param.Name(), before[i])
			case !unchanged(before[i], call.after[i]):
				t.Fatalf("%s changed %s, which its modifies does not list: %v became %v", key, param.Name(), before[i], call.after[i])
			}
		}
		// The function called what it was handed only with
		// arguments that the requires of calls allow.
		for _, param := range fn.params {
			cb := fn.calls.get(param)
			if cb == nil {
				continue
			}
			during := call.during[param.Name()]
			if len(during) != len(call.calls[param.Name()]) && (during != nil || readsWritten(fn, cb)) {
				t.Fatalf("the harness of %s records %d states in during for %d calls of %s, whose requires under calls read what the entry may write "+
					"or use old: they would be judged in the state before the call, not at each call of %s",
					key, len(during), len(call.calls[param.Name()]), param.Name(), param.Name())
			}
			for k, args := range call.calls[param.Name()] {
				given := maps.Clone(env.given)
				var givenOld map[*types.Var]*logic.Term
				if during != nil {
					// A plain path reads the arguments as they were at this
					// call, and old(p) as they were before the call.
					givenOld = env.given
					for i, p := range fn.params {
						if _, isFunc := p.Type().Underlying().(*types.Signature); !isFunc {
							value := during[k][i]
							if snap, ok := value.(snapped); ok {
								value = snap.value
							}
							given[p] = g.groundTerm(value)
						}
					}
				}
				for i, p := range cb.params {
					given[p] = g.groundTerm(args[i])
				}
				inner := &specEnv{v: env.v, fn: cb.fn, given: given, givenOld: givenOld, givenPost: map[*types.Var]*logic.Term{}}
				for _, c := range cb.requires {
					formula, err := pv.res.Formula(c.node, inner)
					if err != nil {
						t.Fatalf("calls requires %q: %v", c.text, err)
					}
					if !eval.judge(t, fmt.Sprintf("calls requires %q", c.text), formula) {
						t.Fatalf("%s called %s with %v, for which the calls requires %q is false, in the call with arguments %v",
							key, param.Name(), args, c.text, before)
					}
				}
			}
		}
		for i, result := range call.results {
			if fn.vouches[i] && isError(fn.results[i].Type()) {
				checkVouched(t, result)
			}
			if result == nil && !isError(fn.results[i].Type()) {
				env.givenResults = append(env.givenResults, logic.RefLit(0))
			} else {
				env.givenResults = append(env.givenResults, g.groundTerm(result))
			}
		}
		for _, c := range fn.ensures {
			formula, err := pv.res.Formula(c.node, env)
			if err != nil {
				t.Fatalf("ensures %q: %v", c.text, err)
			}
			if !eval.judge(t, fmt.Sprintf("ensures %q", c.text), formula) {
				t.Fatalf("ensures %q is false for the call with arguments %v, which left them as %v and returned %v",
					c.text, before, call.after, call.results)
			}
			conds := conditions(formula)
			if met[c] == nil {
				met[c] = make([]int, len(conds))
			}
			for j, cond := range conds {
				if eval.judge(t, fmt.Sprintf("condition %d of ensures %q", j+1, c.text), cond) {
					met[c][j]++
				}
			}
		}
		earlier = append(earlier, call.results...)
	}
	if checked < 100 {
		t.Fatalf("only %d of 400 random calls satisfied the requires; the harness does not exercise the contract", checked)
	}
}

// unchanged reports whether an argument is as it was: deeply equal, with a
// float equal to itself also when it is a NaN.
func unchanged(before, after any) bool {
	if x, isFloat := before.(float64); isFloat {
		y, isFloat := after.(float64)
		return isFloat && math.Float64bits(x) == math.Float64bits(y)
	}
	if x, isFloat := before.(float32); isFloat {
		y, isFloat := after.(float32)
		return isFloat && math.Float32bits(x) == math.Float32bits(y)
	}
	return reflect.DeepEqual(before, after)
}

// conditions returns what must hold in some sample for a clause to be
// checked: the condition of an implication, those of each implication of
// a conjunction, and both sides of an iff.
func conditions(t *logic.Term) []*logic.Term {
	switch t.Op {
	case logic.OpImplies:
		return []*logic.Term{t.Args[0]}
	case logic.OpIff:
		return []*logic.Term{t.Args[0], logic.Not(t.Args[0])}
	case logic.OpAnd:
		var all []*logic.Term
		for _, arg := range t.Args {
			all = append(all, conditions(arg)...)
		}
		return all
	}
	return nil
}

// extent returns where the memory a slice or a pointer refers to lies, as
// addresses from start up to end, and false when it refers to none: a nil
// pointer, or a slice of capacity zero, which shares runtime.zerobase with
// every other.
func extent(value any) (start, end uintptr, ok bool) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Slice:
		if v.Cap() == 0 {
			return 0, 0, false
		}
		start = v.Pointer()
		return start, start + uintptr(v.Cap())*v.Type().Elem().Size(), true
	case reflect.Pointer:
		if v.IsNil() {
			return 0, 0, false
		}
		start = v.Pointer()
		return start, start + max(v.Type().Elem().Size(), 1), true
	case reflect.Map:
		// A map is the one object its header points to.
		if v.IsNil() {
			return 0, 0, false
		}
		start = v.Pointer()
		return start, start + 1, true
	}
	return 0, 0, false
}

// relation decides fresh(x) and within(a, b) of a call from the real
// memory: a result is fresh when it refers to no memory, or to memory that
// no argument and no earlier result reaches directly; within(a, b) holds
// when a refers to no memory, or lies inside b's. Only results can be
// fresh, and only a result can lie within a parameter, which is all that
// the shipped entries say.
func relation(t *testing.T, fn *funcInfo, call sample, earlier []any, name string, paths []logic.Path) bool {
	t.Helper()
	valueOf := func(p logic.Path) any {
		if len(p.Steps) > 0 {
			t.Fatalf("the harness can tell %s only of a parameter or a result, not of a path", name)
		}
		if i, isResult := fn.resultNames[p.Root]; isResult {
			return call.results[i]
		}
		for i, param := range fn.params {
			if param.Name() == p.Root {
				return call.after[i]
			}
		}
		t.Fatalf("%s(%s): no parameter or result is called %s", name, p.Root, p.Root)
		return nil
	}
	if _, isResult := fn.resultNames[paths[0].Root]; !isResult {
		t.Fatalf("the harness can tell %s only of a result, not of %s", name, paths[0].Root)
	}
	value := valueOf(paths[0])
	switch v := reflect.ValueOf(value); {
	case !v.IsValid():
		// A nil interface value is not fresh, as a nil pointer is not.
		return false
	case v.Kind() == reflect.Pointer && v.IsNil():
		// A nil pointer is not fresh, and lies within nothing.
		return false
	case v.Kind() == reflect.Map && v.IsNil():
		// A nil map is not fresh, as a nil pointer is not.
		return false
	case v.Kind() != reflect.Slice && v.Kind() != reflect.Pointer && v.Kind() != reflect.Map:
		t.Fatalf("the harness cannot tell %s of %s, a %T; it tells it of slices, pointers, and maps", name, paths[0].Root, value)
	}
	start, end, refers := extent(value)
	if !refers {
		// A slice of capacity zero has no memory.
		return true
	}
	overlaps := func(extents [][2]uintptr) bool {
		return slices.ContainsFunc(extents, func(e [2]uintptr) bool { return start < e[1] && e[0] < end })
	}
	switch name {
	case "fresh":
		// Fresh memory is none that an argument, another result of the
		// call, or an earlier result reaches, at any depth.
		var others []any
		for i, other := range call.results {
			if i != fn.resultNames[paths[0].Root] {
				others = append(others, other)
			}
		}
		return !overlaps(reach(call.after...)) && !overlaps(reach(others...)) && !overlaps(reach(earlier...))
	case "within":
		s, e, ok := extent(valueOf(paths[1]))
		return ok && s <= start && end <= e
	}
	t.Fatalf("the harness cannot tell %s", name)
	return false
}

// checkVouched checks an error that a shipped contract vouches for: every
// error in its tree has a dynamic type someone has read, and == on it is
// identity.
func checkVouched(t *testing.T, result any) {
	t.Helper()
	for err, _ := result.(error); err != nil; err = errors.Unwrap(err) {
		if _, several := err.(interface{ Unwrap() []error }); several {
			t.Fatalf("%v wraps several errors, which vouches does not cover", err)
		}
		name := reflect.TypeOf(err).String()
		if !reviewedErrorTypes[name] {
			t.Fatalf("the tree of %q holds a %s, which is not among the reviewed error types; read its methods against what vouches claims and add it", result, name)
		}
		if err != err { //nolint:staticcheck // == on the error must be identity
			t.Fatalf("%q is not equal to itself", err)
		}
	}
}

// TestRemoveOutcomes checks that the harness of os.Remove produces each
// outcome it is meant to, so that the errors checkVouched sees include
// every kind os.Remove returns here.
func TestRemoveOutcomes(t *testing.T) {
	alone(t)
	scratch = t.TempDir()
	seen := map[string]bool{}
	rng := rand.New(rand.NewSource(1))
	for range 400 {
		err, _ := harnesses["os.Remove"](rng).results[0].(error)
		var errno syscall.Errno
		switch {
		case err == nil:
			seen["success"] = true
		case errors.As(err, &errno):
			seen[errno.Error()] = true
		}
	}
	for _, want := range []string{"success", syscall.ENOENT.Error(), syscall.ENOTEMPTY.Error(), syscall.ENOTDIR.Error(), syscall.EINVAL.Error()} {
		if !seen[want] {
			t.Errorf("no call of os.Remove ended with %s; got %v", want, seen)
		}
	}
}

// TestFileOutcomes checks that the harnesses of the os entries produce
// each outcome they are meant to, so that the errors checkVouched sees
// include every kind those functions return here.
func TestFileOutcomes(t *testing.T) {
	alone(t)
	scratch = t.TempDir()
	defer func() {
		for _, f := range keptOpen {
			f.Close()
		}
		keptOpen = nil
	}()
	outcome := func(err error) string {
		var errno syscall.Errno
		switch {
		case err == nil:
			return "success"
		case errors.Is(err, os.ErrDeadlineExceeded):
			return "deadline"
		case errors.Is(err, os.ErrClosed):
			return os.ErrClosed.Error()
		case errors.As(err, &errno):
			return errno.Error()
		}
		return err.Error()
	}
	for key, want := range map[string][]string{
		"os.Open":                {"success", syscall.ENOENT.Error(), syscall.EACCES.Error(), syscall.ENOTDIR.Error(), syscall.EINVAL.Error(), syscall.ENAMETOOLONG.Error()},
		"os.Create":              {"success", syscall.EISDIR.Error(), syscall.EACCES.Error(), syscall.ENOTDIR.Error()},
		"os.WriteFile":           {"success", syscall.EACCES.Error(), syscall.EISDIR.Error()},
		"os.MkdirAll":            {"success", syscall.ENOTDIR.Error(), syscall.EACCES.Error()},
		"(*os.File).Close":       {"success", os.ErrClosed.Error(), os.ErrInvalid.Error()},
		"(*os.File).Read":        {"success", io.EOF.Error(), os.ErrClosed.Error(), os.ErrInvalid.Error(), syscall.EISDIR.Error(), syscall.EBADF.Error(), "deadline"},
		"(*os.File).Write":       {"success", os.ErrClosed.Error(), os.ErrInvalid.Error(), syscall.EBADF.Error(), syscall.EPIPE.Error(), "deadline"},
		"(*os.File).WriteString": {"success", os.ErrClosed.Error(), os.ErrInvalid.Error(), syscall.EBADF.Error(), syscall.EPIPE.Error(), "deadline"},
		"os.Getwd":               {"success", syscall.ENOENT.Error()},
	} {
		seen := map[string]bool{}
		rng := rand.New(rand.NewSource(1))
		for range 400 {
			call := harnesses[key](rng)
			err, _ := call.results[len(call.results)-1].(error)
			seen[outcome(err)] = true
		}
		for _, w := range want {
			// A file of mode 000 is open to root.
			if w == syscall.EACCES.Error() && os.Geteuid() == 0 {
				continue
			}
			if !seen[w] {
				t.Errorf("no call of %s ended with %s; got %v", key, w, seen)
			}
		}
	}
}

// TestReadFileEntry checks the guide's entry for os.ReadFile, in the trust
// file of the corpus, against the real function on what it claims to be
// given: regular files, missing names, directories, and names no system
// opens, but no FIFO, which ReadFile would wait on for ever.
func TestReadFileEntry(t *testing.T) {
	alone(t)
	scratch = t.TempDir()
	defer func() {
		for _, f := range keptOpen {
			f.Close()
		}
		keptOpen = nil
	}()
	pv, imports := shippedVerifier(t)
	pv.projectTrust = loadTrustFile(filepath.Join("testdata", "trusted.yaml"))
	osPkg, err := imports.Import("os")
	if err != nil {
		t.Fatal(err)
	}
	fn := pv.trustedContract(osPkg.Scope().Lookup("ReadFile").(*types.Func))
	for _, defect := range fn.defects {
		t.Errorf("contract cannot be used: %s", defect)
	}
	met := coverage{}
	checkContract(t, pv, "os.ReadFile", fn, func(rng *rand.Rand) sample {
		name := randomPath(rng)
		for strings.HasSuffix(name, "fifo") {
			name = randomPath(rng)
		}
		data, err := os.ReadFile(name)
		return sample{before: []any{name}, results: []any{data, err}}
	}, met)
	met.require(t, fn)
}

// recordingError is an error whose methods fail the test when called while
// the call it is handed to is active: the entries of the os predicates
// claim under asserts that they call no method of what err holds, but for
// IsTimeout its Timeout. It also has every other method of lookedFor
// (probes_test.go), which an assertion could find.
type recordingError struct {
	log        *keptLog
	timeout    bool
	allowed    bool
	allowError bool
	wrapping   error
}

func (e recordingError) Error() string {
	if !e.allowError {
		e.log.called("Error of the error handed to an os predicate")
	}
	return "recorded"
}

func (e recordingError) Unwrap() error {
	e.log.called("Unwrap of the error handed to an os predicate")
	return e.wrapping
}

func (e recordingError) Is(error) bool {
	e.log.called("Is of the error handed to an os predicate")
	return true
}

func (e recordingError) String() string {
	e.log.called("String of the error handed to an os predicate")
	return ""
}

func (e recordingError) As(any) bool {
	e.log.called("As of the error handed to an os predicate")
	return false
}

func (e recordingError) Temporary() bool {
	e.log.called("Temporary of the error handed to an os predicate")
	return false
}

func (e recordingError) GoString() string {
	e.log.called("GoString of the error handed to an os predicate")
	return ""
}

func (e recordingError) Format(fmt.State, rune) {
	e.log.called("Format of the error handed to an os predicate")
}

func (e recordingError) WriteString(string) (int, error) {
	e.log.called("WriteString of the error handed to an os predicate")
	return 0, nil
}

func (e recordingError) ReadFrom(io.Reader) (int64, error) {
	e.log.called("ReadFrom of the error handed to an os predicate")
	return 0, nil
}

func (e recordingError) WriteTo(io.Writer) (int64, error) {
	e.log.called("WriteTo of the error handed to an os predicate")
	return 0, nil
}

func (e recordingError) Close() error {
	e.log.called("Close of the error handed to an os predicate")
	return nil
}

func (e recordingError) Flush() error {
	e.log.called("Flush of the error handed to an os predicate")
	return nil
}

func (e recordingError) Timeout() bool {
	if !e.allowed {
		e.log.called("Timeout of the error handed to an os predicate")
	}
	return e.timeout
}

// osPredicate returns a harness for an os predicate on errors: nil, the
// errors of package fs and syscall it looks for, those wrapped in a
// *PathError, a *LinkError, or a *SyscallError, and a recording error,
// bare or wrapped. Each call runs as one that is handed what it is given,
// so a method of the recording error called during it fails the test.
func osPredicate(predicate func(error) bool, timeout bool) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		k := &keptLog{}
		recorded := recordingError{log: k, timeout: rng.Intn(2) == 0, allowed: timeout, wrapping: fs.ErrNotExist}
		inner := []error{nil, fs.ErrNotExist, fs.ErrExist, fs.ErrPermission, syscall.ENOENT, syscall.EEXIST, syscall.EACCES,
			syscall.ETIMEDOUT, recorded}[rng.Intn(9)]
		err := inner
		if inner != nil {
			switch rng.Intn(4) {
			case 1:
				err = &os.PathError{Op: "open", Path: "x", Err: inner}
			case 2:
				err = &os.LinkError{Op: "link", Old: "x", New: "y", Err: inner}
			case 3:
				err = os.NewSyscallError("read", inner)
			}
		}
		before := snapshot(err)
		done := k.enter()
		result := predicate(err)
		done()
		k.check()
		return sample{before: before, after: []any{err}, results: []any{result}}
	}
}

// TestMustCompilePanics holds that regexp.MustCompile and MustCompilePOSIX
// do not return on a pattern that does not compile, which is what lets
// their entries claim a result that is not nil where an initialiser calls
// them.
func TestMustCompilePanics(t *testing.T) {
	parallel(t)
	type pair struct {
		must    func(string) *regexp.Regexp
		compile func(string) (*regexp.Regexp, error)
	}
	pairs := map[string]pair{"MustCompile": {regexp.MustCompile, regexp.Compile}, "MustCompilePOSIX": {regexp.MustCompilePOSIX, regexp.CompilePOSIX}}
	failed := 0
	for _, expr := range []string{"(", "a{1001}", "[z-a]", "\\q", "x**", "a+b", strings.Repeat("(", 1001) + strings.Repeat(")", 1001)} {
		for name, p := range pairs {
			_, err := p.compile(expr)
			if err == nil {
				continue
			}
			failed++
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("regexp.%s(%q) returned, where the function without Must fails", name, expr)
					}
				}()
				p.must(expr)
			}()
		}
	}
	if failed < 10 {
		t.Errorf("only %d of the patterns fail to compile", failed)
	}
}

// checkUnicodeRangeEntry runs the entries of unicode.Is and unicode.In on
// nil, empty, invalid-stride, and valid RangeTables (including high-bit R32
// ranges), grounding the nested RangeTable slice fields through c.path.
func checkUnicodeRangeEntry(t *testing.T, pv *pkgVerifier, key string, fn *funcInfo) {
	rng := rand.New(rand.NewSource(46))
	tables := []*unicode.RangeTable{
		nil,
		{},
		{R16: []unicode.Range16{{Lo: 'a', Hi: 'z', Stride: 0}}},
		{R32: []unicode.Range32{{Lo: 0x10000, Hi: 0x10010, Stride: 0}}},
		{R16: []unicode.Range16{{Lo: 'a', Hi: 'z', Stride: 1}, {Lo: 'A', Hi: 'Z', Stride: 2}}},
		{R32: []unicode.Range32{{Lo: 0x10000, Hi: 0x10010, Stride: 1}, {Lo: 0x80000000, Hi: 0xFFFFFFFF, Stride: 1}}},
		unicode.Latin,
		unicode.Greek,
		unicode.Number,
	}
	intSeq := func(xs []int64) *logic.Term {
		seq := logic.Fill(logic.IntLit(0), logic.IntLit(0))
		for _, x := range xs {
			seq = logic.Push(seq, logic.IntLit(x))
		}
		return seq
	}
	strides16 := func(tab *unicode.RangeTable) *logic.Term {
		if tab == nil {
			return intSeq(nil)
		}
		xs := make([]int64, len(tab.R16))
		for i, r := range tab.R16 {
			xs[i] = int64(r.Stride)
		}
		return intSeq(xs)
	}
	strides32 := func(tab *unicode.RangeTable) *logic.Term {
		if tab == nil {
			return intSeq(nil)
		}
		xs := make([]int64, len(tab.R32))
		for i, r := range tab.R32 {
			xs[i] = int64(r.Stride)
		}
		return intSeq(xs)
	}
	calls, rejected := 0, 0
	hitRunes := []rune{'a', 'a', 'a', 0x10005, 'm', -1, 'Z', 0, 0x110000}
	for iter := range 400 {
		var r rune
		if iter < len(hitRunes) || rng.Intn(2) == 0 {
			r = hitRunes[iter%len(hitRunes)]
		} else {
			r = randomCodePoint(rng)
		}
		if key == "unicode.Is" {
			var tab *unicode.RangeTable
			if iter < len(tables) {
				tab = tables[iter]
			} else {
				tab = tables[rng.Intn(len(tables))]
			}
			c := &sequenceCheck{t: t, pv: pv, fn: fn, given: map[*types.Var]*logic.Term{
				fn.params[0]: reference(tab == nil),
				fn.params[1]: logic.IntLit(int64(r)),
			}}
			s16, s32 := strides16(tab), strides32(tab)
			c.path = func(name string, steps []logic.Step, when logic.When) *logic.Term {
				if name != fn.params[0].Name() || tab == nil {
					return nil
				}
				if len(steps) == 2 && steps[0].Field == "R16" && steps[1].Len {
					return logic.IntLit(int64(len(tab.R16)))
				}
				if len(steps) == 2 && steps[0].Field == "R32" && steps[1].Len {
					return logic.IntLit(int64(len(tab.R32)))
				}
				if len(steps) == 3 && steps[0].Field == "R16" && steps[1].Index != nil && steps[2].Field == "Stride" {
					return logic.Select(s16, steps[1].Index)
				}
				if len(steps) == 3 && steps[0].Field == "R32" && steps[1].Index != nil && steps[2].Field == "Stride" {
					return logic.Select(s32, steps[1].Index)
				}
				return nil
			}
			if !c.holds(fn.requires) {
				rejected++
				continue
			}
			calls++
			before := snapshot(tab)
			got := unicode.Is(tab, r)
			if fingerprint(tab) != before[0].(snapped).print {
				t.Fatalf("unicode.Is changed its RangeTable")
			}
			c.results = []*logic.Term{logic.BoolLit(got)}
			c.ensure(key)
		} else {
			n := rng.Intn(4)
			tabs := make([]*unicode.RangeTable, n)
			for i := range tabs {
				tabs[i] = tables[rng.Intn(len(tables))]
			}
			refsSeq := logic.Fill(logic.IntLit(0), logic.RefLit(0))
			r16Lens := make([]int64, n)
			r32Lens := make([]int64, n)
			s16Seq := logic.Fill(logic.IntLit(0), intSeq(nil))
			s32Seq := logic.Fill(logic.IntLit(0), intSeq(nil))
			for i, tab := range tabs {
				refsSeq = logic.Push(refsSeq, reference(tab == nil))
				if tab != nil {
					r16Lens[i] = int64(len(tab.R16))
					r32Lens[i] = int64(len(tab.R32))
				}
				s16Seq = logic.Push(s16Seq, strides16(tab))
				s32Seq = logic.Push(s32Seq, strides32(tab))
			}
			r16LenSeq, r32LenSeq := intSeq(r16Lens), intSeq(r32Lens)
			c := &sequenceCheck{t: t, pv: pv, fn: fn, given: map[*types.Var]*logic.Term{
				fn.params[0]: logic.IntLit(int64(r)),
				fn.params[1]: refsSeq,
			}}
			c.path = func(name string, steps []logic.Step, when logic.When) *logic.Term {
				if name != fn.params[1].Name() {
					return nil
				}
				if len(steps) == 1 && steps[0].Len {
					return logic.IntLit(int64(len(tabs)))
				}
				if len(steps) == 1 && steps[0].Index != nil {
					return logic.Select(refsSeq, steps[0].Index)
				}
				if len(steps) == 3 && steps[0].Index != nil && steps[1].Field == "R16" && steps[2].Len {
					return logic.Select(r16LenSeq, steps[0].Index)
				}
				if len(steps) == 3 && steps[0].Index != nil && steps[1].Field == "R32" && steps[2].Len {
					return logic.Select(r32LenSeq, steps[0].Index)
				}
				if len(steps) == 4 && steps[0].Index != nil && steps[1].Field == "R16" && steps[2].Index != nil && steps[3].Field == "Stride" {
					return logic.Select(logic.Select(s16Seq, steps[0].Index), steps[2].Index)
				}
				if len(steps) == 4 && steps[0].Index != nil && steps[1].Field == "R32" && steps[2].Index != nil && steps[3].Field == "Stride" {
					return logic.Select(logic.Select(s32Seq, steps[0].Index), steps[2].Index)
				}
				return nil
			}
			if !c.holds(fn.requires) {
				rejected++
				continue
			}
			calls++
			before := snapshot(tabs)
			got := unicode.In(r, tabs...)
			if fingerprint(tabs) != before[0].(snapped).print {
				t.Fatalf("unicode.In changed its RangeTables")
			}
			c.results = []*logic.Term{logic.BoolLit(got)}
			c.ensure(key)
		}
	}
	if calls == 0 || rejected == 0 {
		t.Fatalf("%s: calls=%d rejected=%d; expected both valid and rejected tables", key, calls, rejected)
	}
}

// TestEncodeRunePanics holds that utf8.EncodeRune panics whenever p is one
// byte shorter than the exact per-range width required by its entry, across
// ASCII, 2-byte, 3-byte, 4-byte, negative, surrogate, and > MaxRune values.
func TestEncodeRunePanics(t *testing.T) {
	parallel(t)
	cases := []struct {
		r    rune
		need int
	}{
		{0, 1}, {'A', 1}, {0x7F, 1},
		{0x80, 2}, {0x7FF, 2},
		{0x800, 3}, {0xD7FF, 3}, {0xD800, 3}, {0xDFFF, 3}, {0xE000, 3}, {0xFFFF, 3},
		{-1, 3}, {-1 << 31, 3}, {0x110000, 3}, {1<<31 - 1, 3},
		{0x10000, 4}, {0x10FFFF, 4},
	}
	for _, tc := range cases {
		p := make([]byte, tc.need)
		if got := utf8.EncodeRune(p, tc.r); got != tc.need {
			t.Errorf("EncodeRune(len=%d, %#x) = %d, want %d", tc.need, tc.r, got, tc.need)
		}
		panicked := false
		func() {
			defer func() {
				if recover() != nil {
					panicked = true
				}
			}()
			utf8.EncodeRune(make([]byte, tc.need-1), tc.r)
		}()
		if !panicked {
			t.Errorf("EncodeRune(len=%d, %#x) did not panic", tc.need-1, tc.r)
		}
	}
}

// TestSplitNEdge386 evaluates the requires of strings.SplitN, strings.SplitAfterN,
// bytes.SplitN, and bytes.SplitAfterN with 32-bit sizes at |s| = MaxInt32, where
// genSplit's len(s)+1 wraps to MinInt and panics in make when n > 0.
func TestSplitNEdge386(t *testing.T) {
	parallel(t)
	pv, imports := shippedVerifier(t)
	narrow := narrowVerifier(pv)
	for _, tc := range []struct {
		pkg  string
		keys []string
	}{
		{"strings", []string{"strings.SplitN", "strings.SplitAfterN"}},
		{"bytes", []string{"bytes.SplitN", "bytes.SplitAfterN"}},
	} {
		pkg, err := imports.Import(tc.pkg)
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range tc.keys {
			fn := contractOfKey(t, narrow, pkg, key)
			holds := func(length, n int) bool {
				check := &sequenceCheck{t: t, pv: narrow, fn: fn, given: map[*types.Var]*logic.Term{
					fn.params[0]: lengthTerm(length),
					fn.params[1]: logic.Bytes(","),
					fn.params[2]: logic.IntLit(int64(n)),
				}}
				return check.holds(fn.requires)
			}
			if !holds(math.MaxInt32-1, 2) {
				t.Errorf("%s on 386 should hold at |s| = MaxInt32-1, n = 2", key)
			}
			if holds(math.MaxInt32, 2) {
				t.Errorf("%s on 386 must reject |s| = MaxInt32, n = 2 (len(s)+1 wraps)", key)
			}
			if !holds(math.MaxInt32, 0) {
				t.Errorf("%s on 386 should hold at |s| = MaxInt32, n = 0", key)
			}
		}
	}
	// bytes.Clone calls append([]byte{}, b...), whose growslice roundupsize
	// wraps int(capmem) to negative on 386 at |b| = MaxInt32.
	bytesPkg, err := imports.Import("bytes")
	if err != nil {
		t.Fatal(err)
	}
	cloneFn := contractOfKey(t, narrow, bytesPkg, "bytes.Clone")
	cloneHolds := func(length int) bool {
		check := &sequenceCheck{t: t, pv: narrow, fn: cloneFn, given: map[*types.Var]*logic.Term{
			cloneFn.params[0]: lengthTerm(length),
		}}
		return check.holds(cloneFn.requires)
	}
	if !cloneHolds(math.MaxInt32 - 65536) {
		t.Errorf("bytes.Clone on 386 should hold at |b| = MaxInt32 - 65536")
	}
	if cloneHolds(math.MaxInt32) {
		t.Errorf("bytes.Clone on 386 must reject |b| = MaxInt32 (growslice roundupsize wraps cap)")
	}
}

func binaryReadHarness(order any, need int, call func([]byte) any) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		n := []int{0, 1, need - 1, need, need + 1, need + 4}[rng.Intn(6)]
		if n < 0 {
			n = 0
		}
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Intn(256))
		}
		before := snapshot(order, b)
		var res any
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			res = call(b)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{order, b}, panicked: panicked}
		}
		return sample{before: before, after: []any{order, b}, results: []any{res}}
	}
}

func binaryPutHarness(order any, need int, val func(*rand.Rand) any, call func([]byte, any)) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		n := []int{0, 1, need - 1, need, need + 1, need + 4}[rng.Intn(6)]
		if n < 0 {
			n = 0
		}
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Intn(256))
		}
		v := val(rng)
		before := snapshot(order, b, v)
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			call(b, v)
		}()
		return sample{before: before, after: []any{order, b, v}, panicked: panicked}
	}
}

func binaryAppendHarness(order any, val func(*rand.Rand) any, call func([]byte, any) []byte) func(rng *rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		b, v := roomyBytes(rng), val(rng)
		before := snapshot(order, b, v)
		return sample{before: before, after: []any{order, b, v}, results: []any{call(b, v)}}
	}
}

func randomBase64Encoding(rng *rand.Rand) *base64.Encoding {
	encs := []*base64.Encoding{
		nil,
		{},
		base64.StdEncoding,
		base64.URLEncoding,
		base64.RawStdEncoding,
		base64.RawURLEncoding,
		base64.StdEncoding.Strict(),
	}
	return encs[rng.Intn(len(encs))]
}

// joinErrorHarness tests errors.Join with mixes of nil, standard, and
// recordingError values, verifying that Join calls no method of errs during
// the call and that joined.Error() calls only Error() and no lookedFor method.
func joinErrorHarness(rng *rand.Rand) sample {
	k := &keptLog{goroutine: goroutineID()}
	n := rng.Intn(5)
	errs := make([]error, n)
	for i := range errs {
		errs[i] = []error{nil, nil, errors.New("boom"), io.EOF, recordingError{log: k, wrapping: fs.ErrNotExist}}[rng.Intn(5)]
	}
	before := snapshot(errs)
	done := k.enter()
	joined := errors.Join(errs...)
	done()
	k.check()
	// Verify joined.Error() invokes only Error() and none of the other lookedFor methods.
	if joined != nil {
		k2 := &keptLog{}
		errs2 := make([]error, len(errs))
		for i, e := range errs {
			if _, ok := e.(recordingError); ok {
				errs2[i] = recordingError{log: k2, allowError: true, wrapping: fs.ErrNotExist}
			} else {
				errs2[i] = e
			}
		}
		j2 := errors.Join(errs2...)
		done2 := k2.enter()
		_ = j2.Error()
		done2()
		k2.check()
	}
	return sample{before: before, after: []any{errs}, results: []any{joined}}
}

func randomStringsReader(rng *rand.Rand) *strings.Reader {
	switch rng.Intn(6) {
	case 0:
		return nil
	case 1:
		return strings.NewReader("")
	case 2:
		return strings.NewReader(utf8Text(rng))
	case 3:
		r := strings.NewReader(utf8Text(rng))
		_, _ = r.ReadByte()
		return r
	case 4:
		r := strings.NewReader(utf8Text(rng))
		_, _, _ = r.ReadRune()
		return r
	default:
		r := strings.NewReader(utf8Text(rng))
		_, _ = r.Read(make([]byte, 32))
		return r
	}
}

func stringsReaderHarness(call func(*strings.Reader) []any) func(*rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		r := randomStringsReader(rng)
		before := snapshot(r)
		var res []any
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			res = call(r)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{r}, panicked: panicked}
		}
		return sample{before: before, after: []any{r}, results: res}
	}
}

func randomBytesReader(rng *rand.Rand) *bytes.Reader {
	switch rng.Intn(6) {
	case 0:
		return nil
	case 1:
		return bytes.NewReader(nil)
	case 2:
		return bytes.NewReader([]byte(utf8Text(rng)))
	case 3:
		r := bytes.NewReader([]byte(utf8Text(rng)))
		_, _ = r.ReadByte()
		return r
	case 4:
		r := bytes.NewReader([]byte(utf8Text(rng)))
		_, _, _ = r.ReadRune()
		return r
	default:
		r := bytes.NewReader([]byte(utf8Text(rng)))
		_, _ = r.Read(make([]byte, 32))
		return r
	}
}

func bytesReaderHarness(call func(*bytes.Reader) []any) func(*rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		r := randomBytesReader(rng)
		before := snapshot(r)
		var res []any
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			res = call(r)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{r}, panicked: panicked}
		}
		return sample{before: before, after: []any{r}, results: res}
	}
}

func randomBigInt(rng *rand.Rand) *big.Int {
	switch rng.Intn(10) {
	case 0:
		return nil
	case 1:
		return new(big.Int)
	case 2:
		return big.NewInt(1)
	case 3:
		return big.NewInt(-1)
	case 4:
		return big.NewInt(math.MaxInt64)
	case 5:
		return big.NewInt(math.MinInt64)
	case 6:
		return new(big.Int).SetUint64(math.MaxUint64)
	case 7:
		return new(big.Int).Lsh(big.NewInt(1), 100)
	case 8:
		return new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 100))
	default:
		return big.NewInt(randomInt64(rng))
	}
}

func bigIntUnaryHarness(call func(*big.Int) any) func(*rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		x := randomBigInt(rng)
		before := snapshot(x)
		var res any
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			res = call(x)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{x}, panicked: panicked}
		}
		return sample{before: before, after: []any{x}, results: []any{res}}
	}
}

func bigIntBinaryHarness(call func(*big.Int, *big.Int) any) func(*rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		x, y := randomBigInt(rng), randomBigInt(rng)
		if rng.Intn(4) == 0 {
			y = x
		}
		before := snapshot(x, y)
		var res any
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			res = call(x, y)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{x, y}, panicked: panicked}
		}
		return sample{before: before, after: []any{x, y}, results: []any{res}}
	}
}

// checkTimerEntries runs the shipped entries of time.NewTimer, (*time.Timer).Stop,
// and (*time.Timer).Reset, verifying the ready ghost state, fresh allocation,
// and that nil or uninitialized (&time.Timer{}) receivers panic when called.
func checkTimerEntries(t *testing.T, pv *pkgVerifier, pkg *types.Package, key string) {
	fn := contractOfKey(t, pv, pkg, key)
	var timers []*time.Timer
	defer func() {
		for _, tm := range timers {
			tm.Stop()
		}
	}()
	newSampleTimer := func(rng *rand.Rand) (*time.Timer, bool) {
		switch rng.Intn(6) {
		case 0:
			return nil, false
		case 1:
			// Also sample nil with ready=true so dropping t != nil alone is caught.
			return nil, true
		case 2:
			return &time.Timer{}, false
		case 3:
			tm := time.NewTimer(time.Hour)
			timers = append(timers, tm)
			return tm, true
		case 4:
			tm := time.NewTimer(0)
			timers = append(timers, tm)
			return tm, true
		default:
			tm := time.NewTimer(time.Hour)
			tm.Stop()
			timers = append(timers, tm)
			return tm, true
		}
	}
	var harness func(*rand.Rand) sample
	switch key {
	case "time.NewTimer":
		harness = func(rng *rand.Rand) sample {
			d := []time.Duration{-time.Second, 0, time.Nanosecond, time.Hour, time.Duration(math.MaxInt64)}[rng.Intn(5)]
			tm := time.NewTimer(d)
			timers = append(timers, tm)
			return sample{
				before:  []any{d},
				results: []any{tm},
				ghost: func(name, state string, primed bool) (bool, bool) {
					return true, name == "result" && state == "ready"
				},
			}
		}
	case "(*time.Timer).Stop":
		harness = func(rng *rand.Rand) sample {
			tm, ready := newSampleTimer(rng)
			before := snapshot(tm)
			var res bool
			var panicked any
			func() {
				defer func() { panicked = recover() }()
				res = tm.Stop()
			}()
			ghost := func(name, state string, primed bool) (bool, bool) {
				if name != "t" || state != "ready" {
					return false, false
				}
				return ready, true
			}
			if panicked != nil {
				return sample{before: before, after: []any{tm}, panicked: panicked, ghost: ghost}
			}
			return sample{before: before, after: []any{tm}, results: []any{res}, ghost: ghost}
		}
	case "(*time.Timer).Reset":
		harness = func(rng *rand.Rand) sample {
			tm, ready := newSampleTimer(rng)
			d := []time.Duration{-time.Second, 0, time.Nanosecond, time.Hour}[rng.Intn(4)]
			before := snapshot(tm, d)
			var res bool
			var panicked any
			func() {
				defer func() { panicked = recover() }()
				res = tm.Reset(d)
			}()
			ghost := func(name, state string, primed bool) (bool, bool) {
				if name != "t" || state != "ready" {
					return false, false
				}
				return ready, true
			}
			if panicked != nil {
				return sample{before: before, after: []any{tm, d}, panicked: panicked, ghost: ghost}
			}
			return sample{before: before, after: []any{tm, d}, results: []any{res}, ghost: ghost}
		}
	default:
		t.Fatalf("unexpected timer key %s", key)
	}
	met := coverage{}
	checkContract(t, pv, key, fn, harness, met)
	met.require(t, fn)
}

func randomURLText(rng *rand.Rand) string {
	cases := []string{
		"",
		"/",
		"/path/to/file?a=1&b=2#frag",
		"http://example.com:8080/p?q=1#f",
		"https://user:pass@[::1]:443/a%20b",
		"http://[fe80::1%25en0]:80/",
		"http://[bad]/",
		"http://[::1]:bad/",
		"http://example.com:99999999/",
		"http://a%zz/",
		"http://a\x00b/",
		"http://example.com/a%2",
		"://missing-scheme",
		"http://bad host/",
		utf8Text(rng),
	}
	return cases[rng.Intn(len(cases))]
}

func randomEscapedURL(rng *rand.Rand) string {
	cases := []string{
		"",
		"plain",
		"a+b%20c%2Fd",
		"%zz",
		"%",
		"%2",
		"hello%25world",
		url.QueryEscape(utf8Text(rng)),
		url.PathEscape(utf8Text(rng)),
	}
	return cases[rng.Intn(len(cases))]
}

func randomInt32(rng *rand.Rand) int32 {
	edges := []int32{math.MinInt32, -1, 0, 1, math.MaxInt32}
	if rng.Intn(2) == 0 {
		return edges[rng.Intn(len(edges))]
	}
	return int32(rng.Uint32())
}

func randomUint32(rng *rand.Rand) uint32 {
	edges := []uint32{0, 1, math.MaxUint32}
	if rng.Intn(2) == 0 {
		return edges[rng.Intn(len(edges))]
	}
	return rng.Uint32()
}

func randomUint64(rng *rand.Rand) uint64 {
	edges := []uint64{0, 1, math.MaxUint64}
	if rng.Intn(2) == 0 {
		return edges[rng.Intn(len(edges))]
	}
	return rng.Uint64()
}

func randomAtomicBool(rng *rand.Rand) *atomic.Bool {
	if rng.Intn(5) == 0 {
		return nil
	}
	var b atomic.Bool
	b.Store(rng.Intn(2) == 0)
	return &b
}

func randomAtomicInt32(rng *rand.Rand) *atomic.Int32 {
	if rng.Intn(5) == 0 {
		return nil
	}
	var x atomic.Int32
	x.Store(randomInt32(rng))
	return &x
}

func randomAtomicInt64(rng *rand.Rand) *atomic.Int64 {
	if rng.Intn(5) == 0 {
		return nil
	}
	var x atomic.Int64
	x.Store(randomInt64(rng))
	return &x
}

func randomAtomicUint32(rng *rand.Rand) *atomic.Uint32 {
	if rng.Intn(5) == 0 {
		return nil
	}
	var x atomic.Uint32
	x.Store(randomUint32(rng))
	return &x
}

func randomAtomicUint64(rng *rand.Rand) *atomic.Uint64 {
	if rng.Intn(5) == 0 {
		return nil
	}
	var x atomic.Uint64
	x.Store(randomUint64(rng))
	return &x
}

func atomicUnaryHarness[P any](gen func(*rand.Rand) P, call func(P) any) func(*rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		x := gen(rng)
		before := snapshot(x)
		var res any
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			res = call(x)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{x}, panicked: panicked}
		}
		return sample{before: before, after: []any{x}, results: []any{res}}
	}
}

func atomicStoreHarness[P, V any](gen func(*rand.Rand) P, genV func(*rand.Rand) V, call func(P, V)) func(*rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		x, v := gen(rng), genV(rng)
		before := snapshot(x, v)
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			call(x, v)
		}()
		return sample{before: before, after: []any{x, v}, panicked: panicked}
	}
}

func atomicSwapHarness[P, V any](gen func(*rand.Rand) P, genV func(*rand.Rand) V, call func(P, V) V) func(*rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		x, v := gen(rng), genV(rng)
		before := snapshot(x, v)
		var res V
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			res = call(x, v)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{x, v}, panicked: panicked}
		}
		return sample{before: before, after: []any{x, v}, results: []any{res}}
	}
}

func atomicCASHarness[P, V any](gen func(*rand.Rand) P, genV func(*rand.Rand) V, call func(P, V, V) bool) func(*rand.Rand) sample {
	return func(rng *rand.Rand) sample {
		x, oldV, newV := gen(rng), genV(rng), genV(rng)
		before := snapshot(x, oldV, newV)
		var swapped bool
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			swapped = call(x, oldV, newV)
		}()
		if panicked != nil {
			return sample{before: before, after: []any{x, oldV, newV}, panicked: panicked}
		}
		return sample{before: before, after: []any{x, oldV, newV}, results: []any{swapped}}
	}
}

// checkCondEntries runs the shipped entries of sync.NewCond, (*sync.Cond).Broadcast,
// and (*sync.Cond).Signal using a probedLocker that fails if Lock, Unlock, or any
// lookedFor method is invoked, and verifies nil receiver panics and the used ghost state.
func checkCondEntries(t *testing.T, pv *pkgVerifier, pkg *types.Package, key string) {
	fn := contractOfKey(t, pv, pkg, key)
	var harness func(*rand.Rand) sample
	switch key {
	case "sync.NewCond":
		harness = func(rng *rand.Rand) sample {
			k := &keptLog{}
			var l sync.Locker
			switch rng.Intn(4) {
			case 0:
				l = nil
			case 1:
				l = &sync.Mutex{}
			default:
				l = probedLocker{report: func(what string) { k.called(what) }}
			}
			before := snapshot(l)
			done := k.enter()
			c := sync.NewCond(l)
			done()
			k.check()
			return sample{
				before:  before,
				after:   []any{l},
				results: []any{c},
				ghost: func(name, state string, primed bool) (bool, bool) {
					return false, name == "result" && state == "used"
				},
			}
		}
	case "(*sync.Cond).Broadcast", "(*sync.Cond).Signal":
		harness = func(rng *rand.Rand) sample {
			k := &keptLog{}
			var c *sync.Cond
			wasUsed := false
			switch rng.Intn(4) {
			case 0:
				c = nil
			case 1:
				c = sync.NewCond(probedLocker{report: func(what string) { k.called(what) }})
			case 2:
				c = sync.NewCond(probedLocker{report: func(what string) { k.called(what) }})
				c.Signal()
				wasUsed = true
			default:
				c = &sync.Cond{}
			}
			before := snapshot(c)
			var panicked any
			done := k.enter()
			func() {
				defer func() { panicked = recover() }()
				if key == "(*sync.Cond).Broadcast" {
					c.Broadcast()
				} else {
					c.Signal()
				}
			}()
			done()
			k.check()
			ghost := func(name, state string, primed bool) (bool, bool) {
				if name != "c" || state != "used" {
					return false, false
				}
				return primed || wasUsed, true
			}
			return sample{before: before, after: []any{c}, panicked: panicked, ghost: ghost}
		}
	default:
		t.Fatalf("unexpected cond key %s", key)
	}
	met := coverage{}
	checkContract(t, pv, key, fn, harness, met)
	met.require(t, fn)
}

// TestCondCopyPanics verifies that copying a sync.Cond after first use panics
// with copyChecker, matching what the sync.Cond used state declaration guards.
func TestCondCopyPanics(t *testing.T) {
	parallel(t)
	var m sync.Mutex
	c := sync.NewCond(&m)
	c.Broadcast()
	copied := *c //nolint:govet // intentionally testing copyChecker panic
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "sync.Cond is copied") {
			t.Fatalf("calling Signal on copied used Cond gave %v, want sync.Cond is copied", r)
		}
	}()
	copied.Signal()
}
