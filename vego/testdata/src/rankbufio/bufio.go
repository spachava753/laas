// Package rankbufio verifies ordinary positive uses of strictly scoped
// *bufio.Writer -> io.Writer / io.StringWriter conversions (D8 of Feature 44).
package rankbufio

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"rankbuflib"
)

// Pair is a sibling struct kept apart from the writer's footprint.
type Pair struct {
	A int
	B int
}

type localPair struct {
	w io.Writer
}

type payload struct {
	N int
}

// localWrite writes a fixed tag through w without keeping w.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func localWrite(w io.Writer) (err error) {
	_, err = w.Write([]byte("local"))
	return err
}

// DirectWrite1 converts a local *bufio.Writer to io.Writer, writes through x,
// then flushes bw.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func DirectWrite1(w io.Writer) (err error) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	if _, err = x.Write([]byte("a")); err != nil {
		return err
	}
	return bw.Flush()
}

// DirectWrite2 writes through bw first, then through converted x, then flushes.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func DirectWrite2(w io.Writer) (err error) {
	bw := bufio.NewWriter(w)
	if _, err = bw.Write([]byte("a")); err != nil {
		return err
	}
	var x io.Writer = bw
	if _, err = x.Write([]byte("b")); err != nil {
		return err
	}
	return bw.Flush()
}

// WithStringWriter1 converts bw explicitly to io.StringWriter and calls WriteString.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func WithStringWriter1(w io.Writer, s string) (err error) {
	bw := bufio.NewWriter(w)
	var sw io.StringWriter = bw
	if _, err = sw.WriteString(s); err != nil {
		return err
	}
	return bw.Flush()
}

// WithStringWriter2 passes bw directly to io.WriteString (optional StringWriter).
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func WithStringWriter2(w io.Writer, s string) (err error) {
	bw := bufio.NewWriter(w)
	if _, err = io.WriteString(bw, s); err != nil {
		return err
	}
	return bw.Flush()
}

// WithHelpersAB calls local and cross-package helpers, fmt.Fprintf, io.WriteString,
// and json.NewEncoder(...).Encode on converted bw in order A then B, keeping p.A.
//
// @Requires w != nil And p != nil
// @Modifies w
// @Ensures p.A' = p.A
func WithHelpersAB(w io.Writer, p *Pair, n int) (err error) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	if err = rankbuflib.WriteTwice(x, []byte("1"), []byte("2")); err != nil {
		return err
	}
	if err = rankbuflib.WriteStrings(bw, "hi", "there"); err != nil {
		return err
	}
	if err = rankbuflib.FormatLines(x, n); err != nil {
		return err
	}
	if err = localWrite(x); err != nil {
		return err
	}
	if _, err = fmt.Fprintf(x, "%d", n); err != nil {
		return err
	}
	if err = json.NewEncoder(x).Encode(payload{N: n}); err != nil {
		return err
	}
	return bw.Flush()
}

// WithHelpersBA runs the same helpers in the reverse order B then A.
//
// @Requires w != nil And p != nil
// @Modifies w
// @Ensures p.A' = p.A
func WithHelpersBA(w io.Writer, p *Pair, n int) (err error) {
	bw := bufio.NewWriter(w)
	var x io.Writer = bw
	if err = json.NewEncoder(x).Encode(payload{N: n}); err != nil {
		return err
	}
	if _, err = fmt.Fprintf(x, "%d", n); err != nil {
		return err
	}
	if err = localWrite(x); err != nil {
		return err
	}
	if err = rankbuflib.FormatLines(x, n); err != nil {
		return err
	}
	if err = rankbuflib.WriteStrings(bw, "there", "hi"); err != nil {
		return err
	}
	if err = rankbuflib.WriteTwice(x, []byte("2"), []byte("1")); err != nil {
		return err
	}
	return bw.Flush()
}

// BothBranchesFresh creates bw via bufio.NewWriter in both branches before converting.
//
// @Requires w1 != nil And w2 != nil
// @Modifies w1, w2
// @Ensures True
func BothBranchesFresh(w1, w2 io.Writer, cond bool) (err error) {
	var bw *bufio.Writer
	if cond {
		bw = bufio.NewWriter(w1)
	} else {
		bw = bufio.NewWriter(w2)
	}
	var x io.Writer = bw
	_, err = x.Write([]byte("ok"))
	return err
}

// WithDeferFlush flushes bw in a deferred literal while x is used locally.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func WithDeferFlush(w io.Writer) (err error) {
	bw := bufio.NewWriter(w)
	defer func() {
		_ = bw.Flush()
	}()
	var x io.Writer = bw
	_, err = x.Write([]byte("deferred"))
	return err
}

// WithLocalStruct keeps converted bw inside a non-escaping local struct value.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func WithLocalStruct(w io.Writer) (err error) {
	bw := bufio.NewWriter(w)
	s := localPair{w: bw}
	if err = localWrite(s.w); err != nil {
		return err
	}
	return bw.Flush()
}

// InlineConversion converts bufio.NewWriter(w) directly at a call site.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func InlineConversion(w io.Writer) (err error) {
	_, err = io.WriteString(bufio.NewWriter(w), "inline")
	return err
}

// ThroughIdentityUsedLocally passes bw through rankbuflib.Identity and uses the
// returned io.Writer only locally.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func ThroughIdentityUsedLocally(w io.Writer) (err error) {
	bw := bufio.NewWriter(w)
	x := rankbuflib.Identity(bw)
	if _, err = x.Write([]byte("id")); err != nil {
		return err
	}
	return bw.Flush()
}

// TwoBufiosSequential converts two *bufio.Writer wrappers over two io.Writer
// parameters sequentially across footprint epochs in both orders.
//
// @Requires w1 != nil And w2 != nil
// @Modifies w1, w2
// @Ensures True
func TwoBufiosSequential(w1, w2 io.Writer) (err error) {
	b1 := bufio.NewWriter(w1)
	if err = localWrite(b1); err != nil {
		return err
	}
	if err = b1.Flush(); err != nil {
		return err
	}
	b2 := bufio.NewWriter(w2)
	if err = localWrite(b2); err != nil {
		return err
	}
	if _, err = fmt.Fprintf(b2, "x"); err != nil {
		return err
	}
	if err = b2.Flush(); err != nil {
		return err
	}
	b1b := bufio.NewWriter(w1)
	if err = localWrite(b1b); err != nil {
		return err
	}
	return b1b.Flush()
}

// TwoBufiosSameParamSequential converts two *bufio.Writer wrappers over the
// same writer sequentially across footprint epochs.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func TwoBufiosSameParamSequential(w io.Writer) (err error) {
	b1 := bufio.NewWriter(w)
	if err = localWrite(b1); err != nil {
		return err
	}
	if err = b1.Flush(); err != nil {
		return err
	}
	b2 := bufio.NewWriter(w)
	if err = localWrite(b2); err != nil {
		return err
	}
	return b2.Flush()
}
