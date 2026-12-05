package vego

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/spachava753/laas/vego/internal/logic"
	"golang.org/x/tools/go/analysis"
)

// probeCalls counts the calls of the methods of fmtProbe.
var probeCalls int

// probeMarks is set in a child process of checkExitEntry, where a count is
// lost when the process ends: a method of a probe then writes probeMark to
// standard output at once (F13 of the review of step 1 of F37).
var probeMarks bool

// probeMark is what a probe writes when probeMarks is set.
const probeMark = "a method of a probe ran"

// ran counts a call of a method fmt must not call, and writes the mark.
func ran(count *int) {
	*count++
	if probeMarks {
		fmt.Fprintln(os.Stdout, probeMark)
	}
}

// fmtProbe has every method fmt calls, all of them on the pointer, so its
// own method set is empty and vego counts it as plain.
type fmtProbe struct{ n int }

func (p *fmtProbe) String() string                { ran(&probeCalls); return "probe" }
func (p *fmtProbe) Error() string                 { ran(&probeCalls); return "probe" }
func (p *fmtProbe) GoString() string              { ran(&probeCalls); return "probe" }
func (p *fmtProbe) Format(f fmt.State, verb rune) { ran(&probeCalls) }

// withProbes holds probes in exported and unexported fields.
type withProbes struct {
	Exported fmtProbe
	hidden   fmtProbe
	N        int
	S        string
}

// probeNest holds probes at every depth the plain rule allows.
type probeNest struct {
	W   withProbes
	Ws  []withProbes
	Wss [][]withProbes
}

// probeName is a named string type without methods.
type probeName string

// badCalls counts the calls of methods fmt must not call on the values of
// the rule for String and Error methods.
var badCalls int

// valueString has String on the value; fmt calls it on a value and through
// a pointer that is not nil.
type valueString struct{ N int }

func (v valueString) String() string { return "value" }

// both is an error and a Stringer; fmt must call Error only.
type both struct{ N int }

func (b both) Error() string  { return "error" }
func (b both) String() string { ran(&badCalls); return "string" }

// nilSafe has String on the pointer and answers for nil.
type nilSafe struct{ N int }

func (p *nilSafe) String() string {
	if p == nil {
		return "nil"
	}
	return "safe"
}

// nilPanics has String on the pointer and panics for nil.
type nilPanics struct{ N int }

func (p *nilPanics) String() string { return strings.Repeat("x", p.N) }

// probeFormat returns a format of every verb and form the reviewers tried
// against fmt, with operands too few or too many.
func probeFormat(rng *rand.Rand) string {
	parts := []string{"%v", "%+v", "%#v", "%s", "%x", "%X", "%q", "%d", "%T", "%p", "%w", "%z", "%[1]v %[1]s", "%6.2v", "% x", "%-8q",
		"%[2]d", "%*d", "%.*s", "%!", "%", "%%", "text "}
	var b strings.Builder
	for range rng.Intn(6) {
		b.WriteString(parts[rng.Intn(len(parts))])
	}
	return b.String()
}

// plainOperands returns values of every shape the rule calls plain, each
// of which holds a probe or is a named type, and errors of known origin.
func plainOperands() []any {
	return []any{
		0, -1, 1 << 62, uint8(200), true, 2.5, "", "text", "\xff\x00", []byte("hi"), []int{1, 2}, []string{"a", ""},
		fmtProbe{3}, withProbes{N: 1, S: "s"}, []withProbes{{N: 2}}, [][]withProbes{{{N: 3}}, nil},
		probeNest{Ws: []withProbes{{}}, Wss: [][]withProbes{{{}}}},
		probeName("x"), []probeName{"a", "b"}, struct {
			A int
			B string
		}{1, "x"},
		nil, errors.New("made"), fmt.Errorf("wrapped: %w", io.EOF),
		// Values whose String or Error method the rule checks.
		valueString{1}, &valueString{2}, (*valueString)(nil), both{3}, &both{4}, &nilSafe{5}, (*nilSafe)(nil), &nilPanics{6}, (*nilPanics)(nil),
	}
}

// TestPlainFormatting checks what the rule for formatting claims of package
// fmt, on which the shipped entries with formats and fmt.Errorf rest:
// formatting a value of a type that the rule calls plain runs none of the
// methods fmt calls, also when the type holds, at any depth, a type whose
// pointer has them all, whatever the verbs, the indices, and the number of
// operands; and of a value with a String or Error method, fmt calls only
// that method, and Error for a value that has both. Every function shipped
// with formats is run.
func TestPlainFormatting(t *testing.T) {
	alone(t)
	scratch = t.TempDir()
	// Values of every shape the rule calls plain, each of which holds a
	// probe or is a named type, and errors of known origin.
	operands := plainOperands()
	// A logger whose output is io.Discard formats nothing, so it writes
	// to a buffer.
	logger := log.New(&bytes.Buffer{}, "p ", log.Lshortfile)
	stdout, err := os.CreateTemp(scratch, "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdout.Close() }()
	saved := os.Stdout
	os.Stdout = stdout
	defer func() { os.Stdout = saved }()
	savedLog := log.Writer()
	log.SetOutput(&bytes.Buffer{})
	defer log.SetOutput(savedLog)
	calls := map[string]func(format string, a []any){
		"fmt.Sprintf":           func(format string, a []any) { _ = fmt.Sprintf(format, a...) },
		"fmt.Sprint":            func(_ string, a []any) { _ = fmt.Sprint(a...) },
		"fmt.Sprintln":          func(_ string, a []any) { _ = fmt.Sprintln(a...) },
		"fmt.Errorf":            func(format string, a []any) { _ = fmt.Errorf(format, a...) },
		"fmt.Fprintf":           func(format string, a []any) { _, _ = fmt.Fprintf(&bytes.Buffer{}, format, a...) },
		"fmt.Fprint":            func(_ string, a []any) { _, _ = fmt.Fprint(&bytes.Buffer{}, a...) },
		"fmt.Fprintln":          func(_ string, a []any) { _, _ = fmt.Fprintln(&bytes.Buffer{}, a...) },
		"fmt.Printf":            func(format string, a []any) { _, _ = fmt.Printf(format, a...) },
		"fmt.Print":             func(_ string, a []any) { _, _ = fmt.Print(a...) },
		"fmt.Println":           func(_ string, a []any) { _, _ = fmt.Println(a...) },
		"log.Printf":            func(format string, a []any) { log.Printf(format, a...) },
		"log.Print":             func(_ string, a []any) { log.Print(a...) },
		"log.Println":           func(_ string, a []any) { log.Println(a...) },
		"(*log.Logger).Printf":  func(format string, a []any) { logger.Printf(format, a...) },
		"(*log.Logger).Print":   func(_ string, a []any) { logger.Print(a...) },
		"(*log.Logger).Println": func(_ string, a []any) { logger.Println(a...) },
	}
	// Every shipped entry with formats is run here, or, when it ends the
	// process, in a child process (exitCases).
	for _, file := range shippedContracts() {
		for key, entry := range file.entries {
			if _, run := calls[key]; len(entry.formats) > 0 && !run && !slices.Contains(exitKeys, key) {
				t.Errorf("%s is shipped with formats, and neither this test nor a child process of checkExitEntry runs it", key)
			}
		}
	}
	rng := rand.New(rand.NewSource(1))
	for range 3000 {
		format := probeFormat(rng)
		a := make([]any, rng.Intn(4))
		for i := range a {
			a[i] = operands[rng.Intn(len(operands))]
		}
		for name, call := range calls {
			probeCalls, badCalls = 0, 0
			call(format, a)
			if probeCalls != 0 {
				t.Fatalf("%s(%q, %#v) ran %d methods of a probe", name, format, a, probeCalls)
			}
			if badCalls != 0 {
				t.Fatalf("%s(%q, %#v) called String on an error", name, format, a)
			}
		}
	}
}

// boundCase is one operand of TestFormatBound: the Go value, its type for
// the bound, its value in the logic, and what fmt prints of the parts the
// logic has no terms for, which the guide assumes.
type boundCase struct {
	value   any
	t       types.Type
	val     value
	assumed func(verbs []string) int
	// pointer is set when value is a pointer to a struct, and t and val
	// are what it points to.
	pointer bool
}

// pair is a struct of the kind the bound reads field by field.
type pair struct {
	A int
	B string
}

// boundCases returns operands at the extremes of what fmt prints for them.
func boundCases() []boundCase {
	pkg := types.NewPackage("github.com/spachava753/laas/vego", "vego")
	pairType := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "pair", nil), types.NewStruct([]*types.Var{
		types.NewField(token.NoPos, pkg, "A", types.Typ[types.Int], false),
		types.NewField(token.NoPos, pkg, "B", types.Typ[types.String], false),
	}, nil), nil)
	none := func([]string) int { return 0 }
	scalar := func(x any, t types.Type) boundCase {
		return boundCase{x, t, value{logic.IntLit(0)}, none, false}
	}
	text := func(s string) boundCase {
		return boundCase{s, types.Typ[types.String], value{logic.Bytes(s)}, none, false}
	}
	header := func(n int) value {
		return value{logic.RefLit(1), logic.IntLit(0), logic.IntLit(int64(n)), logic.IntLit(int64(n))}
	}
	// printed measures, for what the bound has no term for, the most fmt
	// prints of it under any of the verbs.
	printed := func(x any) func(verbs []string) int {
		return func(verbs []string) int {
			most := 0
			for _, verb := range verbs {
				most = max(most, len(fmt.Sprintf(verb, x)))
			}
			return most
		}
	}
	words := []string{"\x80\x01\u0080", "", "plain"}
	pairs := []pair{{-1 << 63, "\x80\x80"}, {1, ""}}
	return []boundCase{
		scalar(math.MinInt64, types.Typ[types.Int64]),
		scalar(uint64(math.MaxUint64), types.Typ[types.Uint64]),
		scalar(uint8(255), types.Typ[types.Uint8]),
		scalar(true, types.Typ[types.Bool]),
		scalar(-math.MaxFloat64, types.Typ[types.Float64]),
		scalar(math.SmallestNonzeroFloat64, types.Typ[types.Float64]),
		scalar(float32(-math.MaxFloat32), types.Typ[types.Float32]),
		scalar(complex(-math.MaxFloat64, -math.MaxFloat64), types.Typ[types.Complex128]),
		text("\x80\x01\u0080 \U0010ffff"),
		text(strings.Repeat("\x01", 1000)),
		text(strings.Repeat("\u0080", 500)),
		text(""),
		{[]byte("\x80\x01\xff\x00"), types.NewSlice(types.Typ[types.Uint8]), header(4), none, false},
		{[]byte(strings.Repeat("\xff", 1000)), types.NewSlice(types.Typ[types.Uint8]), header(1000), none, false},
		{[]int{math.MinInt64, 0, 7}, types.NewSlice(types.Typ[types.Int]), header(3), none, false},
		{[]float64{-math.MaxFloat64, math.SmallestNonzeroFloat64}, types.NewSlice(types.Typ[types.Float64]), header(2), none, false},
		{words, types.NewSlice(types.Typ[types.String]), header(len(words)), func(verbs []string) int {
			total := 0
			for _, word := range words {
				total += printed(word)(verbs)
			}
			return total
		}, false},
		{pair{math.MinInt64, "\x80\x01"}, pairType, value{logic.IntLit(0), logic.Bytes("\x80\x01")}, none, false},
		{pairs, types.NewSlice(pairType), header(len(pairs)), func(verbs []string) int {
			total := 0
			for _, p := range pairs {
				total += printed(p.B)(verbs)
			}
			return total
		}, false},
		{nil, types.Typ[types.UntypedNil], nil, none, false},
		{&pair{math.MinInt64, strings.Repeat("\x80", 300)}, pairType, value{logic.IntLit(0), logic.Bytes(strings.Repeat("\x80", 300))}, none, true},
		{(*pair)(nil), pairType, value{logic.IntLit(0), logic.Bytes("")}, none, true},
		{errors.New("made \x80"), types.Universe.Lookup("error").Type(), value{logic.NilErr()}, printed(errors.New("made \x80")), false},
	}
}

