// Package step2 exercises the shipped entries and built-in errors models of
// F43 step 2 in both directions: calls that must verify without fake cycles
// and calls whose real cycles must be refused.
package step2

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync/atomic"

	"cycles/step2imp"
)

// Unrelated has an exported method that calls back into every verifying
// function below; none of those calls may reach Unrelated.
type Unrelated struct{}

func (Unrelated) Boom() {
	_ = LoadOK(nil)
	_, _, _ = ReadRuneOK(nil)
	EscapeOK(nil)
	_ = WithoutCancelOK(nil)
	_ = ErrorsIsOK(nil)
	_ = ErrorsAsOK(nil)
	_ = ErrorsAsTypeOK(nil)
}

// LoadOK calls (*sync/atomic.Value).Load, which runs nothing of what v holds.
//
// @Requires v != nil
// @Ensures True
func LoadOK(v *atomic.Value) (x any) { return v.Load() }

// ReadRuneOK calls (*bufio.Reader).ReadRune; the package has no Read method
// calling back into ReadRuneOK, so there is no cycle.
//
// @Requires b != nil And ready(b)
// @Modifies b
// @Ensures ready(b') And (err = nil -> 1 <= size And size <= 4) And (err != nil -> size = 0)
func ReadRuneOK(b *bufio.Reader) (r rune, size int, err error) { return b.ReadRune() }

// EscapeOK calls (*encoding/json.Encoder).SetEscapeHTML, which runs nothing
// of the writer enc holds.
//
// @Requires enc != nil
// @Modifies enc
// @Ensures True
func EscapeOK(enc *json.Encoder) { enc.SetEscapeHTML(false) }

// WithoutCancelOK calls context.WithoutCancel, which runs nothing of ctx.
//
// @Requires ctx != nil
// @Ensures err = nil Or err = context.Canceled Or err = context.DeadlineExceeded
func WithoutCancelOK(ctx context.Context) (err error) { return context.WithoutCancel(ctx).Err() }

// ErrorsIsOK calls errors.Is on a known error; unrelated exported methods
// are not reached.
//
// @Ensures True
func ErrorsIsOK(err error) (ok bool) {
	e := errors.New("x")
	return errors.Is(e, io.EOF)
}

// ErrorsAsOK calls errors.As with a non-local target *json.SyntaxError.
//
// @Ensures True
func ErrorsAsOK(err error) (ok bool) {
	e := errors.New("x")
	var se *json.SyntaxError
	return errors.As(e, &se)
}

// ErrorsAsTypeOK calls errors.AsType with a non-local target *json.SyntaxError.
//
// @Ensures True
func ErrorsAsTypeOK(err error) (ok bool) {
	e := errors.New("x")
	_, ok = errors.AsType[*json.SyntaxError](e)
	return ok
}

// --- Negative / defective companions: real cycles must be refused ---

// badReader reads by calling back into ReadRuneCycle.
type badReader struct{}

func (badReader) Read([]byte) (int, error) {
	_, _, _ = ReadRuneCycle(nil)
	return 0, io.EOF
}

// @Requires b != nil And ready(b)
// @Modifies b
// @Ensures ready(b')
func ReadRuneCycle(b *bufio.Reader) (r rune, size int, err error) {
	return b.ReadRune() // want `this call may not end: ReadRuneCycle hands b to b.ReadRune\(\) at step2.go:\d+:\d+, which may run badReader.Read, badReader.Read calls ReadRuneCycle`
}

// srcErr provides a source-vouched error (accepted by vcgen's knownError, but
// unknown to callgraph.go's pure-AST D7 check, so errors.Is/As/AsType still
// exercise errorsErrMethods cycles).
type srcErr interface {
	// @Vouches err
	// @Ensures ok -> err = nil
	Get(ok bool) (err error)
}

type fixedSrc struct{}

// @Ensures (ok -> err = nil) And (~ok -> err != nil)
func (fixedSrc) Get(ok bool) (err error) {
	if ok {
		return nil
	}
	return errors.New("x")
}

// badIs has an Is method calling back into ErrorsIsCycle.
type badIs struct{}

func (badIs) Error() string { return "badIs" }
func (badIs) Is(error) bool {
	_ = ErrorsIsCycle()
	return false
}

