// Package rankbufiobad tests adversarial negative probes for strictly scoped
// *bufio.Writer conversions (D8 of Feature 44). Every function here must be rejected.
package rankbufiobad

import (
	"bufio"
	"fmt"
	"io"

	"rankbuflib"
)

type box struct {
	bw *bufio.Writer
}

var globalW io.Writer

// Sink is a source interface whose method takes an io.Writer argument.
type Sink interface {
	// @Requires w != nil
	// @Modifies w
	// @Ensures True
	Take(w io.Writer)
}

// ResetWriter has Reset (no shipped contract).
type ResetWriter interface {
	Write(p []byte) (n int, err error)
	Reset(w io.Writer)
}

// StatefulWriter is a source interface with a declared state.
//
// @State active
type StatefulWriter interface {
	// @Receiver w
	// @Modifies w, behind(w)
	// @Ensures active(w') And 0 <= n <= |p| And (n < |p| -> err != nil)
	Write(p []byte) (n int, err error)
}

// WriterFn is a function type taking an io.Writer.
//
// @Requires dst != nil
// @Modifies dst
// @Ensures True
type WriterFn func(dst io.Writer)

// WriteMethod is a function type matching (*bufio.Writer).Write.
//
// @Ensures 0 <= n <= |p| And (n < |p| -> err != nil)
type WriteMethod func(p []byte) (n int, err error)

// ExtReset is project-trusted with empty keeps (could assert *bufio.Writer and Reset(nil)).
func ExtReset(w io.Writer) {}

// ConvertParam refuses converting a *bufio.Writer parameter.
//
// @Requires bw != nil And ready(bw)
// @Modifies bw
// @Ensures True
func ConvertParam(bw *bufio.Writer) {
	var x io.Writer = bw // want `converting bw to an interface is not supported: only a \*bufio.Writer made here by bufio.NewWriter`
	_, _ = x.Write([]byte("a"))
}

// ConvertField refuses converting a *bufio.Writer read from a struct field.
//
// @Requires b != nil And b.bw != nil And ready(b.bw)
// @Modifies b.bw
// @Ensures True
func ConvertField(b *box) {
	var x io.Writer = b.bw // want `converting b.bw to an interface is not supported: only a \*bufio.Writer made here by bufio.NewWriter`
	_, _ = x.Write([]byte("a"))
}

// ConvertZero refuses converting a zero &bufio.Writer{}.
//
// @Ensures True
func ConvertZero() {
	bw := &bufio.Writer{}
	var x io.Writer = bw // want `converting bw to an interface is not supported: only a \*bufio.Writer made here by bufio.NewWriter`
	_, _ = x.Write([]byte("a"))
}

// ConvertBranchOneNotFresh refuses when one branch is a parameter.
//
// @Requires w != nil And param != nil And ready(param)
// @Modifies w, param
// @Ensures True
func ConvertBranchOneNotFresh(w io.Writer, param *bufio.Writer, cond bool) {
	var bw *bufio.Writer
	if cond {
		bw = bufio.NewWriter(w)
	} else {
		bw = param
	}
	var x io.Writer = bw // want `converting bw to an interface is not supported: only a \*bufio.Writer made here by bufio.NewWriter`
	_, _ = x.Write([]byte("a"))
}

// ReturnConverted refuses returning the converted io.Writer.
//
// @Requires w != nil
// @Ensures out != nil
func ReturnConverted(w io.Writer) (out io.Writer) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	return x // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
}

// ReturnInlineConverted refuses returning bufio.NewWriter(w) directly as io.Writer.
//
// @Requires w != nil
// @Ensures out != nil
func ReturnInlineConverted(w io.Writer) (out io.Writer) {
	return bufio.NewWriter(w) // want `bufio.NewWriter\(w\) is or holds a \*bufio.Writer converted to an interface`
}

// ReturnUnderlyingAfterConvert refuses returning bw after converting it to io.Writer.
//
// @Requires w != nil
// @Modifies w
// @Ensures bw != nil
func ReturnUnderlyingAfterConvert(w io.Writer) (bw *bufio.Writer) {
	bw = bufio.NewWriter(w)
	var x io.Writer = bw
	_, _ = x.Write([]byte("a"))
	return bw // want `bw is or holds a \*bufio.Writer converted to an interface`
}

// StoreConvertedInField refuses storing converted x into a struct field in memory.
//
// @Requires w != nil And h != nil
// @Modifies h
// @Ensures True
func StoreConvertedInField(w io.Writer, h *rankbuflib.Holder) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	h.W = x // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
}