// TestBoundOnFormatting checks the bound vego proves on what formatting
// writes against the running fmt. Each weight is checked alone, for one
// operand under one verb: what fmt writes is at most what fmtWeight counts
// for it, the width and precision included. And for formats drawn at
// random, what Sprintf writes, or Sprint and Sprintln without a format, is
// at most fmtBound plus what fmt prints of the parts that are assumed, each
// counted for every verb and once more, as the bound counts operands. The
// formats hold the widest verbs, widths and precisions up to a million and
// the largest fmt reads, indices, and stars.
func TestBoundOnFormatting(t *testing.T) {
	parallel(t)
	cases := boundCases()
	verbs := []string{"%v", "%+v", "%#v", "%s", "%q", "%+q", "%#q", "%x", "%X", "% x", "% #x", "%#x", "%d", "%b", "%#b", "%o", "%O", "%U", "%#U",
		"%c", "%e", "%E", "%f", "%F", "%g", "%G", "%t", "%T", "%p", "%w", "%z"}
	parts := append(slices.Clone(verbs), "%8.3v", "%-12q", "%.400e", "%9999.0f", "%[1]v %[1]q", "%[2]d", "%*d", "%.*s", "%!", "x ", "%")
	eval := &evaluator{bindings: map[string]*big.Int{}}
	t.Run("each verb", func(t *testing.T) {
		for _, c := range cases {
			for _, verb := range append(slices.Clone(verbs), "%8.3v", "%-12q", "%.400e", "%999999.0f", "%999999v", "% #999x") {
				out := fmt.Sprintf(verb, c.value)
				linear, _ := fmtWeight(c.val, c.t, constantSpec(verb), true, "x")
				weight := eval.number(linear.term()).Int64() + int64(c.assumed(verbs))
				if c.pointer {
					weight += fmtPointerCost
				}
				if int64(len(out)) > weight {
					t.Errorf("%s of a %s wrote %d bytes, more than its weight %d", verb, c.t, len(out), weight)
				}
			}
		}
	})
	rng := rand.New(rand.NewSource(1))
	check := func(spec fmtSpec, format string, picked []boundCase, out string) {
		t.Helper()
		ops := make([]fmtOperand, len(picked))
		assumed := 0
		uses := 1
		if !spec.line {
			uses = int(eval.number(spec.verbs).Int64()) + 1
		}
		for i, c := range picked {
			ops[i] = fmtOperand{val: c.val, t: c.t, pointer: c.pointer}
			assumed += uses * c.assumed(verbs)
		}
		size := fmtBound(spec, ops)
		term, complete := size.term(), size.complete
		if complete && assumed != 0 {
			t.Fatalf("formatting %q: the bound counts all of it, but %d bytes are assumed", format, assumed)
		}
		bound := eval.number(term).Int64() + int64(assumed)
		if int64(len(out)) > bound {
			t.Fatalf("formatting %q with %d operands wrote %d bytes, more than the bound %d", format, len(picked), len(out), bound)
		}
	}
	t.Run("formats", func(t *testing.T) {
		text := cases[slices.IndexFunc(cases, func(c boundCase) bool { s, ok := c.value.(string); return ok && len(s) == 1000 })]
		number := boundCase{999999, types.Typ[types.Int], value{logic.IntLit(0)}, func([]string) int { return 0 }, false}
		// Fixed calls first: one operand used eight times, and a width
		// taken from an operand.
		for _, fixed := range []struct {
			format string
			picked []boundCase
		}{
			{"%[1]q%[1]q%[1]q%[1]q%[1]q%[1]q%[1]q%[1]q", []boundCase{text}},
			{"%*d", []boundCase{number, number}},
			{"%10000009.10000009f", []boundCase{cases[4]}},
		} {
			a := make([]any, len(fixed.picked))
			for i, c := range fixed.picked {
				a[i] = c.value
			}
			check(constantSpec(fixed.format), fixed.format, fixed.picked, fmt.Sprintf(fixed.format, a...))
		}
		for range 2000 {
			var b strings.Builder
			for range rng.Intn(5) {
				b.WriteString(parts[rng.Intn(len(parts))])
			}
			format := b.String()
			picked := make([]boundCase, rng.Intn(4))
			a := make([]any, len(picked))
			for i := range picked {
				picked[i] = cases[rng.Intn(len(cases))]
				a[i] = picked[i].value
			}
			check(constantSpec(format), format, picked, fmt.Sprintf(format, a...))
			// The spec checkFormatAlloc gives a format that is not a
			// constant, and one without a format.
			length := logic.IntLit(int64(len(format)))
			check(fmtSpec{verbs: length, length: length, width: fmtMaxWidth, precision: fmtMaxWidth, expands: true}, format, picked, fmt.Sprintf(format, a...))
			check(fmtSpec{line: true}, "", picked, fmt.Sprintln(a...))
			check(fmtSpec{line: true}, "", picked, fmt.Sprint(a...))
		}
	})
}

// writeWatch is a writer that records whether it has been written.
type writeWatch struct{ written bool }

func (w *writeWatch) Write(p []byte) (int, error) {
	w.written = true
	return len(p), nil
}

// lateFormatted is an operand whose String method records whether the
// writer it watches was written before it was formatted.
type lateFormatted struct {
	w    *writeWatch
	late *bool
}

func (f lateFormatted) String() string {
	if f.w.written {
		*f.late = true
	}
	return "x"
}

// formatsFirst reports whether a function that formats its operands and
// writes to w formatted every operand before it wrote anything.
func formatsFirst(call func(w io.Writer, v ...any)) bool {
	w := &writeWatch{}
	late := false
	call(w, lateFormatted{w, &late}, lateFormatted{w, &late})
	return w.written && !late
}

// TestFormatsBeforeWriting holds what formats claims of a function that
// also writes or runs something its entry lists: that it formats every
// value before it writes anything its modifies lists or runs any code its
// runs lists, so that the values checked in the state of the call are the
// values formatted. Each such shipped entry has a harness here, and the
// check is seen to fail on a function that writes first.
func TestFormatsBeforeWriting(t *testing.T) {
	alone(t)
	calls := map[string]func(w io.Writer, v ...any){
		"fmt.Fprintf":           func(w io.Writer, v ...any) { fmt.Fprintf(w, "%v %v", v...) },
		"fmt.Fprint":            func(w io.Writer, v ...any) { fmt.Fprint(w, v...) },
		"fmt.Fprintln":          func(w io.Writer, v ...any) { fmt.Fprintln(w, v...) },
		"(*log.Logger).Printf":  func(w io.Writer, v ...any) { log.New(w, "p ", log.Lshortfile).Printf("%v %v", v...) },
		"(*log.Logger).Print":   func(w io.Writer, v ...any) { log.New(w, "p ", log.Lshortfile).Print(v...) },
		"(*log.Logger).Println": func(w io.Writer, v ...any) { log.New(w, "p ", log.Lshortfile).Println(v...) },
	}
	for _, file := range shippedContracts() {
		for key, entry := range file.entries {
			if len(entry.formats) > 0 && (len(entry.modifies) > 0 || len(entry.runs) > 0) && calls[key] == nil {
				t.Errorf("%s formats and writes or runs what its entry lists, and no harness here checks that it formats first", key)
			}
		}
	}
	for key, call := range calls {
		if !formatsFirst(call) {
			t.Errorf("%s wrote to its writer before it had formatted every value", key)
		}
	}
	writesFirst := func(w io.Writer, v ...any) {
		_, _ = w.Write([]byte("first "))
		fmt.Fprint(w, v...)
	}
	if formatsFirst(writesFirst) {
		t.Error("a function that writes before it formats passed the check")
	}
}

// spyCounter records which fmt methods ran during a live fmt call.
type spyCounter struct {
	format, goString, err, str int
}

type spyAll struct{ c *spyCounter }

func (s spyAll) Format(f fmt.State, verb rune) { s.c.format++ }
func (s spyAll) GoString() string              { s.c.goString++; return "gs" }
func (s spyAll) Error() string                 { s.c.err++; return "err" }
func (s spyAll) String() string                { s.c.str++; return "str" }

