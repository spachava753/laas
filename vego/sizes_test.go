package vego

import (
	"go/types"
	"testing"

	"github.com/spachava753/laas/vego/internal/logic"
	"golang.org/x/tools/go/analysis"
)

// TestRewriteMarked checks where a marked bound is replaced: an atom
// Le(t, mark) under And, Or, the consequent of Implies, and a quantifier's
// body, where a smaller bound gives a stronger hypothesis and dropping it a
// weaker one; and nowhere else, where either would change what the
// hypothesis says in the other direction (F2 of the design review of F38).
func TestRewriteMarked(t *testing.T) {
	parallel(t)
	mark := logic.IntLit(1 << 48)
	marks := map[*logic.Term]bool{mark: true}
	x, y := logic.Const("x", logic.Int), logic.Const("y", logic.Int)
	smaller := logic.IntLit(1000)
	with := func(atom *logic.Term) *logic.Term { return logic.Le(atom.Args[0], smaller) }
	k := logic.Bound("k", logic.Int)
	positive := []*logic.Term{
		logic.Le(x, mark),
		logic.And(logic.Le(x, mark), logic.Le(y, logic.IntLit(3))),
		logic.Or(logic.Eq(x, logic.IntLit(0)), logic.Le(x, mark)),
		logic.Implies(logic.Le(y, logic.IntLit(3)), logic.Le(x, mark)),
		logic.Forall(k, logic.Implies(logic.Le(logic.IntLit(0), k), logic.Le(logic.Add(x, k), mark))),
	}
	for _, hyp := range positive {
		got, ok := rewriteMarked(hyp, marks, with)
		if !ok || holdsMark(got, marks) || !containsTerm(got, smaller) {
			t.Errorf("rewriteMarked(%s) = %s, %v; want the mark replaced", hyp, got, ok)
		}
	}
	elsewhere := []*logic.Term{
		logic.Not(logic.Le(x, mark)),
		logic.Implies(logic.Le(x, mark), logic.Le(y, logic.IntLit(3))),
		logic.Eq(x, mark),
		logic.Le(mark, x),
		logic.Le(logic.Add(x, mark), y),
		logic.Iff(logic.Le(x, mark), logic.Le(y, logic.IntLit(3))),
		logic.And(logic.Le(x, mark), logic.Not(logic.Le(y, mark))),
	}
	for _, hyp := range elsewhere {
		if got, ok := rewriteMarked(hyp, marks, with); ok {
			t.Errorf("rewriteMarked(%s) = %s; a mark that does not stand only as an upper bound in a weakening position must leave the hypothesis alone", hyp, got)
		}
	}
	unmarked := logic.Le(x, logic.IntLit(1<<48))
	if got, ok := rewriteMarked(unmarked, marks, with); !ok || got != unmarked {
		t.Errorf("rewriteMarked(%s) = %s, %v; a bound by the same number that is not the mark must stay", unmarked, got, ok)
	}
}

// containsTerm reports whether t holds sub, by pointer.
func containsTerm(t, sub *logic.Term) bool {
	if t == sub {
		return true
	}
	for _, arg := range t.Args {
		if containsTerm(arg, sub) {
			return true
		}
	}
	return false
}

