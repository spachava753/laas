package fmtcyclesbad

import (
	"fmt"
	"fmtcycleslib"
	"io"
)

// A1 (D1.3): Unexported embedded struct clears flagEmbedRO on its exported
// fields, so fmt.Sprintf("%v", OuterEmb{privEmb{Pub: l}}) calls (*LoopEmb).String()
// and overflows the stack at runtime. Isolated via RunnerEmb so only
// formatTargetsFor catches the cycle.
type RunnerEmb interface {
	// @Ensures True
	RunEmb()
}

type privEmb struct {
	Pub *LoopEmb
}

type OuterEmb struct {
	privEmb
}

type UnvEmb struct{ L *LoopEmb }

func (u UnvEmb) RunEmb() {
	_ = fmt.Sprintf("%v", OuterEmb{privEmb{Pub: u.L}})
}

type LoopEmb struct{ R RunnerEmb }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopEmb) String() (s string) {
	l.R.RunEmb() // want `vego:\ this\ call\ may\ not\ end:.*RunEmb.*LoopEmb`
	return "emb"
}

// A2 (D6): Depth > 0 pointer with String() IS called by fmt before skipping
// pointer dereference.
type RunnerBox interface {
	// @Ensures True
	RunBox()
}

type BoxPtr struct {
	P *LoopBox
}

type UnvBox struct{ L *LoopBox }

func (u UnvBox) RunBox() {
	_ = fmt.Sprintf("%v", BoxPtr{P: u.L})
}

type LoopBox struct{ R RunnerBox }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopBox) String() (s string) {
	l.R.RunBox() // want `vego:\ this\ call\ may\ not\ end:.*RunBox.*LoopBox`
	return "box"
}

// A3 (D6): Non-pointer verb %s on embedded pointer hits badVerb (resetting
// depth to 0), reaching nested (*LoopBadVerb).String().
type RunnerBadVerb interface {
	// @Ensures True
	RunBadVerb()
}

type Mid struct {
	B *LoopBadVerb
}

type Top struct {
	M *Mid
}

type UnvBadVerb struct{ L *LoopBadVerb }

func (u UnvBadVerb) RunBadVerb() {
	_ = fmt.Sprintf("%s", Top{M: &Mid{B: u.L}})
}

type LoopBadVerb struct{ R RunnerBadVerb }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopBadVerb) String() (s string) {
	l.R.RunBadVerb() // want `vego:\ this\ call\ may\ not\ end:.*RunBadVerb.*LoopBadVerb`
	return "badverb"
}

// A4b (D6 catchPanic): An unverified RunPanic() calling fmt.Sprintf("%v", err)
// may run an unverified Error() that panics with PanicStr; fmt.catchPanic
// catches it and calls PanicStr.String(), causing an infinite loop at runtime.
// Gating the error {Format, Error} short-circuit on verifiedNode catches this!
type RunnerPanic interface {
	// @Ensures True
	RunPanic()
}

type PanickingErr struct {
	S PanicStr
}

func (p PanickingErr) Error() string {
	panic(p.S)
}

type UnvPanic struct {
	Err error
}

func (u UnvPanic) RunPanic() {
	_ = fmt.Sprintf("%v", u.Err)
}

type PanicStr struct {
	R RunnerPanic
}

// @Requires p.R != nil
// @Ensures True
func (p PanicStr) String() (s string) {
	p.R.RunPanic() // want `vego:\ this\ call\ may\ not\ end:.*UnvPanic\.RunPanic formats with fmt\.Sprintf\("%v", u\.Err\).*which may run PanicStr\.String`
	return "ok"
}

// A5 (D6 promoted interface method): EmbStr embeds an unexported stringer
// interface, promoting interface method String(). Because the embedded field
// is unexported, ONLY checking isIfaceMethod(m) in types.NewMethodSet(EmbStr)
// catches this cycle!
type RunnerProm interface {
	// @Ensures True
	RunProm()
}

type privStringer interface {
	String() string
}

type EmbStr struct {
	privStringer
}

type UnvProm struct{ L *LoopPromIface }

func (u UnvProm) RunProm() {
	_ = fmt.Sprintf("%v", EmbStr{u.L})
}

type LoopPromIface struct{ R RunnerProm }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopPromIface) String() (s string) {
	l.R.RunProm() // want `vego:\ this\ call\ may\ not\ end:.*RunProm.*LoopPromIface`
	return "prom"
}

// A6 (D6 non-formatted operand w io.Writer): %T suppresses p, NOT w!
type WriterLoop struct {
	W io.Writer
}

// @Requires w != nil And w.W != nil
// @Modifies w.W
// @Ensures True
func (w *WriterLoop) Write(p []byte) (n int, err error) {
	_, _ = fmt.Fprintf(w.W, "%T", p) // want `vego:\ this\ call\ may\ not\ end:.*fmt\.Fprintf.*WriterLoop`
	return len(p), nil
}

// A8: Exact fmt.Formatter (Format(fmt.State, rune)) is called even by %d.
type RunnerFmt interface {
	// @Ensures True
	RunFmt()
}

type UnvFmt struct{ R RealFmtLoop }

func (u UnvFmt) RunFmt() {
	_ = fmt.Sprintf("%d", u.R)
}

type RealFmtLoop struct{ R RunnerFmt }

// @Requires r.R != nil
// @Ensures True
func (r RealFmtLoop) Format(s fmt.State, verb rune) {
	r.R.RunFmt() // want `vego:\ this\ call\ may\ not\ end:.*UnvFmt\.RunFmt formats with fmt\.Sprintf\("%d", u\.R\).*which may run RealFmtLoop\.Format`
}

// A9 (S2-1): External trusted String() whose receiver holds code (fmt.Stringer)
// and omits runs MUST be refused by checkFormattable (not under runs is NOT
// not run) AND must not be treated as pure in callgraph/rank.
type ExtWrapLoop struct {
	W *fmtcycleslib.Wrapper
}

// @Requires l != nil
// @Ensures True
func (l *ExtWrapLoop) String() (s string) {
	return fmt.Sprintf("%v", l.W) // want `vego:\ cannot\ verify\ String:.*holds.*list w under runs`
}
