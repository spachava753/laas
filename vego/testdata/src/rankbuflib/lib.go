// Package rankbuflib provides cross-package helpers for testing strictly scoped
// *bufio.Writer conversions (D8 of Feature 44).
package rankbuflib

import (
	"fmt"
	"io"
)

// Holder stores an io.Writer in memory.
type Holder struct {
	W io.Writer
}

// WriteTwice writes a then b to w without keeping w.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func WriteTwice(w io.Writer, a, b []byte) (err error) {
	if _, err = w.Write(a); err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

// WriteStrings writes two strings via io.WriteString (asserts io.StringWriter).
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func WriteStrings(w io.Writer, a, b string) (err error) {
	if _, err = io.WriteString(w, a); err != nil {
		return err
	}
	_, err = io.WriteString(w, b)
	return err
}

// FormatLines writes a formatted integer line to w.
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func FormatLines(w io.Writer, n int) (err error) {
	_, err = fmt.Fprintf(w, "%d\n", n)
	return err
}

// Identity returns w unchanged (does not keep w, result flows from w).
//
// @Requires w != nil
// @Ensures out = w
func Identity(w io.Writer) (out io.Writer) {
	return w
}

// KeepWriter stores w in h.W (keeps w).
//
// @Requires w != nil And h != nil
// @Modifies h
// @Ensures True
func KeepWriter(w io.Writer, h *Holder) {
	h.W = w
}

// ExtTouch is a project-trusted function with empty keeps that could assert
// w to *bufio.Writer and call Reset(nil).
func ExtTouch(w io.Writer) {}

// PassToTrusted hands w to ExtTouch (keeps[0] == false, bufioUnsafe[0] == true).
//
// @Requires w != nil
// @Modifies w
// @Ensures True
func PassToTrusted(w io.Writer) {
	ExtTouch(w)
}