// shippedClasses is the class of every shipped entry in the bound on every
// value under a declared memory (sizes.go, and the ROADMAP's Sizes under a
// declared memory), each read from the source of Go 1.26.6 and 1.27.3:
// what it exposes of new memory is written (W), it reserves at most the
// array of an operand, which keeps the bound by the operand's (O), it
// reserves by a number and its entry declares what keeps the bound (N), it
// reserves a constant (C), or it exposes no memory it made (none: a part
// of what it is handed, a number, a boolean, or nothing). The parsers of
// strconv are W: on an error they return a *NumError that holds a copy of
// their input (F23 of the review of step 2c).
var shippedClasses = map[string][]string{
	"N": {
		"(*bytes.Buffer).Grow", "(*strings.Builder).Grow", "slices.Grow", "os.ReadFile",
		"bytes.SplitN", "bytes.SplitAfterN", "strings.SplitN", "strings.SplitAfterN",
	},
	"C": {
		"(*bufio.Scanner).Scan", "(*regexp.Regexp).Match", "(*regexp.Regexp).MatchString", "bufio.NewReader", "bufio.NewScanner",
		"bufio.NewWriter", "context.WithoutCancel", "crypto/md5.Sum", "crypto/sha256.Sum256", "(*encoding/json.Encoder).SetEscapeHTML", "io.LimitReader", "io.MultiWriter", "io.NopCloser", "io.TeeReader",
		"log.New", "math/big.NewInt", "net.SplitHostPort", "net/http.NewServeMux", "os.Create", "os.Open", "(*os.File).Stat", "sort.Slice", "sort.SliceStable",
		"strings.NewReader", "sync.NewCond", "time.NewTimer",
	},
	"O": {
		"(*encoding/base64.Encoding).DecodeString", "bytes.Map", "bytes.ToLower", "bytes.ToTitle", "bytes.ToUpper", "(embed.FS).ReadDir",
	},
	"W": {
		"strconv.Atoi", "strconv.ParseBool", "strconv.ParseFloat", "strconv.ParseInt", "strconv.ParseUint",
		"strconv.FormatFloat", "strconv.AppendFloat", "strconv.FormatUint", "strconv.AppendUint", "strconv.AppendQuote",
		"(*bufio.Scanner).Text", "(*bytes.Buffer).ReadBytes", "(*bytes.Buffer).ReadString", "(*bytes.Buffer).String", "(*bytes.Buffer).Write", "(*bytes.Buffer).WriteByte", "(*bytes.Buffer).WriteRune",
		"(*bytes.Buffer).WriteString", "(*encoding/json.Decoder).Decode", "(*encoding/json.Encoder).Encode", "(*log.Logger).Print",
		"(*log.Logger).Printf", "(*log.Logger).Println", "(*net/url.URL).Query", "(*regexp.Regexp).FindStringSubmatch",
		"(*strings.Builder).Write", "(*strings.Builder).WriteByte", "(*strings.Builder).WriteRune", "(*strings.Builder).WriteString",
		"(*encoding/base64.Encoding).AppendEncode", "(*encoding/base64.Encoding).EncodeToString",
		"(encoding/binary.bigEndian).AppendUint16", "(encoding/binary.bigEndian).AppendUint32", "(encoding/binary.bigEndian).AppendUint64",
		"(encoding/binary.littleEndian).AppendUint16", "(encoding/binary.littleEndian).AppendUint32", "(encoding/binary.littleEndian).AppendUint64",
		"(encoding/json.Number).Float64", "(encoding/json.Number).Int64",
		"(net/http.Header).Set", "(time.Duration).String",
		"bytes.Clone", "bytes.Fields", "bytes.FieldsFunc", "bytes.Join", "bytes.NewBufferString", "bytes.Repeat", "bytes.Replace", "bytes.ReplaceAll",
		"bytes.Split", "bytes.SplitAfter",
		"encoding/hex.EncodeToString", "encoding/json.Marshal", "encoding/json.MarshalIndent", "encoding/json.Unmarshal", "errors.Join", "fmt.Fprint",
		"fmt.Fprintf", "fmt.Fprintln", "fmt.Print", "fmt.Printf", "fmt.Println", "fmt.Sprint", "fmt.Sprintf", "fmt.Sprintln", "io.MultiReader",
		"io.WriteString", "log.Fatal", "log.Fatalf", "log.Fatalln", "log.Print", "log.Printf", "log.Println", "maps.Clone", "maps.Copy",
		"mime.ParseMediaType", "net.JoinHostPort", "net/http.Error", "net/http.NotFound",
		"net/url.Parse", "net/url.ParseRequestURI", "net/url.PathEscape", "net/url.PathUnescape", "net/url.QueryEscape", "net/url.QueryUnescape",
		"os.Getenv", "os.Getwd", "os.LookupEnv", "os.Lstat", "os.MkdirAll", "os.Remove", "os.Stat",
		"os.WriteFile", "path.Clean", "path.Dir", "path.Join", "path/filepath.Clean", "path/filepath.Dir", "path/filepath.FromSlash", "path/filepath.Join",
		"path/filepath.Rel", "path/filepath.ToSlash", "regexp.Compile", "regexp.MustCompile", "regexp.MustCompilePOSIX", "slices.Clone", "slices.Insert",
		"strconv.AppendInt", "strconv.FormatInt", "strconv.Itoa", "strconv.Quote", "strconv.Unquote", "strings.Fields", "strings.FieldsFunc",
		"strings.Join", "strings.Map", "strings.Repeat", "strings.Replace", "strings.ReplaceAll", "strings.Split", "strings.SplitAfter",
		"strings.ToLower", "strings.ToTitle", "strings.ToUpper", "time.Parse", "time.ParseDuration", "time.ParseInLocation", "unicode/utf8.AppendRune",
		"io.ReadAll", "io/ioutil.ReadAll", "(*bufio.Reader).ReadString", "(*bufio.Reader).ReadBytes", "os.ReadDir", "(embed.FS).ReadFile",
	},
	"none": {
		"(*bytes.Buffer).Read", "(io/fs.DirEntry).Name", "(io/fs.DirEntry).IsDir", "(io/fs.DirEntry).Type",
		"(io/fs.FileInfo).IsDir", "(io/fs.FileInfo).ModTime", "(io/fs.FileInfo).Mode", "(io/fs.FileInfo).Name", "(io/fs.FileInfo).Size",
		"(io/fs.FileMode).IsDir",
		"(*encoding/base64.Encoding).Decode", "(*encoding/base64.Encoding).DecodedLen", "(*encoding/base64.Encoding).Encode", "(*encoding/base64.Encoding).EncodedLen",
		"(encoding/binary.bigEndian).PutUint16", "(encoding/binary.bigEndian).PutUint32", "(encoding/binary.bigEndian).PutUint64",
		"(encoding/binary.bigEndian).Uint16", "(encoding/binary.bigEndian).Uint32", "(encoding/binary.bigEndian).Uint64",
		"(encoding/binary.littleEndian).PutUint16", "(encoding/binary.littleEndian).PutUint32", "(encoding/binary.littleEndian).PutUint64",
		"(encoding/binary.littleEndian).Uint16", "(encoding/binary.littleEndian).Uint32", "(encoding/binary.littleEndian).Uint64",
		"(encoding/json.Number).String",
		"(io/fs.FileMode).IsRegular", "(io/fs.FileMode).Type",
		"(*bufio.Reader).ReadByte", "(*bufio.Reader).ReadRune", "(*bufio.Scanner).Err", "(*bufio.Writer).Flush", "(*bufio.Writer).Write", "(*bufio.Writer).WriteByte",
		"(*bufio.Writer).WriteString", "(*bytes.Buffer).Available", "(*bytes.Buffer).Bytes", "(*bytes.Buffer).Cap", "(*bytes.Buffer).Len",
		"(*bytes.Buffer).Next", "(*bytes.Buffer).ReadByte", "(*bytes.Buffer).ReadRune", "(*bytes.Buffer).Reset", "(*bytes.Buffer).Truncate",
		"(*bytes.Buffer).UnreadByte", "(*bytes.Buffer).UnreadRune",
		"(*bytes.Reader).Len", "(*bytes.Reader).Read", "(*bytes.Reader).ReadByte", "(*bytes.Reader).ReadRune", "(*bytes.Reader).Size",
		"(*bytes.Reader).UnreadByte", "(*bytes.Reader).UnreadRune",
		"(*math/big.Int).BitLen", "(*math/big.Int).Cmp", "(*math/big.Int).CmpAbs", "(*math/big.Int).Int64",
		"(*math/big.Int).IsInt64", "(*math/big.Int).IsUint64", "(*math/big.Int).Sign", "(*math/big.Int).Uint64",
		"(*net/http.Request).Context", "(*net/http.Request).PathValue", "(*net/url.URL).Hostname", "(*net/url.URL).Port",
		"(*os.File).Close", "(*os.File).Name", "(*os.File).Read", "(*os.File).Write", "(*os.File).WriteString",
		"(*regexp.Regexp).FindString", "(*strings.Builder).Len", "(*strings.Builder).Reset", "(*strings.Builder).String",
		"(*strings.Reader).Len", "(*strings.Reader).Read", "(*strings.Reader).ReadByte", "(*strings.Reader).ReadRune", "(*strings.Reader).Size",
		"(*strings.Reader).UnreadByte", "(*strings.Reader).UnreadRune",
		"(*sync.Cond).Broadcast", "(*sync.Cond).Signal",
		"(*sync.Mutex).Lock",
		"(*sync.Mutex).TryLock", "(*sync.Mutex).Unlock", "(*sync.Once).Do", "(*sync.RWMutex).Lock", "(*sync.RWMutex).RLock",
		"(*sync.RWMutex).RUnlock", "(*sync.RWMutex).TryLock", "(*sync.RWMutex).TryRLock", "(*sync.RWMutex).Unlock",
		"(*sync/atomic.Bool).CompareAndSwap", "(*sync/atomic.Bool).Load", "(*sync/atomic.Bool).Store", "(*sync/atomic.Bool).Swap",
		"(*sync/atomic.Int32).Add", "(*sync/atomic.Int32).CompareAndSwap", "(*sync/atomic.Int32).Load", "(*sync/atomic.Int32).Store", "(*sync/atomic.Int32).Swap",
		"(*sync/atomic.Int64).Add", "(*sync/atomic.Int64).CompareAndSwap", "(*sync/atomic.Int64).Load", "(*sync/atomic.Int64).Store", "(*sync/atomic.Int64).Swap",
		"(*sync/atomic.Pointer[T]).Load",
		"(*sync/atomic.Uint32).Add", "(*sync/atomic.Uint32).CompareAndSwap", "(*sync/atomic.Uint32).Load", "(*sync/atomic.Uint32).Store", "(*sync/atomic.Uint32).Swap",
		"(*sync/atomic.Uint64).Add", "(*sync/atomic.Uint64).CompareAndSwap", "(*sync/atomic.Uint64).Load", "(*sync/atomic.Uint64).Store", "(*sync/atomic.Uint64).Swap",
		"(*sync/atomic.Value).Load",
		"(*time.Timer).Reset", "(*time.Timer).Stop", "(context.Context).Err",
		"(io.Closer).Close", "(io.Reader).Read", "(io.StringWriter).WriteString", "(io.Writer).Write", "(net/http.Header).Del",
		"(net/http.Header).Get", "(net/http.ResponseWriter).Header", "(net/http.ResponseWriter).Write", "(net/http.ResponseWriter).WriteHeader",
		"(net/url.Values).Get", "(time.Duration).Abs", "(time.Duration).Hours", "(time.Duration).Microseconds", "(time.Duration).Milliseconds",
		"(time.Duration).Minutes", "(time.Duration).Nanoseconds", "(time.Duration).Round", "(time.Duration).Seconds", "(time.Duration).Truncate",
		"(time.Time).Add", "(time.Time).AddDate", "(time.Time).After", "(time.Time).Before", "(time.Time).Date", "(time.Time).Day", "(time.Time).Equal",
		"(time.Time).Hour", "(time.Time).In", "(time.Time).IsZero", "(time.Time).Local", "(time.Time).Location", "(time.Time).Minute", "(time.Time).Month",
		"(time.Time).Nanosecond", "(time.Time).Round", "(time.Time).Second", "(time.Time).Sub", "(time.Time).Truncate", "(time.Time).UTC",
		"(time.Time).Unix", "(time.Time).UnixMicro", "(time.Time).UnixMilli", "(time.Time).UnixNano", "(time.Time).Weekday", "(time.Time).Year",
		"(time.Time).YearDay", "(time.Time).Zone",
		"bytes.Compare", "bytes.Contains", "bytes.ContainsAny", "bytes.ContainsFunc", "bytes.ContainsRune", "bytes.Count", "bytes.Cut",
		"bytes.CutPrefix", "bytes.CutSuffix", "bytes.Equal", "bytes.EqualFold", "bytes.HasPrefix",
		"bytes.HasSuffix", "bytes.Index", "bytes.IndexAny", "bytes.IndexByte", "bytes.IndexFunc", "bytes.IndexRune", "bytes.LastIndex",
		"bytes.LastIndexByte", "bytes.LastIndexFunc", "bytes.Trim", "bytes.TrimFunc", "bytes.TrimLeft", "bytes.TrimLeftFunc", "bytes.TrimPrefix",
		"bytes.TrimRight", "bytes.TrimRightFunc", "bytes.TrimSpace", "bytes.TrimSuffix", "cmp.Compare", "cmp.Or",
		"context.Background", "context.CancelFunc", "context.TODO", "io.ReadAtLeast", "io.ReadFull", "maps.DeleteFunc",
		"math.Abs", "math.Atan2", "math.Cbrt", "math.Ceil", "math.Copysign", "math.Cos", "math.Exp", "math.Float32bits", "math.Float32frombits",
		"math.Float64bits", "math.Float64frombits", "math.Floor", "math.Inf", "math.IsInf", "math.IsNaN",
		"math.Log", "math.Log10", "math.Max", "math.Min", "math.Mod", "math.Modf", "math.NaN", "math.Pow", "math.Round", "math.Signbit", "math.Sin", "math.Sqrt", "math.Trunc",
		"math/rand.Float32", "math/rand.Float64", "math/rand.Int", "math/rand.Int31", "math/rand.Int31n", "math/rand.Int63", "math/rand.Int63n",
		"math/rand.Intn", "math/rand.Uint32", "math/rand.Uint64", "net/http.StatusText", "os.Exit", "os.IsExist", "os.IsNotExist", "os.IsPermission", "os.IsTimeout", "path.Base",
		"path.Ext", "path.IsAbs", "path.Split", "path/filepath.Base", "path/filepath.Ext", "path/filepath.IsAbs", "path/filepath.IsLocal", "path/filepath.Match", "path/filepath.Split", "slices.BinarySearch",
		"slices.Clip", "slices.Compact", "slices.Contains", "slices.ContainsFunc", "slices.Delete", "slices.DeleteFunc", "slices.Equal", "slices.EqualFunc",
		"slices.Index", "slices.IndexFunc", "slices.IsSorted", "slices.Max", "slices.Min", "slices.Reverse", "slices.Sort", "slices.SortFunc", "slices.SortStableFunc", "sort.Find", "sort.Ints",
		"sort.IntsAreSorted", "sort.Search", "sort.SearchInts", "sort.Strings", "strconv.CanBackquote", "strconv.FormatBool", "strconv.UnquoteChar",
		"strings.Contains", "strings.ContainsAny", "strings.ContainsFunc", "strings.ContainsRune", "strings.Count", "strings.Cut", "strings.CutPrefix", "strings.CutSuffix", "strings.EqualFold",
		"strings.HasPrefix", "strings.HasSuffix", "strings.Index", "strings.IndexAny", "strings.IndexByte", "strings.IndexFunc", "strings.IndexRune", "strings.LastIndex",
		"strings.LastIndexByte", "strings.LastIndexFunc", "strings.Trim", "strings.TrimFunc", "strings.TrimLeft", "strings.TrimLeftFunc", "strings.TrimPrefix",
		"strings.TrimRight", "strings.TrimRightFunc", "strings.TrimSpace", "strings.TrimSuffix", "time.Date", "time.Now", "time.Since", "time.Sleep",
		"time.Unix", "time.Until", "unicode.In", "unicode.Is", "unicode.IsDigit", "unicode.IsLetter", "unicode.IsLower", "unicode.IsNumber", "unicode.IsPrint", "unicode.IsSpace", "unicode.IsUpper",
		"unicode.ToLower", "unicode.ToUpper",
		"unicode/utf8.DecodeLastRune", "unicode/utf8.DecodeLastRuneInString", "unicode/utf8.DecodeRune", "unicode/utf8.DecodeRuneInString",
		"unicode/utf8.EncodeRune", "unicode/utf8.RuneCount", "unicode/utf8.RuneCountInString", "unicode/utf8.RuneLen",
		"unicode/utf8.Valid", "unicode/utf8.ValidRune", "unicode/utf8.ValidString",
	},
}

