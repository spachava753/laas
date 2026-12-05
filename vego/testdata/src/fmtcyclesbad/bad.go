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

// A10 (Step 3 / D8): Forwarder call passing a concrete Stringer emits an
// unresolved formatting edge at the call site, catching the recursion cycle.
type RunnerFwdTok interface {
	// @Ensures True
	RunFwdTok()
}

func fwdErr(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

type UnvFwdTok struct{ L *LoopFwdTok }

func (u UnvFwdTok) RunFwdTok() {
	_ = fwdErr("tok %v", u.L)
}

type LoopFwdTok struct{ R RunnerFwdTok }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopFwdTok) String() (s string) {
	l.R.RunFwdTok() // want `vego:\ this\ call\ may\ not\ end:.*UnvFwdTok\.RunFwdTok formats with fwdErr\("tok %v", u\.L\).*which may run \(\*LoopFwdTok\)\.String`
	return "fwdtok"
}

// A11 (Step 3 / D8): An unexported method matching an interface in the package
// MUST be disqualified from being a forwarder, so its body keeps full spread
// edges even when a caller passes plain ints.
type RunnerIfaceFwd interface {
	// @Ensures True
	RunIfaceFwd()
}

type privFwdSink interface {
	sinkErr(string, ...any) string
}

type UnvIfaceFwd struct{}

func (u UnvIfaceFwd) sinkErr(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func (u UnvIfaceFwd) RunIfaceFwd() {
	var s privFwdSink = u
	_ = s.sinkErr("%d", 1)
}

type LoopIfaceFwd struct{ R RunnerIfaceFwd }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopIfaceFwd) String() (s string) {
	l.R.RunIfaceFwd() // want `vego:\ this\ call\ may\ not\ end:.*sinkErr.*LoopIfaceFwd`
	return "ifacefwd"
}

// A12 (Step 3 / D8): Non-forwarded spread into a qualified forwarder
// (fwdSpreadErr("%v", u.Args...)) gets full spread effect at the call site.
type RunnerFwdSpread interface {
	// @Ensures True
	RunFwdSpread()
}

func fwdSpreadErr(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

type UnvFwdSpread struct{ Args []any }

func (u UnvFwdSpread) RunFwdSpread() {
	_ = fwdSpreadErr("%v", u.Args...)
}

type LoopFwdSpread struct{ R RunnerFwdSpread }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopFwdSpread) String() (s string) {
	l.R.RunFwdSpread() // want `vego:\ this\ call\ may\ not\ end:.*UnvFwdSpread\.RunFwdSpread formats with fwdSpreadErr\("%v", u\.Args\.\.\.\).*which may run \(\*LoopFwdSpread\)\.String`
	return "fwdspread"
}

// A13 (Step 3 / D8): Forwarder that mutates format has formatClean=false, so
// %T on any is NOT trusted at the call site.
type RunnerMutFmt interface {
	// @Ensures True
	RunMutFmt()
}

func mutFmtFwd(format string, args ...any) string {
	format = "%v " + format
	return fmt.Sprintf(format, args...)
}

type UnvMutFmt struct{ A any }

func (u UnvMutFmt) RunMutFmt() {
	_ = mutFmtFwd("%T", u.A)
}

type LoopMutFmt struct{ R RunnerMutFmt }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopMutFmt) String() (s string) {
	l.R.RunMutFmt() // want `vego:\ this\ call\ may\ not\ end:.*UnvMutFmt\.RunMutFmt formats with mutFmtFwd\("%T", u\.A\).*which may run \(\*LoopMutFmt\)\.String`
	return "mutfmt"
}

// A14 (S3-1): Pointer to a type parameter (*T) formatted directly or via a
// forwarder invokes pointer-receiver String() on the instantiated concrete type.
type RunnerGenPtr interface {
	// @Ensures True
	RunGenPtr()
}

func genPtrDirect[T any](p *T) string {
	return fmt.Sprintf("%v", p)
}

func genPtrFwd[T any](p *T) string {
	return fwdErr("%v", p)
}

type UnvGenPtrDirect struct{ L *LoopGenPtrDirect }

func (u UnvGenPtrDirect) RunGenPtr() { _ = genPtrDirect(u.L) }

type LoopGenPtrDirect struct{ R RunnerGenPtr }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopGenPtrDirect) String() (s string) {
	l.R.RunGenPtr() // want `vego:\ this\ call\ may\ not\ end:.*genPtrDirect.*\(\*LoopGenPtrDirect\)\.String`
	return "genptrdirect"
}

type RunnerGenPtrFwd interface {
	// @Ensures True
	RunGenPtrFwd()
}

type UnvGenPtrFwd struct{ L *LoopGenPtrFwd }

func (u UnvGenPtrFwd) RunGenPtrFwd() { _ = genPtrFwd(u.L) }

type LoopGenPtrFwd struct{ R RunnerGenPtrFwd }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopGenPtrFwd) String() (s string) {
	l.R.RunGenPtrFwd() // want `vego:\ this\ call\ may\ not\ end:.*genPtrFwd.*\(\*LoopGenPtrFwd\)\.String`
	return "genptrfwd"
}

// A15 (S3-1): Struct holding *T (GenWrap[T]{P *T}) at depth > 0 also invokes
// pointer-receiver String() before fmt skips dereferencing at depth > 0.
type GenWrap[T any] struct{ P *T }

func genWrapDirect[T any](w GenWrap[T]) string {
	return fmt.Sprintf("%v", w)
}

func genWrapFwd[T any](w GenWrap[T]) string {
	return fwdErr("%v", w)
}

type RunnerGenWrap interface {
	// @Ensures True
	RunGenWrap()
}

type UnvGenWrap struct{ L *LoopGenWrap }

func (u UnvGenWrap) RunGenWrap() { _ = genWrapDirect(GenWrap[LoopGenWrap]{P: u.L}) }

type LoopGenWrap struct{ R RunnerGenWrap }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopGenWrap) String() (s string) {
	l.R.RunGenWrap() // want `vego:\ this\ call\ may\ not\ end:.*genWrapDirect.*\(\*LoopGenWrap\)\.String`
	return "genwrap"
}

type RunnerGenWrapFwd interface {
	// @Ensures True
	RunGenWrapFwd()
}

type UnvGenWrapFwd struct{ L *LoopGenWrapFwd }

func (u UnvGenWrapFwd) RunGenWrapFwd() { _ = genWrapFwd(GenWrap[LoopGenWrapFwd]{P: u.L}) }

type LoopGenWrapFwd struct{ R RunnerGenWrapFwd }

// @Requires l != nil And l.R != nil
// @Ensures True
func (l *LoopGenWrapFwd) String() (s string) {
	l.R.RunGenWrapFwd() // want `vego:\ this\ call\ may\ not\ end:.*genWrapFwd.*\(\*LoopGenWrapFwd\)\.String`
	return "genwrapfwd"
}