// @Ensures True
func ErrorsIsCycle() (ok bool) {
	var src srcErr = fixedSrc{}
	e := src.Get(false)
	return errors.Is(e, io.EOF) // want `this call may not end: ErrorsIsCycle hands e to errors.Is\(e, io.EOF\) at step2.go:\d+:\d+, which may run badIs.Is, badIs.Is calls ErrorsIsCycle`
}

// badUnwrap has an Unwrap() error method calling back into ErrorsUnwrapCycle.
type badUnwrap struct{}

func (badUnwrap) Error() string { return "badUnwrap" }
func (badUnwrap) Unwrap() error {
	_ = ErrorsUnwrapCycle()
	return nil
}

// @Ensures True
func ErrorsUnwrapCycle() (ok bool) {
	var src srcErr = fixedSrc{}
	e := src.Get(false)
	return errors.Is(e, io.EOF) // want `this call may not end: ErrorsUnwrapCycle hands e to errors.Is\(e, io.EOF\) at step2.go:\d+:\d+, which may run badUnwrap.Unwrap, badUnwrap.Unwrap calls ErrorsUnwrapCycle`
}

// badUnwrapMulti has an Unwrap() []error method calling back into ErrorsUnwrapMultiCycle.
type badUnwrapMulti struct{}

func (badUnwrapMulti) Error() string { return "badUnwrapMulti" }
func (badUnwrapMulti) Unwrap() []error {
	_ = ErrorsUnwrapMultiCycle()
	return nil
}

// @Ensures True
func ErrorsUnwrapMultiCycle() (ok bool) {
	var src srcErr = fixedSrc{}
	e := src.Get(false)
	return errors.Is(e, io.EOF) // want `this call may not end: ErrorsUnwrapMultiCycle hands e to errors.Is\(e, io.EOF\) at step2.go:\d+:\d+, which may run badUnwrapMulti.Unwrap, badUnwrapMulti.Unwrap calls ErrorsUnwrapMultiCycle`
}

// badAs has an As method calling back into ErrorsAsCycle and ErrorsAsTypeCycle.
type badAs struct{}

func (badAs) Error() string { return "badAs" }
func (badAs) As(any) bool {
	_ = ErrorsAsCycle()
	_ = ErrorsAsTypeCycle()
	return false
}

// @Ensures True
func ErrorsAsCycle() (ok bool) {
	var src srcErr = fixedSrc{}
	e := src.Get(false)
	var se *json.SyntaxError
	return errors.As(e, &se) // want `this call may not end: ErrorsAsCycle hands e to errors.As\(e, &se\) at step2.go:\d+:\d+, which may run badAs.As, badAs.As calls ErrorsAsCycle`
}

// @Ensures True
func ErrorsAsTypeCycle() (ok bool) {
	var src srcErr = fixedSrc{}
	e := src.Get(false)
	_, ok = errors.AsType[*json.SyntaxError](e) // want `this call may not end: ErrorsAsTypeCycle hands e to errors.AsType\[\*json.SyntaxError\]\(e\) at step2.go:\d+:\d+, which may run badAs.As, badAs.As calls ErrorsAsTypeCycle`
	return ok
}

// PingImpl implements step2imp.Pinger and calls ErrorsIsImpCycle; an imported
// error (step2imp.ImpErr) whose Is calls P.Ping closes the cycle.
type PingImpl struct{}

// @Variant 1
// @Ensures True
func (PingImpl) Ping() (n int) {
	_ = ErrorsIsImpCycle() // want `this call may not end: PingImpl.Ping calls ErrorsIsImpCycle at step2.go:\d+:\d+, ErrorsIsImpCycle hands e to errors.Is\(e, io.EOF\) at step2.go:\d+:\d+, which may run PingImpl.Ping`
	return step2imp.Plain()
}

// @Variant 0
// @Ensures True
func ErrorsIsImpCycle() (ok bool) {
	var src srcErr = fixedSrc{}
	e := src.Get(false)
	return errors.Is(e, io.EOF) // want `this call may not end: ErrorsIsImpCycle hands e to errors.Is\(e, io.EOF\) at step2.go:\d+:\d+, which may run PingImpl.Ping, PingImpl.Ping calls ErrorsIsImpCycle`
}
