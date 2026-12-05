package fmtcycles

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// Tok has a String method and formats %T, %p, non-stringable verbs, pure
// stdlib Stringers (time.Duration, *strings.Builder), known stdlib errors,
// embedded pointers, and stickyRO fields without triggering recursion:through-format.
type Tok struct {
	Line int
	Val  TokVal
	Dur  time.Duration
}

type TokVal int

// @Ensures True
func (v TokVal) String() (s string) { return "val" }

// DateFmt has Format(string) string, which is NOT fmt.Formatter.
type DateFmt struct{ Day int }

func (d DateFmt) Format(layout string) string { return layout }

// Chain holds a pointer to itself; printed via fmtPointer at depth > 0.
type Chain struct {
	Val  int
	Next *Chain
}

// PrivTok hides a *Tok in an unexported non-embedded field (flagStickyRO).
type PrivTok struct {
	t *Tok
}

// MyErr is a concrete error type in this package whose Error() does not call
// (*Tok).String().
type MyErr struct{ Msg string }

// @Requires e != nil And |e.Msg| <= 100
// @Ensures True
func (e *MyErr) Error() (s string) {
	return fmt.Sprintf("err: %s", e.Msg)
}

// @Ensures True
func (t *Tok) String() (s string) {
	if t == nil {
		return "<nil>"
	}
	return fmt.Sprintf("line=%d val=%d dur=%v ptr=%p", t.Line, t.Val, t.Dur, t)
}

// Formatting %T on any/error/io.Reader inside String() triggers no cycle.
//
// @Ensures True
func (t *Tok) FormatTypeAndPtr(a any, r io.Reader, err error, xs []*Tok) (s string) {
	s = fmt.Sprintf("%T %T %p", a, err, t)
	s = fmt.Sprintf("%p %T %T", xs, r, a)
	return s
}

// Formatting known stdlib errors, pure stdlib Stringers, embedded pointers,
// and stickyRO fields inside a Stringer triggers no cycle (both orders).
//
// @Requires |msg| <= 100
// @Ensures True
func (t *Tok) FormatSafeValues(msg string, c Chain, p PrivTok) (s string) {
	e1 := errors.New("boom")
	e2 := fmt.Errorf("wrap: %s", msg)
	s = fmt.Sprintf("%v %v %v %v", e1, e2, c, p)
	s = fmt.Sprintf("%v %v %v %v", p, c, e2, e1)
	return s
}

// Formatting into *strings.Builder and *bytes.Buffer with concrete %T, %d, %p.
//
// @Requires t != nil
// @Ensures True
func FormatIntoBuffers(t *Tok) (s string) {
	var sb strings.Builder
	var bb bytes.Buffer
	_, _ = fmt.Fprintf(&sb, "%T %d %p", t, t.Line, t)
	_, _ = fmt.Fprintf(&bb, "%p %d %T", t, t.Line, t)
	return sb.String() + bb.String()
}

// Counter recurses on its own String() through fmt.Sprintf with a Variant
// (resolved recursion, NOT unbreakable recursion:through-format).
type Counter int

// @Requires c >= 0
// @Variant c
// @Ensures True
func (c Counter) String() (s string) {
	if c == 0 {
		return "0"
	}
	return fmt.Sprintf("(%v)", c-1)
}

// Step 3 (D8): Unexported non-escaping variadic formatting forwarders eliminate
// false recursion:through-format cycles when callers pass plain operands.
type LexRunner interface {
	// @Ensures True
	Step(pos int)
}

type lex struct {
	err error
}

func (l *lex) errorf(format string, args ...any) {
	l.err = fmt.Errorf(format, args...)
}

func warnf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func warnf2(format string, args ...any) string {
	return warnf(format, args...)
}

func debugln(args ...any) string {
	return fmt.Sprintln(args...)
}

func (l *lex) Step(pos int) {
	l.errorf("unexpected token at %d", pos)
	_ = warnf2("pos=%d", pos)
	_ = debugln(pos)
}

type LexTok struct {
	R   LexRunner
	Pos int
}

// @Requires t != nil And t.R != nil
// @Ensures True
func (t *LexTok) String() (s string) {
	t.R.Step(t.Pos)
	return "lextok"
}