// TestEntryClasses checks that every shipped entry has a class, and that
// an entry declares what it must meet under a declared memory exactly when
// it reserves by a number: a new entry is read before it ships.
func TestEntryClasses(t *testing.T) {
	parallel(t)
	class := map[string]string{}
	for name, keys := range shippedClasses {
		for _, key := range keys {
			if _, twice := class[key]; twice {
				t.Errorf("%s is listed twice", key)
			}
			class[key] = name
		}
	}
	seen := map[string]bool{}
	for _, file := range shippedContracts() {
		for key, entry := range file.entries {
			seen[key] = true
			got, listed := class[key]
			switch {
			case !listed:
				t.Errorf("the shipped entry %s has no class in shippedClasses; read what it reserves and what it writes before it ships", key)
			case got == "N" && len(entry.declared) == 0:
				t.Errorf("%s reserves by a number, and its entry declares nothing for a declared memory", key)
			case got != "N" && len(entry.declared) > 0:
				t.Errorf("%s declares clauses for a declared memory and is listed as %s", key, got)
			}
		}
	}
	for key := range class {
		if !seen[key] {
			t.Errorf("shippedClasses lists %s, which has no shipped entry", key)
		}
	}
}

// TestDeclareOffer checks that a message offers to declare a memory only
// where that would take effect, and says that a declared one does not
// where it proves nothing (F28 of the review of step 3b).
func TestDeclareOffer(t *testing.T) {
	parallel(t)
	declared := parseTrustFile("/work/vego-trusted.yaml", []byte("version: 1\nsizes:\n  memory: 256GB\n  reason: r\n"), false)
	offer := func(goarch string, file *trustFile) string {
		v := &fnVerifier{pkgVerifier: &pkgVerifier{pass: &analysis.Pass{Pkg: types.NewPackage("example.com/p", "p"), TypesSizes: types.SizesFor("gc", goarch)}, projectTrust: file}}
		return v.declareOffer("under which it converts")
	}
	for _, c := range []struct {
		goarch string
		file   *trustFile
		want   string
	}{
		{"amd64", nil, "; or, if the machines the program runs on never hold 256GB of its data at once, declare that under sizes in vego-trusted.yaml, under which it converts"},
		{"amd64", declared, ""},
		{"386", nil, ""},
		{"386", declared, "; the memory declared under sizes proves nothing on this platform, where one allocation is at most 4294967295 bytes, less than the 1280000065536 bytes it would bound an array by"},
	} {
		if got := offer(c.goarch, c.file); got != c.want {
			t.Errorf("on %s with a declaration %v: %q, want %q", c.goarch, c.file != nil, got, c.want)
		}
	}
}