type spyStr struct{ c *spyCounter }

func (s spyStr) String() string { s.c.str++; return "str" }

type spyGoStr struct{ c *spyCounter }

func (s spyGoStr) GoString() string { s.c.goString++; return "gs" }
func (s spyGoStr) String() string   { s.c.str++; return "str" }

type spyErr struct{ c *spyCounter }

func (s spyErr) Error() string  { s.c.err++; return "err" }
func (s spyErr) String() string { s.c.str++; return "str" }

type spyNonFmtFormat struct {
	c *spyCounter
	n int
}

func (s spyNonFmtFormat) Format(layout string) string { s.c.format++; return layout }

type spyHiddenInner struct {
	Pub    spyStr
	PubPtr *spyStr
	priv   spyStr
}

type spyOuterEmbed struct{ spyHiddenInner }
type spyOuterField struct{ h spyHiddenInner }

// TestParseFormatVerbsAndLiveFmt differentially checks parseFormatVerbs and
// classifyFormatArg against the running fmt (Go 1.26.6 and Go 1.27.3) across
// edge-case formats, randomized constant formats, D1 embedded unexported
// structs, D4 %p/%T width/precision bounds, and reflect.Value.
func TestVerbSemantics(t *testing.T) {
	parallel(t)

	// 1. Edge cases of parseFormatVerbs (D5.2).
	t.Run("edge cases", func(t *testing.T) {
		check := func(format string, numArgs int, wrapErrs, shipped bool, wantOK bool, want []verbUse) {
			t.Helper()
			got, ok := parseFormatVerbs(format, numArgs, wrapErrs, shipped)
			if ok != wantOK {
				t.Fatalf("parseFormatVerbs(%q, %d, %v, %v): ok=%v, want %v", format, numArgs, wrapErrs, shipped, ok, wantOK)
			}
			if !wantOK {
				return
			}
			if len(got) != len(want) {
				t.Fatalf("parseFormatVerbs(%q, %d): len=%d, want %d", format, numArgs, len(got), len(want))
			}
			for i := range want {
				if !got[i].known || len(got[i].uses) != 1 || got[i].uses[0] != want[i] {
					t.Fatalf("parseFormatVerbs(%q, %d)[%d] = %+v, want [%+v]", format, numArgs, i, got[i], want[i])
				}
			}
		}
		check("%*", 1, false, true, true, []verbUse{{isStar: true}})
		check("%*", 2, false, true, true, []verbUse{{isStar: true}, {verb: 'v'}})
		check("%*%", 1, false, true, true, []verbUse{{isStar: true}})
		check("%.*%", 1, false, true, true, []verbUse{{isStar: true}})
		check("%.", 1, false, true, true, []verbUse{{verb: '.'}})
		check("%.-2s", 1, false, true, true, []verbUse{{verb: '-'}})
		check("%#w", 1, true, true, true, []verbUse{{verb: 'w', sharpV: true}})
		check("%#v", 1, false, true, true, []verbUse{{verb: 'v', sharpV: true}})
		check("%+v", 1, false, true, true, []verbUse{{verb: 'v', sharpV: false}})
		check("%T", 2, false, true, true, []verbUse{{verb: 'T'}, {verb: 'v'}})
		check("%% %p", 1, false, true, true, []verbUse{{verb: 'p'}})
		check("%[1]s", 1, false, true, false, nil)
		check("%*[1]d", 2, false, true, false, nil)
		check("%.[1]*s", 2, false, true, false, nil)
		check("%[", 1, false, true, false, nil)
		check("%1234567d", 1, false, true, false, nil)
		check("%.1234567f", 1, false, true, false, nil)
		// Non-shipped project formats entry with %w falls back to unknown (D5.1).
		check("%w", 1, false, false, false, nil)
		check("%#w", 1, false, false, false, nil)
	})

	// 2. Live differential check: whenever parseFormatVerbs says an operand
	// does NOT call a method, real fmt.Sprintf / fmt.Errorf must not call it.
	t.Run("live differential", func(t *testing.T) {
		rng := rand.New(rand.NewSource(47))
		parts := []string{
			"%T", "%p", "%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d", "%02d", "%b", "%o",
			"%w", "%#w", "%*d", "%.*s", "%*", "%*%", "%.*%", "%.", "%.-2s", "%%", "%", "%#q", "lit ",
		}
		for _, wrapErrs := range []bool{false, true} {
			for range 1000 {
				var sb strings.Builder
				for range rng.Intn(5) {
					sb.WriteString(parts[rng.Intn(len(parts))])
				}
				format := sb.String()
				n := rng.Intn(4)
				ovs, ok := parseFormatVerbs(format, n, wrapErrs, true)
				if !ok {
					continue
				}
				c := &spyCounter{}
				// Test with spyAll, spyGoStr, spyErr, spyStr, spyNonFmtFormat.
				for kind := range 5 {
					*c = spyCounter{}
					args := make([]any, n)
					for i := range args {
						switch kind {
						case 0:
							args[i] = spyAll{c}
						case 1:
							args[i] = spyGoStr{c}
						case 2:
							args[i] = spyErr{c}
						case 3:
							args[i] = &spyStr{c}
						case 4:
							args[i] = spyNonFmtFormat{c: c, n: 7}
						}
					}
					if wrapErrs {
						_ = fmt.Errorf(format, args...)
					} else {
						_ = fmt.Sprintf(format, args...)
					}
					// Check that no forbidden method ran when every arg's verb excludes it.
					mayFormat, mayGoStr, mayErr, mayStr := false, false, false, false
					for _, ov := range ovs {
						for _, u := range ov.uses {
							if u.isStar || u.verb == 'T' {
								continue
							}
							if u.verb == 'p' && kind == 3 {
								continue
							}
							if u.verb == 'w' && (!wrapErrs || (kind != 0 && kind != 2)) {
								continue
							}
							if kind == 0 {
								mayFormat = true
							}
							if kind == 1 && u.sharpV {
								mayGoStr = true
							}
							if (kind == 0 || kind == 2) && isStringableVerb(u, wrapErrs) {
								mayErr = true
							}
							if (kind == 1 || kind == 3) && isStringableVerb(u, wrapErrs) {
								mayStr = true
							}
						}
					}
					if c.format > 0 && !mayFormat {
						t.Fatalf("wrapErrs=%v kind=%d format=%q n=%d: Format ran unexpectedly", wrapErrs, kind, format, n)
					}
					if c.goString > 0 && !mayGoStr {
						t.Fatalf("wrapErrs=%v kind=%d format=%q n=%d: GoString ran unexpectedly", wrapErrs, kind, format, n)
					}
					if c.err > 0 && !mayErr {
						t.Fatalf("wrapErrs=%v kind=%d format=%q n=%d: Error ran unexpectedly", wrapErrs, kind, format, n)
					}
					if c.str > 0 && !mayStr {
						t.Fatalf("wrapErrs=%v kind=%d format=%q n=%d: String ran unexpectedly", wrapErrs, kind, format, n)
					}
				}
			}
		}
	})

	// 3. D1 live check: unexported embedded struct clears flagEmbedRO while
	// unexported non-embedded field keeps flagStickyRO.
	t.Run("D1 unexported embedded vs field", func(t *testing.T) {
		c := &spyCounter{}
		_ = fmt.Sprintf("%v", spyOuterEmbed{spyHiddenInner{Pub: spyStr{c}, PubPtr: &spyStr{c}, priv: spyStr{c}}})
		if c.str != 2 {
			t.Fatalf("expected 2 String calls on exported fields of unexported embedded struct, got %d", c.str)
		}
		*c = spyCounter{}
		_ = fmt.Sprintf("%v", spyOuterField{h: spyHiddenInner{Pub: spyStr{c}, PubPtr: &spyStr{c}, priv: spyStr{c}}})
		if c.str != 0 {
			t.Fatalf("expected 0 String calls inside unexported non-embedded struct field, got %d", c.str)
		}
		// reflect.Value unwrapping check: fmt calls wrapped spyStr.String(), NOT reflect.Value.String().
		*c = spyCounter{}
		_ = fmt.Sprintf("%v", reflect.ValueOf(spyStr{c}))
		if c.str != 1 {
			t.Fatalf("expected fmt to unwrap reflect.Value and call spyStr.String(), got %d", c.str)
		}
	})

	// 4. D4 live size-bound check for %p precision, %T width, %p on slice, and fmtPointer.
	t.Run("D4 bounds", func(t *testing.T) {
		eval := &evaluator{bindings: map[string]*big.Int{}}
		x := 42
		sl := make([]string, 1000)
		type testCase struct {
			format string
			arg    any
			op     fmtOperand
		}
		cases := []testCase{
			{"%.1000p", &x, fmtOperand{kind: opPtrAddr, t: types.NewPointer(types.Typ[types.Int])}},
			{"%1000p", &x, fmtOperand{kind: opPtrAddr, t: types.NewPointer(types.Typ[types.Int])}},
			{"%1000.500p", &x, fmtOperand{kind: opPtrAddr, t: types.NewPointer(types.Typ[types.Int])}},
			{"%p", sl, fmtOperand{kind: opPtrAddr, t: types.NewSlice(types.Typ[types.String])}},
			{"%1000T", x, fmtOperand{kind: opType, t: types.Typ[types.Int]}},
			{"%.1000T", x, fmtOperand{kind: opType, t: types.Typ[types.Int]}},
			{"%#v", &x, fmtOperand{kind: opDirectPtr, t: types.NewPointer(types.Typ[types.Int])}},
			{"%#b", &x, fmtOperand{kind: opDirectPtr, t: types.NewPointer(types.Typ[types.Int])}},
			{"%s", &x, fmtOperand{kind: opDirectPtr, t: types.NewPointer(types.Typ[types.Int])}},
		}
		for _, tc := range cases {
			out := fmt.Sprintf(tc.format, tc.arg)
			sz := fmtBound(constantSpec(tc.format), []fmtOperand{tc.op})
			if !sz.complete {
				t.Errorf("%q on %s: expected complete bound", tc.format, tc.op.t)
			}
			if int64(len(out)) > sz.each.c {
				t.Errorf("%q wrote %d bytes > operand weight %d", tc.format, len(out), sz.each.c)
			}
			bound := eval.number(sz.term()).Int64()
			if int64(len(out)) > bound {
				t.Errorf("%q wrote %d bytes > bound %d", tc.format, len(out), bound)
			}
		}
		// %T on interface must have complete == false (Q1 Option a), including
		// interfaces embedding error (S1-4).
		szIface := fmtBound(constantSpec("%T"), []fmtOperand{{kind: opType, t: types.Universe.Lookup("any").Type()}})
		if szIface.complete {
			t.Error("type verb on interface must not be complete")
		}
		customErrPkg := types.NewPackage("example.com/netlike", "netlike")
		customErrObj := types.NewTypeName(token.NoPos, customErrPkg, "NetErr", nil)
		customErrIface := types.NewInterfaceType(
			[]*types.Func{types.NewFunc(token.NoPos, customErrPkg, "Timeout",
				types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.Bool])), false))},
			[]types.Type{types.Universe.Lookup("error").Type()},
		).Complete()
		customErrType := types.NewNamed(customErrObj, customErrIface, nil)
		if szErr := fmtBound(constantSpec("%T"), []fmtOperand{{kind: opType, t: customErrType}}); szErr.complete {
			t.Error("type verb on error-embedding interface must not be complete (S1-4)")
		}

		// S1-2: Type aliases erase at runtime; fmtTypeName must bound expanded reflect name.
		type LongAlias = struct {
			VeryLongFieldName01, VeryLongFieldName02, VeryLongFieldName03, VeryLongFieldName04, VeryLongFieldName05 int
			VeryLongFieldName06, VeryLongFieldName07, VeryLongFieldName08, VeryLongFieldName09, VeryLongFieldName10 int
		}
		liveAliasOut := fmt.Sprintf("%T", LongAlias{})
		longFields := make([]*types.Var, 10)
		for i := range 10 {
			longFields[i] = types.NewField(token.NoPos, customErrPkg, fmt.Sprintf("VeryLongFieldName%02d", i+1), types.Typ[types.Int], false)
		}
		aliasRHS := types.NewStruct(longFields, nil)
		aliasObj := types.NewTypeName(token.NoPos, customErrPkg, "A", nil)
		aliasType := types.NewAlias(aliasObj, aliasRHS)
		if bound := fmtTypeName(aliasType); int64(len(liveAliasOut)) > bound {
			t.Errorf("fmtTypeName(%s) = %d < live reflect name len %d (%q)", aliasType, bound, len(liveAliasOut), liveAliasOut)
		}
		// Pointer and slice of alias must also expand.
		liveSliceOut := fmt.Sprintf("%T", []LongAlias(nil))
		if bound := fmtTypeName(types.NewSlice(aliasType)); int64(len(liveSliceOut)) > bound {
			t.Errorf("fmtTypeName([]A) = %d < live reflect name len %d", bound, len(liveSliceOut))
		}
	})

	// Direct type-level checks for reflect.Value, *[4]int value-receiver Stringer
	// (D3), and Format(string) string vs fmt.Formatter (Format(fmt.State, rune)).
	t.Run("classify_unit", func(t *testing.T) {
		reflectPkg := types.NewPackage("reflect", "reflect")
		rvObj := types.NewTypeName(token.NoPos, reflectPkg, "Value", nil)
		rvType := types.NewNamed(rvObj, types.NewStruct(nil, nil), nil)
		rvType.AddMethod(types.NewFunc(token.NoPos, reflectPkg, "String",
			types.NewSignatureType(types.NewVar(token.NoPos, reflectPkg, "v", rvType), nil, nil, nil,
				types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false)))

		if why := plainReason(rvType, map[types.Type]bool{}); why == "" {
			t.Error("plainReason accepted reflect.Value")
		}
		if p := classifyFormatArg(rvType, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted reflect.Value under verb v")
		}
		if p := classifyFormatArg(rvType, operandVerbs{known: true, uses: []verbUse{{verb: 's'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted reflect.Value under verb s")
		}
		if p := classifyFormatArg(rvType, operandVerbs{known: true, uses: []verbUse{{verb: 'T'}}}, false); p.why != "" || p.kind != opType {
			t.Errorf("classifyFormatArg rejected reflect.Value under verb T: %+v", p)
		}

		// D3: value-receiver String() on *[4]int must be refused cleanly.
		demoPkg := types.NewPackage("example.com/demo", "demo")
		arrObj := types.NewTypeName(token.NoPos, demoPkg, "ArrStr", nil)
		arrType := types.NewNamed(arrObj, types.NewArray(types.Typ[types.Int], 4), nil)
		arrType.AddMethod(types.NewFunc(token.NoPos, demoPkg, "String",
			types.NewSignatureType(types.NewVar(token.NoPos, demoPkg, "a", arrType), nil, nil, nil,
				types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false)))
		ptrArr := types.NewPointer(arrType)
		if p := classifyFormatArg(ptrArr, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted *ArrStr with value-receiver String (D3)")
		}

		// Format(string) string is NOT fmt.Formatter; Format(fmt.State, rune) IS.
		fmtPkg := types.NewPackage("fmt", "fmt")
		stateObj := types.NewTypeName(token.NoPos, fmtPkg, "State", nil)
		stateType := types.NewNamed(stateObj, types.NewInterfaceType(nil, nil).Complete(), nil)

		dateObj := types.NewTypeName(token.NoPos, demoPkg, "DateLike", nil)
		dateType := types.NewNamed(dateObj, types.NewStruct(nil, nil), nil)
		dateType.AddMethod(types.NewFunc(token.NoPos, demoPkg, "Format",
			types.NewSignatureType(types.NewVar(token.NoPos, demoPkg, "d", dateType), nil, nil,
				types.NewTuple(types.NewVar(token.NoPos, nil, "layout", types.Typ[types.String])),
				types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false)))
		if implementsFormatter(dateType) {
			t.Error("DateLike.Format(string) string falsely matched fmt.Formatter")
		}
		if why := plainReason(dateType, map[types.Type]bool{}); why != "" {
			t.Errorf("plainReason rejected DateLike: %s", why)
		}

		realFmtObj := types.NewTypeName(token.NoPos, demoPkg, "RealFmt", nil)
		realFmtType := types.NewNamed(realFmtObj, types.NewStruct(nil, nil), nil)
		realFmtType.AddMethod(types.NewFunc(token.NoPos, demoPkg, "Format",
			types.NewSignatureType(types.NewVar(token.NoPos, demoPkg, "r", realFmtType), nil, nil,
				types.NewTuple(
					types.NewVar(token.NoPos, nil, "s", stateType),
					types.NewVar(token.NoPos, nil, "verb", types.Typ[types.Rune]),
				), nil, false)))
		if !implementsFormatter(realFmtType) {
			t.Error("RealFmt.Format(fmt.State, rune) did not match fmt.Formatter")
		}
		if p := classifyFormatArg(realFmtType, operandVerbs{known: true, uses: []verbUse{{verb: 'd'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted RealFmt under verb d")
		}
		if p := classifyFormatArg(realFmtType, operandVerbs{known: true, uses: []verbUse{{verb: 'T'}}}, false); p.why != "" || p.kind != opType {
			t.Errorf("classifyFormatArg rejected RealFmt under verb T: %+v", p)
		}

		// D1: unexported embedded struct with exported Stringer must be refused;
		// unexported non-embedded field with any must still be walked and refused.
		strObj := types.NewTypeName(token.NoPos, demoPkg, "Str", nil)
		strType := types.NewNamed(strObj, types.Typ[types.Int], nil)
		strType.AddMethod(types.NewFunc(token.NoPos, demoPkg, "String",
			types.NewSignatureType(types.NewVar(token.NoPos, demoPkg, "s", strType), nil, nil, nil,
				types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false)))

		privEmbObj := types.NewTypeName(token.NoPos, demoPkg, "privEmb", nil)
		privEmbType := types.NewNamed(privEmbObj, types.NewStruct([]*types.Var{
			types.NewField(token.NoPos, demoPkg, "S", strType, false),
		}, nil), nil)
		outerEmbObj := types.NewTypeName(token.NoPos, demoPkg, "OuterEmb", nil)
		outerEmbType := types.NewNamed(outerEmbObj, types.NewStruct([]*types.Var{
			types.NewField(token.NoPos, demoPkg, "privEmb", privEmbType, true),
		}, nil), nil)
		if p := classifyFormatArg(outerEmbType, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted OuterEmb with unexported embedded struct holding exported Stringer (D1)")
		}

		privAnyObj := types.NewTypeName(token.NoPos, demoPkg, "PrivAny", nil)
		privAnyType := types.NewNamed(privAnyObj, types.NewStruct([]*types.Var{
			types.NewField(token.NoPos, demoPkg, "a", types.Universe.Lookup("any").Type(), false),
		}, nil), nil)
		if p := classifyFormatArg(privAnyType, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted PrivAny with unexported any field (D1)")
		}

		// D2: promoted String() from embedded struct must be refused.
		promObj := types.NewTypeName(token.NoPos, demoPkg, "Prom", nil)
		promType := types.NewNamed(promObj, types.NewStruct([]*types.Var{
			types.NewField(token.NoPos, demoPkg, "Str", strType, true),
		}, nil), nil)
		if p := classifyFormatArg(promType, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted Prom with promoted String() (D2)")
		}

		// D5.2: %#w on concrete error sets hasW=true.
		errObj := types.NewTypeName(token.NoPos, demoPkg, "MyErr", nil)
		errImpl := types.NewNamed(errObj, types.NewStruct(nil, nil), nil)
		errImpl.AddMethod(types.NewFunc(token.NoPos, demoPkg, "Error",
			types.NewSignatureType(types.NewVar(token.NoPos, demoPkg, "e", errImpl), nil, nil, nil,
				types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false)))
		if p := classifyFormatArg(errImpl, operandVerbs{known: true, uses: []verbUse{{verb: 'w', sharpV: true}}}, true); !p.hasW {
			t.Error("classifyFormatArg did not set hasW for sharp w on concrete error (D5.2)")
		}

		// %p on interface any must be refused (badVerb calls String on dynamic value).
		if p := classifyFormatArg(types.Universe.Lookup("any").Type(), operandVerbs{known: true, uses: []verbUse{{verb: 'p'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted verb p on any")
		}

		// S1-1: Defined pointer to struct must set ptrDeref=true.
		bigStructObj := types.NewTypeName(token.NoPos, demoPkg, "BigStruct", nil)
		bigStructType := types.NewNamed(bigStructObj, types.NewStruct([]*types.Var{
			types.NewField(token.NoPos, demoPkg, "S", types.Typ[types.String], false),
		}, nil), nil)
		namedPtrObj := types.NewTypeName(token.NoPos, demoPkg, "NamedPtrBig", nil)
		namedPtrType := types.NewNamed(namedPtrObj, types.NewPointer(bigStructType), nil)
		if p := classifyFormatArg(namedPtrType, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false); p.why != "" || !p.ptrDeref {
			t.Errorf("classifyFormatArg on NamedPtrBig must set ptrDeref=true, got %+v", p)
		}

		// S1-3: Unnamed *ValStr with unknown format verifies (calls String + walks ValStr);
		// defined pointer NamedPtrValStr must be refused (fmt calls ValStr.String at depth 1).
		valStrObj := types.NewTypeName(token.NoPos, demoPkg, "ValStr", nil)
		valStrType := types.NewNamed(valStrObj, types.NewStruct([]*types.Var{
			types.NewField(token.NoPos, demoPkg, "N", types.Typ[types.Int], false),
		}, nil), nil)
		valStrType.AddMethod(types.NewFunc(token.NoPos, demoPkg, "String",
			types.NewSignatureType(types.NewVar(token.NoPos, demoPkg, "v", valStrType), nil, nil, nil,
				types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false)))
		if p := classifyFormatArg(types.NewPointer(valStrType), operandVerbs{}, false); p.why != "" || p.call == nil || !p.ptrDeref {
			t.Errorf("classifyFormatArg on unnamed *ValStr with unknown format failed: %+v", p)
		}
		namedPtrValStrObj := types.NewTypeName(token.NoPos, demoPkg, "NamedPtrValStr", nil)
		namedPtrValStrType := types.NewNamed(namedPtrValStrObj, types.NewPointer(valStrType), nil)
		if p := classifyFormatArg(namedPtrValStrType, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted defined pointer NamedPtrValStr (S1-3)")
		}

		// S1-4: Interface embedding error must be refused as interface (not concrete).
		netErrObj := types.NewTypeName(token.NoPos, demoPkg, "NetErr", nil)
		netErrIface := types.NewInterfaceType(
			[]*types.Func{types.NewFunc(token.NoPos, demoPkg, "Timeout",
				types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.Bool])), false))},
			[]types.Type{types.Universe.Lookup("error").Type()},
		).Complete()
		netErrType := types.NewNamed(netErrObj, netErrIface, nil)
		if p := classifyFormatArg(netErrType, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted error-embedding interface NetErr under verb v (S1-4)")
		}

		// S1-5: Nested GoStringer inside struct must be refused under %#v and accepted under %v.
		goStrObj := types.NewTypeName(token.NoPos, demoPkg, "GoStr", nil)
		goStrType := types.NewNamed(goStrObj, types.Typ[types.Int], nil)
		goStrType.AddMethod(types.NewFunc(token.NoPos, demoPkg, "GoString",
			types.NewSignatureType(types.NewVar(token.NoPos, demoPkg, "g", goStrType), nil, nil, nil,
				types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false)))
		holdsGoStrObj := types.NewTypeName(token.NoPos, demoPkg, "HoldsGoStr", nil)
		holdsGoStrType := types.NewNamed(holdsGoStrObj, types.NewStruct([]*types.Var{
			types.NewField(token.NoPos, demoPkg, "G", goStrType, false),
		}, nil), nil)
		if p := classifyFormatArg(holdsGoStrType, operandVerbs{known: true, uses: []verbUse{{verb: 'v', sharpV: true}}}, false); p.why == "" {
			t.Error("classifyFormatArg accepted nested GoStringer under sharp v (S1-5)")
		}
		if p := classifyFormatArg(holdsGoStrType, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false); p.why != "" {
			t.Errorf("classifyFormatArg rejected nested GoStringer under plain v: %s", p.why)
		}
	})
}

// catchPanicTarget and catchPanicErr verify live on the running Go toolchain
// that fmt.Sprintf("%v", err) invokes String() on a panic payload via catchPanic.
type catchPanicTarget struct{ calls *int }

func (c catchPanicTarget) String() string {
	*c.calls++
	return "caught"
}

type catchPanicErr struct{ target catchPanicTarget }

func (e catchPanicErr) Error() string { panic(e.target) }

// TestGraphFormatting checks Step 2 call-graph verb precision, D1 embedded
// unexported struct targets, D6 verifiedNode-gated error short-circuit and
// catchPanic behavior, and D7 rank.go unboundedRankSet for unfolded operands.
func TestGraphFormatting(t *testing.T) {
	parallel(t)

	// Live probe (D6): fmt.Sprintf("%v", err) calls String() on panic payload!
	t.Run("live_catchPanic", func(t *testing.T) {
		var n int
		var err error = catchPanicErr{target: catchPanicTarget{calls: &n}}
		out := fmt.Sprintf("%v", err)
		if n != 1 || !strings.Contains(out, "caught") {
			t.Fatalf("expected catchPanic to call String() once, got calls=%d out=%q", n, out)
		}
	})

	// Build a small in-memory package and inspect callGraph() + solveRanks() directly.
	const src = `package f47step2

import (
	"errors"
	"fmt"
	"fmtcycleslib"
	"time"
)

type Tok struct {
	Dur time.Duration
}

// @Ensures True
func (t *Tok) String() (s string) { return "tok" }

type MyErr struct{}

// @Ensures True
func (e *MyErr) Error() (s string) { return "err" }

type RealFmt struct{}

func (r RealFmt) Format(s fmt.State, verb rune) {}

type DateFmt struct{}

func (d DateFmt) Format(layout string) string { return layout }

type Framed struct{ T *Tok }

type privStrIface interface{ String() string }
type PromIfaceStruct struct{ privStrIface }

// Verified function formatting unknown error with %v: D6 emits only Format/Error, NOT String!
//
// @Ensures True
func VerifiedErrFmt(err error) (s string) {
	return fmt.Sprintf("%v", err)
}

// Unverified function formatting unknown error with %v: D6 catchPanic MUST include Tok.String!
func UnverifiedErrFmt(err error) string {
	return fmt.Sprintf("%v", err)
}

// Verified function formatting %T, %p, pure time.Duration: zero edges and out.format == false!
//
// @Ensures True
func VerifiedCleanFmt(t *Tok, a any, err error) (s string) {
	return fmt.Sprintf("%T %T %p %v", a, err, t, t.Dur)
}

// Verified function formatting an un-trusted external Stringer (time.Time):
// D6 MUST keep out.format == true!
//
// @Ensures True
func VerifiedUntrustedExtFmt(tm time.Time) (s string) {
	return fmt.Sprintf("%v", tm)
}

// MultiOpAny tests S2-2: operand 1 (*Tok) must NOT strip (*Tok).String from
// operand 2 (any)'s unresolved rankUnranked targets.
//
// @Ensures True
func MultiOpAny(t *Tok, a any) (s string) {
	return fmt.Sprintf("%v %v", t, a)
}

// S2-1: External trusted String() whose receiver holds fmt.Stringer and omits
// runs must NOT be treated as pure in callgraph or rank.
type ExtWrapLoop struct {
	W *fmtcycleslib.Wrapper
}

// @Requires l != nil
// @Ensures True
func (l *ExtWrapLoop) String() (s string) {
	return fmt.Sprintf("%v", l.W)
}

// D7 rank tests: spread, any, unknown error, nested Stringer must be unbounded;
// %T, %p, and stdlib error must stay bounded.
//
// @Ensures True
func RankSpread(args ...any) (s string) { return fmt.Sprintf("%v", args...) }

// @Ensures True
func RankAny(a any) (s string) { return fmt.Sprintf("%v", a) }

// @Ensures True
func RankUnknownErr(err error) (s string) { return fmt.Sprintf("%v", err) }

// @Ensures True
func RankNestedStr(f Framed) (s string) { return fmt.Sprintf("%v", f) }

// @Ensures True
func RankTypeVerb(a any, err error) (s string) { return fmt.Sprintf("%T %T", a, err) }

// @Ensures True
func RankPtrVerb(p *int, xs []string) (s string) { return fmt.Sprintf("%p %p", p, xs) }

// @Ensures True
func RankKnownErr() (err error) { return fmt.Errorf("bad: %w", errors.New("x")) }
`
	const extSrc = `package fmtcycleslib

import "fmt"

type Wrapper struct {
	Inner fmt.Stringer
}

func (w *Wrapper) String() string {
	if w == nil || w.Inner == nil {
		return ""
	}
	return w.Inner.String()
}
`
	fset := token.NewFileSet()
	extFile, err := parser.ParseFile(fset, "fmtcycleslib.go", extSrc, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	extPkg, err := (&types.Config{Importer: importer.Default()}).Check("fmtcycleslib", fset, []*ast.File{extFile}, nil)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(fset, "f47step2.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Types:      map[ast.Expr]types.TypeAndValue{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits:  map[ast.Node]types.Object{},
		Instances:  map[*ast.Ident]types.Instance{},
	}
	imp := importerFunc(func(path string) (*types.Package, error) {
		if path == "fmtcycleslib" {
			return extPkg, nil
		}
		return importer.Default().Import(path)
	})
	pkg, err := (&types.Config{Importer: imp}).Check("f47step2", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	pass := &analysis.Pass{
		Fset:              fset,
		Files:             []*ast.File{file},
		Pkg:               pkg,
		TypesInfo:         info,
		TypesSizes:        types.SizesFor("gc", "amd64"),
		ReadFile:          func(string) ([]byte, error) { return []byte(src), nil },
		Report:            func(analysis.Diagnostic) {},
		AllPackageFacts:   func() []analysis.PackageFact { return nil },
		AllObjectFacts:    func() []analysis.ObjectFact { return nil },
		ExportObjectFact:  func(types.Object, analysis.Fact) {},
		ExportPackageFact: func(analysis.Fact) {},
		ImportObjectFact: func(types.Object, analysis.Fact) bool {
			return false
		},
		ImportPackageFact: func(*types.Package, analysis.Fact) bool {
			return false
		},
	}
	pv := &pkgVerifier{
		pass:            pass,
		info:            info,
		res:             logic.NewResolver(),
		funcs:           map[*types.Func]*funcInfo{},
		reported:        map[string]bool{},
		outcomes:        map[*funcInfo]*outcome{},
		trusted:         map[*types.Func]*funcInfo{},
		origins:         map[*ast.BlockStmt]*origins{},
		knownReturns:    map[*funcInfo]bool{},
		isParameter:     map[*types.Var]bool{},
		invariants:      map[*types.TypeName]*invariantSet{},
		funcTypes:       map[*types.TypeName]*funcInfo{},
		importedTypes:   map[*types.TypeName]*funcInfo{},
		ifaceMethods:    map[*types.Func]*funcInfo{},
		importedMethods: map[*types.Func]*funcInfo{},
		pendingMethods:  map[*types.Func]bool{},
		typeEntries:     map[string]*funcInfo{},
		unentered:       map[string]bool{},
		ownStates:       map[*types.TypeName][]ifaceState{},
		foreignBroken:   map[*types.Package]bool{},
		imported:        map[*types.Func]*funcInfo{},
		foreign:         map[*types.Package]*logic.Resolver{},
		plain:           logic.NewResolver(),
		trustSources:    map[*trustFile]*token.File{},
	}
	pv.loadTrust(filepath.Join("testdata", "trusted.yaml"))
	pv.collect()
	pv.findSentinels()
	pv.findFixed()
	cg := pv.callGraph()
	ranks := pv.solveRanks()

	nodeOf := func(name string) *callNode {
		t.Helper()
		for obj, n := range cg.byObj {
			if funcTitle(obj) == name {
				return n
			}
		}
		t.Fatalf("node %q not found", name)
		return nil
	}
	hasTarget := func(from, to *callNode) bool {
		for _, e := range from.edges {
			if e.to == to {
				return true
			}
		}
		return false
	}

	tokStr := nodeOf("(*Tok).String")
	myErr := nodeOf("(*MyErr).Error")
	realFmt := nodeOf("RealFmt.Format")
	dateFmt := nodeOf("DateFmt.Format")

	t.Run("D6_verified_error_short_circuit", func(t *testing.T) {
		vErr := nodeOf("VerifiedErrFmt")
		if !hasTarget(vErr, myErr) || !hasTarget(vErr, realFmt) {
			t.Error("VerifiedErrFmt must have edges to (*MyErr).Error and RealFmt.Format")
		}
		if hasTarget(vErr, tokStr) {
			t.Error("VerifiedErrFmt must NOT have edge to (*Tok).String (D6)")
		}
		if hasTarget(vErr, dateFmt) {
			t.Error("VerifiedErrFmt must NOT have edge to DateFmt.Format(string) string")
		}
	})

	t.Run("D6_unverified_error_catchPanic", func(t *testing.T) {
		uErr := nodeOf("UnverifiedErrFmt")
		if !hasTarget(uErr, tokStr) {
			t.Error("UnverifiedErrFmt must include (*Tok).String for fmt.catchPanic (D6)")
		}
		if hasTarget(uErr, dateFmt) {
			t.Error("UnverifiedErrFmt must NOT include DateFmt.Format(string) string")
		}
	})

	t.Run("D6_clean_operands_no_out_format", func(t *testing.T) {
		clean := nodeOf("VerifiedCleanFmt")
		if len(clean.edges) != 0 {
			t.Errorf("VerifiedCleanFmt expected 0 edges, got %d", len(clean.edges))
		}
		if out := cg.outOf(clean); out.format || out.top || out.ambient {
			t.Errorf("VerifiedCleanFmt expected clean out, got %+v", out)
		}
		untrusted := nodeOf("VerifiedUntrustedExtFmt")
		if out := cg.outOf(untrusted); !out.format {
			t.Errorf("VerifiedUntrustedExtFmt expected out.format=true for untrusted external Stringer (D6), got %+v", out)
		}
	})

	t.Run("D6_formatTargetsFor_promoted_iface", func(t *testing.T) {
		promObj := pkg.Scope().Lookup("PromIfaceStruct")
		if promObj == nil {
			t.Fatal("PromIfaceStruct not found")
		}
		res := pv.formatTargetsFor(promObj.Type(), 0, false, false, true, fmtActive{formatter: true, stringable: true}, map[formatVisitKey]bool{})
		if !res.hitInterface || !slices.Contains(res.nodes, tokStr) {
			t.Errorf("PromIfaceStruct formatTargetsFor must set hitInterface=true and include (*Tok).String, got hitInterface=%v nodes=%d", res.hitInterface, len(res.nodes))
		}
	})

	t.Run("D7_rank_unfolded_operands", func(t *testing.T) {
		for _, name := range []string{"RankSpread", "RankAny", "RankUnknownErr", "RankNestedStr"} {
			n := nodeOf(name)
			res := ranks.nodes[rankNode{kind: rankNodeFunc, fn: n.fn.obj}]
			if res == nil || res.bounded {
				t.Errorf("%s must be rank-unbounded (D7), got %+v", name, res)
			}
		}
		for _, name := range []string{"RankTypeVerb", "RankPtrVerb", "RankKnownErr"} {
			n := nodeOf(name)
			res := ranks.nodes[rankNode{kind: rankNodeFunc, fn: n.fn.obj}]
			if res == nil || !res.bounded {
				t.Errorf("%s must stay rank-bounded, got %+v", name, res)
			}
		}
	})

	t.Run("S2_1_trusted_code_holding_receiver_not_pure", func(t *testing.T) {
		wrapObj := extPkg.Scope().Lookup("Wrapper")
		sel := types.NewMethodSet(types.NewPointer(wrapObj.Type())).Lookup(nil, "String")
		wrapStr := sel.Obj().(*types.Func)
		if pv.isPureExternalFmtMethod(wrapStr) {
			t.Error("isPureExternalFmtMethod must be false for (*fmtcycleslib.Wrapper).String whose receiver holds fmt.Stringer (S2-1)")
		}
		loopNode := nodeOf("(*ExtWrapLoop).String")
		if !hasTarget(loopNode, loopNode) {
			t.Error("(*ExtWrapLoop).String must have a self-cycle edge through (*fmtcycleslib.Wrapper).String (S2-1)")
		}
		if pv.callNodeRankBounded(loopNode) {
			t.Error("(*ExtWrapLoop).String must NOT be callNodeRankBounded (S2-1)")
		}
		if sum := ranks.funcs[loopNode.fn.obj]; sum == nil {
			t.Fatal("(*ExtWrapLoop).String missing from ranks.funcs")
		} else if unb, _ := sum.demand.isUnbounded(); !unb {
			t.Errorf("(*ExtWrapLoop).String demand must be unbounded (S2-1), got %+v", sum.demand)
		}
	})

	t.Run("S2_2_per_operand_does_not_strip_other_operands", func(t *testing.T) {
		multi := nodeOf("MultiOpAny")
		hasResolved, hasUnresolved := false, false
		for _, e := range multi.edges {
			if e.to == tokStr {
				if e.resolved {
					hasResolved = true
				} else if e.rank == rankUnranked {
					hasUnresolved = true
				}
			}
		}
		if !hasResolved || !hasUnresolved {
			t.Errorf("MultiOpAny must have both resolved and unresolved rankUnranked edges to (*Tok).String (S2-2), got resolved=%v unresolved=%v", hasResolved, hasUnresolved)
		}
	})

	t.Run("S2_3_imported_error_implsOf", func(t *testing.T) {
		initFmtMethodKeys()
		otherPkg := types.NewPackage("example.com/foreignerr", "foreignerr")
		idxFact := &runsIndexFact{
			Methods: map[string]runsData{
				fmtMethodKeyError: {Format: true},
			},
			Funcs:           map[string]runsData{},
			UnrankedMethods: map[string]bool{},
			UnrankedFuncs:   map[string]bool{},
		}
		pv2 := &pkgVerifier{
			pass: &analysis.Pass{
				Pkg: pkg,
				AllPackageFacts: func() []analysis.PackageFact {
					return []analysis.PackageFact{{Package: otherPkg, Fact: idxFact}}
				},
			},
			info:  info,
			order: pv.order,
			graph: cg,
		}
		impOut, impTargets := pv2.fmtImportedTargets(fmtActive{formatter: true}, true)
		if impOut == nil || !impOut.format || !slices.Contains(impTargets, tokStr) {
			t.Errorf("fmtImportedTargets must propagate imported Error() format summary to (*Tok).String (S2-3), got out=%+v targets=%d", impOut, len(impTargets))
		}
		// Exercise analyzeFormatOperand on the opError branch directly so dropping
		// the fmtImportedTargets call in analyzeFormatOperand is caught too.
		var errArg ast.Expr
		ast.Inspect(nodeOf("VerifiedErrFmt").fn.decl.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && len(call.Args) == 2 {
				errArg = call.Args[1]
				return false
			}
			return true
		})
		if errArg == nil {
			t.Fatal("err argument in VerifiedErrFmt not found")
		}
		fo := pv2.analyzeFormatOperand(errArg, operandVerbs{known: true, uses: []verbUse{{verb: 'v'}}}, false, false, true, false, errOriginResult{})
		if fo.extraOut == nil || !fo.extraOut.format || !slices.Contains(fo.targets, tokStr) {
			t.Errorf("analyzeFormatOperand(opError) must join imported Error() targets to (*Tok).String (S2-3), got extraOut=%+v targets=%d", fo.extraOut, len(fo.targets))
		}
	})
}

// TestForwarderFormatting checks Step 3 (D8): unexported non-escaping variadic
// formatting forwarder discovery, disqualification rules, call-graph precision,
// rank demand folding, and findValueCallers synchronization.
func TestForwarderFormatting(t *testing.T) {
	parallel(t)

	const extSrc = `package fmtcycleslib

import "fmt"

type Wrapper struct {
	Inner fmt.Stringer
}

func (w *Wrapper) String() string {
	if w == nil || w.Inner == nil {
		return ""
	}
	return w.Inner.String()
}
`
	const src = `package f47step3

import (
	"fmt"
	"fmtcycleslib"
	"io"
	"time"
)

type Tok struct{ N int }

// @Ensures True
func (t *Tok) String() (s string) { return "tok" }

type MyErr struct{}

// @Ensures True
func (e *MyErr) Error() (s string) { return "err" }

type MyWriter struct{}

func (w *MyWriter) Write(p []byte) (int, error) { return len(p), nil }

type lexer struct{ err error }

// Qualified forwarders.
func errorf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func (l *lexer) errorf(format string, args ...any) {
	l.err = fmt.Errorf(format, args...)
}

func warnf(format string, args ...any) string {
	return errorf(format, args...)
}

func debugln(args ...any) string {
	return fmt.Sprintln(args...)
}

func logIf(format string, args ...any) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

func multiWrap(format string, args ...any) error {
	_ = fmt.Sprintf(format, args...)
	return fmt.Errorf(format, args...)
}

func multiMixed(format string, args ...any) string {
	_ = fmt.Sprintln(args...)
	return fmt.Sprintf(format, args...)
}

func mutatedFmt(format string, args ...any) string {
	format = "%v " + format
	return fmt.Sprintf(format, args...)
}

func prefixedFmt(format string, args ...any) string {
	return fmt.Sprintf("pre: "+format, args...)
}

func writef(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}

// Disqualified candidates (D8).
func ExportedErrorf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func escFunc(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

var keepEscFunc = escFunc

func (l *lexer) escMethodExpr(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

var keepEscMethodExpr = (*lexer).escMethodExpr

func (l *lexer) escMethodVal(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func (l *lexer) directMethodExpr(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func callDirectMethodExpr(l *lexer) string {
	return (*lexer).directMethodExpr(l, "%d", 1)
}

// @Ensures True
func annFwd(format string, args ...any) (s string) {
	return fmt.Sprintf(format, args...)
}

func takeMethodVal(l *lexer) func(string, ...any) string {
	return l.escMethodVal
}

type errSink interface {
	ifaceErr(string, ...any) string
}

func (l *lexer) ifaceErr(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

type constraintSink interface {
	~*lexer
	unionErr(string, ...any) string
}

func useConstraint[T constraintSink](x T) string {
	return x.unionErr("%d", 1)
}

func (l *lexer) unionErr(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func litCap(format string, args ...any) func() string {
	return func() string { return fmt.Sprintf(format, args...) }
}

func mutArgs(format string, args ...any) string {
	args = append(args, 1)
	return fmt.Sprintf(format, args...)
}

func idxArgs(format string, args ...any) any {
	_ = fmt.Sprintf(format, args...)
	return args[0]
}

func cycA(format string, args ...any) string {
	return cycB(format, args...)
}

func cycB(format string, args ...any) string {
	return cycA(format, args...)
}

//go:linkname linkErr
func linkErr(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func dupTarget(x any, format string, args ...any) string {
	_ = x
	return fmt.Sprintf(format, args...)
}

func dupArgs(format string, args ...any) string {
	return dupTarget(args, format, args...)
}

func chainDisq(format string, args ...any) string {
	return ExportedErrorf(format, args...)
}

// Callers exercising forwarder call-site analysis.
func CallPlain(l *lexer, n int, s string, a any, tok *Tok, dur time.Duration) string {
	l.errorf("t=%T p=%p dur=%d", a, tok, dur)
	return errorf("n=%d s=%s", n, s) + warnf("%d", n) + debugln(n, s) + logIf("%d", n)
}

func CallWithTok(tok *Tok) string {
	return errorf("tok=%v", tok)
}

func CallNonFwdSpread(xs []any) string {
	return errorf("xs=%v", xs...)
}

func CallMutatedFmtWithType(a any) string {
	return mutatedFmt("%T", a)
}

func CallMutatedFmtWithInt(n int) string {
	return mutatedFmt("%d", n)
}

func CallPrefixedFmtWithType(a any) string {
	return prefixedFmt("%T", a)
}

func CallMixedWithType(a any) string {
	return multiMixed("%T", a)
}

func CallMultiWrapErr(err error) error {
	return multiWrap("%w", err)
}

func CallWritefPlain(w io.Writer, n int) {
	writef(w, "%d", n)
}

func CallExtWrap(w *fmtcycleslib.Wrapper) string {
	return errorf("%v", w)
}

func CallDisqExported(n int) string {
	return ExportedErrorf("%d", n)
}

// S3-2: Verified caller calling a forwarder with concrete *Tok must still get
// catchPanic targets (e.g. (*MyErr).Error) because checkFormattable does not
// run on forwarder call sites.
//
// @Ensures True
func VerifiedCallsFwd(tok *Tok) (s string) {
	return errorf("%v", tok)
}

// S3-1: Generic pointers *T, Wrap[T]{P *T}, and []*T must not bypass
// formatTargetsFor, plainWalkReason, rank, or findValueCallers.
type GenWrap[T any] struct {
	P *T
}

func GenPtrFwd[T any](p *T) string         { return errorf("%v", p) }
func GenPtrDirect[T any](p *T) string      { return fmt.Sprintf("%v", p) }
func GenWrapFwd[T any](w GenWrap[T]) string { return errorf("%v", w) }
func GenWrapDirect[T any](w GenWrap[T]) string { return fmt.Sprintf("%v", w) }
func GenSlicePtrDirect[T any](xs []*T) string { return fmt.Sprintf("%v", xs) }
`
	fset := token.NewFileSet()
	extFile, err := parser.ParseFile(fset, "fmtcycleslib.go", extSrc, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	extPkg, err := (&types.Config{Importer: importer.Default()}).Check("fmtcycleslib", fset, []*ast.File{extFile}, nil)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(fset, "f47step3.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Types:      map[ast.Expr]types.TypeAndValue{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits:  map[ast.Node]types.Object{},
		Instances:  map[*ast.Ident]types.Instance{},
	}
	imp := importerFunc(func(path string) (*types.Package, error) {
		if path == "fmtcycleslib" {
			return extPkg, nil
		}
		return importer.Default().Import(path)
	})
	pkg, err := (&types.Config{Importer: imp}).Check("f47step3", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	pass := &analysis.Pass{
		Fset:              fset,
		Files:             []*ast.File{file},
		Pkg:               pkg,
		TypesInfo:         info,
		TypesSizes:        types.SizesFor("gc", "amd64"),
		ReadFile:          func(string) ([]byte, error) { return []byte(src), nil },
		Report:            func(analysis.Diagnostic) {},
		AllPackageFacts:   func() []analysis.PackageFact { return nil },
		AllObjectFacts:    func() []analysis.ObjectFact { return nil },
		ExportObjectFact:  func(types.Object, analysis.Fact) {},
		ExportPackageFact: func(analysis.Fact) {},
		ImportObjectFact:  func(types.Object, analysis.Fact) bool { return false },
		ImportPackageFact: func(*types.Package, analysis.Fact) bool { return false },
	}
	pv := &pkgVerifier{
		pass:            pass,
		info:            info,
		res:             logic.NewResolver(),
		funcs:           map[*types.Func]*funcInfo{},
		reported:        map[string]bool{},
		outcomes:        map[*funcInfo]*outcome{},
		trusted:         map[*types.Func]*funcInfo{},
		origins:         map[*ast.BlockStmt]*origins{},
		knownReturns:    map[*funcInfo]bool{},
		isParameter:     map[*types.Var]bool{},
		invariants:      map[*types.TypeName]*invariantSet{},
		funcTypes:       map[*types.TypeName]*funcInfo{},
		importedTypes:   map[*types.TypeName]*funcInfo{},
		ifaceMethods:    map[*types.Func]*funcInfo{},
		importedMethods: map[*types.Func]*funcInfo{},
		pendingMethods:  map[*types.Func]bool{},
		typeEntries:     map[string]*funcInfo{},
		unentered:       map[string]bool{},
		ownStates:       map[*types.TypeName][]ifaceState{},
		foreignBroken:   map[*types.Package]bool{},
		imported:        map[*types.Func]*funcInfo{},
		foreign:         map[*types.Package]*logic.Resolver{},
		plain:           logic.NewResolver(),
		trustSources:    map[*trustFile]*token.File{},
	}
	pv.loadTrust(filepath.Join("testdata", "trusted.yaml"))
	pv.collect()
	pv.findSentinels()
	pv.findFixed()
	fwds := pv.fmtForwarders()
	cg := pv.callGraph()
	ranks := pv.solveRanks()

	nodeOf := func(name string) *callNode {
		t.Helper()
		for obj, n := range cg.byObj {
			if funcTitle(obj) == name {
				return n
			}
		}
		t.Fatalf("node %q not found", name)
		return nil
	}
	hasTarget := func(from, to *callNode) bool {
		for _, e := range from.edges {
			if e.to == to {
				return true
			}
		}
		return false
	}
	isBounded := func(name string) bool {
		t.Helper()
		n := nodeOf(name)
		res := ranks.nodes[rankNode{kind: rankNodeFunc, fn: n.fn.obj}]
		return res != nil && res.bounded
	}

	tokStr := nodeOf("(*Tok).String")
	myErr := nodeOf("(*MyErr).Error")
	myWriter := nodeOf("(*MyWriter).Write")

	t.Run("discovery_and_properties", func(t *testing.T) {
		qualified := []struct {
			name        string
			hasFormat   bool
			formatClean bool
			wrapErrs    bool
		}{
			{"errorf", true, true, false},
			{"(*lexer).errorf", true, true, true},
			{"warnf", true, true, false},
			{"debugln", false, true, false},
			{"logIf", true, true, false},
			{"multiWrap", true, true, true},
			{"multiMixed", true, false, false},
			{"mutatedFmt", true, false, false},
			{"prefixedFmt", true, false, false},
			{"writef", true, true, false},
		}
		for _, want := range qualified {
			n := nodeOf(want.name)
			fwd := fwds[n.fn.obj]
			if fwd == nil {
				t.Errorf("%s should qualify as a fmtForwarder", want.name)
				continue
			}
			if fwd.hasFormat != want.hasFormat || fwd.formatClean != want.formatClean || fwd.wrapErrs != want.wrapErrs {
				t.Errorf("%s summary mismatch: got hasFormat=%v formatClean=%v wrapErrs=%v, want %v %v %v",
					want.name, fwd.hasFormat, fwd.formatClean, fwd.wrapErrs, want.hasFormat, want.formatClean, want.wrapErrs)
			}
		}
		disqualified := []string{
			"ExportedErrorf", "escFunc", "(*lexer).escMethodExpr", "(*lexer).escMethodVal",
			"(*lexer).directMethodExpr", "annFwd",
			"(*lexer).ifaceErr", "(*lexer).unionErr", "litCap", "mutArgs", "idxArgs",
			"cycA", "cycB", "linkErr", "dupArgs", "chainDisq",
		}
		for _, name := range disqualified {
			n := nodeOf(name)
			if fwds[n.fn.obj] != nil {
				t.Errorf("%s must NOT qualify as a fmtForwarder (D8)", name)
			}
		}
	})

	t.Run("call_site_precision_and_soundness", func(t *testing.T) {
		// Clean callers: zero edges to Tok.String/MyErr.Error, clean out, rank-bounded, mayCallValues=false.
		for _, name := range []string{"CallPlain", "CallMutatedFmtWithInt"} {
			n := nodeOf(name)
			if hasTarget(n, tokStr) || hasTarget(n, myErr) {
				t.Errorf("%s must not have formatting edges to Tok.String or MyErr.Error", name)
			}
			if out := cg.outOf(n); out.format || out.top {
				t.Errorf("%s must not set out.format/top, got %+v", name, out)
			}
			if !isBounded(name) {
				t.Errorf("%s must be rank-bounded", name)
			}
			if pv.mayCallValues(n.fn.obj) {
				t.Errorf("%s must have mayCallValues=false", name)
			}
		}
		// Inside forwarders themselves, args... edges are suppressed!
		if hasTarget(nodeOf("errorf"), tokStr) {
			t.Error("errorf body must suppress forwarded args... edge to (*Tok).String")
		}
		// Non-args operand inside writef (w io.Writer) MUST remain intact!
		wf := nodeOf("writef")
		if hasTarget(wf, tokStr) {
			t.Error("writef body must suppress args... edge to (*Tok).String")
		}
		if !hasTarget(wf, myWriter) {
			t.Error("writef body must KEEP non-args io.Writer edge to (*MyWriter).Write (D8)")
		}
		// CallWithTok: unresolved rankUnranked edge to (*Tok).String.
		cTok := nodeOf("CallWithTok")
		foundUnres := false
		for _, e := range cTok.edges {
			if e.to == tokStr && !e.resolved && e.rank == rankUnranked {
				foundUnres = true
			}
		}
		if !foundUnres {
			t.Error("CallWithTok must emit unresolved rankUnranked edge to (*Tok).String")
		}
		if !pv.mayCallValues(cTok.fn.obj) {
			t.Error("CallWithTok must set mayCallValues=true")
		}
		// Unbounded / unsafe forwarder call sites: non-forwarded spread, unclean format + %T, wrapErrs, ext wrapper.
		for _, name := range []string{
			"CallNonFwdSpread", "CallMutatedFmtWithType", "CallPrefixedFmtWithType",
			"CallMixedWithType", "CallMultiWrapErr", "CallExtWrap",
		} {
			n := nodeOf(name)
			if !hasTarget(n, tokStr) {
				t.Errorf("%s must have edge to (*Tok).String", name)
			}
			if isBounded(name) {
				t.Errorf("%s must be rank-unbounded", name)
			}
			if !pv.mayCallValues(n.fn.obj) {
				t.Errorf("%s must have mayCallValues=true", name)
			}
		}
		// Disqualified ExportedErrorf retains full spread edges in its body.
		if !hasTarget(nodeOf("ExportedErrorf"), tokStr) {
			t.Error("disqualified ExportedErrorf must keep spread edge to (*Tok).String")
		}
		if isBounded("CallDisqExported") {
			t.Error("CallDisqExported must be rank-unbounded through disqualified ExportedErrorf")
		}
		// S3-2: VerifiedCallsFwd must receive catchPanic targets (MyErr.Error).
		if !hasTarget(nodeOf("VerifiedCallsFwd"), myErr) {
			t.Error("VerifiedCallsFwd must include catchPanic target (*MyErr).Error (S3-2)")
		}
		// S3-1: Generic pointer operands (*T, GenWrap[T]{P *T}, []*T) via both
		// direct fmt.Sprintf and forwarders must emit (*Tok).String, be
		// rank-unbounded, and set mayCallValues=true.
		for _, name := range []string{
			"GenPtrFwd", "GenPtrDirect", "GenWrapFwd", "GenWrapDirect", "GenSlicePtrDirect",
		} {
			n := nodeOf(name)
			if !hasTarget(n, tokStr) {
				t.Errorf("%s must have edge to (*Tok).String (S3-1)", name)
			}
			if isBounded(name) {
				t.Errorf("%s must be rank-unbounded (S3-1)", name)
			}
			if !pv.mayCallValues(n.fn.obj) {
				t.Errorf("%s must have mayCallValues=true (S3-1)", name)
			}
		}
	})

	// In a package with NO local String/Error/Format/GoString methods,
	// callGraph().sites[call] is empty, so findValueCallers MUST itself mark
	// unsafe forwarder call sites (any, spread, external code-holding receiver)
	// as mayCallValues=true while keeping plain forwarder calls false.
	t.Run("no_local_stringers_mayCallValues", func(t *testing.T) {
		const minSrc = `package f47step3min

import (
	"fmt"
	"fmtcycleslib"
)

func errorf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func PlainFwd(n int) string                  { return errorf("%d", n) }
func AnyFwd(a any) string                    { return errorf("%v", a) }
func SpreadFwd(xs []any) string              { return errorf("%v", xs...) }
func ExtWrapFwd(w *fmtcycleslib.Wrapper) string { return errorf("%v", w) }
`
		fset2 := token.NewFileSet()
		file2, err := parser.ParseFile(fset2, "f47step3min.go", minSrc, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		info2 := &types.Info{
			Defs:       map[*ast.Ident]types.Object{},
			Uses:       map[*ast.Ident]types.Object{},
			Types:      map[ast.Expr]types.TypeAndValue{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
			Implicits:  map[ast.Node]types.Object{},
			Instances:  map[*ast.Ident]types.Instance{},
		}
		pkg2, err := (&types.Config{Importer: imp}).Check("f47step3min", fset2, []*ast.File{file2}, info2)
		if err != nil {
			t.Fatal(err)
		}
		pass2 := &analysis.Pass{
			Fset:              fset2,
			Files:             []*ast.File{file2},
			Pkg:               pkg2,
			TypesInfo:         info2,
			TypesSizes:        types.SizesFor("gc", "amd64"),
			ReadFile:          func(string) ([]byte, error) { return []byte(minSrc), nil },
			Report:            func(analysis.Diagnostic) {},
			AllPackageFacts:   func() []analysis.PackageFact { return nil },
			AllObjectFacts:    func() []analysis.ObjectFact { return nil },
			ExportObjectFact:  func(types.Object, analysis.Fact) {},
			ExportPackageFact: func(analysis.Fact) {},
			ImportObjectFact:  func(types.Object, analysis.Fact) bool { return false },
			ImportPackageFact: func(*types.Package, analysis.Fact) bool { return false },
		}
		pv2 := &pkgVerifier{
			pass:            pass2,
			info:            info2,
			res:             logic.NewResolver(),
			funcs:           map[*types.Func]*funcInfo{},
			reported:        map[string]bool{},
			outcomes:        map[*funcInfo]*outcome{},
			trusted:         map[*types.Func]*funcInfo{},
			origins:         map[*ast.BlockStmt]*origins{},
			knownReturns:    map[*funcInfo]bool{},
			isParameter:     map[*types.Var]bool{},
			invariants:      map[*types.TypeName]*invariantSet{},
			funcTypes:       map[*types.TypeName]*funcInfo{},
			importedTypes:   map[*types.TypeName]*funcInfo{},
			ifaceMethods:    map[*types.Func]*funcInfo{},
			importedMethods: map[*types.Func]*funcInfo{},
			pendingMethods:  map[*types.Func]bool{},
			typeEntries:     map[string]*funcInfo{},
			unentered:       map[string]bool{},
			ownStates:       map[*types.TypeName][]ifaceState{},
			foreignBroken:   map[*types.Package]bool{},
			imported:        map[*types.Func]*funcInfo{},
			foreign:         map[*types.Package]*logic.Resolver{},
			plain:           logic.NewResolver(),
			trustSources:    map[*trustFile]*token.File{},
		}
		pv2.loadTrust(filepath.Join("testdata", "trusted.yaml"))
		pv2.collect()
		pv2.findSentinels()
		pv2.findFixed()
		fnObj := func(name string) *types.Func {
			t.Helper()
			obj := pkg2.Scope().Lookup(name)
			if obj == nil {
				t.Fatalf("%s not found", name)
			}
			return obj.(*types.Func)
		}
		if pv2.mayCallValues(fnObj("PlainFwd")) {
			t.Error("PlainFwd must have mayCallValues=false")
		}
		for _, name := range []string{"AnyFwd", "SpreadFwd", "ExtWrapFwd"} {
			if !pv2.mayCallValues(fnObj(name)) {
				t.Errorf("%s must have mayCallValues=true even with zero local Stringers", name)
			}
		}
	})
}

type importerFunc func(path string) (*types.Package, error)

func (f importerFunc) Import(path string) (*types.Package, error) { return f(path) }