// StoreConvertedInSlice refuses storing converted x into a slice literal.
//
// @Requires w != nil
// @Ensures True
func StoreConvertedInSlice(w io.Writer) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	ws := []io.Writer{x} // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
	_ = ws
}

// StoreConvertedInGlobal refuses storing converted x into a package-level variable.
//
// @Requires w != nil
// @Modifies globalW
// @Ensures True
func StoreConvertedInGlobal(w io.Writer) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	globalW = x // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
}

// ReturnConvertedAsAny refuses boxing x into any and returning it.
//
// @Requires w != nil
// @Ensures True
func ReturnConvertedAsAny(w io.Writer) (a any) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	a = x
	return a // want `a, which holds bw, is or holds a \*bufio.Writer converted to an interface`
}

// StoreBWBeforeConvert refuses when bw escaped into memory BEFORE conversion (AttackBefore).
//
// @Requires w != nil And b != nil
// @Modifies w, b
// @Ensures True
func StoreBWBeforeConvert(w io.Writer, b *box) {
	bw := bufio.NewWriter(w)
	b.bw = bw // want `bw is or holds a \*bufio.Writer converted to an interface`
	var x io.Writer = bw
	_, _ = x.Write([]byte("a"))
}

// StoreBWAliasAfterConvert refuses when an alias bw2 escapes AFTER conversion (AttackAliasAfter).
//
// @Requires w != nil And b != nil
// @Modifies w, b
// @Ensures True
func StoreBWAliasAfterConvert(w io.Writer, b *box) {
	bw := bufio.NewWriter(w)
	bw2 := bw
	var x io.Writer = bw
	b.bw = bw2 // want `bw2, which holds bw, is or holds a \*bufio.Writer converted to an interface`
	_, _ = x.Write([]byte("a"))
}

// CaptureInEscapingLit refuses capturing converted x in an escaping function literal.
//
// @Requires w != nil
// @Ensures True
func CaptureInEscapingLit(w io.Writer) (fn func()) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw // want `bw is or holds a \*bufio.Writer converted to an interface`
	return func() { // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
		_, _ = x.Write([]byte("a"))
	}
}

// PassToKeepingHelper refuses handing bw to a verified helper that keeps it.
//
// @Requires w != nil And h != nil
// @Modifies h
// @Ensures True
func PassToKeepingHelper(w io.Writer, h *rankbuflib.Holder) {
	bw := bufio.NewWriter(w)
	rankbuflib.KeepWriter(bw, h) // want `bw is or holds a \*bufio.Writer converted to an interface`
}

// PassToTrustedDirect refuses handing converted x to a project-trusted function (keeps: []).
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func PassToTrustedDirect(w io.Writer) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	ExtReset(x) // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
}

// PassToTrustedCrossPkg refuses handing bw to a cross-package verified helper that
// passes it to a project-trusted function (OwnBufioUnsafe propagation).
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func PassToTrustedCrossPkg(w io.Writer) {
	bw := bufio.NewWriter(w)
	rankbuflib.PassToTrusted(bw) // want `bw is or holds a \*bufio.Writer converted to an interface`
}

// PassToSourceIfaceArg refuses passing converted x to a source interface method.
//
// @Requires w != nil And s != nil
// @Modifies w
// @Ensures True
func PassToSourceIfaceArg(w io.Writer, s Sink) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	s.Take(x) // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
}

// PassToFuncValue refuses passing converted x to a function value.
//
// @Requires w != nil And f != nil
// @Modifies w
// @Ensures True
func PassToFuncValue(w io.Writer, f WriterFn) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	f(x) // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
}

// ReturnThroughIdentity refuses returning the result of rankbuflib.Identity(bw).
//
// @Requires w != nil
// @Ensures out != nil
func ReturnThroughIdentity(w io.Writer) (out io.Writer) {
	bw := bufio.NewWriter(w)
	y := rankbuflib.Identity(bw)
	return y // want `y, which holds bw, is or holds a \*bufio.Writer converted to an interface`
}

// PassToBufioNewWriter refuses wrapping converted x in bufio.NewWriter (keeps: w: [result]).
//
// @Requires w != nil
// @Ensures True
func PassToBufioNewWriter(w io.Writer) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	bw2 := bufio.NewWriter(x) // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
	_ = bw2
}

