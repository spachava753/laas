// Package rankcycle tests Step 2 positive value-rank call-graph cases:
// same-package decorators (two kinds composed in both orders), mutual
// helper+decorator, trusted runs wrappers, immutable value-receiver and
// defined-func decorators, rank-preserving func-value parameters, and D7
// known-origin error variables.
package rankcycle

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// --- 1. Two ordinary io.Writer decorators in both composition orders ---

type prefixWriter struct {
	w   io.Writer
	tag byte
}

// @Requires e != nil And e.w != nil And 0 <= |p|
// @Modifies e.w
// @Ensures 0 <= n And n <= |p| And (n < |p| -> err != nil)
func (e *prefixWriter) Write(p []byte) (n int, err error) {
	return e.w.Write(p)
}

// MakePrefixWriter wraps w in a prefixWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func MakePrefixWriter(w io.Writer, tag byte) (out io.Writer) {
	return &prefixWriter{w: w, tag: tag}
}

type countWriter struct {
	w    io.Writer
	mark int
}

// @Requires c != nil And c.w != nil And 0 <= |p|
// @Modifies c.w
// @Ensures 0 <= n And n <= |p| And (n < |p| -> err != nil)
func (c *countWriter) Write(p []byte) (n int, err error) {
	return c.w.Write(p)
}

// MakeCountWriter wraps w in a countWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func MakeCountWriter(w io.Writer) (out io.Writer) {
	return &countWriter{w: w}
}

// ComposeAB composes prefixWriter over countWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func ComposeAB(w io.Writer) (out io.Writer) {
	return MakePrefixWriter(MakeCountWriter(w), 'a')
}

// ComposeBA composes countWriter over prefixWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func ComposeBA(w io.Writer) (out io.Writer) {
	return MakeCountWriter(MakePrefixWriter(w, 'b'))
}

// --- 2. Mutual helper + decorator ---

// writeMark is a verified helper called by headerWriter.Write while itself
// calling w.Write (cycle: writeMark -> (*headerWriter).Write -> writeMark).
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func writeMark(w io.Writer, n int) {
	_, _ = fmt.Fprintf(w, "%d", n)
}

type headerWriter struct {
	w   io.Writer
	hdr byte
}

// @Requires h != nil And h.w != nil And 0 <= |p|
// @Modifies h.w
// @Ensures 0 <= n And n <= |p| And (n < |p| -> err != nil)
func (h *headerWriter) Write(p []byte) (n int, err error) {
	w := h.w
	writeMark(w, len(p))
	return w.Write(p)
}

// MakeHeaderWriter wraps w in a headerWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func MakeHeaderWriter(w io.Writer) (out io.Writer) {
	return &headerWriter{w: w, hdr: 'h'}
}

// --- 3. Decorator calling trusted io.WriteString and fmt.Fprintf ---

type stringWriter struct {
	w   io.Writer
	tag int
}

// @Requires s != nil And s.w != nil And 0 <= |p|
// @Modifies s.w
// @Ensures 0 <= n And n <= |p| And (n < |p| -> err != nil)
func (s *stringWriter) Write(p []byte) (n int, err error) {
	w := s.w
	_, _ = io.WriteString(w, "hdr:")
	_, _ = fmt.Fprintf(w, "%d", len(p))
	return w.Write(p)
}

// MakeStringWriter wraps w in a stringWriter.
//
// @Requires w != nil
// @Ensures out != nil And fresh(out, w)
func MakeStringWriter(w io.Writer) (out io.Writer) {
	return &stringWriter{w: w, tag: 1}
}

// --- 4. Unexported non-escaping immutable value-receiver & defined-func decorators ---

// Runner is a stateless callback interface.
type Runner interface {
	// @Requires True
	// @Ensures True
	Run()
}

type immValWrap struct {
	r   Runner
	tag int
}

// @Requires v.r != nil
// @Ensures True
func (v immValWrap) Run() {
	v.r.Run()
}

// MakeImmValWrap converts an immutable value-receiver wrapper to Runner.
//
// @Requires r != nil
// @Ensures out != nil
func MakeImmValWrap(r Runner) (out Runner) {
	return immValWrap{r: r, tag: 1}
}

// @Ensures True
type immFuncWrap func()

// @Requires f != nil
// @Ensures True
func (f immFuncWrap) Run() {
	f()
}

// MakeImmFuncWrap converts an immutable defined-func type to Runner.
//
// @Ensures out != nil
func MakeImmFuncWrap() (out Runner) {
	var f immFuncWrap = func() {}
	return f
}

// --- 5. Function-value parameter self-call (rank-preserving, non-duplicating) ---

// StepFn is a contracted self-taking function type.
//
// @Ensures True
type StepFn func(StepFn)

// runStep calls its parameter with nil (budget drops from 1 + r(x) to r(x)).
//
// @Ensures True
func runStep(x StepFn) {
	if x != nil {
		x(nil)
	}
}

// MakeRunStep exposes runStep as a StepFn value.
//
// @Ensures out != nil
func MakeRunStep() (out StepFn) {
	return runStep
}

// --- 6. D7: Known-origin error variables ---

// @Ensures (ok -> err = nil) And (~ok -> err != nil)
func helperMakeErr(ok bool) (err error) {
	if ok {
		return nil
	}
	return errors.New("helper failed")
}

// CheckKnownErrors verifies that local error variables from errors.New,
// fmt.Errorf, same-package verified helpers, raw trusted vouches (os.Open),
// and flow-sensitive reuse before an unvouched call are all known at call.
//
// @Requires w != nil And |path| <= 64
// @Modifies w
// @Ensures True
func CheckKnownErrors(w io.Writer, path string, ok bool) (out error) {
	err := errors.New("boom")
	if errors.Is(err, io.EOF) {
		return fmt.Errorf("direct: %w", err)
	}
	err = helperMakeErr(ok)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("helper: %w", err)
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	_ = f.Close()
	// Flow-sensitive reuse: overwriting err later with an unvouched interface
	// return must not poison the earlier known-origin checks above.
	_, err = w.Write([]byte("ok"))
	return err
}