// PassToFmtFormatArg refuses passing converted x as a format operand (not writer param).
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func PassToFmtFormatArg(w io.Writer) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	_, _ = fmt.Fprintf(w, "%v", x) // want `x, which holds bw, is or holds a \*bufio.Writer converted to an interface`
}

// MethodValueEscapes refuses escaping bw.Write as a method value.
//
// @Requires w != nil
// @Ensures True
func MethodValueEscapes(w io.Writer) (fn WriteMethod) {
	bw := bufio.NewWriter(w)
	return bw.Write // want `cannot verify MethodValueEscapes: Write may call through a function value or an interface value`
}

// ConvertToResetIface refuses converting bw to an interface with an unseen method (Reset).
//
// @Requires w != nil
// @Ensures True
func ConvertToResetIface(w io.Writer) {
	bw := bufio.NewWriter(w)
	var r ResetWriter = bw // want `converting a value of type \*bufio.Writer to ResetWriter is not supported: ResetWriter has a method with no contract`
	_ = r
}

// ConvertToStatefulIface refuses converting bw to a stateful interface.
//
// @Requires w != nil
// @Ensures True
func ConvertToStatefulIface(w io.Writer) {
	bw := bufio.NewWriter(w)
	var s StatefulWriter = bw // want `converting a value of type \*bufio.Writer to StatefulWriter is not supported: StatefulWriter has states`
	_ = s
}

// pickSecond is a verified variadic helper returning ws[1].
//
// @Requires |ws| >= 2
// @Ensures True
func pickSecond(ws ...io.Writer) (out io.Writer) {
	return ws[1]
}

// LeakInPlaceLit refuses leaking bw through a direct in-place function literal parameter (S3-1).
//
// @Requires w != nil
// @Ensures True
func LeakInPlaceLit(w io.Writer) (out io.Writer) {
	bw := bufio.NewWriter(w)
	return func(x io.Writer) (r io.Writer) { return x }(bw) // want `is or holds a \*bufio.Writer converted to an interface`
}

// LeakInPlaceLitNaked refuses leaking bw through an in-place literal with a naked return (S3-1).
//
// @Requires w != nil
// @Ensures True
func LeakInPlaceLitNaked(w io.Writer) (out io.Writer) {
	bw := bufio.NewWriter(w)
	return func(x io.Writer) (r io.Writer) { r = x; return }(bw) // want `is or holds a \*bufio.Writer converted to an interface`
}

// LeakBoundLit refuses leaking bw through a bound local function literal parameter (S3-1).
//
// @Requires w != nil
// @Ensures True
func LeakBoundLit(w io.Writer) (out io.Writer) {
	bw := bufio.NewWriter(w)
	id := func(x io.Writer) (r io.Writer) { return x }
	return id(bw) // want `is or holds a \*bufio.Writer converted to an interface`
}

// LeakDeferInPlaceLit refuses leaking bw through a deferred in-place literal parameter (S3-1).
//
// @Requires w != nil
// @Ensures True
func LeakDeferInPlaceLit(w io.Writer) (out io.Writer) {
	bw := bufio.NewWriter(w)
	defer func(x io.Writer) { out = x }(bw)
	return w // want `is or holds a \*bufio.Writer converted to an interface`
}

// LeakDeferBoundLit refuses leaking bw through a deferred bound literal parameter (S3-1).
//
// @Requires w != nil
// @Ensures True
func LeakDeferBoundLit(w io.Writer) (out io.Writer) {
	bw := bufio.NewWriter(w)
	fn := func(x io.Writer) { out = x }
	defer fn(bw)
	return w // want `is or holds a \*bufio.Writer converted to an interface`
}

// LeakVariadic refuses passing converted bw into a variadic slice parameter (S3-2).
//
// @Requires w != nil
// @Ensures True
func LeakVariadic(w io.Writer) (out io.Writer) {
	bw := bufio.NewWriter(w)
	return pickSecond(w, bw) // want `bw is or holds a \*bufio.Writer converted to an interface`
}

// LeakVariadicInPlaceLit refuses packing converted bw into a variadic in-place literal (S3-1+S3-2).
//
// @Requires w != nil
// @Ensures True
func LeakVariadicInPlaceLit(w io.Writer) (out io.Writer) {
	bw := bufio.NewWriter(w)
	return func(ws ...io.Writer) (r io.Writer) { return ws[1] }(w, bw) // want `packed into a variadic slice` `returned by LeakVariadicInPlaceLit`
}
